package injector

import (
	"fmt"
	"log"
	"log/slog"
	"sync"
	"test/pkg/config"
	"test/pkg/models/wallet"
	"test/tools/logging"
	"time"

	"github.com/jackc/pgx/v5"
	gpsql "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	orm  *OrmConnectionsInjector
	once sync.Once
)

// OrmConnectionsInjector - инъектор подключений GORM
type OrmConnectionsInjector struct {
	logger         *slog.Logger
	DatabaseConfig config.PgConfig
	connection     *gorm.DB
}

// PostgresOrm Postgres получает менеджер подключений Postgres для GORM
func (i *OrmConnectionsInjector) PostgresOrm() (*gorm.DB, error) {
	if i.connection != nil {
		return i.connection, nil
	}
	dsn := i.connectionDsnString()
	gormCfg := gorm.Config{}
	db, err := gorm.Open(gpsql.Open(dsn), &gormCfg)
	if err != nil {
		i.logger.Error("Ошибка при подключении к БД")
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		i.logger.Error("Ошибка при подключении к БД")
		return nil, err
	}
	sqlDB.SetMaxOpenConns(i.DatabaseConfig.MaxConnections)
	sqlDB.SetMaxIdleConns(i.DatabaseConfig.MaxConnections / 2)
	duration := time.Duration(i.DatabaseConfig.MaxConnectionIdleTime) * time.Second
	sqlDB.SetConnMaxLifetime(duration)
	i.connection = db
	return db, nil
}

func (i *OrmConnectionsInjector) mustMigrate() error {
	schema := pgx.Identifier{i.DatabaseConfig.Schema}.Sanitize()
	i.connection.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schema))
	err := i.connection.AutoMigrate(&wallet.Wallet{})
	i.createInitialData()
	return err
}

// Создание начальных данных в БД так как API ручка для добавления записей не предусмотрена
func (i *OrmConnectionsInjector) createInitialData() {
	schema := pgx.Identifier{i.DatabaseConfig.Schema}.Sanitize()
	var count int64
	i.connection.Model(&wallet.Wallet{}).Count(&count)
	if count == 0 {
		i.connection.Exec(fmt.Sprintf("INSERT INTO %s.wallets DEFAULT VALUES", schema))
		i.connection.Exec(fmt.Sprintf("INSERT INTO %s.wallets DEFAULT VALUES", schema))
		i.connection.Exec(fmt.Sprintf("INSERT INTO %s.wallets DEFAULT VALUES", schema))
	}
}

func (i *OrmConnectionsInjector) connectionDsnString() string {
	cfg := i.DatabaseConfig
	connStr := fmt.Sprintf(
		"user=%v password=%v host=%v port=%v dbname=%v sslmode=disable search_path=%v",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.Schema,
	)
	return connStr
}

func Orm() *OrmConnectionsInjector {
	if orm == nil {
		orm = mustInitOrm()
	}
	return orm
}

func mustInitOrm() *OrmConnectionsInjector {
	once.Do(func() {
		logger := logging.WithModuleName("OrmConnectionsInjector")
		orm = &OrmConnectionsInjector{
			DatabaseConfig: config.Config().Pg,
			logger:         logger,
		}
		_, err := orm.PostgresOrm()
		if err != nil {
			log.Fatalf("Не удалось подключится к БД %v", err)
		}
		err = orm.mustMigrate()
		if err != nil {
			log.Fatalf("Ошибка при миграции %v", err)
		}
	})
	db, err := orm.connection.DB()
	if err != nil {
		log.Fatalf("Не удалось подключится к БД %v", err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatalf("Ошибка проверки подключения к БД %v", err)
	}
	return orm
}

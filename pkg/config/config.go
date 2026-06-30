package config

import (
	"log"
	"os"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

var (
	config *ModuleConfig
	once   sync.Once
)

const cfgPath = "../config.env"

type ModuleConfig struct {
	Host    string       `yaml:"host" env:"HOST" env-default:"localhost"`
	Port    int          `yaml:"port" env:"PORT" envDefault:"8080"`
	Pg      PgConfig     `yaml:"pg"`
	Logging LoggerConfig `yaml:"logging"`
}

type PgConfig struct {
	Host                  string `env:"PG_HOST" env-default:"localhost"`
	Port                  int    `env:"PG_PORT" envDefault:"5432"`
	Username              string `env:"PG_USER" env-default:"postgres"`
	Password              string `env:"PG_PASSWORD" env-default:"postgres"`
	Database              string `env:"PG_DATABASE" env-default:"postgres"`
	Schema                string `env:"PG_SCHEMA" env-default:"public"`
	MaxConnections        int    `env:"PG_MAX_CONNS" env-default:"10"`
	MaxConnectionIdleTime int    `env:"PG_MAX_CONN_IDLE_TIME" env-default:"100"`
}

type LoggerConfig struct {
	RootLogLevel string `env:"LOG_LEVEL" env-default:"DEBUG"`
}

func Config() *ModuleConfig {
	if config == nil {
		config = mustLoadConfig()
	}
	return config
}

func mustLoadConfig() *ModuleConfig {
	once.Do(func() {
		configPath := os.Getenv("CONFIG_PATH")
		if len(configPath) == 0 {
			configPath = cfgPath
		}
		var cfg ModuleConfig
		var cfgErr error
		_, fileErr := os.Stat(configPath)
		if os.IsNotExist(fileErr) {
			log.Println(
				"Файл конфигурации не найден, " +
					"используются только переменные окружения",
			)
			cfgErr = cleanenv.ReadEnv(&cfg)
		} else {
			log.Println("Файл конфигурации найден")
			cfgErr = cleanenv.ReadConfig(configPath, &cfg)
		}
		if cfgErr != nil {
			log.Fatalf("Ошибка при чтении конфигурации: %v", cfgErr)
		}
		config = &cfg
	})

	return config
}

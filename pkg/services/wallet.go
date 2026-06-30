package services

import (
	"errors"
	"log/slog"
	"test/pkg/models/errs/net"
	"test/pkg/models/wallet"
	"test/tools/logging"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletService struct {
	logger *slog.Logger
	orm    *gorm.DB
}

func NewWalletService(orm *gorm.DB) *WalletService {
	return &WalletService{
		orm:    orm,
		logger: logging.WithModuleName("WalletService"),
	}
}

func (w WalletService) GetWallet(id string) (*wallet.Wallet, error) {
	wall := &wallet.Wallet{}
	qRes := w.orm.First(&wall, id)
	err := qRes.Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, net.DatabaseError("Запись не найдена", &err)
	}
	if err != nil {
		return nil, net.DatabaseError("Ошибка при получении записи", &err)
	}
	return wall, err
}

func (w WalletService) ChangeWallet(
	id uuid.UUID,
	amount float64,
	operation wallet.OperationType,
) (*wallet.Wallet, error) {
	exptr := "amount + ?"
	if operation == wallet.WithdrawOperation {
		exptr = "amount - ?"
	}
	wall := &wallet.Wallet{}
	res := w.orm.
		Model(wall).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Update("amount", gorm.Expr(exptr, amount))
	if res.Error != nil {
		return nil, net.DatabaseError("Ошибка при обновлении записи", &res.Error)
	}
	if res.RowsAffected < 0 {
		return nil, net.DatabaseError("Запись не найдена", nil)
	}
	return wall, nil
}

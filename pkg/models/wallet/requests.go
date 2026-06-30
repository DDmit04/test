package wallet

import (
	"github.com/google/uuid"
)

type ChangeWalletRequest struct {
	WalletId      uuid.UUID     `validate:"required" schema:"valletId" json:"valletId"`
	Amount        float64       `validate:"required,gt=0" schema:"amount" json:"amount"`
	OperationType OperationType `validate:"required,oneof=DEPOSIT WITHDRAW" schema:"operationType" json:"operationType"`
}

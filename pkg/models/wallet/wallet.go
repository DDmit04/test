package wallet

import "github.com/google/uuid"

type OperationType string

const (
	DepositOperation  OperationType = "DEPOSIT"
	WithdrawOperation OperationType = "WITHDRAW"
)

type Wallet struct {
	Id     uuid.UUID `json:"id" gorm:"primary_key;type:uuid;default:gen_random_uuid()"`
	Amount float64   `json:"amount" gorm:"default:0"`
}

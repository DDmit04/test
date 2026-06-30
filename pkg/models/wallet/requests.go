package wallet

type ChangeWalletRequest struct {
	WalletId      string        `validate:"required,uuid4" schema:"valletId" json:"valletId"`
	Amount        float64       `validate:"required,gt=0" schema:"amount" json:"amount"`
	OperationType OperationType `validate:"required,oneof=DEPOSIT WITHDRAW" schema:"operationType" json:"operationType"`
}

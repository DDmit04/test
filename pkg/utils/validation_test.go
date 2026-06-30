package utils

import (
	"net/http"
	"reflect"
	"test/pkg/models/errs/net"
	"test/pkg/models/wallet"
	"testing"

	"github.com/google/uuid"
)

func TestValidateModel(t *testing.T) {
	tests := []struct {
		name  string
		model interface{}
		want  *net.ErrorResponse
	}{
		{
			name: "valid model deposit",
			model: wallet.ChangeWalletRequest{
				WalletId:      uuid.New().String(),
				OperationType: wallet.DepositOperation,
				Amount:        10,
			},
			want: nil,
		},
		{
			name: "valid model withdraw",
			model: wallet.ChangeWalletRequest{
				WalletId:      uuid.New().String(),
				OperationType: wallet.WithdrawOperation,
				Amount:        10,
			},
			want: nil,
		},
		{
			name: "invalid amount 0",
			model: wallet.ChangeWalletRequest{
				WalletId:      uuid.New().String(),
				OperationType: wallet.WithdrawOperation,
				Amount:        0,
			},
			want: &net.ErrorResponse{
				Message:       "Неверный запрос",
				DetailMessage: "Поле \"amount\" является обязательным",
				ErrorCode:     net.ValidationErrorCode,
				Status:        http.StatusBadRequest,
			},
		},
		{
			name: "invalid amount negative",
			model: wallet.ChangeWalletRequest{
				WalletId:      uuid.New().String(),
				OperationType: wallet.WithdrawOperation,
				Amount:        -10,
			},
			want: &net.ErrorResponse{
				Message:       "Неверный запрос",
				DetailMessage: "Поле \"amount\" не прошло валидацию",
				ErrorCode:     net.ValidationErrorCode,
				Status:        http.StatusBadRequest,
			},
		},
		{
			name: "invalid operation",
			model: wallet.ChangeWalletRequest{
				WalletId:      uuid.New().String(),
				OperationType: "qwe",
				Amount:        10,
			},
			want: &net.ErrorResponse{
				Message:       "Неверный запрос",
				DetailMessage: "Поле \"operationType\" выходит за рамки разрешённых значений (DEPOSIT WITHDRAW)",
				ErrorCode:     net.ValidationErrorCode,
				Status:        http.StatusBadRequest,
			},
		},
		{
			name: "invalid id",
			model: wallet.ChangeWalletRequest{
				WalletId:      "qwe",
				OperationType: wallet.WithdrawOperation,
				Amount:        10,
			},
			want: &net.ErrorResponse{
				Message:       "Неверный запрос",
				DetailMessage: "Поле \"valletId\" должно содержать валидный UUID4",
				ErrorCode:     net.ValidationErrorCode,
				Status:        http.StatusBadRequest,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateModel(tt.model)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ValidateModel() = %v, want %v", got, tt.want)
			}
		})
	}
}

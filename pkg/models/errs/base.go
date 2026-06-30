package errs

import (
	"net/http"
	"strings"
)

const (
	ErrorCode = "Error"
)

type ModuleError struct {
	Status      int
	ErrorCode   string
	BaseMessage string
	Message     string
	BaseError   *error
}

func (m ModuleError) Error() string {
	var sb strings.Builder
	if m.BaseMessage != "" {
		sb.WriteString(m.BaseMessage)
	} else {
		sb.WriteString("Ошибка")
	}

	sb.WriteString(": ")

	if m.Message != "" {
		sb.WriteString(m.Message)
	} else {
		sb.WriteString("Что то пошло не так")
	}
	return sb.String()
}

func UnexpectedError(message string, baseError *error) *ModuleError {
	return &ModuleError{
		BaseMessage: "Что то пошло не так",
		ErrorCode:   ErrorCode,
		Message:     message,
		BaseError:   baseError,
		Status:      http.StatusInternalServerError,
	}
}

package net

import (
	"net/http"
	errs "test/pkg/models/errs"
)

const (
	RequestErrorCode = "RequestError"
)

func RequestError(message string, baseError *error) *errs.ModuleError {
	return &errs.ModuleError{
		BaseMessage: "ошибка при выполнении запроса",
		ErrorCode:   RequestErrorCode,
		Message:     message,
		BaseError:   baseError,
		Status:      http.StatusInternalServerError,
	}
}

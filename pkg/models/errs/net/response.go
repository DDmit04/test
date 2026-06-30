package net

import (
	"net/http"
	"test/pkg/models/errs"
)

const (
	NotFoundErrorCode   = "NotFoundError"
	ValidationErrorCode = "ValidationError"
	DatabaseErrorCode   = "DatabaseError"
)

type ErrorResponse struct {
	Message       string `json:"message"`
	DetailMessage string `json:"detail_message"`
	ErrorCode     string `json:"error_code"`
	Status        int    `json:"-"`
}

func FromValidationError(message string) ErrorResponse {
	err := ErrorResponse{
		Message:       "Неверный запрос",
		DetailMessage: message,
		ErrorCode:     ValidationErrorCode,
		Status:        http.StatusBadRequest,
	}
	return err
}

func FromUnexpectedError() ErrorResponse {
	return ErrorResponse{
		Message:   "Неизвестная ошибка",
		ErrorCode: errs.ErrorCode,
		Status:    http.StatusInternalServerError,
	}
}

func FromModuleError(moduleError *errs.ModuleError) ErrorResponse {
	status := moduleError.Status
	if status == 0 {
		status = http.StatusInternalServerError
	}
	return ErrorResponse{
		Message:       moduleError.BaseMessage,
		DetailMessage: moduleError.Message,
		ErrorCode:     moduleError.ErrorCode,
		Status:        status,
	}
}

func NotFound(message string, baseError *error) *errs.ModuleError {
	return &errs.ModuleError{
		BaseMessage: "не найдено",
		ErrorCode:   NotFoundErrorCode,
		Message:     message,
		BaseError:   baseError,
		Status:      http.StatusNotFound,
	}
}

func DatabaseError(message string, baseError *error) *errs.ModuleError {
	return &errs.ModuleError{
		BaseMessage: "ошибка при общении с БД",
		ErrorCode:   DatabaseErrorCode,
		Message:     message,
		BaseError:   baseError,
		Status:      http.StatusInternalServerError,
	}
}

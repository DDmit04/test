package utils

import (
	"errors"
	"log/slog"
	"net/http"
	"test/pkg/models/errs"
	"test/pkg/models/errs/net"

	"github.com/go-chi/render"
)

type CustomHandlerFunc func(w http.ResponseWriter, r *http.Request) error

// ResponseFromError преобразует error в JSON ответ об ошибке
func ResponseFromError(err error) net.ErrorResponse {
	var response net.ErrorResponse
	errToLog := err
	var moduleError *errs.ModuleError
	ok := errors.As(err, &moduleError)
	if ok {
		response = net.FromModuleError(moduleError)
		if moduleError.BaseError != nil {
			errToLog = *moduleError.BaseError
		}
	} else {
		response = net.FromUnexpectedError()
	}
	slog.Default().Error(
		"Ошибка во время выполнения запроса",
		slog.Any("error", errToLog),
	)
	return response
}

// ErrorHandlerWrapper обёртка над хендлером go-chi, которая перехватывает ошибки
func ErrorHandlerWrapper(internalHandler CustomHandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := internalHandler(w, r)
		if err != nil {
			response := ResponseFromError(err)
			render.Status(r, response.Status)
			render.JSON(w, r, response)
		}
	}
}

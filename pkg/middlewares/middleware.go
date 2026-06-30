package middlewares

import (
	"fmt"
	"log/slog"
	"net/http"
	"test/pkg/models/errs/net"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/go-chi/render"
)

// Recoverer Обработчик, который превращает панику в ошибку 500
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rvr := recover(); rvr != nil {
				if rvr == http.ErrAbortHandler {
					panic(rvr)
				}
				slog.Default().Error(
					"Непредвиденная ошибка",
					slog.Any("error", rvr),
				)

				render.Status(r, http.StatusInternalServerError)
				render.JSON(w, r, net.FromUnexpectedError())
				return
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// NotFound Обработчик, который возвращает 404 если по URL'у не найдена ни одна API ручка
func NotFound(w http.ResponseWriter, r *http.Request) {
	reqCtx := *chi.RouteContext(r.Context())
	if !reqCtx.Routes.Match(&reqCtx, r.Method, r.URL.Path) {
		err := net.NotFound("", nil)
		response := net.FromModuleError(err)
		render.Status(r, response.Status)
		render.JSON(w, r, response)
	}
}

// Log Обработчик, который логирует данные о запросе после его завершения
func Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		elapsed := time.Since(start)
		minutes := int(elapsed.Minutes())
		seconds := int(elapsed.Seconds()) % 60
		milliseconds := int(elapsed.Milliseconds())
		formatted := fmt.Sprintf("%02d:%02d:%05d", minutes, seconds, milliseconds)

		slog.Info("Запрос обработан",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("duration", formatted),
			slog.Any("status", r.Context().Value(render.StatusCtxKey)),
		)
	})
}

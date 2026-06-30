package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"test/pkg/api"
	"test/pkg/api/wallet"
	"test/pkg/config"
	"test/pkg/injector"
	"test/pkg/middlewares"
	"test/tools/logging"

	"github.com/go-chi/chi/v5"
)

func main() {
	cfg := config.Config()
	setupLogger(cfg.Logging)
	injector.Orm()
	injector.Services()
	router := setupRouter()

	_, cancel := context.WithCancel(context.Background())
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigChan
		fmt.Printf("Получен сигнал: %v. Завершение работы...", sig)
		cancel()
		os.Exit(0)
	}()
	runServer(cfg.Host, cfg.Port, router)
}

func setupLogger(logCfg config.LoggerConfig) {
	logLvl := new(slog.LevelVar)
	logLvl.Set(logging.LogLevel(logCfg.RootLogLevel))
	opts := &slog.HandlerOptions{Level: logLvl}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)
	slog.Debug("Логгер настроен")
}

func setupRouter() *chi.Mux {
	router := chi.NewRouter()
	router.Use(middlewares.Recoverer)
	router.Use(middlewares.Log)
	router.NotFound(middlewares.NotFound)

	controllers := [1]api.Routable{
		wallet.NewWalletController(),
	}
	for _, controller := range controllers {
		controllerUrl, err := controller.BasePath()
		if err != nil {
			msg := fmt.Sprintf("Ошибка при инициализации контроллера %s", controller.GetName())
			slog.Error(msg)
			panic(err)
		}
		router.Mount(controllerUrl, controller.Router())
		slog.Debug("Контроллер настроен",
			slog.String("basepath", controllerUrl),
			slog.String("name", controller.GetName()),
		)
	}
	return router
}

func runServer(host string, port int, router *chi.Mux) {
	slog.Default().Debug(
		"Http сервер запускается",
		slog.String("host", host),
		slog.Int("port", port),
	)
	addr := fmt.Sprintf("%s:%d", host, port)
	err := http.ListenAndServe(addr, router)
	if err != nil {
		panic(err)
	}
}

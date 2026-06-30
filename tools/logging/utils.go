package logging

import (
	"log"
	"log/slog"
)

func LogLevel(levelStr string) slog.Level {
	lvl := slog.Level(0)
	err := lvl.UnmarshalText([]byte(levelStr))
	if err != nil {
		log.Println("Ошибка при определении уровня логирования, использован уровень INFO")
		return slog.LevelInfo
	}
	return lvl
}

func WithModuleName(moduleName string) *slog.Logger {
	logger := slog.Default()
	return logger.With("module", moduleName)
}

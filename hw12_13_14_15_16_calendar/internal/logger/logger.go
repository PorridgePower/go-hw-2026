package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
)

type Logger struct {
	logger *slog.Logger
	// TODO
}

func New(config *config.LoggerConf) *Logger {
	jsonHandler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: config.Level})
	slogLogger := slog.New(jsonHandler).With(slog.String("service", "calendar"))
	return &Logger{logger: slogLogger}
}

func (l Logger) Debug(ctx context.Context, msg string) {
	l.logger.Log(ctx, slog.LevelDebug, msg)
}

func (l Logger) Info(ctx context.Context, msg string) {
	l.logger.Log(ctx, slog.LevelInfo, msg)

}

func (l Logger) Warn(ctx context.Context, msg string) {
	l.logger.Log(ctx, slog.LevelWarn, msg)
}

func (l Logger) Error(ctx context.Context, msg string) {
	l.logger.Log(ctx, slog.LevelError, msg)
}

// TODO

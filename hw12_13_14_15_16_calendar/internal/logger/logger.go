package logger

import (
	"context"
	"log/slog"
	"os"
)

type Logger struct {
	logger *slog.Logger
	// TODO
}

func New(level slog.Level) *Logger {
	jsonHandler := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level})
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

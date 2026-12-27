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

func argsToAttrs(args []any) []slog.Attr {
	attrs := make([]slog.Attr, len(args)/2)
	for i := 0; i < len(args); i += 2 {
		key, ok := args[i].(string)
		if !ok {
			continue
		}
		attrs[i/2] = slog.Any(key, args[i+1])
	}

	return attrs
}

func (l Logger) Debug(ctx context.Context, msg string, args ...any) {
	l.logger.LogAttrs(ctx, slog.LevelDebug, msg, argsToAttrs(args)...)
}

func (l Logger) Info(ctx context.Context, msg string, args ...any) {
	l.logger.LogAttrs(ctx, slog.LevelInfo, msg, argsToAttrs(args)...)

}

func (l Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.logger.LogAttrs(ctx, slog.LevelWarn, msg, argsToAttrs(args)...)
}

func (l Logger) Error(ctx context.Context, msg string, args ...any) {
	l.logger.LogAttrs(ctx, slog.LevelError, msg, argsToAttrs(args)...)
}

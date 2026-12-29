package app

import (
	"context"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
)

type App struct { // TODO
}

type Logger interface {
	Info(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, args ...any)
	Warn(ctx context.Context, msg string, args ...any)
	Debug(ctx context.Context, msg string, args ...any)
}

func New(logger Logger, storage storage.Storage) *App { //nolint:revive
	return &App{}
}

func (a *App) CreateEvent(ctx context.Context, id, title string) error { //nolint:revive
	// TODO
	return nil
	// return a.storage.CreateEvent(storage.Event{ID: id, Title: title})
}

// TODO

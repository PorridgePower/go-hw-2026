package storage

import (
	"context"
	"time"
)

type Logger interface {
	Info(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, args ...any)
	Warn(ctx context.Context, msg string, args ...any)
	Debug(ctx context.Context, msg string, args ...any)
}

type Storage interface {
	Add(ctx context.Context, event Event) (*Event, error)
	Update(ctx context.Context, event Event) error
	Delete(ctx context.Context, id int) error
	Get(ctx context.Context, id int) (*Event, error)
	GetAll(ctx context.Context) ([]Event, error)

	GetEventsByDay(ctx context.Context, date time.Time) ([]Event, error)
	GetEventsByWeek(ctx context.Context, date time.Time) ([]Event, error)
	GetEventsByMonth(ctx context.Context, date time.Time) ([]Event, error)

	Connect(ctx context.Context) error
	Close(ctx context.Context) error
}

package storage

import (
	"context"
	"time"
)

type Logger interface {
	Debug(ctx context.Context, msg string)
	Info(ctx context.Context, msg string)
	Warn(ctx context.Context, msg string)
	Error(ctx context.Context, msg string)
}

type Storage interface {
	Add(ctx context.Context, event *Event) (Event, error)
	Update(ctx context.Context, event Event) error
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (Event, error)
	GetAll(ctx context.Context) ([]Event, error)

	GetEventsByDay(ctx context.Context, date time.Time) ([]Event, error)
	GetEventsByWeek(ctx context.Context, date time.Time) ([]Event, error)
	GetEventsByMonth(ctx context.Context, date time.Time) ([]Event, error)

	Connect(ctx context.Context) error
	Close(ctx context.Context) error
}

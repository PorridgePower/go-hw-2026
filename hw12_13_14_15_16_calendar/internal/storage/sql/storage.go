package sqlstorage

import (
	"context"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
)

type Storage struct { // TODO
}

func New() *Storage {
	return &Storage{}
}

func (s *Storage) Connect(ctx context.Context) error {
	// TODO
	return nil
}

func (s *Storage) Close(ctx context.Context) error {
	// TODO
	return nil
}

func (s *Storage) Add(ctx context.Context, event *storage.Event) (storage.Event, error) {
	// TODO
	return storage.Event{}, nil
}

func (s *Storage) Update(ctx context.Context, event storage.Event) error {
	// TODO
	return nil
}

func (s *Storage) Delete(ctx context.Context, id string) error {
	// TODO
	return nil
}

func (s *Storage) Get(ctx context.Context, id string) (storage.Event, error) {
	// TODO
	return storage.Event{}, nil
}

func (s *Storage) GetAll(ctx context.Context) ([]storage.Event, error) {
	// TODO
	return nil, nil
}

func (s *Storage) GetEventsByDay(ctx context.Context, date time.Time) ([]storage.Event, error) {
	// TODO
	return nil, nil
}
func (s *Storage) GetEventsByWeek(ctx context.Context, date time.Time) ([]storage.Event, error) {
	// TODO
	return nil, nil
}
func (s *Storage) GetEventsByMonth(ctx context.Context, date time.Time) ([]storage.Event, error) {
	// TODO
	return nil, nil
}

package sqlstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
	"github.com/jmoiron/sqlx"
)

type Storage struct {
	dbConnect *sqlx.DB
	dsn       string
	log       storage.Logger
}

func New(config *config.DBConf, log storage.Logger) *Storage {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?",
		config.User, config.Password, config.Host, config.Port, config.Name)
	return &Storage{dbConnect: nil, dsn: dsn}
}

func (s *Storage) Connect(ctx context.Context) error {
	s.log.Debug(ctx, s.dsn)

	dbConnect, err := sqlx.Open("pgx", s.dsn)
	if err != nil {
		return err
	}
	if err := dbConnect.Ping(); err != nil {
		return err
	}
	s.dbConnect = dbConnect
	s.log.Debug(ctx, "db connected")

	return nil
}

func (s *Storage) Close(ctx context.Context) error {
	// TODO
	if s.dbConnect == nil {
		return nil
	}
	if err := s.dbConnect.Close(); err != nil {
		return err
	}
	s.log.Debug(ctx, "db disconnected")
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

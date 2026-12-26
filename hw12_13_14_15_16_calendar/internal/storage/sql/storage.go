package sqlstorage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose"
)

var MigrationPath = "./migrations"

type eventModel struct {
	ID          int       `db:"id"`
	Title       string    `db:"title"`
	Description string    `db:"description"`
	StartsAt    time.Time `db:"starts_at"`
	EndsAt      time.Time `db:"ends_at"`
	UserID      uuid.UUID `db:"user_id"`
}

type Storage struct {
	dbConnect *sqlx.DB
	dsn       string
	log       storage.Logger
}

func New(config *config.DBConf, log storage.Logger) *Storage {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?",
		config.User, config.Password, config.Host, config.Port, config.Name)
	return &Storage{
		dbConnect: nil,
		dsn:       dsn,
		log:       log,
	}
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

	s.migrate(ctx)

	return nil
}

func (s *Storage) migrate(ctx context.Context) error {
	s.log.Info(ctx, "applying migrations")

	// err = d.migrate(ctx)

	// dbDriver, err := postgres.WithInstance(d.dbConnect.DB, &postgres.Config{})
	// if err != nil {
	// 	return fmt.Errorf("db, DB.migrate, postgres.WithInstance, err: %w", err)
	// }

	// migration, err := migrate.NewWithDatabaseInstance("file://"+MigrationPath, d.config.Database, dbDriver)
	// if err != nil {
	// 	return fmt.Errorf("db, DB.migrate, migrate.NewWithDatabaseInstance, err: %w", err)
	// }

	// err = migration.Up()
	// if err != nil {
	// 	if !errors.Is(err, migrate.ErrNoChange) {
	// 		return fmt.Errorf("db, DB.migrate, migration.Up , err: %w", err)
	// 	}

	// 	d.logger.Info(ctx, "no new migrations")
	// }

	if err := goose.Up(s.dbConnect.DB, MigrationPath); err != nil && !errors.Is(err, goose.ErrNoNextVersion) {
		return fmt.Errorf("fail migration: %w", err)
	}

	s.log.Info(ctx, "migration completed")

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
	stmt := "select * from events"
	rows, err := s.dbConnect.QueryContext(ctx, stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]storage.Event)
	for rows.Next() {
		var event modelEvent
		err = rows.StructScan(&event)
		if err != nil {
			s.log.Error(ctx, err.Error())
		}
		results = append(events, event)
	}
	return results, rows.Err()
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

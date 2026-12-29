package sqlstorage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
	_ "github.com/jackc/pgx/v5/stdlib" // register driver
	"github.com/jmoiron/sqlx"
	"github.com/pressly/goose"
)

var MigrationPath = "./migrations"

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
	if err := dbConnect.PingContext(ctx); err != nil {
		return err
	}
	s.dbConnect = dbConnect
	s.log.Debug(ctx, "db connected")

	s.migrate(ctx)

	return nil
}

func (s *Storage) migrate(ctx context.Context) error {
	s.log.Info(ctx, "applying migrations")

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

func (s *Storage) getEventsInInterval(ctx context.Context, start, end time.Time) ([]storage.Event, error) {
	query := `select id, title, description, user_id, starts_at, ends_at 
			from events
			WHERE starts_at < $2 AND ends_at > $1
			order by starts_at`

	rows, err := s.dbConnect.QueryxContext(ctx, query, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []storage.Event
	for rows.Next() {
		var event storage.Event
		if err := rows.StructScan(&event); err != nil {
			s.log.Error(ctx, err.Error())
			continue
		}
		results = append(results, event)
	}
	return results, rows.Err()
}

func (s *Storage) Add(ctx context.Context, event storage.Event) (*storage.Event, error) {
	stmt := `insert into events (title, description, user_id, starts_at, ends_at)
			values ($1, $2, $3, $4, $5)
			returning id, title, description, user_id, starts_at, ends_at`
	var e storage.Event
	err := s.dbConnect.QueryRowxContext(ctx, stmt,
		event.Title,
		event.Description,
		event.UserID,
		event.StartTime,
		event.EndTime,
	).Scan(&e.ID, &e.Title, &e.Description, &e.UserID, &e.StartTime, &e.EndTime)
	if err != nil {
		return nil, fmt.Errorf("event add: %w", err)
	}
	copyEvent := e
	return &copyEvent, nil
}

func (s *Storage) Update(ctx context.Context, event storage.Event) error {
	stmt := `update events 
	set title=$1, description=$2, user_id=$3, starts_at=$4, ends_at=$5 
	where id = $6`
	result, err := s.dbConnect.ExecContext(
		ctx,
		stmt,
		event.Title,
		event.Description,
		event.UserID,
		event.StartTime,
		event.EndTime,
		event.ID,
	)
	if err != nil {
		return fmt.Errorf("event update: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return storage.ErrEventNotFound
	}
	return nil
}

func (s *Storage) Delete(ctx context.Context, id int) error {
	stmt := `delete from events where id=$1`
	result, err := s.dbConnect.ExecContext(ctx, stmt, id)
	if err != nil {
		return fmt.Errorf("event delete: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return storage.ErrEventNotFound
	}
	return nil
}

func (s *Storage) Get(ctx context.Context, id int) (*storage.Event, error) {
	query := `select id, title, description, user_id, starts_at, ends_at 
			from events where id=$1`
	var event storage.Event
	err := s.dbConnect.GetContext(ctx, &event, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrEventNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("event get: %w", err)
	}
	copyEvent := event
	return &copyEvent, nil
}

func (s *Storage) GetAll(ctx context.Context) ([]storage.Event, error) {
	query := `select id, title, description, user_id, starts_at, ends_at 
			from events
			order by starts_at`
	rows, err := s.dbConnect.QueryxContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []storage.Event
	for rows.Next() {
		var event storage.Event
		if err := rows.StructScan(&event); err != nil {
			s.log.Error(ctx, err.Error())
			continue
		}
		results = append(results, event)
	}
	return results, rows.Err()
}

func (s *Storage) GetEventsByDay(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 0, 1)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}

func (s *Storage) GetEventsByWeek(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 0, 7)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}

func (s *Storage) GetEventsByMonth(ctx context.Context, date time.Time) ([]storage.Event, error) {
	dateUTC := date.UTC()
	intervalStart := time.Date(dateUTC.Year(), dateUTC.Month(), dateUTC.Day(), 0, 0, 0, 0, time.UTC)
	intervalEnd := intervalStart.AddDate(0, 1, 0)

	return s.getEventsInInterval(ctx, intervalStart, intervalEnd)
}

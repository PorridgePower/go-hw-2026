package storage

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID          int        `db:"id"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	UserID      uuid.UUID  `db:"user_id"`
	StartTime   time.Time  `db:"starts_at"`
	EndTime     time.Time  `db:"ends_at"`
	// TODO
}

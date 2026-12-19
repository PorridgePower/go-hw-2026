package storage

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        string
	Title     string
	UserID    uuid.UUID
	StartTime time.Time
	EndTime   time.Time
	// TODO
}

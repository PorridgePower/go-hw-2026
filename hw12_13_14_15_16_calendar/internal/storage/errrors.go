package storage

import "errors"

var (
	ErrEventNotFound = errors.New("event not found")
	ErrUnknownStor   = errors.New("unknown storage type")
)

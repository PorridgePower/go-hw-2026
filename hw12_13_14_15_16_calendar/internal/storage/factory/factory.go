package factory

import (
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/config"
	"github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage"
	memorystor "github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage/memory"
	sqlstor "github.com/PorridgePower/go-hw-2026/hw12_13_14_15_calendar/internal/storage/sql"
)

func NewStorage(config *config.DBConf) (storage.Storage, error) {
	switch config.Type {
	case "inmem":
		return memorystor.New(), nil
	case "postgres":
		return sqlstor.New(), nil
	default:
		return nil, storage.ErrUnknownStor
	}
}

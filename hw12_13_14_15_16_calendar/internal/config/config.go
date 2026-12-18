package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/heetch/confita"
	"github.com/heetch/confita/backend/env"
	"github.com/heetch/confita/backend/file"
)

var (
	ErrFailParse = errors.New("fail to parse config")
)

// При желании конфигурацию можно вынести в internal/config.
// Организация конфига в main принуждает нас сужать API компонентов, использовать
// при их конструировании только необходимые параметры, а также уменьшает вероятность циклической зависимости.
type Config struct {
	Logger LoggerConf `config:"logger"`
	Server ServerConf `config:"server"`
	DB     DBConf     `config:"db"`
	// TODO
}

type LoggerConf struct {
	Level slog.Level
}

type ServerConf struct {
	Host string
	Port uint
}

type DBConf struct {
	Type     string
	Host     string
	Port     uint
	User     string
	Password string `config:"DB_PASSWORD"` // TODO
	Name     string
}

func NewConfig(confpath string) (Config, error) {

	for _, env := range os.Environ() {
		fmt.Println(env)
	}

	cfg := Config{
		Logger: LoggerConf{Level: slog.LevelInfo},
		Server: ServerConf{Host: "127.0.0.1",
			Port: 8080,
		},
		DB: DBConf{
			Type: "postgres",
			Host: "127.0.0.1",
			Port: 5432,
			User: "calendar",
			Name: "calendar",
		},
	}

	loader := confita.NewLoader(
		file.NewBackend(confpath),
		env.NewBackend(),
	)

	if err := loader.Load(context.Background(), &cfg); err != nil {
		return cfg, fmt.Errorf("%w: %w", ErrFailParse, err)
	}

	return cfg, nil
}

// TODO

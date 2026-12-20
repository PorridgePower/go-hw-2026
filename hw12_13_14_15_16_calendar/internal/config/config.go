package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/goccy/go-yaml"
)

var (
	ErrFailParse = errors.New("fail to parse config")
)

// При желании конфигурацию можно вынести в internal/config.
// Организация конфига в main принуждает нас сужать API компонентов, использовать
// при их конструировании только необходимые параметры, а также уменьшает вероятность циклической зависимости.
type Config struct {
	Logger LoggerConf `yaml:"logger"`
	Server ServerConf `yaml:"server"`
	DB     DBConf     `yaml:"db"`
	// TODO
}

type LoggerConf struct {
	Level slog.Level `yaml:"level"     env:"LOGGER_LEVEL"`
}

type ServerConf struct {
	Host string `yaml:"host"     env:"SERVER_HOST"`
	Port uint   `yaml:"port"     env:"SERVER_PORT"`
}

type DBConf struct {
	Type     string `yaml:"type"     env:"DB_TYPE"`
	Host     string `yaml:"host"     env:"DB_HOST"`
	Port     uint   `yaml:"port"     env:"DB_PORT"`
	User     string `yaml:"user"     env:"DB_USER"`
	Password string `yaml:"password" env:"DB_PASSWORD"`
	Name     string `yaml:"name"     env:"DB_NAME"`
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

	if data, err := os.ReadFile(confpath); err == nil {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("%w: %w", ErrFailParse, err)
		}
	}

	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("%w: %w", ErrFailParse, err)
	}

	return cfg, nil
}

// TODO

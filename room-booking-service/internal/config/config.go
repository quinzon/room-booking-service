package config

import (
	"time"

	env "github.com/caarlos0/env/v11"
)

type Config struct {
	Server   ServerConfig   `envPrefix:"SERVER_"`
	Postgres PostgresConfig `envPrefix:"POSTGRES_"`
	LogLevel string         `env:"LOG_LEVEL" envDefault:"info"`
}

type ServerConfig struct {
	Port            int           `env:"PORT" envDefault:"8080"`
	Host            string        `env:"HOST" envDefault:"0.0.0.0"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"30s"`
}

type PostgresConfig struct {
	Host     string        `env:"HOST,required"`
	Port     int           `env:"PORT" envDefault:"5432"`
	Username string        `env:"USER,required"`
	Password string        `env:"PASSWORD,required"`
	DBName   string        `env:"DB,required"`
	Timeout  time.Duration `env:"TIMEOUT" envDefault:"30s"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

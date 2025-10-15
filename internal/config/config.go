package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	Redis  RedisConfig
	Logger LoggerConfig
	API    ApiConfig
}

type RedisConfig struct {
	Host         string        `env:"CACHE_HOST" envDefault:"cache:6379"`
	Password     string        `env:"CACHE_PASSWORD"`
	ConnDeadline time.Duration `env:"CACHE_CONN_DEADLINE" envDefault:"10s"`
}

type LoggerConfig struct {
	Development bool `env:"LOG_DEV" envDefault:"false"`
	Caller      bool `env:"LOG_CALLER" envDefault:"false"`
}

type ApiConfig struct {
	BaseURL string        `env:"API_BASE_URL"`
	TTL     time.Duration `env:"API_TTL" envDefault:"10s"`
}

func New() (AppConfig, error) {
	var cfg AppConfig
	_ = godotenv.Load()
	err := env.Parse(&cfg)
	if err != nil {
		return AppConfig{}, fmt.Errorf("error parsing config: %w", err)
	}
	return cfg, nil
}

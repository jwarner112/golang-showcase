package config

import (
	"context"
	"fmt"

	"github.com/sethvargo/go-envconfig"

	"github.com/jwarner112/golang-showcase/internal/wellknown"
)

type Config struct {
	DbURL string `env:"DATABASE_URL, required"`
}

func Must(ctx context.Context) *Config {
	cfg, err := New(ctx)
	if err != nil {
		panic(err)
	}
	return cfg
}

func New(ctx context.Context) (*Config, error) {
	cfg := &Config{}
	if err := envconfig.Process(ctx, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %w", wellknown.ErrConfig, err)
	}
	return cfg, nil
}

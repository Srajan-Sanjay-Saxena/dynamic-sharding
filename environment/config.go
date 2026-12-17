package environment

import (
	"context"
	"errors"
	"fmt"

	envparser "github.com/caarlos0/env/v11"
)

// Config is the whole service configuration. Each concern is its own struct
// with its own env prefix and its own validation, so one section can change
// without touching the others.
type Config struct {
	Env      Environment
	Server   ServerConfig   `envPrefix:"SERVER_"`
	Database DatabaseConfig `envPrefix:"DB_"`
	Etcd     EtcdConfig     `envPrefix:"ETCD_"`
}

// Load reads the configuration for env: from AWS SSM Parameter Store for
// staging and production, from the process environment (and .env) for development.
func Load(ctx context.Context, env Environment) (Config, error) {
	src, err := sourceFor(ctx, env)
	if err != nil {
		return Config{}, fmt.Errorf("configure %s source: %w", env, err)
	}
	return load(ctx, env, src)
}

func load(ctx context.Context, env Environment, src source) (Config, error) {
	vals, err := src.values(ctx)
	if err != nil {
		return Config{}, fmt.Errorf("load %s configuration: %w", env, err)
	}
	return parse(env, vals)
}

// parse turns key/value pairs into a validated Config.
func parse(env Environment, vals map[string]string) (Config, error) {
	cfg := Config{Env: env}

	if err := envparser.ParseWithOptions(&cfg, envparser.Options{Environment: vals}); err != nil {
		return Config{}, fmt.Errorf("parse %s configuration: %w", env, err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("invalid %s configuration: %w", env, err)
	}
	return cfg, nil
}

// validate runs every section's own checks and reports all problems together.
func (c Config) validate() error {
	return errors.Join(
		c.Server.validate(),
		c.Database.validate(),
		c.Etcd.validate(),
	)
}

package environment

import (
	"context"
	"errors"
	"fmt"
	"time"

	envparser "github.com/caarlos0/env/v11"
)

type Config struct {
	Environment Environment    // set by Load, not parsed; defaults to development
	Server      ServerConfig   `envPrefix:"SERVER_"`
	Database    DatabaseConfig `envPrefix:"DB_"`
	Etcd        EtcdConfig     `envPrefix:"ETCD_"`
}

type ServerConfig struct {
	Port int `env:"PORT" envDefault:"8080"`
}

type DatabaseConfig struct {
	// One DSN per shard, "|"-separated; position = shard index. Has passwords.
	ShardDSNs []string `env:"SHARD_DSNS,required,notEmpty" envSeparator:"|"`
	PoolSize  int      `env:"POOL_SIZE" envDefault:"7"`
}

type EtcdConfig struct {
	Endpoints   []string      `env:"ENDPOINTS,required,notEmpty" envSeparator:","`
	DialTimeout time.Duration `env:"DIAL_TIMEOUT" envDefault:"5s"`
}

// Load reads the config for env: SSM for staging/production, env vars + .env.development for development.
func Load(ctx context.Context, env Environment) (Config, error) {
	var src sourceContract
	switch env {
	case Staging, Production:
		src = prodSource{}
	default:
		env, src = Development, devSource{}
	}

	vals, err := src.LoadEnv(ctx, env)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{Environment: env}
	if err := envparser.ParseWithOptions(&cfg, envparser.Options{Environment: vals}); err != nil {
		return Config{}, err
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// validate checks only what the struct tags can't (required/notEmpty is already done by the parser).
func (c Config) validate() error {
	var errs []error
	if p := c.Server.Port; p < 1 || p > 65535 {
		errs = append(errs, fmt.Errorf("SERVER_PORT must be 1-65535, got %d", p))
	}
	if c.Database.PoolSize < 1 {
		errs = append(errs, fmt.Errorf("DB_POOL_SIZE must be >= 1, got %d", c.Database.PoolSize))
	}
	if c.Etcd.DialTimeout <= 0 {
		errs = append(errs, fmt.Errorf("ETCD_DIAL_TIMEOUT must be > 0, got %s", c.Etcd.DialTimeout))
	}
	return errors.Join(errs...)
}

// String keeps DSN passwords out of logs.
func (d DatabaseConfig) String() string {
	return fmt.Sprintf("{shards:%d pool_size:%d dsns:[redacted]}", len(d.ShardDSNs), d.PoolSize)
}

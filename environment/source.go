package environment

import (
	"context"
	"errors"
	"io/fs"
	"os"

	envparser "github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"

	"github.com/Srajan-Sanjay-Saxena/dynamic-sharding/services/ssm"
)

// sourceContract is where config values come from.
type sourceContract interface {
	// LoadEnv returns the values keyed by env-var name, e.g. DB_SHARD_DSNS.
	LoadEnv(ctx context.Context, env Environment) (map[string]string, error)
	// LoadSourcePath says where they are read from (.env file or SSM path).
	LoadSourcePath(ctx context.Context, env Environment) string
}

// devSource (development): process env vars, plus the .env file for anything not already set.
type devSource struct{}

func (s devSource) LoadSourcePath(context.Context, Environment) string { return ".env.development" }

func (s devSource) LoadEnv(ctx context.Context, env Environment) (map[string]string, error) {
	// godotenv.Load never overrides a variable that is already set, so real env vars win.
	if err := godotenv.Load(s.LoadSourcePath(ctx, env)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return envparser.ToMap(os.Environ()), nil
}

// prodSource (staging and production): AWS SSM Parameter Store under /dynamic-sharding/<env>.
type prodSource struct{}

func (prodSource) LoadSourcePath(_ context.Context, env Environment) string {
	return "/dynamic-sharding/" + string(env)
}

func (s prodSource) LoadEnv(ctx context.Context, env Environment) (map[string]string, error) {
	client, err := ssm.New(ctx, s.LoadSourcePath(ctx, env))
	if err != nil {
		return nil, err
	}
	return client.Values(ctx)
}

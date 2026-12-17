package environment

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// source returns configuration values keyed by environment-variable name
// (for example DB_SHARD_DSNS). Every source produces the same shape, so one
// parser and one set of struct tags serve all environments.
type source interface {
	values(ctx context.Context) (map[string]string, error)
}

// sourceFor picks where an environment's configuration comes from.
func sourceFor(ctx context.Context, env Environment) (source, error) {
	if env.UsesParameterStore() {
		return newSSMSource(ctx, env)
	}
	return envSource{dotenvPath: ".env"}, nil
}

// envSource reads the process environment, plus an optional local .env file.
// Variables that are really set win over the file.
type envSource struct {
	dotenvPath string // "" disables the file
}

func (s envSource) values(context.Context) (map[string]string, error) {
	out := make(map[string]string)

	if s.dotenvPath != "" {
		fromFile, err := godotenv.Read(s.dotenvPath)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		maps.Copy(out, fromFile)
	}

	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			out[k] = v
		}
	}
	return out, nil
}

// Package logger builds the service's slog logger for an environment.
package logger

import (
	"log/slog"
	"os"

	"github.com/Srajan-Sanjay-Saxena/dynamic-sharding/environment"
)

// New returns a logger for env and makes it the slog default.
//
//	development:          readable text, debug level, with file:line
//	staging, production:  JSON (one object per line, for CloudWatch etc.), info level
func New(env environment.Environment) *slog.Logger {
	var handler slog.Handler
	switch env {
	case environment.Staging, environment.Production:
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	default:
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true})
	}

	log := slog.New(handler).With("env", string(env))
	slog.SetDefault(log)
	return log
}

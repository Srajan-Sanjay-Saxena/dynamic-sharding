// Package environment decides which environment the service runs in
// (development, staging, production) and loads its configuration for it.
package environment

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

type Environment string

const (
	Development Environment = "development"
	Staging     Environment = "staging"
	Production  Environment = "production"
)

const (
	// EnvVar is the environment variable that selects the environment.
	EnvVar = "GO_ENV"
	// FlagName is the CLI flag (--env) that overrides EnvVar.
	FlagName = "env"
)

func (e Environment) String() string { return string(e) }

// UsesParameterStore reports whether configuration comes from AWS SSM Parameter Store.
// Development reads plain environment variables (and a local .env file) instead.
func (e Environment) UsesParameterStore() bool {
	return e == Staging || e == Production
}

// Resolve picks the environment: the --env flag wins over GO_ENV, and if neither
// is set it falls back to development. An unknown value is an error, so a typo
// like "prodution" can never silently load development settings.
func Resolve(args []string, getenv func(string) string) (Environment, error) {
	fs := flag.NewFlagSet("dynamic-sharding", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fromFlag := fs.String(FlagName, "", "environment: development, staging or production (overrides "+EnvVar+")")
	if err := fs.Parse(args); err != nil {
		return "", fmt.Errorf("parse flags: %w", err)
	}

	raw := *fromFlag
	if strings.TrimSpace(raw) == "" {
		raw = getenv(EnvVar)
	}
	if strings.TrimSpace(raw) == "" {
		return Development, nil
	}
	return parseEnvironment(raw)
}

func parseEnvironment(raw string) (Environment, error) {
	switch e := Environment(strings.ToLower(strings.TrimSpace(raw))); e {
	case Development, Staging, Production:
		return e, nil
	default:
		return "", fmt.Errorf("unknown environment %q: want development, staging or production", raw)
	}
}

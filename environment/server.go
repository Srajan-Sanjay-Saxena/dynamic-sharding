package environment

import "fmt"

// ServerConfig: the HTTP server (SERVER_*).
type ServerConfig struct {
	Port int `env:"PORT" envDefault:"8080"`
}

func (s ServerConfig) validate() error {
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("SERVER_PORT must be between 1 and 65535, got %d", s.Port)
	}
	return nil
}

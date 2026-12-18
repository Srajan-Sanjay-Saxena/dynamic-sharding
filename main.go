package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/Srajan-Sanjay-Saxena/dynamic-sharding/environment"
	"github.com/Srajan-Sanjay-Saxena/dynamic-sharding/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	env, err := environment.Resolve(os.Args[1:], os.Getenv)
	if err != nil {
		return err
	}
	log := logger.New(env)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cfg, err := environment.Load(ctx, env)
	if err != nil {
		return err
	}

	log.Info("config loaded",
		"server_port", cfg.Server.Port,
		"database", cfg.Database.String(), // String() redacts the DSNs
		"etcd_endpoints", cfg.Etcd.Endpoints,
		"etcd_dial_timeout", cfg.Etcd.DialTimeout.String(),
	)
	return nil
}

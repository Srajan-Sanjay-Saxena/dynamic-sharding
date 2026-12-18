package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/Srajan-Sanjay-Saxena/dynamic-sharding/environment"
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

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cfg, err := environment.Load(ctx, env)
	if err != nil {
		return err
	}

	log.Printf("environment=%s", cfg.Environment)
	log.Printf("server port=%d | database %s | etcd endpoints=%v dial_timeout=%s",
		cfg.Server.Port, cfg.Database, cfg.Etcd.Endpoints, cfg.Etcd.DialTimeout)
	return nil
}

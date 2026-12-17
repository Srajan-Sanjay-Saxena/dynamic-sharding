package environment

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// staticSource returns fixed values, standing in for SSM or the process environment.
type staticSource map[string]string

func (s staticSource) values(context.Context) (map[string]string, error) { return s, nil }

type failingSource struct{ err error }

func (f failingSource) values(context.Context) (map[string]string, error) { return nil, f.err }

func validValues() staticSource {
	return staticSource{
		"DB_SHARD_DSNS":  "postgres://app:secret-pw@localhost:5433/signup|postgres://app:secret-pw@localhost:5434/signup",
		"ETCD_ENDPOINTS": "localhost:2379",
	}
}

func TestLoad_WithOnlyRequiredValues_FillsEveryNestedSectionAndDefaults(t *testing.T) {
	cfg, err := load(context.Background(), Production, validValues())
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if cfg.Env != Production {
		t.Errorf("Env = %q, want production", cfg.Env)
	}
	if len(cfg.Database.ShardDSNs) != 2 || !strings.HasSuffix(cfg.Database.ShardDSNs[1], ":5434/signup") {
		t.Errorf("ShardDSNs = %v, want 2 DSNs split on |", cfg.Database.ShardDSNs)
	}
	if cfg.Database.BucketCount != 1024 || cfg.Database.PoolSize != 7 {
		t.Errorf("database defaults = %+v", cfg.Database)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d, want default 8080", cfg.Server.Port)
	}
	if len(cfg.Etcd.Endpoints) != 1 || cfg.Etcd.DialTimeout != 5*time.Second {
		t.Errorf("etcd = %+v", cfg.Etcd)
	}
}

func TestLoad_WhenValuesAreSet_OverridesDefaults(t *testing.T) {
	vals := validValues()
	vals["SERVER_PORT"] = "9000"
	vals["DB_BUCKET_COUNT"] = "4096"
	vals["DB_POOL_SIZE"] = "12"
	vals["ETCD_ENDPOINTS"] = "etcd-1:2379,etcd-2:2379,etcd-3:2379"
	vals["ETCD_DIAL_TIMEOUT"] = "750ms"

	cfg, err := load(context.Background(), Staging, vals)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if cfg.Server.Port != 9000 || cfg.Database.BucketCount != 4096 || cfg.Database.PoolSize != 12 {
		t.Errorf("overrides not applied: %+v", cfg)
	}
	if len(cfg.Etcd.Endpoints) != 3 || cfg.Etcd.DialTimeout != 750*time.Millisecond {
		t.Errorf("etcd overrides not applied: %+v", cfg.Etcd)
	}
}

func TestLoad_WhenRequiredValuesAreMissing_ReportsAllOfThem(t *testing.T) {
	_, err := load(context.Background(), Production, staticSource{})
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"DB_SHARD_DSNS", "ETCD_ENDPOINTS"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}

func TestLoad_WhenSectionsAreInvalid_ReportsEverySectionTogether(t *testing.T) {
	vals := validValues()
	vals["SERVER_PORT"] = "70000"
	vals["DB_BUCKET_COUNT"] = "1"
	vals["DB_POOL_SIZE"] = "0"
	vals["ETCD_DIAL_TIMEOUT"] = "-1s"

	_, err := load(context.Background(), Production, vals)
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"SERVER_PORT", "DB_BUCKET_COUNT", "DB_POOL_SIZE", "ETCD_DIAL_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}

func TestLoad_WhenTheSourceFails_ReturnsThatError(t *testing.T) {
	boom := errors.New("ssm unreachable")

	if _, err := load(context.Background(), Production, failingSource{err: boom}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}

func TestConfigFormatting_DoesNotLeakShardPasswords(t *testing.T) {
	cfg, err := load(context.Background(), Production, validValues())
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), cfg.Database.String()} {
		if strings.Contains(out, "secret-pw") || strings.Contains(out, "postgres://") {
			t.Fatalf("formatted config leaks a DSN: %s", out)
		}
	}
}

func TestEnvSource_RealEnvironmentVariablesWinOverTheDotEnvFile(t *testing.T) {
	dotenv := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(dotenv, []byte("DB_POOL_SIZE=3\nDB_BUCKET_COUNT=2048\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DB_POOL_SIZE", "9")

	got, err := envSource{dotenvPath: dotenv}.values(context.Background())
	if err != nil {
		t.Fatalf("values: %v", err)
	}

	if got["DB_POOL_SIZE"] != "9" {
		t.Errorf("DB_POOL_SIZE = %q, want the real env value 9", got["DB_POOL_SIZE"])
	}
	if got["DB_BUCKET_COUNT"] != "2048" {
		t.Errorf("DB_BUCKET_COUNT = %q, want the .env value 2048", got["DB_BUCKET_COUNT"])
	}
}

func TestEnvSource_WhenDotEnvFileDoesNotExist_IsNotAnError(t *testing.T) {
	src := envSource{dotenvPath: filepath.Join(t.TempDir(), "missing.env")}

	if _, err := src.values(context.Background()); err != nil {
		t.Fatalf("a missing .env must be fine: %v", err)
	}
}

func TestLoad_InDevelopment_ReadsTheProcessEnvironment(t *testing.T) {
	t.Setenv("DB_SHARD_DSNS", "postgres://app:pw@localhost:5433/signup")
	t.Setenv("ETCD_ENDPOINTS", "localhost:2379")

	cfg, err := Load(context.Background(), Development)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Env != Development || len(cfg.Database.ShardDSNs) != 1 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

package environment

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// devEnv runs the test in an empty temp dir (no .env.development) with the given env vars set.
func devEnv(t *testing.T, vals map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for k, v := range vals {
		t.Setenv(k, v)
	}
}

func validValues() map[string]string {
	return map[string]string{
		"DB_SHARD_DSNS":  "postgres://app:secret-pw@localhost:5433/signup|postgres://app:secret-pw@localhost:5434/signup",
		"ETCD_ENDPOINTS": "localhost:2379",
	}
}

func TestLoad_WithOnlyRequiredValues_FillsEveryNestedSectionAndDefaults(t *testing.T) {
	devEnv(t, validValues())

	cfg, err := Load(context.Background(), Development)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Environment != Development {
		t.Errorf("Env = %q, want development", cfg.Environment)
	}
	if len(cfg.Database.ShardDSNs) != 2 || !strings.HasSuffix(cfg.Database.ShardDSNs[1], ":5434/signup") {
		t.Errorf("ShardDSNs = %v, want 2 DSNs split on |", cfg.Database.ShardDSNs)
	}
	if cfg.Database.PoolSize != 7 || cfg.Server.Port != 8080 {
		t.Errorf("defaults not applied: %+v", cfg)
	}
	if len(cfg.Etcd.Endpoints) != 1 || cfg.Etcd.DialTimeout != 5*time.Second {
		t.Errorf("etcd = %+v", cfg.Etcd)
	}
}

func TestLoad_WhenValuesAreSet_OverridesDefaults(t *testing.T) {
	vals := validValues()
	vals["SERVER_PORT"] = "9000"
	vals["DB_POOL_SIZE"] = "12"
	vals["ETCD_ENDPOINTS"] = "etcd-1:2379,etcd-2:2379,etcd-3:2379"
	vals["ETCD_DIAL_TIMEOUT"] = "750ms"
	devEnv(t, vals)

	cfg, err := Load(context.Background(), Development)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Server.Port != 9000 || cfg.Database.PoolSize != 12 {
		t.Errorf("overrides not applied: %+v", cfg)
	}
	if len(cfg.Etcd.Endpoints) != 3 || cfg.Etcd.DialTimeout != 750*time.Millisecond {
		t.Errorf("etcd overrides not applied: %+v", cfg.Etcd)
	}
}

func TestLoad_WhenRequiredValuesAreMissing_ReportsAllOfThem(t *testing.T) {
	devEnv(t, map[string]string{"DB_SHARD_DSNS": "", "ETCD_ENDPOINTS": ""})

	_, err := Load(context.Background(), Development)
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
	vals["DB_POOL_SIZE"] = "0"
	vals["ETCD_DIAL_TIMEOUT"] = "-1s"
	devEnv(t, vals)

	_, err := Load(context.Background(), Development)
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"SERVER_PORT", "DB_POOL_SIZE", "ETCD_DIAL_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}

func TestLoad_WhenEnvironmentIsEmpty_DefaultsToDevelopment(t *testing.T) {
	devEnv(t, validValues())

	cfg, err := Load(context.Background(), "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Environment != Development {
		t.Fatalf("Environment = %q, want development", cfg.Environment)
	}
}

func TestConfigFormatting_DoesNotLeakShardPasswords(t *testing.T) {
	devEnv(t, validValues())

	cfg, err := Load(context.Background(), Development)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	for _, out := range []string{fmt.Sprintf("%v", cfg), fmt.Sprintf("%+v", cfg), cfg.Database.String()} {
		if strings.Contains(out, "secret-pw") || strings.Contains(out, "postgres://") {
			t.Fatalf("formatted config leaks a DSN: %s", out)
		}
	}
}

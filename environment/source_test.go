package environment

import (
	"context"
	"os"
	"testing"
)

func TestDevSource_RealEnvironmentVariablesWinOverTheDotEnvFile(t *testing.T) {
	devEnv(t, map[string]string{"DB_POOL_SIZE": "9"})
	if err := os.WriteFile(".env.development", []byte("DB_POOL_SIZE=3\nSERVER_PORT=9001\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Unsetenv("SERVER_PORT") }) // godotenv.Load sets it in the process env

	got, err := devSource{}.LoadEnv(context.Background(), Development)
	if err != nil {
		t.Fatalf("LoadEnv: %v", err)
	}

	if got["DB_POOL_SIZE"] != "9" {
		t.Errorf("DB_POOL_SIZE = %q, want the real env value 9", got["DB_POOL_SIZE"])
	}
	if got["SERVER_PORT"] != "9001" {
		t.Errorf("SERVER_PORT = %q, want the .env.development value 9001", got["SERVER_PORT"])
	}
}

func TestDevSource_WhenDotEnvFileDoesNotExist_IsNotAnError(t *testing.T) {
	devEnv(t, nil)

	if _, err := (devSource{}).LoadEnv(context.Background(), Development); err != nil {
		t.Fatalf("a missing .env.development must be fine: %v", err)
	}
}

func TestLoadSourcePath_DevUsesDotEnvProdUsesSSMPath(t *testing.T) {
	ctx := context.Background()
	if got := (devSource{}).LoadSourcePath(ctx, Development); got != ".env.development" {
		t.Errorf("dev: %q", got)
	}
	for _, env := range []Environment{Staging, Production} {
		if got, want := (prodSource{}).LoadSourcePath(ctx, env), "/dynamic-sharding/"+string(env); got != want {
			t.Errorf("%s: %q, want %q", env, got, want)
		}
	}
}

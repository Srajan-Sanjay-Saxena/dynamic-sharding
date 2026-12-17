package environment

import "testing"

func fakeGetenv(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestResolve_WhenNeitherFlagNorGoEnvIsSet_ReturnsDevelopment(t *testing.T) {
	got, err := Resolve(nil, fakeGetenv(nil))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != Development {
		t.Fatalf("got %q, want %q", got, Development)
	}
}

func TestResolve_WhenOnlyGoEnvIsSet_UsesGoEnv(t *testing.T) {
	got, err := Resolve(nil, fakeGetenv(map[string]string{"GO_ENV": "staging"}))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != Staging {
		t.Fatalf("got %q, want %q", got, Staging)
	}
}

func TestResolve_WhenFlagAndGoEnvDisagree_FlagWins(t *testing.T) {
	for _, args := range [][]string{{"--env=production"}, {"-env=production"}, {"--env", "production"}} {
		got, err := Resolve(args, fakeGetenv(map[string]string{"GO_ENV": "development"}))
		if err != nil {
			t.Fatalf("Resolve(%v): %v", args, err)
		}
		if got != Production {
			t.Fatalf("Resolve(%v) = %q, want %q", args, got, Production)
		}
	}
}

func TestResolve_WhenValueHasDifferentCaseOrSpaces_IsNormalised(t *testing.T) {
	got, err := Resolve([]string{"--env=  Production "}, fakeGetenv(nil))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got != Production {
		t.Fatalf("got %q, want %q", got, Production)
	}
}

func TestResolve_WhenEnvironmentIsUnknown_ReturnsError(t *testing.T) {
	if _, err := Resolve([]string{"--env=prodution"}, fakeGetenv(nil)); err == nil {
		t.Fatal("a typo in --env must be an error, not a silent fallback to development")
	}
	if _, err := Resolve(nil, fakeGetenv(map[string]string{"GO_ENV": "qa"})); err == nil {
		t.Fatal("an unknown GO_ENV must be an error")
	}
}

func TestResolve_WhenFlagIsUnknown_ReturnsError(t *testing.T) {
	if _, err := Resolve([]string{"--enviroment=production"}, fakeGetenv(nil)); err == nil {
		t.Fatal("an unknown flag must be an error")
	}
}

func TestEnvironmentUsesParameterStore_OnlyForStagingAndProduction(t *testing.T) {
	want := map[Environment]bool{Development: false, Staging: true, Production: true}
	for env, expected := range want {
		if got := env.UsesParameterStore(); got != expected {
			t.Errorf("%s.UsesParameterStore() = %v, want %v", env, got, expected)
		}
	}
}

package config_test

import (
	"os"
	"strings"
	"testing"

	"github.com/caygnus/snipple/server/internal/config"
)

// unsetEnv removes name for the test; Setenv first so the old value comes back after.
func unsetEnv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")

	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

// clearEnv unsets every SNIPPLE_ variable for the test, so the machine's own env never leaks in.
func clearEnv(t *testing.T) {
	t.Helper()

	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "SNIPPLE_") {
			unsetEnv(t, name)
		}
	}
}

func apiEnv(t *testing.T) {
	t.Helper()
	clearEnv(t)
	t.Setenv("SNIPPLE_PUBLIC_URL", "https://snipple.example.com")
	t.Setenv("SNIPPLE_DATABASE_URL", "postgres://app_rw@db/snipple")
	t.Setenv("SNIPPLE_SUPABASE_URL", "https://x.supabase.co")
	t.Setenv("SNIPPLE_SUPABASE_ANON_KEY", "anon")
	t.Setenv("SNIPPLE_SUPABASE_SECRET_KEY", "secret")
	t.Setenv("SNIPPLE_AI_GATEWAY_API_KEY", "gw")
}

func mustNew(t *testing.T) *config.Configuration {
	t.Helper()

	cfg, err := config.New()
	if err != nil {
		t.Fatalf("config.New: %v", err)
	}

	return cfg
}

func TestDefaultsLoad(t *testing.T) {
	apiEnv(t)

	cfg := mustNew(t)
	if err := cfg.Check("api"); err != nil {
		t.Fatalf("Check(api): %v", err)
	}

	if cfg.BillingEnabled() || cfg.PushEnabled() {
		t.Fatal("billing and push must be off unless switched on")
	}

	if cfg.WebAppURL() != "https://snipple.example.com" {
		t.Fatalf("WebAppURL = %q", cfg.WebAppURL())
	}
}

func TestCheckNamesVariable(t *testing.T) {
	apiEnv(t)
	unsetEnv(t, "SNIPPLE_DATABASE_URL")

	err := mustNew(t).Check("api")
	if err == nil || !strings.Contains(err.Error(), "SNIPPLE_DATABASE_URL") {
		t.Fatalf("want SNIPPLE_DATABASE_URL in error, got %v", err)
	}
}

func TestOpenAPINeedsNoEnv(t *testing.T) {
	clearEnv(t)

	cfg := mustNew(t)
	for _, mode := range []string{"openapi", "fetcher"} {
		if err := cfg.Check(mode); err != nil {
			t.Fatalf("Check(%s): %v", mode, err)
		}
	}
}

func TestMigrateNeedsOwnerURL(t *testing.T) {
	clearEnv(t)

	err := mustNew(t).Check("migrate")
	if err == nil {
		t.Fatal("want error")
	}

	msg := err.Error()
	if !strings.Contains(msg, "SNIPPLE_MIGRATE_DATABASE_URL") || !strings.Contains(msg, "SNIPPLE_APP_RW_PASSWORD") ||
		strings.Contains(msg, "SNIPPLE_DATABASE_URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBillingOnRequiresDodo(t *testing.T) {
	apiEnv(t)
	t.Setenv("SNIPPLE_BILLING", "on")

	err := mustNew(t).Check("api")
	if err == nil || !strings.Contains(err.Error(), "SNIPPLE_DODO_PAYMENTS_API_KEY") {
		t.Fatalf("want Dodo key in error, got %v", err)
	}
}

func TestAIEnabledRequiresGatewayKey(t *testing.T) {
	apiEnv(t)
	unsetEnv(t, "SNIPPLE_AI_GATEWAY_API_KEY")

	if err := mustNew(t).Check("worker"); err == nil || !strings.Contains(err.Error(), "SNIPPLE_AI_GATEWAY_API_KEY") {
		t.Fatalf("want gateway key in error, got %v", err)
	}

	t.Setenv("SNIPPLE_AI_ENABLED", "false")

	if err := mustNew(t).Check("worker"); err != nil {
		t.Fatalf("Check(worker) with AI off: %v", err)
	}
}

func TestFetcherNeedsNoDatabase(t *testing.T) {
	clearEnv(t)

	if err := mustNew(t).Check("fetcher"); err != nil {
		t.Fatal(err)
	}
}

func TestErrorsNeverContainValues(t *testing.T) {
	clearEnv(t)
	t.Setenv("SNIPPLE_DODO_PAYMENTS_ENVIRONMENT", "nonsense-secret-123")
	t.Setenv("SNIPPLE_LIMIT_FREE_SAVES", "-7")

	_, err := config.New()
	if err == nil {
		t.Fatal("want error")
	}

	for _, name := range []string{"SNIPPLE_DODO_PAYMENTS_ENVIRONMENT", "SNIPPLE_LIMIT_FREE_SAVES"} {
		if !strings.Contains(err.Error(), name) {
			t.Fatalf("error should name %s: %v", name, err)
		}
	}

	if strings.Contains(err.Error(), "secret-123") || strings.Contains(err.Error(), "-7") {
		t.Fatalf("error leaks a value: %v", err)
	}

	// A value of the wrong type is named too, still without its value.
	t.Setenv("SNIPPLE_HTTP_PORT", "port-secret-456")

	_, err = config.New()
	if err == nil || !strings.Contains(err.Error(), "SNIPPLE_HTTP_PORT") || strings.Contains(err.Error(), "secret-456") {
		t.Fatalf("type error: %v", err)
	}
}

func TestPlanLimits(t *testing.T) {
	clearEnv(t)
	t.Setenv("SNIPPLE_LIMIT_FREE_SAVES", "7")
	t.Setenv("SNIPPLE_LIMIT_FREE_AUDIO_SECONDS", "8")
	t.Setenv("SNIPPLE_LIMIT_FREE_ASKS", "9")
	t.Setenv("SNIPPLE_LIMIT_PAID_SAVES", "-1")

	if s, a, k := mustNew(t).PlanLimits("free"); s != -1 || a != -1 || k != -1 {
		t.Fatalf("billing off must be unlimited, got %d %d %d", s, a, k)
	}

	t.Setenv("SNIPPLE_BILLING", "on")

	cfg := mustNew(t)
	if s, a, k := cfg.PlanLimits("free"); s != 7 || a != 8 || k != 9 {
		t.Fatalf("free = %d %d %d", s, a, k)
	}

	if s, _, _ := cfg.PlanLimits("paid"); s != -1 {
		t.Fatalf("paid saves = %d", s)
	}
}

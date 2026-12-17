package config_test

import (
	"os"
	"strings"
	"testing"

	"github.com/omkar273/snipple/server/internal/config"
)

func unsetEnv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")

	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
}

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
	t.Setenv("SNIPPLE_API_URL", "https://snipple.example.com")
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

func TestWebAppURLFallsBackToPublicURL(t *testing.T) {
	apiEnv(t)

	cfg := mustNew(t)
	if err := cfg.Check(); err != nil || cfg.WebAppURL() != "https://snipple.example.com" {
		t.Fatalf("Check = %v, WebAppURL = %q", err, cfg.WebAppURL())
	}

	t.Setenv("SNIPPLE_WEB_APP_URL", "https://app.example.com")

	if got := mustNew(t).WebAppURL(); got != "https://app.example.com" {
		t.Fatalf("WebAppURL = %q", got)
	}
}

func TestNewNeedsNoEnv(t *testing.T) {
	clearEnv(t)
	mustNew(t)
}

func TestMigrateNeedsOwnerURL(t *testing.T) {
	clearEnv(t)

	err := mustNew(t).CheckMigrate()
	if err == nil {
		t.Fatal("want error")
	}

	msg := err.Error()
	if !strings.Contains(msg, "SNIPPLE_DATABASE_MIGRATE_URL") || !strings.Contains(msg, "SNIPPLE_DATABASE_APP_RW_PASSWORD") ||
		strings.Contains(msg, "SNIPPLE_DATABASE_URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAIEnabledRequiresGatewayKey(t *testing.T) {
	apiEnv(t)
	unsetEnv(t, "SNIPPLE_AI_GATEWAY_API_KEY")

	if err := mustNew(t).Check(); err == nil || !strings.Contains(err.Error(), "SNIPPLE_AI_GATEWAY_API_KEY") {
		t.Fatalf("want gateway key in error, got %v", err)
	}

	t.Setenv("SNIPPLE_AI_ENABLED", "false")

	if err := mustNew(t).Check(); err != nil {
		t.Fatalf("Check with AI off: %v", err)
	}
}

func TestErrorsNeverContainValues(t *testing.T) {
	clearEnv(t)
	t.Setenv("SNIPPLE_LOG_LEVEL", "nonsense-secret-123")
	t.Setenv("SNIPPLE_RATE_LIMIT_ITEMS_PER_MINUTE", "-7")

	_, err := config.New()
	if err == nil {
		t.Fatal("want error")
	}

	for _, name := range []string{"SNIPPLE_LOG_LEVEL", "SNIPPLE_RATE_LIMIT_ITEMS_PER_MINUTE"} {
		if !strings.Contains(err.Error(), name) {
			t.Fatalf("error should name %s: %v", name, err)
		}
	}

	if strings.Contains(err.Error(), "secret-123") || strings.Contains(err.Error(), "-7") {
		t.Fatalf("error leaks a value: %v", err)
	}

	t.Setenv("SNIPPLE_API_PORT", "port-secret-456")

	_, err = config.New()
	if err == nil || !strings.Contains(err.Error(), "SNIPPLE_API_PORT") || strings.Contains(err.Error(), "secret-456") {
		t.Fatalf("type error: %v", err)
	}
}

package config

import (
	"errors"
	"fmt"
)

type Mode string

const (
	ModeLocal  Mode = "local"
	ModeAPI    Mode = "api"
	ModeWorker Mode = "worker"
)

func (c *Configuration) Check() error {
	keys := []string{"server.public_url", "database.url", "supabase.url", "supabase.anon_key", "supabase.secret_key"}

	if c.AI.Enabled {
		keys = append(keys, "ai.gateway_api_key")
	}

	if c.PostHog.Enabled {
		keys = append(keys, "posthog.key")
	}

	if c.PushEnabled() {
		keys = append(keys, "push.firebase_project_id", "push.service_account_json")
	}

	return c.require(keys...)
}

func (c *Configuration) CheckMigrate() error {
	return c.require("database.migrate_url", "database.app_rw_password")
}

func (c *Configuration) require(keys ...string) error {
	var errs []error

	for _, key := range keys {
		if isUnset(c.v.GetString(key)) {
			errs = append(errs, fmt.Errorf("%w: %s", ErrMissingEnv, c.envs[key]))
		}
	}

	return errors.Join(errs...)
}

func (c *Configuration) PushEnabled() bool { return c.Push.Mode == "on" }

func (c *Configuration) WebAppURL() string {
	if c.Server.WebAppURL != "" {
		return c.Server.WebAppURL
	}

	return c.Server.PublicURL
}

func (c *Configuration) MonthlyLimits() (saves, audioSeconds, asks int64) {
	if c.Limits.Mode != "on" {
		return -1, -1, -1
	}

	return c.Limits.Saves, c.Limits.AudioSeconds, c.Limits.Asks
}

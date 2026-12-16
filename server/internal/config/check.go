package config

import (
	"errors"
	"fmt"

	"github.com/omkar273/snipple/server/internal/types"
)

const (
	ModeAPI     = "api"
	ModeWorker  = "worker"
	ModeMigrate = "migrate"
	ModeFetcher = "fetcher"
	ModeOpenAPI = "openapi"
)

func (c *Configuration) Check(mode string) error {
	var keys []string

	switch mode {
	case ModeAPI:
		keys = []string{
			"server.public_url", "database.url", "supabase.url", "supabase.anon_key", "supabase.secret_key",
		}
		keys = append(keys, c.conditional(false)...)
	case ModeWorker:
		keys = []string{"server.public_url", "database.url", "supabase.url"}
		keys = append(keys, c.conditional(true)...)
	case ModeMigrate:
		keys = []string{"database.migrate_url", "database.app_rw_password"}
	case ModeFetcher, ModeOpenAPI:
	default:
		return fmt.Errorf("%w: %q", ErrUnknownMode, mode)
	}

	var errs []error

	for _, key := range keys {
		if isUnset(c.v.GetString(key)) {
			errs = append(errs, fmt.Errorf("%w: %s", ErrMissingEnv, c.envs[key]))
		}
	}

	return errors.Join(errs...)
}

func (c *Configuration) conditional(worker bool) []string {
	var keys []string

	if c.AI.Enabled {
		keys = append(keys, "ai.gateway_api_key")
	}

	if c.BillingEnabled() {
		keys = append(keys, "billing.dodo.api_key", "billing.dodo.webhook_key", "billing.dodo.product_id")
	}

	if worker && c.PushEnabled() {
		keys = append(keys, "push.firebase_project_id", "push.service_account_json")
	}

	return keys
}

func (c *Configuration) BillingEnabled() bool { return c.Billing.Mode == "on" }

func (c *Configuration) PushEnabled() bool { return c.Push.Mode == "on" }

func (c *Configuration) WebAppURL() string {
	if c.Server.WebAppURL != "" {
		return c.Server.WebAppURL
	}

	return c.Server.PublicURL
}

func (c *Configuration) PlanLimits(plan types.Plan) (int64, int64, int64) { //nolint:revive,gocritic // nonamedreturns bans names, so the order is documented
	if !c.BillingEnabled() {
		return -1, -1, -1
	}

	limit := c.Limits.Free
	if plan == types.PlanPaid {
		limit = c.Limits.Paid
	}

	return limit.Saves, limit.AudioSeconds, limit.Asks
}

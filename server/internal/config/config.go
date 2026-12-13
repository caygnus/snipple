// Package config reads config.yaml and the environment once at start and fails
// fast with the variable's name, never its value.
package config

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
)

var (
	// ErrMissingEnv names a variable that is unset or blank.
	ErrMissingEnv = errors.New("missing environment variable")
	// ErrInvalidEnv names a variable whose value fails a check.
	ErrInvalidEnv = errors.New("invalid environment variable")
	// ErrUnknownMode is a mode that is not one of the five.
	ErrUnknownMode = errors.New("unknown mode")
)

// Embedded, not read from disk: each binary runs from its own working directory.
//
//go:embed config.yaml
var defaults []byte

// Configuration is every setting. config.yaml holds the defaults, each leaf's env
// tag overrides its key, and Check adds what each mode requires.
type Configuration struct {
	Server   Server   `mapstructure:"server"`
	Database Database `mapstructure:"database"`
	Supabase Supabase `mapstructure:"supabase"`
	Media    Media    `mapstructure:"media"`
	Fetcher  Fetcher  `mapstructure:"fetcher"`
	AI       AI       `mapstructure:"ai"`
	Search   Search   `mapstructure:"search"`
	Billing  Billing  `mapstructure:"billing"`
	Limits   Limits   `mapstructure:"limits"`
	Telegram Telegram `mapstructure:"telegram"`
	YouTube  YouTube  `mapstructure:"youtube"`
	Push     Push     `mapstructure:"push"`
	Admin    Admin    `mapstructure:"admin"`
	PostHog  PostHog  `mapstructure:"posthog"`
	Android  Android  `mapstructure:"android"`

	v    *viper.Viper
	envs map[string]string
}

// Server is the HTTP server. PublicURL and WebAppURL are origins with no trailing slash.
type Server struct {
	Port                    int    `env:"SNIPPLE_HTTP_PORT" mapstructure:"port" validate:"min=1,max=65535"`
	PublicURL               string `env:"SNIPPLE_PUBLIC_URL" mapstructure:"public_url" validate:"omitempty,url,endsnotwith=/"`
	WebAppURL               string `env:"SNIPPLE_WEB_APP_URL" mapstructure:"web_app_url" validate:"omitempty,url,endsnotwith=/"`
	RateLimitItemsPerMinute int    `env:"SNIPPLE_RATE_LIMIT_ITEMS_PER_MINUTE" mapstructure:"rate_limit_items_per_minute" validate:"min=1"`
}

// Database holds the app_rw URL and the owner settings of the migrate mode.
type Database struct {
	URL           string `env:"SNIPPLE_DATABASE_URL" mapstructure:"url"`
	MigrateURL    string `env:"SNIPPLE_MIGRATE_DATABASE_URL" mapstructure:"migrate_url"`
	AppRWPassword string `env:"SNIPPLE_APP_RW_PASSWORD" mapstructure:"app_rw_password"`
}

// Supabase is the project the server signs users in through.
type Supabase struct {
	URL       string `env:"SNIPPLE_SUPABASE_URL" mapstructure:"url" validate:"omitempty,url"`
	AnonKey   string `env:"SNIPPLE_SUPABASE_ANON_KEY" mapstructure:"anon_key"`
	SecretKey string `env:"SNIPPLE_SUPABASE_SECRET_KEY" mapstructure:"secret_key"`
}

// Media is the shared volume for downloaded media.
type Media struct {
	Dir string `env:"SNIPPLE_MEDIA_DIR" mapstructure:"dir"`
}

// Fetcher is the fetch service and its only way out.
type Fetcher struct {
	URL            string `env:"SNIPPLE_FETCHER_URL" mapstructure:"url" validate:"omitempty,url"`
	Port           int    `env:"SNIPPLE_FETCHER_PORT" mapstructure:"port"`
	EgressProxyURL string `env:"SNIPPLE_EGRESS_PROXY_URL" mapstructure:"egress_proxy_url"`
}

// AI is the Vercel AI Gateway and the model for each job.
type AI struct {
	Enabled        bool            `env:"SNIPPLE_AI_ENABLED" mapstructure:"enabled"`
	GatewayBaseURL string          `env:"SNIPPLE_AI_GATEWAY_BASE_URL" mapstructure:"gateway_base_url"`
	GatewayAPIKey  string          `env:"SNIPPLE_AI_GATEWAY_API_KEY" mapstructure:"gateway_api_key"`
	DailyBudgetUSD decimal.Decimal `env:"SNIPPLE_AI_DAILY_BUDGET_USD" mapstructure:"daily_budget_usd" validate:"gt=0"`
	Models         Models          `mapstructure:"models"`
}

// Models names the model for each AI job.
type Models struct {
	Understand string `env:"SNIPPLE_MODEL_UNDERSTAND" mapstructure:"understand"`
	Ask        string `env:"SNIPPLE_MODEL_ASK" mapstructure:"ask"`
	Rerank     string `env:"SNIPPLE_MODEL_RERANK" mapstructure:"rerank"`
	Embed      string `env:"SNIPPLE_MODEL_EMBED" mapstructure:"embed"`
	Transcribe string `env:"SNIPPLE_MODEL_TRANSCRIBE" mapstructure:"transcribe"`
}

// Search is the default retrieval mode.
type Search struct {
	DefaultMode string `env:"SNIPPLE_DEFAULT_SEARCH_MODE" mapstructure:"default_mode" validate:"oneof=keyword embedding hybrid rerank"`
}

// Billing is the hosted-only Dodo Payments setup; Mode "off" means every plan is unlimited.
type Billing struct {
	Mode           string `env:"SNIPPLE_BILLING" mapstructure:"mode" validate:"oneof=on off"`
	UpgradeEnabled bool   `env:"SNIPPLE_BILLING_UPGRADE_ENABLED" mapstructure:"upgrade_enabled"`
	Dodo           Dodo   `mapstructure:"dodo"`
}

// Dodo is the Dodo Payments account.
type Dodo struct {
	APIKey      string `env:"SNIPPLE_DODO_PAYMENTS_API_KEY" mapstructure:"api_key"`
	WebhookKey  string `env:"SNIPPLE_DODO_PAYMENTS_WEBHOOK_KEY" mapstructure:"webhook_key"`
	ProductID   string `env:"SNIPPLE_DODO_PRODUCT_ID" mapstructure:"product_id"`
	Environment string `env:"SNIPPLE_DODO_PAYMENTS_ENVIRONMENT" mapstructure:"environment" validate:"oneof=test_mode live_mode"`
}

// Limits holds the monthly plan limits and the paid plan's daily limits; -1 is unlimited.
type Limits struct {
	Free      Limit `mapstructure:"free"`
	Paid      Limit `mapstructure:"paid"`
	PaidDaily Limit `mapstructure:"paid_daily"`
}

// Limit is one plan's allowance for saves, audio seconds and asks.
type Limit struct {
	Saves        int64 `mapstructure:"saves" validate:"min=-1"`
	AudioSeconds int64 `mapstructure:"audio_seconds" validate:"min=-1"`
	Asks         int64 `mapstructure:"asks" validate:"min=-1"`
}

// Telegram is the bot and the operator's alert chat; an empty token turns the bot off.
type Telegram struct {
	BotToken       string `env:"SNIPPLE_TELEGRAM_BOT_TOKEN" mapstructure:"bot_token"`
	BotUsername    string `env:"SNIPPLE_TELEGRAM_BOT_USERNAME" mapstructure:"bot_username"`
	OperatorChatID int64  `env:"SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID" mapstructure:"operator_chat_id"`
}

// YouTube is the optional Data API key; empty sends YouTube metadata through the fetcher.
type YouTube struct {
	APIKey string `env:"SNIPPLE_YOUTUBE_API_KEY" mapstructure:"api_key"`
}

// Push is Firebase Cloud Messaging; Mode "off" keeps self-host free of it.
type Push struct {
	Mode               string `env:"SNIPPLE_PUSH" mapstructure:"mode" validate:"oneof=on off"`
	FirebaseProjectID  string `env:"SNIPPLE_FIREBASE_PROJECT_ID" mapstructure:"firebase_project_id"`
	ServiceAccountJSON string `env:"SNIPPLE_FIREBASE_SERVICE_ACCOUNT_JSON" mapstructure:"service_account_json"`
}

// Admin guards the River dashboard; an empty password turns it off.
type Admin struct {
	Password string `env:"SNIPPLE_ADMIN_PASSWORD" mapstructure:"password"`
}

// PostHog is errors, product events and flags; an empty Key turns it off.
type PostHog struct {
	Key            string `env:"SNIPPLE_POSTHOG_KEY" mapstructure:"key"`
	Host           string `env:"SNIPPLE_POSTHOG_HOST" mapstructure:"host" validate:"omitempty,url"`
	PersonalAPIKey string `env:"SNIPPLE_POSTHOG_PERSONAL_API_KEY" mapstructure:"personal_api_key"`
	Environment    string `env:"SNIPPLE_POSTHOG_ENVIRONMENT" mapstructure:"environment"`
}

// Android is what assetlinks.json and getConfig serve for the app.
type Android struct {
	PackageName string `env:"SNIPPLE_ANDROID_PACKAGE_NAME" mapstructure:"package_name"`
	CertSHA256  string `env:"SNIPPLE_ANDROID_CERT_SHA256" mapstructure:"cert_sha256"`
	PlayURL     string `env:"SNIPPLE_ANDROID_PLAY_URL" mapstructure:"play_url" validate:"omitempty,url"`
}

// New reads config.yaml, then the environment, and checks the format of every
// key that is set. Errors name a variable, never its value.
func New() (*Configuration, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	if err := v.ReadConfig(bytes.NewReader(defaults)); err != nil {
		return nil, fmt.Errorf("read config.yaml: %w", err)
	}

	envs := map[string]string{}
	bindEnvs(v, reflect.TypeFor[Configuration](), "", envs)

	cfg := Configuration{v: v, envs: envs}
	if err := v.Unmarshal(&cfg, viper.DecodeHook(decodeHook())); err != nil {
		if decodeErr, ok := errors.AsType[*mapstructure.DecodeError](err); ok {
			return nil, fmt.Errorf("%w: %s has the wrong type", ErrInvalidEnv, envs[decodeErr.Name()])
		}

		return nil, ErrInvalidEnv
	}

	validate := newValidator()

	var invalid validator.ValidationErrors
	if err := validate.Struct(&cfg); errors.As(err, &invalid) {
		errs := make([]error, 0, len(invalid))
		for _, field := range invalid {
			errs = append(errs, fmt.Errorf("%w: %s fails the %s=%s check", ErrInvalidEnv, cfg.envName(field), field.Tag(), field.Param()))
		}

		return nil, errors.Join(errs...)
	} else if err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

// decodeHook is Viper's defaults plus text-unmarshaled values such as decimal.Decimal.
func decodeHook() mapstructure.DecodeHookFunc { //nolint:ireturn // mapstructure returns its hook as an interface
	return mapstructure.ComposeDecodeHookFunc(
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
		mapstructure.TextUnmarshallerHookFunc(),
	)
}

// newValidator names a field by its variable, or by its key where it has none (the limits).
func newValidator() *validator.Validate {
	validate := validator.New(validator.WithRequiredStructEnabled())
	// A Decimal is checked (gt=0, ...) through its nearest float, which is exact enough for a limit.
	validate.RegisterCustomTypeFunc(func(v reflect.Value) any {
		d, _ := reflect.TypeAssert[decimal.Decimal](v)

		return d.InexactFloat64()
	}, decimal.Decimal{})
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		if env := field.Tag.Get("env"); env != "" {
			return env
		}

		return field.Tag.Get("mapstructure")
	})

	return validate
}

// bindEnvs binds each leaf key to the variable in its env tag, recording key →
// variable for errors. Limits have no tag; limits.free.saves is SNIPPLE_LIMIT_FREE_SAVES.
func bindEnvs(v *viper.Viper, t reflect.Type, prefix string, envs map[string]string) {
	for field := range t.Fields() {
		if !field.IsExported() {
			continue
		}

		key := prefix + field.Tag.Get("mapstructure")
		if field.Type.Kind() == reflect.Struct && field.Type != reflect.TypeFor[decimal.Decimal]() {
			bindEnvs(v, field.Type, key+".", envs)

			continue
		}

		env := field.Tag.Get("env")
		if env == "" {
			env = "SNIPPLE_LIMIT_" + strings.ToUpper(strings.NewReplacer("limits.", "", ".", "_").Replace(key))
		}
		// BindEnv fails only when given no key.
		_ = v.BindEnv(key, env)
		envs[key] = env
	}
}

// envName is the variable behind a failed field, found by key for leaves with no env tag.
func (c *Configuration) envName(field validator.FieldError) string {
	if strings.HasPrefix(field.Field(), "SNIPPLE_") {
		return field.Field()
	}

	return c.envs[strings.TrimPrefix(field.Namespace(), "Configuration.")]
}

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
	ErrMissingEnv  = errors.New("missing environment variable")
	ErrInvalidEnv  = errors.New("invalid environment variable")
	ErrUnknownMode = errors.New("unknown mode")
)

const unsetPlaceholder = "__FILL_ME__"

//go:embed config.yaml
var defaults []byte

type Configuration struct {
	Deployment Deployment `mapstructure:"deployment"`
	Logging    Logging    `mapstructure:"logging"`
	Server     Server     `mapstructure:"server"`
	Database   Database   `mapstructure:"database"`
	Supabase   Supabase   `mapstructure:"supabase"`
	Media      Media      `mapstructure:"media"`
	Fetcher    Fetcher    `mapstructure:"fetcher"`
	AI         AI         `mapstructure:"ai"`
	Search     Search     `mapstructure:"search"`
	Limits     Limits     `mapstructure:"limits"`
	Telegram   Telegram   `mapstructure:"telegram"`
	YouTube    YouTube    `mapstructure:"youtube"`
	Push       Push       `mapstructure:"push"`
	Admin      Admin      `mapstructure:"admin"`
	PostHog    PostHog    `mapstructure:"posthog"`
	Android    Android    `mapstructure:"android"`

	v    *viper.Viper
	envs map[string]string
}

type Deployment struct {
	Mode Mode `env:"SNIPPLE_DEPLOYMENT_MODE" mapstructure:"mode" validate:"oneof=local api worker"`
}

type Logging struct {
	Enabled bool   `env:"SNIPPLE_LOG_ENABLED" mapstructure:"enabled"`
	Level   string `env:"SNIPPLE_LOG_LEVEL" mapstructure:"level" validate:"oneof=debug info warn error"`
}

type Server struct {
	Port                    int    `env:"SNIPPLE_HTTP_PORT" mapstructure:"port" validate:"min=1,max=65535"`
	PublicURL               string `env:"SNIPPLE_PUBLIC_URL" mapstructure:"public_url" validate:"omitempty,url,endsnotwith=/"`
	WebAppURL               string `env:"SNIPPLE_WEB_APP_URL" mapstructure:"web_app_url" validate:"omitempty,url,endsnotwith=/"`
	RateLimitItemsPerMinute int    `env:"SNIPPLE_RATE_LIMIT_ITEMS_PER_MINUTE" mapstructure:"rate_limit_items_per_minute" validate:"min=1"`
}

type Database struct {
	URL           string `env:"SNIPPLE_DATABASE_URL" mapstructure:"url"`
	MigrateURL    string `env:"SNIPPLE_MIGRATE_DATABASE_URL" mapstructure:"migrate_url"`
	AppRWPassword string `env:"SNIPPLE_APP_RW_PASSWORD" mapstructure:"app_rw_password"`
}

type Supabase struct {
	URL       string `env:"SNIPPLE_SUPABASE_URL" mapstructure:"url" validate:"omitempty,url"`
	AnonKey   string `env:"SNIPPLE_SUPABASE_ANON_KEY" mapstructure:"anon_key"`
	SecretKey string `env:"SNIPPLE_SUPABASE_SECRET_KEY" mapstructure:"secret_key"`
}

type Media struct {
	Dir string `env:"SNIPPLE_MEDIA_DIR" mapstructure:"dir"`
}

type Fetcher struct {
	URL            string `env:"SNIPPLE_FETCHER_URL" mapstructure:"url" validate:"omitempty,url"`
	Port           int    `env:"SNIPPLE_FETCHER_PORT" mapstructure:"port"`
	EgressProxyURL string `env:"SNIPPLE_EGRESS_PROXY_URL" mapstructure:"egress_proxy_url"`
}

type AI struct {
	Enabled        bool            `env:"SNIPPLE_AI_ENABLED" mapstructure:"enabled"`
	GatewayBaseURL string          `env:"SNIPPLE_AI_GATEWAY_BASE_URL" mapstructure:"gateway_base_url"`
	GatewayAPIKey  string          `env:"SNIPPLE_AI_GATEWAY_API_KEY" mapstructure:"gateway_api_key"`
	DailyBudgetUSD decimal.Decimal `env:"SNIPPLE_AI_DAILY_BUDGET_USD" mapstructure:"daily_budget_usd" validate:"gt=0"`
	Models         Models          `mapstructure:"models"`
}

type Models struct {
	Understand string `env:"SNIPPLE_MODEL_UNDERSTAND" mapstructure:"understand"`
	Ask        string `env:"SNIPPLE_MODEL_ASK" mapstructure:"ask"`
	Rerank     string `env:"SNIPPLE_MODEL_RERANK" mapstructure:"rerank"`
	Embed      string `env:"SNIPPLE_MODEL_EMBED" mapstructure:"embed"`
	Transcribe string `env:"SNIPPLE_MODEL_TRANSCRIBE" mapstructure:"transcribe"`
}

type Search struct {
	DefaultMode string `env:"SNIPPLE_DEFAULT_SEARCH_MODE" mapstructure:"default_mode" validate:"oneof=keyword embedding hybrid rerank"`
}

type Limits struct {
	Mode         string `env:"SNIPPLE_LIMITS" mapstructure:"mode" validate:"oneof=on off"`
	Saves        int64  `env:"SNIPPLE_LIMIT_SAVES" mapstructure:"saves" validate:"min=-1"`
	AudioSeconds int64  `env:"SNIPPLE_LIMIT_AUDIO_SECONDS" mapstructure:"audio_seconds" validate:"min=-1"`
	Asks         int64  `env:"SNIPPLE_LIMIT_ASKS" mapstructure:"asks" validate:"min=-1"`
}

type Telegram struct {
	BotToken       string `env:"SNIPPLE_TELEGRAM_BOT_TOKEN" mapstructure:"bot_token"`
	BotUsername    string `env:"SNIPPLE_TELEGRAM_BOT_USERNAME" mapstructure:"bot_username"`
	OperatorChatID int64  `env:"SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID" mapstructure:"operator_chat_id"`
}

type YouTube struct {
	APIKey string `env:"SNIPPLE_YOUTUBE_API_KEY" mapstructure:"api_key"`
}

type Push struct {
	Mode               string `env:"SNIPPLE_PUSH" mapstructure:"mode" validate:"oneof=on off"`
	FirebaseProjectID  string `env:"SNIPPLE_FIREBASE_PROJECT_ID" mapstructure:"firebase_project_id"`
	ServiceAccountJSON string `env:"SNIPPLE_FIREBASE_SERVICE_ACCOUNT_JSON" mapstructure:"service_account_json"`
}

type Admin struct {
	Password string `env:"SNIPPLE_ADMIN_PASSWORD" mapstructure:"password"`
}

type PostHog struct {
	Enabled     bool   `env:"SNIPPLE_POSTHOG_ENABLED" mapstructure:"enabled"`
	Key         string `env:"SNIPPLE_POSTHOG_KEY" mapstructure:"key"`
	Host        string `env:"SNIPPLE_POSTHOG_HOST" mapstructure:"host" validate:"omitempty,url"`
	Environment string `env:"SNIPPLE_POSTHOG_ENVIRONMENT" mapstructure:"environment"`
}

type Android struct {
	PackageName string `env:"SNIPPLE_ANDROID_PACKAGE_NAME" mapstructure:"package_name"`
	CertSHA256  string `env:"SNIPPLE_ANDROID_CERT_SHA256" mapstructure:"cert_sha256"`
	PlayURL     string `env:"SNIPPLE_ANDROID_PLAY_URL" mapstructure:"play_url" validate:"omitempty,url"`
}

func NewValidated() (*Configuration, error) {
	cfg, err := New()
	if err != nil {
		return nil, err
	}

	if err := cfg.Check(); err != nil {
		return nil, err
	}

	return cfg, nil
}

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

func isUnset(s string) bool {
	s = strings.TrimSpace(s)

	return s == "" || s == unsetPlaceholder
}

func placeholderHook() mapstructure.DecodeHookFunc { //nolint:ireturn // mapstructure returns its hook as an interface
	return mapstructure.DecodeHookFuncType(func(_, _ reflect.Type, data any) (any, error) {
		if s, ok := data.(string); ok && isUnset(s) {
			return "", nil
		}

		return data, nil
	})
}

func decodeHook() mapstructure.DecodeHookFunc { //nolint:ireturn // mapstructure returns its hook as an interface
	return mapstructure.ComposeDecodeHookFunc(
		placeholderHook(),
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","),
		mapstructure.TextUnmarshallerHookFunc(),
	)
}

func newValidator() *validator.Validate {
	validate := validator.New(validator.WithRequiredStructEnabled())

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
		_ = v.BindEnv(key, env)
		envs[key] = env
	}
}

func (c *Configuration) envName(field validator.FieldError) string {
	if strings.HasPrefix(field.Field(), "SNIPPLE_") {
		return field.Field()
	}

	return c.envs[strings.TrimPrefix(field.Namespace(), "Configuration.")]
}

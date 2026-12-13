package analytics

const propPlatform = "platform"

// Events is the frozen list of product events and the only props each may carry.
// Anything else is dropped, so user content cannot reach PostHog.
//
//nolint:gochecknoglobals // a read-only table, the one place the list lives
var Events = map[string][]string{
	"item_saved":      {propPlatform, "source"},
	"item_processed":  {"status", "depth", "duration_ms"},
	"search":          {"mode", "result_count", "latency_ms"},
	"quota_refused":   {"kind"},
	"import_started":  {propPlatform, "format"},
	"import_finished": {propPlatform, "count", "failed"},
	"ask":             {"result_count", "fell_back"},
	"mcp_tool_called": {"tool"},
	"digest_sent":     {"item_count", "channels"},
	"digest_opened":   {},
	"reminder_set":    {"source"},
	"reminder_sent":   {"channel"},
	"plan_changed":    {"from", "to"},
}

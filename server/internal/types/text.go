package types //nolint:revive // the package name Flexprice uses for shared values

import "strings"

// CleanText drops NUL bytes and invalid UTF-8, which Postgres refuses in a text parameter.
func CleanText(s string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "")
}

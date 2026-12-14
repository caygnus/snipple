package types //nolint:revive,nolintlint // the package name Flexprice uses for shared values; whichever file the linter lists first carries the report

import "strings"

func CleanText(s string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "")
}

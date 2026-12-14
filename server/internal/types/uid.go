package types //nolint:revive,nolintlint // the package name Flexprice uses for shared values; whichever file the linter lists first carries the report

import (
	"strings"

	"github.com/oklog/ulid/v2"
)

const (
	PrefixItem     = "itm"
	PrefixFolder   = "fld"
	PrefixImport   = "imp"
	PrefixReminder = "rem"
	PrefixDigest   = "dig"
	PrefixToken    = "tok"
)

func GenerateUID() string {
	return ulid.Make().String()
}

func GenerateUIDWithPrefix(prefix string) string {
	if prefix == "" {
		return GenerateUID()
	}

	return prefix + "_" + GenerateUID()
}

func HasPrefix(prefix, id string) bool {
	raw, ok := strings.CutPrefix(id, prefix+"_")
	if !ok {
		return false
	}

	_, err := ulid.ParseStrict(raw)

	return err == nil
}

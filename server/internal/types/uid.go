// Package types holds the small shared values every layer uses, such as entity id prefixes.
package types //nolint:revive // the package name Flexprice uses for shared values

import (
	"strings"

	"github.com/oklog/ulid/v2"
)

// Id prefixes: the kind of entity an id names (decision 55).
const (
	PrefixItem     = "itm"
	PrefixFolder   = "fld"
	PrefixImport   = "imp"
	PrefixReminder = "rem"
	PrefixDigest   = "dig"
	PrefixToken    = "tok"
)

// GenerateUID returns a k-sortable unique identifier.
func GenerateUID() string {
	return ulid.Make().String()
}

// GenerateUIDWithPrefix returns a k-sortable unique identifier with a prefix, such as itm_01J9Z6E0P3Q8V2M4N5R7S8T9WX.
func GenerateUIDWithPrefix(prefix string) string {
	if prefix == "" {
		return GenerateUID()
	}

	return prefix + "_" + GenerateUID()
}

// HasPrefix reports whether id is a well-formed id of the kind named by prefix.
func HasPrefix(prefix, id string) bool {
	raw, ok := strings.CutPrefix(id, prefix+"_")
	if !ok {
		return false
	}

	_, err := ulid.ParseStrict(raw)

	return err == nil
}

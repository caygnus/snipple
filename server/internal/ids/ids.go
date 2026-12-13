// Package ids makes every entity id: a short prefix naming the kind, then a UUIDv7,
// such as itm_0190f3a2-.... Nothing else calls uuid.NewV7.
package ids

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Prefix names a kind of entity. Its field is unexported, so the list below is the only way to get one.
type Prefix struct{ name string }

func (p Prefix) String() string { return p.name }

//nolint:gochecknoglobals // the closed registry of prefixes
var (
	Item     = Prefix{"itm"}
	Folder   = Prefix{"fld"}
	Import   = Prefix{"imp"}
	Reminder = Prefix{"rem"}
	Digest   = Prefix{"dig"}
	Token    = Prefix{"tok"}
)

var errBadID = errors.New("bad id")

// New returns a new id of kind p; ids of one kind sort by creation time.
func New(p Prefix) string {
	return p.name + "_" + uuid.Must(uuid.NewV7()).String()
}

// UUID is the UUID inside id, or an error when id is not of kind p.
func UUID(p Prefix, id string) (uuid.UUID, error) {
	raw, ok := strings.CutPrefix(id, p.name+"_")
	if !ok {
		return uuid.Nil, fmt.Errorf("%w: want prefix %s_", errBadID, p.name)
	}

	u, err := uuid.Parse(raw)
	if err != nil || len(raw) != len(uuid.Nil.String()) {
		return uuid.Nil, fmt.Errorf("%w: %s", errBadID, raw)
	}

	return u, nil
}

// Valid reports whether id is a well-formed id of kind p.
func Valid(p Prefix, id string) bool {
	_, err := UUID(p, id)

	return err == nil
}

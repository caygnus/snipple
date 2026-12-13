package linkedin

import (
	"encoding/json"

	"github.com/omkar273/snipple/server/pkg/sources"
)

func (Adapter) MapFetch(base sources.SavedPost, _ []json.RawMessage) (sources.SavedPost, error) {
	base.Title, base.Language, base.Kind = "", "", sources.KindPost

	return base, nil
}

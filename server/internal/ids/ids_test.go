package ids_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/caygnus/snipple/server/internal/ids"
)

func TestNewCarriesItsPrefixAndSortsByTime(t *testing.T) {
	first := ids.New(ids.Item)
	second := ids.New(ids.Item)

	assert.Regexp(t, `^itm_[0-9a-f-]{36}$`, first)
	assert.Less(t, first, second)
	assert.True(t, ids.Valid(ids.Item, first))
}

func TestValidRejectsAnotherKindOrAMalformedID(t *testing.T) {
	item := ids.New(ids.Item)

	assert.False(t, ids.Valid(ids.Folder, item))
	assert.False(t, ids.Valid(ids.Item, "itm_not-a-uuid"))
	assert.False(t, ids.Valid(ids.Item, ""))
}

func TestUUIDRecoversTheUnderlyingUUID(t *testing.T) {
	id := ids.New(ids.Folder)

	u, err := ids.UUID(ids.Folder, id)
	require.NoError(t, err)
	assert.Equal(t, id, "fld_"+u.String())

	_, err = ids.UUID(ids.Item, id)
	assert.Error(t, err)
}

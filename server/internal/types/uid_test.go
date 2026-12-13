package types_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/omkar273/snipple/server/internal/types"
)

func TestGenerateUIDWithPrefixCarriesItsPrefixAndSortsByTime(t *testing.T) {
	first := types.GenerateUIDWithPrefix(types.PrefixItem)
	second := types.GenerateUIDWithPrefix(types.PrefixItem)

	assert.Regexp(t, `^itm_[0-9A-HJKMNP-TV-Z]{26}$`, first)
	assert.Less(t, first, second)
	assert.True(t, types.HasPrefix(types.PrefixItem, first))
}

func TestGenerateUIDWithEmptyPrefixIsBare(t *testing.T) {
	assert.Regexp(t, `^[0-9A-HJKMNP-TV-Z]{26}$`, types.GenerateUIDWithPrefix(""))
}

func TestHasPrefixRejectsAnotherKindOrAMalformedID(t *testing.T) {
	item := types.GenerateUIDWithPrefix(types.PrefixItem)

	assert.False(t, types.HasPrefix(types.PrefixFolder, item))
	assert.False(t, types.HasPrefix(types.PrefixItem, "itm_not-a-ulid"))
	assert.False(t, types.HasPrefix(types.PrefixItem, ""))
}

package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/api"
	"github.com/caygnus/snipple/server/internal/api/dto"
	ierr "github.com/caygnus/snipple/server/internal/errors"
	"github.com/caygnus/snipple/server/internal/reqctx"
	"github.com/caygnus/snipple/server/internal/types"
)

var errDB = errors.New("db password=x")

// newAPI builds the contract API over h; handlers left nil answer 501.
//
//nolint:ireturn // humatest returns its interface
func newAPI(t *testing.T, h api.Handlers) (humatest.TestAPI, *observer.ObservedLogs) {
	t.Helper()

	core, logs := observer.New(zap.ErrorLevel)
	a := api.NewAPI(http.NewServeMux(), analytics.Nop(), zap.New(core))
	api.Register(a, h)

	return humatest.Wrap(t, a), logs
}

// errorBody decodes the shared error shape.
func errorBody(t *testing.T, raw []byte) ierr.APIError {
	t.Helper()

	var e ierr.APIError
	require.NoError(t, json.Unmarshal(raw, &e))

	return e
}

func TestStubReturns501(t *testing.T) {
	ta, _ := newAPI(t, api.Handlers{})

	resp := ta.Get("/v1/items")

	require.Equal(t, http.StatusNotImplemented, resp.Code)
	assert.Equal(t, "not_implemented", errorBody(t, resp.Body.Bytes()).Code)
}

func TestMergeConflictNamesOperation(t *testing.T) {
	set := func(context.Context, *dto.CreateItemInput) (*dto.CreateItemOutput, error) { return nil, nil } //nolint:nilnil // never called

	_, err := api.Merge([]api.Handlers{{CreateItem: set}, {CreateItem: set}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "createItem")

	merged, err := api.Merge([]api.Handlers{{CreateItem: set}, {}})
	require.NoError(t, err)
	assert.NotNil(t, merged.CreateItem)
}

func TestServerErrorBodyIsGeneric(t *testing.T) {
	ta, logs := newAPI(t, api.Handlers{
		GetMe: func(context.Context, *dto.GetMeInput) (*dto.GetMeOutput, error) { return nil, errDB },
	})

	ctx, _ := reqctx.With(context.Background(), "req-1") //nolint:forbidigo // a test has no request to take a context from
	resp := ta.GetCtx(ctx, "/v1/me")

	require.Equal(t, http.StatusInternalServerError, resp.Code)
	assert.NotContains(t, resp.Body.String(), "password")

	body := errorBody(t, resp.Body.Bytes())
	assert.Equal(t, "internal_error", body.Code)
	assert.Equal(t, "internal error", body.Message)

	entries := logs.FilterMessage("api_failed").All()
	require.Len(t, entries, 1)
	assert.Equal(t, "req-1", entries[0].ContextMap()["request_id"])
	assert.NotContains(t, entries[0].ContextMap()["error"], "password")
}

func TestHandlerErrorKeepsItsCode(t *testing.T) {
	ta, _ := newAPI(t, api.Handlers{
		GetItem: func(context.Context, *dto.GetItemInput) (*dto.GetItemOutput, error) {
			return nil, ierr.New(ierr.CodeCollectionNotFound, "no such folder")
		},
		DeleteMe: func(context.Context, *dto.DeleteMeInput) (*dto.DeleteMeOutput, error) {
			return nil, ierr.Wrap(errDB, ierr.CodeUpstreamFailed, "try again")
		},
	})

	resp := ta.Get("/v1/items/" + types.GenerateUIDWithPrefix(types.PrefixItem))
	require.Equal(t, http.StatusNotFound, resp.Code)
	assert.Equal(t, "collection_not_found", errorBody(t, resp.Body.Bytes()).Code)

	resp = ta.Post("/v1/me/delete", map[string]any{"confirm": "DELETE"})
	require.Equal(t, http.StatusBadGateway, resp.Code)
	assert.Equal(t, "upstream_failed", errorBody(t, resp.Body.Bytes()).Code)

	// Huma's own validation error takes the default code.
	resp = ta.Post("/v1/me/delete", map[string]any{"confirm": "no"})
	require.Equal(t, http.StatusUnprocessableEntity, resp.Code)
	assert.Equal(t, "unprocessable_entity", errorBody(t, resp.Body.Bytes()).Code)
}

func TestAnIDOfAnotherKindIsRefused(t *testing.T) {
	ta, _ := newAPI(t, api.Handlers{})

	assert.Equal(t, http.StatusUnprocessableEntity, ta.Get("/v1/items/"+types.GenerateUIDWithPrefix(types.PrefixFolder)).Code)
	assert.Equal(t, http.StatusNotImplemented, ta.Get("/v1/items/"+types.GenerateUIDWithPrefix(types.PrefixItem)).Code)
}

package errors_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ierr "github.com/omkar273/snipple/server/internal/errors"
)

var errDB = errors.New("db password=x")

func TestWrapKeepsTheCauseForIsAndLogs(t *testing.T) {
	err := ierr.Wrap(errDB, ierr.CodeUpstreamFailed, "try again")

	require.ErrorIs(t, err, errDB)
	assert.True(t, ierr.Is(err, ierr.CodeUpstreamFailed))
	assert.Contains(t, err.Error(), "password")
	assert.NotContains(t, ierr.Respond(err).Message, "password")
	assert.Equal(t, http.StatusBadGateway, ierr.Respond(err).Status)
}

func TestDetailsReachTheResponse(t *testing.T) {
	resp := ierr.Respond(ierr.New(ierr.CodeBadTimezone, "unknown zone").WithDetails(map[string]any{"timezone": "Mars/Base"}))

	assert.Len(t, resp.Errors, 1)
	assert.Equal(t, "timezone", resp.Errors[0].Location)
}

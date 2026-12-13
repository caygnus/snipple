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

func TestRespondKeepsCodeAndHint(t *testing.T) {
	resp := ierr.Respond(ierr.New(ierr.CodeBadURL, "that link is not supported"))

	assert.Equal(t, http.StatusBadRequest, resp.Status)
	assert.Equal(t, "bad_url", resp.Code)
	assert.Equal(t, "that link is not supported", resp.Message)
}

func TestRespondHidesAnUnclassifiedCause(t *testing.T) {
	resp := ierr.Respond(errDB)

	assert.Equal(t, http.StatusInternalServerError, resp.Status)
	assert.Equal(t, "internal_error", resp.Code)
	assert.NotContains(t, resp.Message, "password")
}

func TestWrapKeepsTheCauseForIsAndLogs(t *testing.T) {
	err := ierr.Wrap(errDB, ierr.CodeUpstreamFailed, "try again")

	require.ErrorIs(t, err, errDB)
	assert.True(t, ierr.Is(err, ierr.CodeUpstreamFailed))
	assert.Contains(t, err.Error(), "password")
	assert.NotContains(t, ierr.Respond(err).Message, "password")
	assert.Equal(t, http.StatusBadGateway, ierr.Respond(err).Status)
}

func TestCodeOfFindsAWrappedError(t *testing.T) {
	inner := ierr.New(ierr.CodeNameTaken, "taken")
	outer := ierr.Wrap(inner, ierr.CodeNameTaken, "taken")

	assert.Equal(t, ierr.CodeNameTaken, ierr.CodeOf(outer))
	assert.Equal(t, ierr.CodeInternal, ierr.CodeOf(errDB))
}

func TestForStatusDefaultsByStatus(t *testing.T) {
	assert.Equal(t, ierr.CodeUnprocessable, ierr.ForStatus(http.StatusUnprocessableEntity))
	assert.Equal(t, ierr.CodeInternal, ierr.ForStatus(http.StatusBadGateway))
	assert.Equal(t, ierr.CodeBadRequest, ierr.ForStatus(http.StatusTeapot))
}

func TestDetailsReachTheResponse(t *testing.T) {
	resp := ierr.Respond(ierr.New(ierr.CodeBadTimezone, "unknown zone").WithDetails(map[string]any{"timezone": "Mars/Base"}))

	assert.Len(t, resp.Errors, 1)
	assert.Equal(t, "timezone", resp.Errors[0].Location)
}

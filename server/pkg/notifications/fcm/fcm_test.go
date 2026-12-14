package fcm_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/omkar273/snipple/server/pkg/notifications"
	"github.com/omkar273/snipple/server/pkg/notifications/fcm"
)

const deviceToken = "device-token-abc123"

var recipient = notifications.Recipient{Channel: "fcm", Address: deviceToken} //nolint:gochecknoglobals // shared read-only fixture

func newSender(t *testing.T, h http.HandlerFunc, timeout time.Duration) *fcm.Sender {
	t.Helper()

	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	s, err := fcm.New(fcm.Config{ProjectID: "proj-1", BaseURL: srv.URL, Timeout: timeout, HTTPClient: srv.Client()})
	require.NoError(t, err)

	return s
}

func reply(code int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
}

func TestNewWithoutProjectIsOff(t *testing.T) {
	s, err := fcm.New(fcm.Config{})
	require.NoError(t, err)
	assert.Nil(t, s)
}

func TestSendPostsMessage(t *testing.T) {
	var path, method string

	var got map[string]json.RawMessage

	s := newSender(t, func(w http.ResponseWriter, r *http.Request) {
		path, method = r.URL.Path, r.Method
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		w.WriteHeader(http.StatusOK)
	}, time.Second)

	out, err := s.Send(t.Context(), recipient, notifications.Message{
		Title: strings.Repeat("t", 80), Body: strings.Repeat("é", 250),
		Data: map[string]string{"item_id": "itm_1"}, AndroidChannel: "reminders", ID: "rem_1",
	})
	require.NoError(t, err)
	assert.Equal(t, notifications.OutcomeDelivered, out)
	assert.Equal(t, http.MethodPost, method)
	assert.Equal(t, "/v1/projects/proj-1/messages:send", path)

	var msg struct {
		Token        string `json:"token"`
		Notification struct {
			Title string `json:"title"`
			Body  string `json:"body"`
		} `json:"notification"`
		Android struct {
			Notification struct {
				ChannelID string `json:"channel_id"`
				Tag       string `json:"tag"`
			} `json:"notification"`
		} `json:"android"`
		Data map[string]string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(got["message"], &msg))
	assert.Equal(t, deviceToken, msg.Token)
	assert.Len(t, []rune(msg.Notification.Title), 65)
	assert.Len(t, []rune(msg.Notification.Body), 200)
	assert.True(t, strings.HasSuffix(msg.Notification.Body, "…"))
	assert.Equal(t, "reminders", msg.Android.Notification.ChannelID)
	assert.Equal(t, "rem_1", msg.Android.Notification.Tag)
	assert.Equal(t, map[string]string{"item_id": "itm_1"}, msg.Data)
}

func TestDeadTokenIsGone(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"not found":    reply(http.StatusNotFound, `{}`),
		"unregistered": reply(http.StatusForbidden, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`),
		"bad token":    reply(http.StatusBadRequest, `{"error":{"status":"INVALID_ARGUMENT","message":"The registration token is not a valid FCM registration token"}}`),
	}
	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := newSender(t, h, time.Second).Send(t.Context(), recipient, notifications.Message{Title: "hi"})
			require.NoError(t, err)
			assert.Equal(t, notifications.OutcomeGone, out)
		})
	}
}

func TestInvalidMessageIsNotGone(t *testing.T) {
	h := reply(http.StatusBadRequest, `{"error":{"status":"INVALID_ARGUMENT","message":"Invalid JSON payload received. Unknown name \"foo\""}}`)

	out, err := newSender(t, h, time.Second).Send(t.Context(), recipient, notifications.Message{Title: "hi"})
	require.Error(t, err)
	assert.Equal(t, notifications.OutcomeFailed, out)
}

func TestServerErrorFailsWithoutToken(t *testing.T) {
	h := reply(http.StatusInternalServerError, `{"error":{"status":"INTERNAL","message":"token `+deviceToken+`"}}`)

	out, err := newSender(t, h, time.Second).Send(t.Context(), recipient, notifications.Message{Title: "hi"})
	require.Error(t, err)
	assert.Equal(t, notifications.OutcomeFailed, out)
	assert.NotContains(t, err.Error(), deviceToken)
}

func TestWrongChannelFails(t *testing.T) {
	called := false
	s := newSender(t, func(http.ResponseWriter, *http.Request) { called = true }, time.Second)

	out, err := s.Send(t.Context(), notifications.Recipient{Channel: "telegram", Address: "1"}, notifications.Message{Title: "hi"})
	require.Error(t, err)
	assert.Equal(t, notifications.OutcomeFailed, out)
	assert.False(t, called)
}

func TestTimeoutFails(t *testing.T) {
	s := newSender(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
		w.WriteHeader(http.StatusOK)
	}, 50*time.Millisecond)

	out, err := s.Send(t.Context(), recipient, notifications.Message{Title: "hi"})
	require.Error(t, err)
	assert.Equal(t, notifications.OutcomeFailed, out)
}

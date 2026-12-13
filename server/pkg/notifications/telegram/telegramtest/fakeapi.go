package telegramtest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"
)

const emptyPollWait = 50 * time.Millisecond

type Sent struct {
	ChatID       int64
	Text         string
	HasParseMode bool
}

type failure struct {
	method      string
	status      int
	description string
	retryAfter  int
}

type API struct {
	srv      *httptest.Server
	mu       sync.Mutex
	updates  []models.Update
	failures []failure
	sent     []Sent
	calls    map[string]int
	hold     time.Duration
	aborted  atomic.Int64
}

func New(tb testing.TB, token string) *API {
	tb.Helper()

	a := &API{calls: map[string]int{}}
	prefix := "/bot" + token + "/"

	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, ok := strings.CutPrefix(r.URL.Path, prefix)
		if !ok {
			http.NotFound(w, r)

			return
		}

		a.handle(w, r, method)
	}))
	tb.Cleanup(a.srv.Close)

	return a
}

func (a *API) URL() string { return a.srv.URL }

func (a *API) QueueUpdates(u ...models.Update) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.updates = append(a.updates, u...)
}

func (a *API) FailNext(method string, status int, description string, retryAfter int) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.failures = append(a.failures, failure{method, status, description, retryAfter})
}

func (a *API) HoldPolls(d time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.hold = d
}

func (a *API) PollsCancelled() int { return int(a.aborted.Load()) }

func (a *API) Sent() []Sent {
	a.mu.Lock()
	defer a.mu.Unlock()

	return append([]Sent(nil), a.sent...)
}

func (a *API) Calls(method string) int {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.calls[method]
}

func (a *API) handle(w http.ResponseWriter, r *http.Request, method string) {
	a.mu.Lock()
	a.calls[method]++

	for i, f := range a.failures {
		if f.method == method {
			a.failures = append(a.failures[:i], a.failures[i+1:]...)
			a.mu.Unlock()
			writeFailure(w, f)

			return
		}
	}

	a.mu.Unlock()

	switch method {
	case "getUpdates":
		a.getUpdates(w, r)
	case "sendMessage":
		a.sendMessage(w, r)
	default:
		write(w, true)
	}
}

func (a *API) getUpdates(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, 1<<20))

	a.mu.Lock()
	queued, hold := a.updates, a.hold
	a.updates = nil
	a.mu.Unlock()

	if len(queued) > 0 {
		write(w, queued)

		return
	}

	wait := emptyPollWait
	if hold > 0 {
		wait = hold
	}

	select {
	case <-time.After(wait):
		write(w, []models.Update{})
	case <-r.Context().Done():
		a.aborted.Add(1)
	}
}

func (a *API) sendMessage(w http.ResponseWriter, r *http.Request) {
	var s Sent

	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var body struct {
			ChatID    int64  `json:"chat_id"`
			Text      string `json:"text"`
			ParseMode string `json:"parse_mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeFailure(w, failure{status: http.StatusBadRequest, description: "Bad Request: " + err.Error()})

			return
		}

		s = Sent{ChatID: body.ChatID, Text: body.Text, HasParseMode: body.ParseMode != ""}
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		_ = r.ParseMultipartForm(1 << 20) //nolint:gosec // body is capped by MaxBytesReader above
		chat, _ := strconv.ParseInt(r.FormValue("chat_id"), 10, 64)
		_, hasMode := r.Form["parse_mode"]
		if r.MultipartForm != nil {
			_, hasMode = r.MultipartForm.Value["parse_mode"]
		}

		s = Sent{ChatID: chat, Text: r.FormValue("text"), HasParseMode: hasMode}
	}

	a.mu.Lock()
	a.sent = append(a.sent, s)
	id := len(a.sent)
	a.mu.Unlock()

	write(w, models.Message{ID: id, Chat: models.Chat{ID: s.ChatID}, Text: s.Text})
}

func write[T any](w http.ResponseWriter, result T) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct { //nolint:errchkjson // generic result, test fake
		OK     bool `json:"ok"`
		Result T    `json:"result"`
	}{true, result})
}

type failureParameters struct {
	RetryAfter int `json:"retry_after"`
}

type failureBody struct {
	OK          bool               `json:"ok"`
	ErrorCode   int                `json:"error_code"`
	Description string             `json:"description"`
	Parameters  *failureParameters `json:"parameters,omitempty"`
}

func writeFailure(w http.ResponseWriter, f failure) {
	body := failureBody{ErrorCode: f.status, Description: f.description}
	if f.retryAfter > 0 {
		body.Parameters = &failureParameters{RetryAfter: f.retryAfter}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(f.status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		return
	}
}

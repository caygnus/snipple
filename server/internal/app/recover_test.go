package app_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/caygnus/snipple/server/internal/analytics"
	"github.com/caygnus/snipple/server/internal/app"
	"github.com/caygnus/snipple/server/internal/config"
)

func TestRecoverReportsPanic(t *testing.T) {
	var (
		mu   sync.Mutex
		body string
	)

	ph := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)

		mu.Lock()
		body += string(raw)
		mu.Unlock()
	}))
	defer ph.Close()

	cfg := &config.Configuration{}
	cfg.PostHog.Key = "phc_test"
	cfg.PostHog.Host = ph.URL

	an := analytics.New(cfg, nil, zap.NewNop())
	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	h := app.RequestLog(logger)(app.Recover(an, logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("db password=x") //nolint:forbidigo // the panic is the subject
	})))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", nil))

	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"code":"internal_error"`) ||
		strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("response = %d %s", rec.Code, rec.Body.String())
	}

	_ = an.Close()

	mu.Lock()
	defer mu.Unlock()

	if !strings.Contains(body, "$exception") || !strings.Contains(body, `"request_id"`) {
		t.Fatalf("PostHog got %s", body)
	}

	if logs.FilterMessage("panic_recovered").Len() != 1 ||
		logs.FilterMessage("panic_recovered").All()[0].ContextMap()["request_id"] != rec.Header().Get("X-Request-ID") {
		t.Fatal("panic_recovered log missing or without request_id")
	}
}

package analytics_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/omkar273/snipple/server/internal/analytics"
	"github.com/omkar273/snipple/server/internal/config"
	"github.com/omkar273/snipple/server/internal/types"
)

const (
	platform = "platform"
	youtube  = "youtube"
)

var errLookup = errors.New("lookup failed")

func newID(t *testing.T) uuid.UUID {
	t.Helper()

	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}

	return id
}

type sent struct {
	Event      string         `json:"event"`
	DistinctID string         `json:"distinct_id"`
	Properties map[string]any `json:"properties"`
}

type fakePostHog struct {
	*httptest.Server

	mu     sync.Mutex
	events []sent
}

func newFake(t *testing.T) *fakePostHog {
	t.Helper()

	fake := &fakePostHog{}
	fake.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Batch []sent `json:"batch"`
		}

		_ = json.NewDecoder(r.Body).Decode(&body)

		fake.mu.Lock()
		fake.events = append(fake.events, body.Batch...)
		fake.mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(fake.Close)

	return fake
}

func (f *fakePostHog) named(event string) []sent {
	f.mu.Lock()
	defer f.mu.Unlock()

	var out []sent

	for _, e := range f.events {
		if e.Event == event {
			out = append(out, e)
		}
	}

	return out
}

func cfgFor(host string) *config.Configuration {
	cfg := &config.Configuration{}
	cfg.PostHog.Key = "phc_test"
	cfg.PostHog.Host = host
	cfg.PostHog.Environment = "test"

	return cfg
}

func TestTrackDropsUnknownProps(t *testing.T) {
	fake := newFake(t)
	core, logs := observer.New(zap.InfoLevel)
	an := analytics.New(cfgFor(fake.URL), func(context.Context) (bool, error) { return false, nil }, zap.New(core))

	an.Track(types.WithUserID(t.Context(), newID(t)), "item_saved", map[string]any{platform: youtube, "source": "app", "caption": "secret words"})
	an.Track(types.WithUserID(t.Context(), newID(t)), "not_an_event", map[string]any{platform: youtube})
	_ = an.Close()

	got := fake.named("item_saved")
	if len(got) != 1 || got[0].Properties[platform] != youtube {
		t.Fatalf("want one item_saved, got %+v", got)
	}

	if _, leaked := got[0].Properties["caption"]; leaked {
		t.Fatal("caption reached PostHog")
	}

	if len(fake.named("not_an_event")) != 0 {
		t.Fatal("unknown event was sent")
	}

	if logs.FilterMessage("analytics_prop_dropped").Len() != 1 {
		t.Fatalf("want one analytics_prop_dropped log, got %d", logs.FilterMessage("analytics_prop_dropped").Len())
	}
}

func TestTrackRespectsOptOut(t *testing.T) {
	fake := newFake(t)
	a, b, c := newID(t), newID(t), newID(t)
	calls := map[uuid.UUID]int{}

	optOut := func(ctx context.Context) (bool, error) {
		id := types.UserID(ctx)

		calls[id]++

		switch id {
		case a:
			return true, nil
		case c:
			return false, errLookup
		default:
			return false, nil
		}
	}

	an := analytics.New(cfgFor(fake.URL), optOut, zap.NewNop())
	for _, id := range []uuid.UUID{a, a, b, c} {
		an.Track(types.WithUserID(t.Context(), id), "quota_refused", map[string]any{"kind": "saves"})
	}

	_ = an.Close()

	got := fake.named("quota_refused")
	if len(got) != 1 || got[0].DistinctID != b.String() {
		t.Fatalf("only B's event should arrive, got %+v", got)
	}

	if calls[a] != 1 {
		t.Fatalf("A's answer should be cached, lookups = %d", calls[a])
	}
}

func TestFlagDefaultWhenUnreachable(t *testing.T) {
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()

	cfg := cfgFor(dead.URL)
	cfg.PostHog.PersonalAPIKey = "phx_test"
	an := analytics.New(cfg, nil, zap.NewNop())

	defer func() { _ = an.Close() }()

	if !an.FlagBool(types.WithUserID(t.Context(), newID(t)), "x", true) || an.FlagBool(types.WithUserID(t.Context(), newID(t)), "x", false) {
		t.Fatal("flag must return the coded default")
	}

	if an.FlagString(types.WithUserID(t.Context(), newID(t)), "x", "hybrid") != "hybrid" {
		t.Fatal("string flag must return the coded default")
	}
}

func TestOffWhenNoKey(t *testing.T) {
	fake := newFake(t)
	cfg := cfgFor(fake.URL)
	cfg.PostHog.Key = ""

	an := analytics.New(cfg, nil, zap.NewNop())
	an.Track(types.WithUserID(t.Context(), newID(t)), "item_saved", map[string]any{platform: youtube})
	an.CaptureError(t.Context(), errLookup, nil)
	_ = an.Close()

	if len(fake.events) != 0 {
		t.Fatalf("no key, no events: %+v", fake.events)
	}
}

func TestNopIsSafe(t *testing.T) {
	for _, an := range []*analytics.Client{analytics.Nop(), nil} {
		an.Track(types.WithUserID(t.Context(), newID(t)), "item_saved", map[string]any{platform: "x"})
		an.CaptureError(t.Context(), errLookup, map[string]string{"request_id": "r"})

		if !an.FlagBool(types.WithUserID(t.Context(), newID(t)), "k", true) || an.FlagString(types.WithUserID(t.Context(), newID(t)), "k", "d") != "d" {
			t.Fatal("flags must return the default")
		}

		if err := an.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

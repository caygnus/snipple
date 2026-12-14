package pipeline

import (
	"os"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const liveGateway = "https://ai-gateway.vercel.sh"

func TestLiveHindiMarathi(t *testing.T) {
	key := os.Getenv("AI_GATEWAY_API_KEY")
	if os.Getenv("SNIPPLE_LIVE_AI") != "1" || key == "" {
		t.Skip("set SNIPPLE_LIVE_AI=1 and AI_GATEWAY_API_KEY to run against the real Gateway")
	}

	frame := readTestdata(t, "frame-devanagari.jpg")
	l := newLane(t, liveGateway, key)

	for _, c := range []struct{ file, language string }{{"hi-10s.m4a", "hi"}, {"mr-10s.m4a", "mr"}} {
		t.Run(c.language, func(t *testing.T) {
			itemID := l.upload(t, readTestdata(t, c.file), frame)

			l.playLane2(t, itemID)
			l.process(t, itemID)

			got := l.row(t, itemID)
			assert.Equal(t, "ready", got.Status)
			assert.Equal(t, c.language, got.Language)
			assert.NotEmpty(t, got.Summary)
			assert.True(t, hasDevanagari(got.SummaryOriginal), "summary_original %q has no Devanagari", got.SummaryOriginal)
			assert.NotEmpty(t, got.Title)

			assert.Contains(t, lo.Slice(l.find(t, got.Title, "hybrid"), 0, topThree), itemID)
		})
	}

	for _, e := range l.logs.FilterMessage("ai_call").All() {
		t.Logf("ai_call purpose=%v model=%v cost_usd_micros=%v", e.ContextMap()["purpose"], e.ContextMap()["model"], e.ContextMap()["cost_usd_micros"])
	}
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()

	raw, err := os.ReadFile("testdata/" + name) //nolint:gosec // a fixed test file name
	if os.IsNotExist(err) {
		t.Skipf("testdata/%s is recorded by the team member who holds the Gateway key", name)
	}

	require.NoError(t, err)

	return raw
}

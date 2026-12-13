package app_test

import (
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/caygnus/snipple/server/internal/app"
)

func TestHealth(t *testing.T) {
	_, api := humatest.New(t)
	app.Health(api)

	resp := api.Get("/healthz")
	if resp.Code != 200 {
		t.Fatalf("status = %d", resp.Code)
	}

	var body struct {
		OK bool `json:"ok"`
	}

	if err := jsonDecode(resp.Body.Bytes(), &body); err != nil || !body.OK {
		t.Fatalf("body = %s", resp.Body.String())
	}
}

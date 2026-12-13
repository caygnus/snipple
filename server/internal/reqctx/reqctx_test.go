package reqctx_test

import (
	"testing"

	"github.com/caygnus/snipple/server/internal/reqctx"
)

func TestWithAndFrom(t *testing.T) {
	if reqctx.From(t.Context()) != nil {
		t.Fatal("From on a bare context must be nil")
	}

	ctx, info := reqctx.With(t.Context(), "r-1")
	info.UserID = "u-1"

	got := reqctx.From(ctx)
	if got != info || got.RequestID != "r-1" || got.UserID != "u-1" {
		t.Fatalf("got %+v", got)
	}
}

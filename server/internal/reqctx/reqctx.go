// Package reqctx carries per-request facts that middleware fills in at different depths.
package reqctx

import "context"

// Info is one request's identity. It is a pointer in the context so a middleware
// deeper in the chain (auth sets UserID) writes what the outer logger reads later.
type Info struct {
	RequestID string
	UserID    string
}

type key struct{}

// With returns ctx carrying a new Info for requestID, and that Info.
func With(ctx context.Context, requestID string) (context.Context, *Info) {
	info := &Info{RequestID: requestID}

	return context.WithValue(ctx, key{}, info), info
}

// From returns the request's Info, or nil when ctx has none.
func From(ctx context.Context) *Info {
	info, _ := ctx.Value(key{}).(*Info)

	return info
}

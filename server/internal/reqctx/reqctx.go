package reqctx

import "context"

type Info struct {
	RequestID string
	UserID    string
}

type key struct{}

func With(ctx context.Context, requestID string) (context.Context, *Info) {
	info := &Info{RequestID: requestID}

	return context.WithValue(ctx, key{}, info), info
}

func From(ctx context.Context) *Info {
	info, _ := ctx.Value(key{}).(*Info)

	return info
}

package types //nolint:revive,nolintlint // the package name Flexprice uses for shared values; whichever file the linter lists first carries the report

import (
	"context"

	"github.com/google/uuid"
)

type RequestInfo struct {
	RequestID string
	UserID    string
}

type requestInfoKey struct{}

func WithRequestInfo(ctx context.Context, requestID string) (context.Context, *RequestInfo) {
	info := &RequestInfo{RequestID: requestID}

	return context.WithValue(ctx, requestInfoKey{}, info), info
}

func RequestInfoFrom(ctx context.Context) *RequestInfo {
	info, _ := ctx.Value(requestInfoKey{}).(*RequestInfo)

	return info
}

type userIDKey struct{}

func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

func UserID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userIDKey{}).(uuid.UUID)

	return id
}

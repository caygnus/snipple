package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/zap"

	ierr "github.com/caygnus/snipple/server/internal/errors"
	"github.com/caygnus/snipple/server/internal/reqctx"
)

const bearerScheme = "bearer"

// bearerToken is the token of an "Authorization: Bearer <token>" header.
func bearerToken(header string) string {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return ""
	}

	return strings.TrimSpace(token)
}

// authenticate verifies the header and returns ctx carrying the user, or the error to answer with.
func (v *Verifier) authenticate(ctx context.Context, header string, kind Kind) (context.Context, error) {
	userID, clientID, err := v.verify(ctx, bearerToken(header), kind)
	if err != nil {
		return ctx, err
	}

	if info := reqctx.From(ctx); info != nil {
		info.UserID = userID.String()
	}

	ctx = WithUserID(ctx, userID)

	return context.WithValue(ctx, clientKey{}, clientID), nil
}

// HumaMiddleware authenticates operations whose Security names bearer.
func HumaMiddleware(_ huma.API, v *Verifier) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !needsBearer(ctx.Operation()) {
			next(ctx)

			return
		}

		authed, err := v.authenticate(ctx.Context(), ctx.Header("Authorization"), KindApp)
		if err != nil {
			v.logFailure(err)

			resp := ierr.Respond(err)
			ctx.SetHeader("Content-Type", "application/json")
			ctx.SetStatus(resp.Status)
			_ = json.NewEncoder(ctx.BodyWriter()).Encode(resp) //nolint:errchkjson // the response has plain fields

			return
		}

		next(huma.WithContext(ctx, authed))
	}
}

func needsBearer(op *huma.Operation) bool {
	if op == nil {
		return false
	}

	for _, req := range op.Security {
		if _, ok := req[bearerScheme]; ok {
			return true
		}
	}

	return false
}

// HTTPMiddleware authenticates a raw route; a 401 on an MCP route points at the resource metadata.
func (v *Verifier) HTTPMiddleware(kind Kind, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authed, err := v.authenticate(r.Context(), r.Header.Get("Authorization"), kind)
		if err != nil {
			v.logFailure(err)

			resp := ierr.Respond(err)
			w.Header().Set("Content-Type", "application/json")

			if kind == KindMCP && resp.Status == http.StatusUnauthorized {
				w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+v.publicURL+`/.well-known/oauth-protected-resource"`)
			}

			w.WriteHeader(resp.Status)
			_ = json.NewEncoder(w).Encode(resp) //nolint:errchkjson // the response has plain fields

			return
		}

		next.ServeHTTP(w, r.WithContext(authed))
	})
}

// logFailure logs a server-side failure; a bad token is routine and stays quiet.
func (v *Verifier) logFailure(err error) {
	if ierr.Respond(err).Status >= http.StatusInternalServerError {
		v.logger.Error("auth_failed", zap.String("error", ierr.CodeOf(err).String()))
	}
}

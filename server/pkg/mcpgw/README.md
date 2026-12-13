# pkg/mcpgw

An OAuth-protected MCP server as a block. It checks the caller's bearer token, then serves a fresh MCP server bound to that caller. It imports only the stdlib, the go-sdk and `pkg/authjwt`: no Snipple types, no logging (it returns statuses; the caller logs).

## Config

| Field | Meaning |
| --- | --- |
| `ResourceURL` | The protected resource, e.g. `https://host/mcp`. Its origin builds the `resource_metadata` URL in every 401. |
| `AuthorizationServers` | Issuer URLs published in the metadata. |
| `ResourceName` | Human name published in the metadata. |
| `ServerName`, `ServerVersion` | The MCP server's implementation info. |
| `Audience` | Optional. When set, `Claims.Audience` must contain it. |
| `Accept` | Optional extra check after `Verify`; an error rejects the token. |
| `ExtraTokens` | Optional `TokenChecker`, tried first. `ok` uses its claims as they are; an error is a 401 and never falls through; `ok = false` with no error falls through to `Verify`. |

`New(cfg, verifier, tools)` returns a `*Gateway`. Mount `Handler()` at the resource path (all methods) and `MetadataHandler()` at `/.well-known/oauth-protected-resource` and `/.well-known/oauth-protected-resource/<resource path>`. `Module()` provides `New`; the caller supplies `Config`, `Tools` and the `authjwt.Config` that `authjwt.Module()` turns into the verifier.

## Tools

```go
type Tools interface {
	Register(s *mcp.Server, caller authjwt.Claims)
}
```

`Register` runs on every request, on a new server, with the claims of that request's token. Tools close over `caller`.

## Example

```go
type echo struct{}

func (echo) Register(s *mcp.Server, caller authjwt.Claims) {
	mcp.AddTool(s, &mcp.Tool{Name: "whoami", Description: "Returns the caller's subject"},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: caller.Subject}}}, nil, nil
		})
}

gw := mcpgw.New(mcpgw.Config{
	ResourceURL:          "https://host/mcp",
	AuthorizationServers: []string{"https://host/auth/v1"},
	ResourceName:         "Example",
	ServerName:           "example",
	ServerVersion:        "1.0.0",
}, verifier, echo{})

mux.Handle("/mcp", gw.Handler())
mux.Handle("/.well-known/oauth-protected-resource", gw.MetadataHandler())
```

## Security notes

- **Stateless sessions.** Each request builds its own server from its own token, so a session id can never carry one caller into another caller's request. GET answers 405, which the MCP spec allows.
- **`client_id` required.** Only OAuth-client tokens reach tools; app session tokens carry no `client_id` and get a 401. Tokens from `ExtraTokens` are exempt: the checker vouches for them.
- Every 401 carries `WWW-Authenticate: Bearer resource_metadata="..."` and the body `{"error":"invalid_token"}`, never the reason.

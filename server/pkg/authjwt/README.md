# pkg/authjwt

Checks a JWT against a JWKS: signature, `exp`, `iss` and audience. It imports no Snipple code and no other block.

- `authjwt.New(ctx, Config{Issuer, JWKSURL, Audiences, Refresh})` starts fetching the key set and refreshes it until `ctx` ends.
- `(*Verifier).Ready(ctx)` waits for the first fetch. Call it before serving: until then every token is refused.
- `(*Verifier).Verify(ctx, token)` returns `Claims` (subject, role, email, `client_id`, expiry, all claims in `Raw`) or an error wrapping `ErrInvalid`.
- `authjwt.Module()` provides `*Verifier` from a `Config` the host supplies.

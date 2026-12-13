---
id: L7-02b
title: "`pkg/payments` Dodo API calls, fake server and module"
lane: lane-7-billing
size_h: 1.5
waits_for: [L7-02a]
blocks: [L7-03]
features: []
split_from: L7-02
---

# L7-02b: `pkg/payments` Dodo API calls, fake server and module

## Why

Users upgrade through Dodo's hosted checkout and manage the plan in Dodo's portal. This part makes the Dodo client do those calls, gives every billing test a fake Dodo API to run against, and wires the block into fx.

## What it must do

- Implement on `*Dodo`:
  - `CreateCustomer` → `Customers.New({email, name})`, returns `customer_id`.
  - `Checkout` → `CheckoutSessions.New` with one product (quantity 1), the existing customer when `CustomerID` is set (no `customer` key when empty), `Metadata`, `ReturnURL`; returns `checkout_url`.
  - `Portal` → `Customers.CustomerPortal.New`, returns `.Link`.
  - `Subscription` → `Subscriptions.Get`; `next_billing_date` → `PeriodEnd`, `cancel_at_next_billing_date` → `CancelAtPeriodEnd`; a 404 → `ErrNotFound`.
  - `CancelAtPeriodEnd` → `Subscriptions.Update` with only `cancel_at_next_billing_date: true`: no `status`, no `cancel_reason` (D16).
- The client ignores `DODO_PAYMENTS_BASE_URL` from the environment when `BaseURL` is set.
- `dodotest.NewServer(t)`: an `httptest.Server` serving `GET`/`PATCH /subscriptions/{id}`, `POST /customers` (`cus_test_1`, `cus_test_2`, …), `POST /checkouts` (`https://test.checkout/s_1`), `POST /customers/{id}/customer-portal/session` (`https://test.portal/p_1`), with `SetSubscription`, `Calls`, `Bodies` and `Fail`:
  - `GET` serves the queued states in order, then repeats the last; an unknown id → 404; `PATCH` does not change what `GET` serves.
  - `Fail(method, prefix, status, times)` counts HTTP attempts, and the SDK's one retry is an attempt, so `Fail(…, 2)` fails one provider call; `Calls`/`Bodies` include failed attempts.
- Tests: `TestSubscriptionMapsFields`, `TestSubscriptionNotFound`, `TestCreateCustomerAndCheckout`, `TestCheckoutWithoutCustomer`, `TestPortal`, `TestCancelAtPeriodEnd`, `TestNewDodoIgnoresSDKEnv`, `TestFakeServesLastStateAndFailsAttempts`.
- `Module` provides `NewDodo` as `Provider`.
- README: what the block does, `Provider`, `Config`, the Dodo notes (explicit base URL, signature scheme, `CreateCustomer` before checkout), how to add a provider, testing with `dodotest`.
- Never log keys, signatures, emails or checkout/portal URLs.

## Gives

- `*Dodo` methods `CreateCustomer`, `Checkout`, `Portal`, `Subscription`, `CancelAtPeriodEnd`, so `*Dodo` satisfies `payments.Provider`.
- `func Module() fx.Option { return fx.Module("payments", fx.Provide(fx.Annotate(NewDodo, fx.As(new(Provider))))) }`.
- `dodotest`: `NewServer(t) *Server`, `SetSubscription(id string, states ...payments.Subscription)`, `Calls(method, pathPrefix) int`, `Bodies(method, pathPrefix) [][]byte`, `Fail(method, pathPrefix string, status int, times int)`.
- `server/pkg/payments/README.md`.

## Uses

- `Config`, `Subscription`, `CheckoutRequest`, `ErrNotFound`, `Provider`, `NewDodo` from L7-02a.
- The `pkg/payments` `internal/app/services.go` and README skeletons from A-07.

## Out of scope

- Webhook verification and the `Sign`/`Event` helpers: L7-02a.
- When to call checkout, portal or cancel: L7-04, L7-08. Mapping Dodo config keys: L7-03.

## Done when

`cd server && go test ./pkg/payments/... -count=1 && golangci-lint run ./pkg/payments/...` → `ok` and no lint output.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": Dodo client, block rules)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Blocks and layers" (Payments row), "Billing and quotas", "Account deletion"; decisions 19, 33, 41.
- docs/plans/README.md: D16.

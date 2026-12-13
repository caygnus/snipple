---
id: L7-04
title: "Checkout and portal"
lane: lane-7-billing
size_h: 1.5
waits_for: [L7-01, L7-03]
blocks: [L7-09]
features: []
---

# L7-04: Checkout and portal

## Why

A free user needs a way to pay, and a paying user needs a way to manage or cancel. This ticket serves the two endpoints that hand back Dodo's hosted checkout and customer portal links.

## What it must do

- `POST /v1/billing/checkout` (`createCheckoutSession`):
  1. `BILLING=off` → 404 `billing_disabled`. `billing.upgrade_enabled == false` → 409 `upgrade_unavailable` and no Dodo call (D34).
  2. Read the user with `GetBillingUser` (`WithUser`).
  3. Already `plan = 'paid'` and `subscription_status = 'active'` → return the portal URL instead (no second subscription).
  4. `ensureCustomer`: use the stored `dodo_customer_id`; else, if the user has an email, call `CreateCustomer(email, local part of email)` outside a transaction, then `SetCustomerIfNull`, and use the stored id if another request won; with no email, skip it (the webhook links the customer through `metadata.user_id`).
  5. `Checkout` with `billing.dodo.product_id`, the customer, `ReturnURL` `<WEB_APP_URL>/settings?billing=return`, metadata `{"user_id": <uuid>}` → `{url}`.
- `POST /v1/billing/portal` (`createPortalSession`): off → 404 `billing_disabled`; no customer → 409 `no_customer`; else the portal `{url}`.
- A provider error → 500 with a generic body, logged `billing_provider_failed` with `op`. Never log the URLs.
- Add `newHandlers(s, rc)` returned from `provideHandlers` (`internal/app/services.go`), setting `CreateCheckoutSession` and `CreatePortalSession`.
- Tests: `TestCheckoutCreatesCustomerOnce`, `TestCheckoutPaidUserGetsPortal`, `TestCheckoutUpgradeDisabled`, `TestPortalNoCustomer`, `TestBillingOffEndpoints404`, `TestIsolationCheckoutUsesOwnCustomer`, `TestCheckoutProviderDown`.

## Gives

- `func newHandlers(s *Service, rc *river.Client[pgx.Tx]) api.Handlers` returned from `provideHandlers` (L7-05a adds `DodoWebhook` to it).
- `(s *Service) createCheckoutSession`, `(s *Service) createPortalSession`, `(s *Service) ensureCustomer(ctx, userID, u dbgen.GetBillingUserRow) (string, error)`.

## Uses

- `GetBillingUser`, `SetCustomerIfNull` from L7-01.
- `Service`, `newServiceForTest` from L7-03; `payments.Provider` (`CreateCustomer`, `Checkout`, `Portal`) from L7-02b; `dodotest` from L7-02a/L7-02b.
- `dto.CreateCheckoutSessionInput/Output`, `dto.CreatePortalSessionInput/Output`, `ierr.New` from A-03; `auth.UserID(ctx)` from A-06; `billing.upgrade_enabled`, `cfg.WebAppURL()` from A-02.

## Out of scope

- The webhook that turns a paid checkout into `plan='paid'`: L7-05a.
- The web billing screen and its "Paid plan coming soon" copy: Lane 4b.

## Done when

`cd server && go test ./internal/service/billing/ -run 'Checkout|Portal|BillingOffEndpoints' -count=1` → `ok`.

## Read first

- Lane overview: [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints": `BILLING`, `BILLING_UPGRADE_ENABLED`, checkout)
- Plan: [plan.md](plan.md)
- docs/architecture.md: "Billing and quotas", "Tenant isolation (applies to every component)", "Logging"; decisions 19, 41.
- docs/plans/README.md: D34.

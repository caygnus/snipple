# L7-04: Checkout and portal Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Checkout and portal

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-04: Checkout and portal

Depends on: L7-01, L7-03 · Blocks: L7-09 · Parallel with: L7-05a, L7-05b, L7-06 · Size: 1.5 h · Features: billing

**Files**
- Create: `server/internal/service/billing/checkout.go`, `server/internal/service/billing/checkout_test.go`
- Modify: `server/internal/app/services.go`. Add `newHandlers(s *Service, rc *river.Client[pgx.Tx]) api.Handlers` returned from `provideHandlers` (`internal/app/services.go`), setting `CreateCheckoutSession` and `CreatePortalSession`.

**Interfaces**
- Consumes: `auth.UserID(ctx)`, `dto.CreateCheckoutSessionInput/Output`, `dto.CreatePortalSessionInput/Output`, `ierr.New`, `payments.Provider`.
- Produces: `func (s *Service) createCheckoutSession(ctx context.Context, _ *dto.CreateCheckoutSessionInput) (*dto.CreateCheckoutSessionOutput, error)`, `func (s *Service) createPortalSession(ctx context.Context, _ *dto.CreatePortalSessionInput) (*dto.CreatePortalSessionOutput, error)`, `func (s *Service) ensureCustomer(ctx context.Context, userID uuid.UUID, u dbgen.GetBillingUserRow) (string, error)`.

Behaviour:
- **Checkout:**
  1. Off → 404 `billing_disabled`. `billing.upgrade_enabled == false` → 409 `upgrade_unavailable` (D34).
  2. `GetBillingUser` (`WithUser`).
  3. If `plan = 'paid'` and `subscription_status = 'active'`, return the **portal** URL instead. This avoids a second subscription without a contract change.
  4. `ensureCustomer`:
     - use the stored `dodo_customer_id`;
     - else, if `email` is set, call `pay.CreateCustomer(email, local part of email)` outside a transaction, then `SetCustomerIfNull`; if another request won the race, use the stored id (the orphan Dodo customer is harmless and never reaches a checkout);
     - else (no email) skip it: checkout collects the email, and the webhook links the customer through `metadata.user_id`.
  5. `pay.Checkout({ProductID: billing.dodo.product_id, CustomerID, ReturnURL, Metadata: {"user_id": <uuid>}})` → `{url}`.
- **Portal:** off → 404 `billing_disabled`; no `dodo_customer_id` → 409 `no_customer`; otherwise `pay.Portal(customerID, ReturnURL)` → `{url}`.
- **Provider error:** returned (500, generic body) and logged `billing_provider_failed` with `op`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) (`checkout_test.go`, `dodotest`, handler methods called with `auth.WithUserID`):
  - `TestCheckoutCreatesCustomerOnce`: two sequential calls → `POST /customers` count 1; `users.dodo_customer_id = "cus_test_1"`; both URLs `https://test.checkout/s_1`; the checkout body has `metadata.user_id == user.ID.String()`.
  - `TestCheckoutPaidUserGetsPortal`: user `plan='paid', subscription_status='active', dodo_customer_id='cus_X'` → the portal URL; `POST /checkouts` count 0.
  - `TestCheckoutUpgradeDisabled` (D34): `BILLING_UPGRADE_ENABLED=false` → 409 `upgrade_unavailable`; no request reaches the fake.
  - `TestPortalNoCustomer` → 409 `no_customer`.
  - `TestBillingOffEndpoints404`: `humatest` API with `api.Register(api, newHandlers(s, nil))` and `BILLING=off` → `POST /v1/billing/checkout` and `POST /v1/billing/portal` → 404, body `code == "billing_disabled"`.
  - `TestIsolationCheckoutUsesOwnCustomer`: A has `cus_A`; B's checkout creates `cus_test_1` and never sends `cus_A`.
  - `TestCheckoutProviderDown`: `Fail("POST", "/customers", 503, 2)` → error; no customer id stored.
- [ ] Step 2: `cd server && go test ./internal/service/billing/ -run 'Checkout|Portal|BillingOffEndpoints' -count=1` → FAIL.
- [ ] Step 3: implement.
- [ ] Step 4: run → PASS.

**Done when:** `cd server && go test ./internal/service/billing/ -run 'Checkout|Portal|BillingOffEndpoints' -count=1` → `ok`.

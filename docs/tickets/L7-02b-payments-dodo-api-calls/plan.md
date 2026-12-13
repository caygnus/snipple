# L7-02b: `pkg/payments` Dodo API calls, fake server and module Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the Dodo API methods of `Provider`, the `dodotest` fake Dodo API, the fx `Module` and the block README.

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-02b: `pkg/payments` Dodo API calls, fake server and module

Split from L7-02. Depends on: L7-02a · Blocks: L7-03 · Parallel with: L7-01 · Size: 1.5 h · Features: billing

**Files**
- Modify: `server/pkg/payments/dodo.go`, `server/pkg/payments/dodo_test.go`, `server/pkg/payments/dodotest/server.go` (fake Dodo API), all created in L7-02a
- Modify: `server/pkg/payments/module.go`, `server/pkg/payments/README.md` (Phase A skeletons)

**Interfaces**
- Consumes (L7-02a): `Config`, `Status`, `Subscription`, `CheckoutRequest`, `ErrNotFound`, `Provider`, `NewDodo`.
- Produces: the `*Dodo` methods `CreateCustomer`, `Checkout`, `Portal`, `Subscription`, `CancelAtPeriodEnd` (signatures in the `Provider` interface, L7-02a), so `*Dodo` satisfies `Provider`, and:

```go
func Module() fx.Option { return fx.Module("payments", fx.Provide(fx.Annotate(NewDodo, fx.As(new(Provider))))) }
```

The domain must store the customer id **before** checkout: with two concurrent checkouts, the losing customer must never reach a checkout, or its webhooks would fail the customer guard in L7-05a.

Dodo mapping in `dodo.go`:

| Method | SDK call | Mapping |
|---|---|---|
| `CreateCustomer` | `Customers.New({email, name})` | returns `customer_id` |
| `Checkout` | `CheckoutSessions.New` with `ProductCart [{product_id, quantity: 1}]`, `Customer: AttachExistingCustomerParam{CustomerID}` when non-empty, `Metadata`, `ReturnURL` | returns `checkout_url` |
| `Portal` | `Customers.CustomerPortal.New(ctx, customerID, {ReturnURL})` | returns `.Link` |
| `Subscription` | `Subscriptions.Get` | `next_billing_date` → `PeriodEnd`, `cancel_at_next_billing_date` → `CancelAtPeriodEnd`; `*dodopayments.Error` with `StatusCode == 404` → `ErrNotFound` |
| `CancelAtPeriodEnd` | `Subscriptions.Update(id, {CancelAtNextBillingDate: true})`, nothing else (no `status`, no `cancel_reason`) | — |

`dodotest` (this part; L7-02a made `WebhookKey`, `Sign` and `Event`):
- `NewServer(t) *Server`, an `httptest.Server` with these routes:
  - `GET /subscriptions/{id}`: serves a per-id queue of states set by `SetSubscription(id string, states ...payments.Subscription)` (as Dodo JSON: `subscription_id`, `customer.customer_id`, `status`, `next_billing_date`, `cancel_at_next_billing_date`, `metadata`). Each `GET` takes the next state; once one is left, the last state repeats forever. An id never set → 404.
  - `PATCH /subscriptions/{id}`: records the body and answers the current state; it does **not** change what `GET` serves (a test that wants the new state queues it with `SetSubscription`). An id never set → 404.
  - `POST /customers` (ids `cus_test_1`, `cus_test_2`, …), `POST /checkouts` (`https://test.checkout/s_1`), `POST /customers/{id}/customer-portal/session` (`https://test.portal/p_1`).
- Inspection and fault hooks: `Calls(method, pathPrefix) int`, `Bodies(method, pathPrefix) [][]byte`, `Fail(method, pathPrefix string, status int, times int)`.
  - `Fail` answers `status` to the next `times` matching HTTP **attempts**. The SDK retries a 5xx once (`MaxRetries 1`), so one provider call is 2 attempts and `Fail(…, 2)` fails exactly one provider call.
  - `Calls` and `Bodies` count every attempt, failed ones included.
- `dodotest` imports `payments` and the stdlib only.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `dodo_test.go`. None need a database.
  - `TestSubscriptionMapsFields`: status `on_hold`, `next_billing_date 2027-02-15T00:00:00Z`, `cancel_at_next_billing_date true` → mapped exactly.
  - `TestSubscriptionNotFound`: 404 → `ErrNotFound`.
  - `TestCreateCustomerAndCheckout`: the request bodies have `email`, then `product_cart[0].product_id == "pdt_test"`, `customer.customer_id == "cus_test_1"`, `metadata.user_id == "u1"`, `return_url`.
  - `TestCheckoutWithoutCustomer`: empty `CustomerID` → no `customer` key in the body.
  - `TestPortal`: URL `https://test.portal/p_1`, `return_url` sent.
  - `TestCancelAtPeriodEnd`: the PATCH body has `"cancel_at_next_billing_date":true` and no `"status"` or `"cancel_reason"` key.
  - `TestFakeServesLastStateAndFailsAttempts`: `SetSubscription("sub_1", onHold, active)` → three `Subscription("sub_1")` calls return `on_hold`, `active`, `active`; `Subscription("sub_x")` → `ErrNotFound`; after `Fail("GET", "/subscriptions", 500, 2)` one call returns an error and `Calls("GET", "/subscriptions")` grew by 2, and the next call succeeds.
  - `TestNewDodoIgnoresSDKEnv`: `t.Setenv("DODO_PAYMENTS_BASE_URL", "http://127.0.0.1:1")`, `BaseURL` = the fake → the call reaches the fake.
- [ ] Step 2: `cd server && go test ./pkg/payments/... -count=1` → FAIL.
- [ ] Step 3: implement the five API methods in `dodo.go`, the `dodotest` server, and `internal/app/services.go`. Write the README with: what the block does, the `Provider` interface, `Config`, the Dodo notes above (explicit base URL, signature scheme, `CreateCustomer` before checkout), how to add another provider (implement `Provider`, reuse the `dodotest` test list as the conformance list), and testing with `dodotest`.
- [ ] Step 4: run → PASS; `golangci-lint run ./pkg/payments/...` → no depguard findings.

**Done when:** `cd server && go test ./pkg/payments/... -count=1 && golangci-lint run ./pkg/payments/...` → `ok` and no lint output.

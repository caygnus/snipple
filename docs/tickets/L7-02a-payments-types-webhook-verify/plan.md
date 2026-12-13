# L7-02a: `pkg/payments` types and webhook verification Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `pkg/payments` types, `NewDodo` and `VerifyWebhook`, with the `dodotest` signing and event helpers.

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md) ("Global Constraints" apply to this ticket).

---

### L7-02a: `pkg/payments` types and webhook verification

Split from L7-02. Depends on: A-GATE · Blocks: L7-02b, L7-03 · Parallel with: L7-01 · Size: 1.5 h · Features: billing

**Files**
- Create:
  - `server/pkg/payments/payments.go` (types, `Provider`, errors)
  - `server/pkg/payments/dodo.go` (`NewDodo`, `VerifyWebhook`)
  - `server/pkg/payments/dodo_test.go`
  - `server/pkg/payments/dodotest/server.go` (`WebhookKey`, `Sign`, event builder; L7-02b adds the fake Dodo API)
  - `server/pkg/payments/dodotest/testdata/events/*.json`

**Interfaces** (Produces; nothing snipple-specific):

```go
package payments

type Config struct {
    APIKey, WebhookKey string
    Environment        string        // "test_mode" | "live_mode"
    BaseURL            string        // tests only; overrides Environment
    Timeout            time.Duration // 0 = 10s
}
type Status string // StatusActive "active", StatusOnHold "on_hold", StatusCancelled, StatusFailed,
                   // StatusExpired, StatusPending, StatusPaused, StatusPastDue (Dodo's strings in v1)
type Subscription struct {
    ID, CustomerID    string
    Status            Status
    PeriodEnd         time.Time // Dodo next_billing_date
    CancelAtPeriodEnd bool      // Dodo cancel_at_next_billing_date
    Metadata          map[string]string
}
type CheckoutRequest struct{ ProductID, CustomerID, ReturnURL string; Metadata map[string]string }
type EventKind string // KindSubscription "subscription" | KindPaymentFailed "payment_failed" | KindOther "other"
type Event struct {
    ID, Type        string // webhook-id header; provider's raw type, e.g. "subscription.active"
    Kind            EventKind
    SubscriptionIDs []string
    CustomerID      string
    Metadata        map[string]string
}
var ErrInvalidSignature = errors.New("payments: invalid webhook signature")
var ErrNotFound = errors.New("payments: not found")

type Provider interface {
    CreateCustomer(ctx context.Context, email, name string) (customerID string, err error)
    Checkout(ctx context.Context, r CheckoutRequest) (url string, err error)
    Portal(ctx context.Context, customerID, returnURL string) (url string, err error)
    Subscription(ctx context.Context, id string) (Subscription, error) // ErrNotFound on 404
    CancelAtPeriodEnd(ctx context.Context, subscriptionID string) error
    VerifyWebhook(body []byte, h http.Header) (Event, error) // ErrInvalidSignature on any verify failure
}
func NewDodo(cfg Config) (*Dodo, error) // error only for an unknown Environment
```

Dodo mapping in `dodo.go`:

| Method | SDK call | Mapping |
|---|---|---|
| `VerifyWebhook` | none: `standardwebhooks.NewWebhook(cfg.WebhookKey)` then `.Verify(body, h)` | see below |

`VerifyWebhook` details:
- Verify with the standard-webhooks Go lib (`github.com/standard-webhooks/standard-webhooks/libraries` v1.4.2, package `standardwebhooks`; the SDK already depends on it, so it becomes a direct dependency at the same version). `NewWebhook` strips `whsec_` and base64-decodes the key; `Verify` checks the HMAC and the 5-minute window. An error from either → wrapped in `ErrInvalidSignature`.
- Do not use the SDK's `Webhooks.Unwrap`: it verifies **and** unmarshals into the SDK union, so a validly signed body the SDK can't parse would become a 400 that Dodo retries until it disables the endpoint (Review Focus 1).
- After verification, decode with `encoding/json` in two steps: first the envelope (JSON `type` → `Type string`, `data` → `Data json.RawMessage`), then `Data` into a struct with `subscription_id` (string), `subscription_ids` ([]string), `customer.customer_id` (string) and `metadata` (map[string]string).
- A decode failure after a good signature is not an error: return `Event{ID, Type (whatever decoded, else ""), Kind: KindOther}`, nil. The domain records it and answers 200.
- `Kind`: a `subscription.*` type → `KindSubscription` with `[data.subscription_id]`; `payment.failed` → `KindPaymentFailed` with `data.subscription_ids` (the SDK `Payment` has no `subscription_id`); anything else → `KindOther`.
- `ID` comes from the `webhook-id` header.

Events the domain acts on (names checked against the SDK v1.129.0 `WebhookEventType` constants in `webhookevent.go`; all eight in the architecture exist there):
- `subscription.active`, `subscription.renewed`, `subscription.updated`, `subscription.on_hold`, `subscription.cancelled`, `subscription.failed`, `subscription.expired`, `payment.failed`.
- Because every `subscription.*` event takes the same re-fetch path, `past_due`, `paused`, `unpaused` and `plan_changed` are covered too.

`dodotest` (this part; L7-02b adds `NewServer` and its routes):
- `const WebhookKey = "whsec_" + <base64 of 32 fixed bytes>`.
- `Sign(key, id string, ts time.Time, body []byte) http.Header`: stdlib `crypto/hmac` + `crypto/sha256`, independent of the SDK.
- `Event(typ, subscriptionID, customerID string, metadata map[string]string) []byte`: reads `testdata/events/<typ>.json`, unmarshals it into `map[string]any`, sets `data.subscription_id = subscriptionID` (a `subscription.*` type) or `data.subscription_ids = [subscriptionID]` (`payment.failed`), `data.customer.customer_id = customerID` and `data.metadata = metadata`, and marshals it again. The fixtures hold no placeholders. A type with no fixture → `panic` (use `EventRaw`).
- `EventRaw(typ string, data any) []byte`: marshals `{"business_id":"bus_test","type":typ,"timestamp":"2027-01-15T00:00:00Z","data":data}`. Use it for unknown types (`subscription.brand_new_event`, `brand.new`), for `payment.failed` with a chosen `subscription_ids` list (`["sub_1","sub_2"]` or `[]`), and for a body whose `data` is not an object.
- `dodotest` imports `payments` and the stdlib only.

Fixtures (the eight handled types):
- If Phase A captured one Dodo test event per type (architecture: "a test event for each is sent in Phase A"), copy them.
- Otherwise hand-write them from the SDK v1.129.0 shapes in `webhookevent.go`: top level `business_id`, `type`, `timestamp`, `data`; `data` has `subscription_id`, `status`, `next_billing_date`, `customer.{customer_id, email, name}`, `metadata` (for `payment.failed`: `payment_id`, `subscription_ids`, `customer`, `metadata`). No Dodo account is needed. List them as synthetic in the README's testing section (L7-02b writes it). When the owner runs Runbook part 1 (L7-09 Step 3) and shares the signed sample bodies, those replace the synthetic files.
- Customer email and name are always `test@example.com` / `Test`.

- [ ] Step 1: proposed tests (written only when asked, each justified in the PR) in `dodo_test.go`. None need a database.
  - `TestVerifyWebhookValid`: `dodotest.Sign` header on a `subscription.active` body → `Kind == KindSubscription`, `SubscriptionIDs == ["sub_1"]`, `CustomerID == "cus_1"`, `Metadata["user_id"] == "u1"`, `ID == "wh_1"`. This also proves `Sign` matches the SDK's scheme.
  - `TestVerifyWebhookBadSignature`: signed with another key → `errors.Is(err, ErrInvalidSignature)`.
  - `TestVerifyWebhookTimestampWindow`: `now-6m` and `now+6m` → `ErrInvalidSignature`; `now-4m` → ok.
  - `TestVerifyWebhookUnknownType` (Review Focus 1): signed `EventRaw("subscription.brand_new_event", map[string]any{"subscription_id": "sub_1"})` → no error, `Kind == KindSubscription`, `SubscriptionIDs == ["sub_1"]`; signed `EventRaw("brand.new", map[string]any{})` → `KindOther`, no error.
  - `TestVerifyWebhookBadPayload` (Review Focus 1): signed `EventRaw("subscription.active", "not-an-object")` → no error, `Kind == KindOther`, `Type == "subscription.active"`, `ID == "wh_1"`; a signed body `not json` → no error, `Kind == KindOther`.
  - `TestVerifyWebhookPaymentFailed`: signed `EventRaw("payment.failed", map[string]any{"subscription_ids": []string{"sub_1", "sub_2"}, "customer": map[string]any{"customer_id": "cus_1"}})` → `KindPaymentFailed`, `SubscriptionIDs == ["sub_1","sub_2"]`, `CustomerID == "cus_1"`.
  - `TestNewDodoRejectsBadEnvironment`: `Environment: "prod"` → error.
- [ ] Step 2: `cd server && go test ./pkg/payments/... -run 'VerifyWebhook|NewDodoRejects' -count=1` → FAIL.
- [ ] Step 3: implement `payments.go`, `NewDodo` and `VerifyWebhook` in `dodo.go`, and `WebhookKey`, `Sign`, `Event` and `EventRaw` in `dodotest`, plus the eight fixtures.
- [ ] Step 4: run → PASS; `golangci-lint run ./pkg/payments/...` → no depguard findings.

**Done when:** `cd server && go test ./pkg/payments/... -run 'VerifyWebhook|NewDodoRejects' -count=1 && golangci-lint run ./pkg/payments/...` → `ok` and no lint output.

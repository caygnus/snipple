# pkg/payments

A generic payments block: the `Provider` interface, its Dodo Payments implementation over `dodopayments-go`, a fake Dodo API for tests and an fx module. It imports no Snipple code and no other block, and knows nothing about users, plans or the schema. Its tests need no database.

## Provider

```go
type Provider interface {
	CreateCustomer(ctx, email, name) (customerID string, err error)
	Checkout(ctx, CheckoutRequest) (url string, err error)
	Portal(ctx, customerID, returnURL string) (url string, err error)
	Subscription(ctx, id string) (Subscription, error)
	CancelAtPeriodEnd(ctx, subscriptionID string) error
	VerifyWebhook(body []byte, h http.Header) (Event, error)
}
```

- `Checkout` sells one product (quantity 1) and attaches the existing customer when `CustomerID` is set; with an empty id the body has no `customer` key.
- `Subscription` maps `next_billing_date` to `PeriodEnd` and `cancel_at_next_billing_date` to `CancelAtPeriodEnd`. A 404 is `ErrNotFound`.
- `CancelAtPeriodEnd` sends only `cancel_at_next_billing_date: true`: no `status`, no `cancel_reason`.
- `VerifyWebhook` checks the signature and classifies the event (`KindSubscription`, `KindPaymentFailed`, `KindOther`). A bad signature is `ErrInvalidSignature`; a signed body it cannot decode is `KindOther`, never an error.

## Config

| Field | Meaning |
| --- | --- |
| `APIKey` | Bearer token for the Dodo API. |
| `WebhookKey` | The `whsec_…` signing secret for webhooks. |
| `Environment` | `test_mode` or `live_mode`; picks the base URL. |
| `BaseURL` | Overrides the environment's URL. Tests set it to the fake. |
| `Timeout` | Per-request timeout; zero means 10 s. |

`Module()` provides `NewDodo` as a `Provider`; the host supplies the `Config`.

## Dodo notes

- **Set the base URL explicitly.** The SDK reads `DODO_PAYMENTS_BASE_URL` from the environment; `NewDodo` always passes `WithBaseURL`, so the variable never changes where a call goes.
- **Webhooks use the Standard Webhooks scheme**: `Webhook-Id`, `Webhook-Timestamp` and `Webhook-Signature` (`v1,<base64 HMAC-SHA256>` over `id.timestamp.body`) with the `whsec_` key.
- **Create the customer before checkout.** The caller stores the customer id first, then calls `Checkout` with it. With two concurrent checkouts the losing customer then never reaches a checkout, so its webhooks cannot arrive for a customer the caller does not know.
- The SDK retries a 5xx once (`MaxRetries 1`), so one provider call can be two HTTP attempts.
- Nothing logs keys, signatures, emails or checkout and portal URLs.

## Add another provider

Implement `Provider` in a new file, return `ErrNotFound` for a missing subscription and `ErrInvalidSignature` for a bad webhook signature, and swap it in `Module()`. Run the same behaviours the Dodo tests hold (field mapping, not found, no `customer` key without an id, cancel body, webhook verification) against it as its conformance list.

## Testing with dodotest

`dodotest.NewServer(t)` starts an `httptest.Server` that speaks the Dodo routes; pass its `URL` as `Config.BaseURL`.

| Route | Answer |
| --- | --- |
| `GET /subscriptions/{id}` | the next queued state, then the last one forever; an id never set is 404 |
| `PATCH /subscriptions/{id}` | the current state; it never changes what `GET` serves |
| `POST /customers` | `cus_test_1`, `cus_test_2`, … |
| `POST /checkouts` | `https://test.checkout/s_1` |
| `POST /customers/{id}/customer-portal/session` | `https://test.portal/p_1` |

- `SetSubscription(id, states...)` queues states for `GET`; a test that wants the state after a `PATCH` queues it here.
- `Calls(method, pathPrefix)` and `Bodies(method, pathPrefix)` cover every HTTP attempt, failed ones included.
- `Fail(method, pathPrefix, status, times)` answers `status` to the next `times` matching attempts. The SDK retries once, so `Fail(…, 2)` fails exactly one provider call.
- `WebhookKey`, `Sign`, `Event` and `EventRaw` build signed webhook bodies and headers for `VerifyWebhook`.

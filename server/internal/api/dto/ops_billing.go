package dto

// CreateCheckoutSessionInput is POST /v1/billing/checkout.
type CreateCheckoutSessionInput struct{}

// CreateCheckoutSessionOutput is the Dodo hosted checkout URL.
type CreateCheckoutSessionOutput struct{ Body UrlResponse }

// CreatePortalSessionInput is POST /v1/billing/portal.
type CreatePortalSessionInput struct{}

// CreatePortalSessionOutput is the Dodo customer portal URL.
type CreatePortalSessionOutput struct{ Body UrlResponse }

// DodoWebhookInput is POST /v1/payments/webhook; the signature is checked over the raw bytes.
type DodoWebhookInput struct {
	WebhookID        string `header:"webhook-id"`
	WebhookTimestamp string `header:"webhook-timestamp"`
	WebhookSignature string `header:"webhook-signature"`
	RawBody          []byte
}

// DodoWebhookOutput is empty: 200.
type DodoWebhookOutput struct{}

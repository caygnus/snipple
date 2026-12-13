package dto

type CreateCheckoutSessionInput struct{}

type CreateCheckoutSessionOutput struct{ Body UrlResponse }

type CreatePortalSessionInput struct{}

type CreatePortalSessionOutput struct{ Body UrlResponse }

type DodoWebhookInput struct {
	WebhookID        string `header:"webhook-id"`
	WebhookTimestamp string `header:"webhook-timestamp"`
	WebhookSignature string `header:"webhook-signature"`
	RawBody          []byte
}

type DodoWebhookOutput struct{}

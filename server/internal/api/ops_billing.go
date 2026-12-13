package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func CreateCheckoutSessionOp() huma.Operation {
	return op("createCheckoutSession", http.MethodPost, "/v1/billing/checkout", "billing", "Start a Dodo checkout",
		errs("404 `billing_disabled`, 409 `upgrade_unavailable`", http.StatusNotFound, http.StatusConflict))
}

func CreatePortalSessionOp() huma.Operation {
	return op("createPortalSession", http.MethodPost, "/v1/billing/portal", "billing", "Open the Dodo customer portal",
		errs("404 `billing_disabled`, 409 `no_customer`", http.StatusNotFound, http.StatusConflict))
}

func DodoWebhookOp() huma.Operation {
	return op("dodoWebhook", http.MethodPost, "/v1/payments/webhook", "billing", "Receive a Dodo webhook",
		public, maxBody(64*1024),
		errs("400 `invalid_signature`, 404 `not_found` when BILLING=off", http.StatusBadRequest, http.StatusNotFound))
}

func registerBilling(api huma.API, h Handlers) {
	reg(api, CreateCheckoutSessionOp(), h.CreateCheckoutSession)
	reg(api, CreatePortalSessionOp(), h.CreatePortalSession)
	reg(api, DodoWebhookOp(), h.DodoWebhook)
}

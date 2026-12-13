// Package errors is the only place API error codes are defined. Every service and
// repository returns an *Error built from a Code; one middleware turns it into the response.
package errors //nolint:revive // imported as ierr, as Flexprice does

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Code is a machine-readable error code and its HTTP status. Its fields are unexported,
// so the closed list below is the only way to get one: no file invents a code.
type Code struct {
	name   string
	status int
}

func (c Code) String() string { return c.name }

// Status is the HTTP status this code answers with.
func (c Code) Status() int { return c.status }

//nolint:gochecknoglobals // the closed registry of codes
var (
	// Generic codes: also what Huma's own errors get, by status.
	CodeBadRequest         = Code{"bad_request", http.StatusBadRequest}
	CodeUnauthorized       = Code{"unauthorized", http.StatusUnauthorized}
	CodeForbidden          = Code{"forbidden", http.StatusForbidden}
	CodeNotFound           = Code{"not_found", http.StatusNotFound}
	CodeMethodNotAllowed   = Code{"method_not_allowed", http.StatusMethodNotAllowed}
	CodeConflict           = Code{"conflict", http.StatusConflict}
	CodeTooLarge           = Code{"request_entity_too_large", http.StatusRequestEntityTooLarge}
	CodeUnsupportedMedia   = Code{"unsupported_media_type", http.StatusUnsupportedMediaType}
	CodeUnprocessable      = Code{"unprocessable_entity", http.StatusUnprocessableEntity}
	CodeTooManyRequests    = Code{"too_many_requests", http.StatusTooManyRequests}
	CodeInternal           = Code{"internal_error", http.StatusInternalServerError}
	CodeNotImplemented     = Code{"not_implemented", http.StatusNotImplemented}
	CodeServiceUnavailable = Code{"service_unavailable", http.StatusServiceUnavailable}

	// Specific codes clients branch on (A-03 operation table).
	CodeAccountDeleted     = Code{"account_deleted", http.StatusUnauthorized}
	CodeBadURL             = Code{"bad_url", http.StatusBadRequest}
	CodeBadCursor          = Code{"bad_cursor", http.StatusBadRequest}
	CodeInvalidSignature   = Code{"invalid_signature", http.StatusBadRequest}
	CodePaidFeature        = Code{"paid_feature", http.StatusPaymentRequired}
	CodeCollectionNotFound = Code{"collection_not_found", http.StatusNotFound}
	CodeTelegramDisabled   = Code{"telegram_disabled", http.StatusNotFound}
	CodeBillingDisabled    = Code{"billing_disabled", http.StatusNotFound}
	CodeNameTaken          = Code{"name_taken", http.StatusConflict}
	CodeUpgradeUnavailable = Code{"upgrade_unavailable", http.StatusConflict}
	CodeNoCustomer         = Code{"no_customer", http.StatusConflict}
	CodeAudioTooLarge      = Code{"audio_too_large", http.StatusRequestEntityTooLarge}
	CodeFrameTooLarge      = Code{"frame_too_large", http.StatusRequestEntityTooLarge}
	CodeTooManyFrames      = Code{"too_many_frames", http.StatusRequestEntityTooLarge}
	CodeUnsupportedFile    = Code{"unsupported_file", http.StatusUnsupportedMediaType}
	CodeBadPlatform        = Code{"bad_platform", http.StatusUnprocessableEntity}
	CodeBadTimezone        = Code{"bad_timezone", http.StatusUnprocessableEntity}
	CodeUnrecognisedExport = Code{"unrecognised_export", http.StatusUnprocessableEntity} //nolint:misspell // the contract spells the code so
	CodeDaysOrDueAt        = Code{"days_or_due_at", http.StatusUnprocessableEntity}
	CodeInvalidDueAt       = Code{"invalid_due_at", http.StatusUnprocessableEntity}
	CodeRateLimited        = Code{"rate_limited", http.StatusTooManyRequests}
	CodeTooManyImports     = Code{"too_many_imports", http.StatusTooManyRequests}
	CodeUpstreamFailed     = Code{"upstream_failed", http.StatusBadGateway}
)

// ForStatus is the generic code for a status that carries no specific one, such as Huma's own errors.
func ForStatus(status int) Code {
	for _, c := range []Code{
		CodeBadRequest, CodeUnauthorized, CodeForbidden, CodeNotFound, CodeMethodNotAllowed, CodeConflict,
		CodeTooLarge, CodeUnsupportedMedia, CodeUnprocessable, CodeTooManyRequests, CodeNotImplemented,
		CodeServiceUnavailable,
	} {
		if c.status == status {
			return c
		}
	}

	if status >= http.StatusInternalServerError {
		return CodeInternal
	}

	return CodeBadRequest
}

// Error is what services and repositories return. Hint is the only text a client sees;
// the cause is for logs.
type Error struct {
	Code    Code
	Hint    string
	Details map[string]any
	Err     error
}

// New is an error with a code and a client-facing hint.
func New(code Code, hint string) *Error { return &Error{Code: code, Hint: hint} }

// Wrap keeps err as the cause, so errors.Is and errors.As still see it.
func Wrap(err error, code Code, hint string) *Error { return &Error{Code: code, Hint: hint, Err: err} }

// WithDetails adds structured details a client may use, such as the field at fault.
func (e *Error) WithDetails(details map[string]any) *Error {
	e.Details = details

	return e
}

func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Hint)
	}

	return fmt.Sprintf("%s: %s: %v", e.Code, e.Hint, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// CodeOf is the code of the first *Error in err's chain, or CodeInternal when there is none.
func CodeOf(err error) Code {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code
	}

	return CodeInternal
}

// Is reports whether err carries code.
func Is(err error, code Code) bool { return CodeOf(err) == code }

// APIError is every error body: {status, code, message, errors}.
type APIError struct {
	Status  int      `json:"status"`
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Errors  []Detail `json:"errors,omitempty"`
}

// Detail is one field-level problem, as Huma reports validation failures.
type Detail struct {
	Message  string `json:"message,omitempty"`
	Location string `json:"location,omitempty"`
	Value    any    `json:"value,omitempty"`
}

func (r *APIError) Error() string  { return r.Message }
func (r *APIError) GetStatus() int { return r.Status }

// genericInternal is the body of an error nobody classified.
const genericInternal = "internal error"

// Respond is the one place an error becomes a response. An *Error keeps its code and
// hint; anything else, and any hint of an unclassified error, becomes a generic 500.
func Respond(err error) *APIError {
	e, ok := errors.AsType[*Error](err)
	if !ok {
		return &APIError{Status: CodeInternal.status, Code: CodeInternal.name, Message: genericInternal}
	}

	hint := strings.TrimSpace(e.Hint)
	if hint == "" {
		hint = e.Code.name
	}

	out := &APIError{Status: e.Code.status, Code: e.Code.name, Message: hint}

	for k, v := range e.Details {
		out.Errors = append(out.Errors, Detail{Location: k, Value: v})
	}

	return out
}

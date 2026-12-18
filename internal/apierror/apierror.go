// Package apierror holds the SDK's error model: the wire-error mapping and the
// typed error hierarchy returned to callers. It is re-exported by the bird
// package (bird.APIError, bird.RateLimitError, …), so these names are the
// semver-locked public surface.
package apierror

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/messagebird/bird-sdk-go/internal/requesterror"
)

// RequestValidationError reports an unset required field before a request is sent.
type RequestValidationError = requesterror.RequestValidationError

// ErrorType is the coarse error category clients branch on (ADR-0016). Branch
// on APIError.Type for the flat categories, or use errors.As for the variants
// that carry extra data (RateLimitError, ValidationError).
type ErrorType string

const (
	ErrorTypeBadRequest         ErrorType = "bad_request_error"
	ErrorTypeAuth               ErrorType = "auth_error"
	ErrorTypeBilling            ErrorType = "billing_error"
	ErrorTypePermission         ErrorType = "permission_error"
	ErrorTypeNotFound           ErrorType = "not_found_error"
	ErrorTypeConflict           ErrorType = "conflict_error"
	ErrorTypePrecondition       ErrorType = "precondition_error"
	ErrorTypePayloadTooLarge    ErrorType = "payload_too_large_error"
	ErrorTypeMisdirected        ErrorType = "misdirected_error"
	ErrorTypeValidation         ErrorType = "validation_error"
	ErrorTypeRateLimit          ErrorType = "rate_limit_error"
	ErrorTypeInternal           ErrorType = "internal_error"
	ErrorTypeNotImplemented     ErrorType = "not_implemented_error"
	ErrorTypeServiceUnavailable ErrorType = "service_unavailable_error"
	ErrorTypeGone               ErrorType = "gone_error"
	ErrorTypeTooEarly           ErrorType = "too_early_error"
	ErrorTypeClientClosed       ErrorType = "client_closed_request_error"
)

// APIError is the error the server returned. It is the base for every API
// failure; catch it with errors.As to handle any server error uniformly.
type APIError struct {
	StatusCode int
	Type       ErrorType
	// Code is the stable, opaque error code (E#####).
	Code string
	// Name is a human-readable slug for logs; paired with Code, never replaces it.
	Name string
	// Message is the human-readable description.
	Message string
	// DocURL links to the documentation for this Code.
	DocURL string
	// RequestID correlates with the X-Request-Id response header.
	RequestID string
	// RetryAfter is the server-advised wait, or zero when absent or invalid.
	RetryAfter time.Duration
	// Param is the offending field, when applicable.
	Param string
	// VendorCode is a verbatim code from a downstream system (SMTP reply, decline).
	VendorCode string
	// Remediation is a human-readable next step to resolve this error, when a
	// recovery is known (ADR-0073).
	Remediation string
	// Next lists the recovery steps for this error, in the order to take them.
	Next []NextAction
	// RateLimit names the rate-limit policy limit that refused the request. It
	// is nil except on a rate_limit_error from a rate-limit policy.
	RateLimit *RateLimitContext
	// Quota identifies the refusing organization or workspace limit; nil means the
	// request was refused for another reason.
	Quota *QuotaContext
	// IncompletePeriod identifies the incomplete sub-range when per-value tag
	// statistics are unavailable; nil on every other error.
	IncompletePeriod *IncompletePeriodContext
}

// RateLimitContext is the policy limit that refused a request. Scope is
// "organization" for the limit shared by every workspace in the organization,
// or "workspace" for a limit set on the workspace itself.
type RateLimitContext struct {
	PolicyKey     string `json:"policy_key"`
	Scope         string `json:"scope"`
	WindowSeconds int    `json:"window_seconds"`
	Limit         int    `json:"limit"`
}

// QuotaContext is the quota limit that refused a resource change.
type QuotaContext struct {
	QuotaKey string  `json:"quota_key"`
	Scope    string  `json:"scope"`
	Limit    *int64  `json:"limit,omitempty"`
	Usage    *int64  `json:"usage,omitempty"`
	ResetsAt *string `json:"resets_at,omitempty"`
}

// IncompletePeriodContext identifies the incomplete sub-range when per-value
// tag statistics are unavailable (E01038).
type IncompletePeriodContext struct {
	TagName string    `json:"tag_name,omitempty"`
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Reason  string    `json:"reason"`
	Window  string    `json:"window"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("bird: %s (status %d, type %s, request_id %s)", e.Message, e.StatusCode, e.Type, e.RequestID)
}

// RateLimitError is a 429. RetryAfter is the server-advised wait, or zero when
// none was advised.
type RateLimitError struct {
	*APIError
	// Retain the field for callers constructing RateLimitError literals. SDK
	// responses also carry this delay on the embedded APIError.
	RetryAfter time.Duration
}

func (e *RateLimitError) Unwrap() error { return e.APIError }

// ErrorDetail is one per-field validation failure.
type ErrorDetail struct {
	// Param is the dotted field path, e.g. "to[0]", "subject".
	Param string `json:"param"`
	// Message is what is wrong with this field.
	Message string `json:"message"`
	// Code is a stable problem code, set when one field can be refused for several reasons.
	Code string `json:"code,omitempty"`
}

// NextAction is one recovery step the server suggests (ADR-0124). Read Kind
// before Operation: only an operation step carries one.
type NextAction struct {
	// Kind is what to do about this step: "operation" calls the operation named in
	// Operation and reads again, "external" acts somewhere this API does not reach,
	// "wait" reads again later, "terminal" means nothing resolves this so stop
	// retrying. A value this SDK version does not know is display-only: show
	// Description and offer no action.
	Kind string `json:"kind"`
	// Description is a short human-readable label for the step, suitable for display.
	Description string `json:"description"`
	// Operation is the operationId to call. Set only when Kind is "operation".
	Operation string `json:"operation,omitempty"`
	// Params are the parameters that address Operation, by name — every parameter
	// the call needs, so it can be made from this step alone. A request body, when
	// the operation takes one, is described by the operation and never appears here.
	Params map[string]string `json:"params,omitempty"`
	// URL is a URL to open. Set only when Kind is "external", and only when the
	// step has one; an external step with nothing to open is normal.
	URL string `json:"url,omitempty"`
}

// ValidationError is a 422; Details carries the per-field failures.
type ValidationError struct {
	*APIError
	Details []ErrorDetail
}

func (e *ValidationError) Unwrap() error { return e.APIError }

// ConnectionError is a network-level failure with no HTTP response (DNS,
// connection refused, socket hangup).
type ConnectionError struct{ Err error }

func (e *ConnectionError) Error() string { return "bird: connection error: " + e.Err.Error() }
func (e *ConnectionError) Unwrap() error { return e.Err }

// TimeoutError means a single attempt exceeded its per-attempt timeout.
type TimeoutError struct{ Timeout time.Duration }

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("bird: request timed out after %s", e.Timeout)
}

// WebhookVerificationError means a webhook payload failed signature
// verification (bad signature, stale timestamp, malformed headers).
type WebhookVerificationError struct{ Reason string }

func (e *WebhookVerificationError) Error() string {
	return "bird: webhook verification failed: " + e.Reason
}

// wireError is the on-the-wire error body (snake_case as sent).
type wireError struct {
	Type             string                   `json:"type"`
	Code             string                   `json:"code"`
	Name             string                   `json:"name"`
	Message          string                   `json:"message"`
	DocURL           string                   `json:"doc_url"`
	RequestID        string                   `json:"request_id"`
	Param            string                   `json:"param"`
	VendorCode       string                   `json:"vendor_code"`
	Details          []ErrorDetail            `json:"details"`
	Remediation      string                   `json:"remediation"`
	Next             []NextAction             `json:"next"`
	RateLimit        *RateLimitContext        `json:"rate_limit"`
	Quota            *QuotaContext            `json:"quota"`
	IncompletePeriod *IncompletePeriodContext `json:"incomplete_period"`
}

// errorEnvelope is the wire wrapper: the API sends every error as
// {"error": {...}} (the OpenAPI Error schema).
type errorEnvelope struct {
	Error *wireError `json:"error"`
}

// FromResponse turns a terminal non-2xx response into a typed error. It is the
// single place a wire error becomes a Go error. The API wraps errors as
// {"error": {...}}; a bare top-level body and a non-JSON body are both
// tolerated.
func FromResponse(status int, body []byte, header http.Header) error {
	var w wireError
	if env := (errorEnvelope{}); json.Unmarshal(body, &env) == nil && env.Error != nil {
		w = *env.Error // the wrapped {"error": {...}} envelope
	} else {
		_ = json.Unmarshal(body, &w) // bare top-level body, or a non-JSON body (proxy 502s, etc.)
	}

	typ := ErrorType(w.Type)
	if typ == "" {
		typ = inferType(status)
	}
	requestID := w.RequestID
	if requestID == "" {
		requestID = header.Get("X-Request-Id")
	}
	message := w.Message
	if message == "" {
		message = fmt.Sprintf("request failed with status %d", status)
	}

	retryAfter, _ := ParseRetryAfter(header)
	base := &APIError{
		RetryAfter:       retryAfter,
		StatusCode:       status,
		Type:             typ,
		Code:             w.Code,
		Name:             w.Name,
		Message:          message,
		DocURL:           w.DocURL,
		RequestID:        requestID,
		Param:            w.Param,
		VendorCode:       w.VendorCode,
		Remediation:      w.Remediation,
		Next:             w.Next,
		RateLimit:        w.RateLimit,
		Quota:            w.Quota,
		IncompletePeriod: w.IncompletePeriod,
	}

	switch typ {
	case ErrorTypeRateLimit:
		return &RateLimitError{APIError: base, RetryAfter: retryAfter}
	case ErrorTypeValidation:
		return &ValidationError{APIError: base, Details: w.Details}
	default:
		return base
	}
}

// inferType maps a status to a type for error bodies that carry none.
func inferType(status int) ErrorType {
	switch status {
	case http.StatusBadRequest:
		return ErrorTypeBadRequest
	case http.StatusUnauthorized:
		return ErrorTypeAuth
	case http.StatusPaymentRequired:
		return ErrorTypeBilling
	case http.StatusForbidden:
		return ErrorTypePermission
	case http.StatusNotFound:
		return ErrorTypeNotFound
	case http.StatusConflict:
		return ErrorTypeConflict
	case http.StatusPreconditionFailed, http.StatusPreconditionRequired:
		return ErrorTypePrecondition
	case http.StatusRequestEntityTooLarge:
		return ErrorTypePayloadTooLarge
	case http.StatusGone:
		return ErrorTypeGone
	case http.StatusMisdirectedRequest:
		return ErrorTypeMisdirected
	case http.StatusUnprocessableEntity:
		return ErrorTypeValidation
	case http.StatusTooEarly:
		return ErrorTypeTooEarly
	case http.StatusTooManyRequests:
		return ErrorTypeRateLimit
	case 499:
		return ErrorTypeClientClosed
	case http.StatusNotImplemented:
		return ErrorTypeNotImplemented
	case http.StatusServiceUnavailable:
		return ErrorTypeServiceUnavailable
	default:
		if status >= 500 {
			return ErrorTypeInternal
		}
		return ErrorTypeBadRequest
	}
}

// ParseRetryAfter reads a Retry-After header (delta-seconds or HTTP-date) as a
// duration. A negative or unparseable value reports ok=false — a negative wait
// is meaningless.
func ParseRetryAfter(header http.Header) (time.Duration, bool) {
	v := strings.Trim(header.Get("Retry-After"), " \t")
	if v == "" {
		return 0, false
	}
	if strings.Trim(v, "0123456789") == "" {
		secs, err := strconv.ParseUint(v, 10, 64)
		// The valid interval can exceed both the integer and duration ranges.
		if err != nil || secs > math.MaxInt64/uint64(time.Second) {
			return time.Duration(math.MaxInt64), true
		}
		return time.Duration(secs) * time.Second, true
	}
	// ParseTime's RFC 850 layout takes any zone abbreviation and resolves it
	// against the host's zone, but an HTTP-date with a zone is always GMT.
	if strings.Contains(v, ",") && !strings.HasSuffix(v, " GMT") {
		return 0, false
	}
	t, err := http.ParseTime(v)
	if err != nil {
		return 0, false
	}
	// ParseTime recognizes weekday names but ignores whether they match the date.
	token, _, _ := strings.Cut(v, " ")
	weekday := strings.TrimSuffix(token, ",")
	name := t.Weekday().String()
	if weekday != name && weekday != name[:3] {
		return 0, false
	}
	if d := time.Until(t); d >= 0 {
		return d, true
	}
	return 0, false
}

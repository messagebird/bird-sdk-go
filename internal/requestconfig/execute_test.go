package requestconfig

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/messagebird/bird-sdk-go/internal/apierror"
)

func TestExecuteDoesNotRetryLocalValidation(t *testing.T) {
	cfg := Config{MaxRetries: 2}
	invalid := &apierror.RequestValidationError{Field: "VoiceInboundConfigurationPut.route"}
	attempts := 0
	_, err := cfg.Execute(context.Background(), true, func(context.Context, string) (*http.Response, error) {
		attempts++
		return nil, &json.MarshalerError{Err: invalid}
	})
	if err != invalid || attempts != 1 {
		t.Fatalf("error = %v; attempts = %d", err, attempts)
	}
}

func TestExecuteRetryAfterBeyondBudget(t *testing.T) {
	for _, tc := range []struct {
		name         string
		status       int
		retryAfter   int
		callerBudget time.Duration
	}{
		{name: "caller deadline", status: http.StatusTooManyRequests, retryAfter: 30, callerBudget: 5 * time.Second},
		{name: "SDK cap", status: http.StatusTooManyRequests, retryAfter: 61},
		{name: "service unavailable", status: http.StatusServiceUnavailable, retryAfter: 30, callerBudget: 5 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			if tc.callerBudget > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tc.callerBudget)
				defer cancel()
			}
			attempts := 0
			_, err := (Config{MaxRetries: 2}).Execute(ctx, true, func(context.Context, string) (*http.Response, error) {
				attempts++
				return &http.Response{
					StatusCode: tc.status,
					Header:     http.Header{"Retry-After": {strconv.Itoa(tc.retryAfter)}, "X-Request-Id": {"req_first"}},
					Body:       io.NopCloser(strings.NewReader(`{"error":{"message":"retry later"}}`)),
				}, nil
			})
			var apiErr *apierror.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.RequestID != "req_first" || apiErr.Message != "retry later" || attempts != 1 {
				t.Fatalf("got %v after %d attempts, want the first HTTP %d refusal", err, attempts, tc.status)
			}
			if tc.status == http.StatusTooManyRequests {
				var limited *apierror.RateLimitError
				if !errors.As(err, &limited) || limited.RetryAfter != time.Duration(tc.retryAfter)*time.Second {
					t.Fatalf("got %#v, want the advertised retry interval of %ds", err, tc.retryAfter)
				}
			}
		})
	}
}

func TestExecuteRetryAfterReusesKeyUntilCallerCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var keys []string
	_, err := (Config{MaxRetries: 2}).Execute(ctx, true, func(_ context.Context, key string) (*http.Response, error) {
		keys = append(keys, key)
		wait := "0"
		if len(keys) == 2 {
			cancel()
			wait = "120"
		}
		return &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {wait}}, Body: http.NoBody}, nil
	})
	if err != context.Canceled || len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
		t.Fatalf("error = %v, attempt keys = %v", err, keys)
	}
}

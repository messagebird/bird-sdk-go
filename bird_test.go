package bird_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	bird "github.com/messagebird/bird-sdk-go"
	"github.com/messagebird/bird-sdk-go/option"
)

// newServer starts a test server that closes itself when the test ends.
func newServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

// newClient points a client at the test server with retries off unless a test
// opts back in.
func newClient(t *testing.T, server *httptest.Server, opts ...option.RequestOption) *bird.Client {
	t.Helper()
	base := []option.RequestOption{
		option.WithAPIKey("bk_eu1_test"),
		option.WithBaseURL(server.URL),
		option.WithMaxRetries(0),
	}
	client, err := bird.NewClient(append(base, opts...)...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client
}

const messageJSON = `{
	"id": "em_abc123",
	"from": {"email": "hello@acme.com"},
	"to": [{"email": "customer@example.com"}],
	"subject": "Welcome",
	"category": "transactional",
	"status": "accepted",
	"track_clicks": true,
	"track_opens": true
}`

func TestSendSuccess(t *testing.T) {
	var gotMethod, gotAuth, gotUA, gotIdem, gotBody string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		gotIdem = r.Header.Get("Idempotency-Key")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("X-Request-Id", "req_1")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, messageJSON)
	})

	client := newClient(t, server)
	var meta bird.Response
	msg, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		From:    "hello@acme.com",
		To:      []string{"customer@example.com"},
		Subject: "Welcome",
		HTML:    "<h1>Hi</h1>",
	}, option.WithResponseInto(&meta))
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if msg.Id != "em_abc123" {
		t.Errorf("Id = %q, want em_abc123", msg.Id)
	}
	if msg.Status == nil || *msg.Status != bird.EmailStatusAccepted {
		t.Errorf("Status = %v, want accepted", msg.Status)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotAuth != "Bearer bk_eu1_test" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if !strings.HasPrefix(gotUA, "bird-sdk-go/") {
		t.Errorf("User-Agent = %q", gotUA)
	}
	if gotIdem == "" {
		t.Error("Idempotency-Key was not set on a mutation")
	}
	var sent struct {
		From string `json:"from"`
		HTML string `json:"html"`
	}
	if err := json.Unmarshal([]byte(gotBody), &sent); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	if sent.From != "hello@acme.com" || sent.HTML != "<h1>Hi</h1>" {
		t.Errorf("request body = %+v", sent)
	}
	if meta.Status != http.StatusCreated || meta.RequestID != "req_1" {
		t.Errorf("response metadata = %+v", meta)
	}
}

func TestAmbSendTemplatePresence(t *testing.T) {
	var requestBody []byte
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		requestBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{}`)
	})
	client := newClient(t, server)

	for _, tt := range []struct {
		name    string
		params  bird.AmbSendParams
		present bool
		want    string
	}{
		{name: "absent", params: bird.AmbSendParams{From: "business", To: "customer", Template: "order-confirmation"}},
		{name: "empty", params: bird.AmbSendParams{From: "business", To: "customer", Template: "order-confirmation", Parameters: map[string]any{}}, present: true, want: `{}`},
		{name: "populated", params: bird.AmbSendParams{From: "business", To: "customer", Template: "order-confirmation", Parameters: map[string]any{"first_name": "Ada"}}, present: true, want: `{"first_name":"Ada"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := client.Amb.Send(context.Background(), tt.params); err != nil {
				t.Fatalf("Send: %v", err)
			}
			var sent struct {
				Template map[string]json.RawMessage `json:"template"`
			}
			if err := json.Unmarshal(requestBody, &sent); err != nil {
				t.Fatalf("decode request body: %v", err)
			}
			got, present := sent.Template["parameters"]
			if present != tt.present || (present && string(got) != tt.want) {
				t.Fatalf("parameters = (%v, %s), want (%v, %s); body = %s", present, got, tt.present, tt.want, requestBody)
			}
		})
	}

	t.Run("no template omits template field", func(t *testing.T) {
		if _, err := client.Amb.Send(context.Background(), bird.AmbSendParams{
			From: "business",
			To:   "customer",
			Text: &bird.AMBText{Body: bird.String("hi")},
			Interactive: &bird.AMBInteractive{QuickReply: &bird.AMBNativeQuickReply{
				SummaryText: "Pick one",
				Items:       []bird.AMBQuickReplyItem{{Identifier: "a", Title: "A"}, {Identifier: "b", Title: "B"}},
			}},
			Parameters: map[string]any{},
		}); err != nil {
			t.Fatalf("Send: %v", err)
		}
		var sent map[string]json.RawMessage
		if err := json.Unmarshal(requestBody, &sent); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if _, present := sent["template"]; present {
			t.Fatalf("template field present with no Template set; body = %s", requestBody)
		}
	})
}

func TestErrorMapping(t *testing.T) {
	tests := []struct {
		name   string
		status int
		header map[string]string
		body   string
		check  func(t *testing.T, err error)
	}{
		{
			name:   "validation",
			status: http.StatusUnprocessableEntity,
			body:   `{"error":{"type":"validation_error","code":"E12001","name":"invalid_recipient","message":"bad","doc_url":"https://bird.com/docs/api/errors/E12001","request_id":"req_body","param":"to","vendor_code":"550","details":[{"param":"to[0]","message":"invalid address","code":"recipient_invalid"}]}}`,
			check: func(t *testing.T, err error) {
				var ve *bird.ValidationError
				var api *bird.APIError
				if !errors.As(err, &ve) || !errors.As(err, &api) {
					t.Fatalf("want *ValidationError unwrapping to *APIError, got %T", err)
				}
				if len(ve.Details) != 1 || ve.Details[0].Param != "to[0]" || ve.Details[0].Code != "recipient_invalid" {
					t.Errorf("details = %+v", ve.Details)
				}
				if api.Code != "E12001" || api.Name != "invalid_recipient" || api.Message != "bad" ||
					api.DocURL != "https://bird.com/docs/api/errors/E12001" || api.RequestID != "req_body" ||
					api.Param != "to" || api.VendorCode != "550" {
					t.Errorf("APIError = %+v", api)
				}
			},
		},
		{
			name:   "rate limit",
			status: http.StatusTooManyRequests,
			header: map[string]string{"Retry-After": "30"},
			body:   `{"error":{"type":"rate_limit_error","message":"slow down"}}`,
			check: func(t *testing.T, err error) {
				var rle *bird.RateLimitError
				if !errors.As(err, &rle) || rle.RetryAfter != 30*time.Second || rle.Message != "slow down" {
					t.Fatalf("got %T (%+v), want RateLimitError(30s, slow down)", err, rle)
				}
			},
		},
		{
			name:   "request id falls back to header when body omits it",
			status: http.StatusNotFound,
			header: map[string]string{"X-Request-Id": "req_header"},
			body:   `{"error":{"type":"not_found_error","code":"E40400","message":"no such email"}}`,
			check: func(t *testing.T, err error) {
				var api *bird.APIError
				if !errors.As(err, &api) || api.Type != bird.ErrorTypeNotFound || api.Code != "E40400" || api.Message != "no such email" || api.RequestID != "req_header" {
					t.Fatalf("got %T (%+v)", err, api)
				}
			},
		},
		{
			name:   "auth from status when body is not json",
			status: http.StatusUnauthorized,
			body:   `not json`,
			check: func(t *testing.T, err error) {
				var api *bird.APIError
				if !errors.As(err, &api) || api.Type != bird.ErrorTypeAuth || api.Message == "" {
					t.Fatalf("got %T (%+v)", err, api)
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tc.header {
					w.Header().Set(k, v)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})
			if _, err := newClient(t, server).Email.Get(context.Background(), "em_x"); err == nil {
				t.Fatal("want error, got nil")
			} else {
				tc.check(t, err)
			}
		})
	}
}

func TestPublicRetryAfter(t *testing.T) {
	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	wrongWeekday := tomorrow.AddDate(0, 0, 1).Format("Mon") + tomorrow.Format(", 02 Jan 2006 15:04:05 GMT")
	for _, tc := range []struct {
		name       string
		status     int
		retryAfter string
		truncated  bool
		wantRetry  bool
	}{
		{name: "service unavailable before deadline", status: http.StatusServiceUnavailable, retryAfter: "30"},
		{name: "truncated rate limit", status: http.StatusTooManyRequests, retryAfter: "120", truncated: true},
		{name: "invalid signed seconds", status: http.StatusTooManyRequests, retryAfter: "+61", wantRetry: true},
		{name: "mismatched weekday", status: http.StatusServiceUnavailable, retryAfter: wrongWeekday, wantRetry: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var attempts atomic.Int32
			server := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
				if attempts.Add(1) > 1 {
					_, _ = io.WriteString(w, messageJSON)
					return
				}
				w.Header().Set("Retry-After", tc.retryAfter)
				w.Header().Set("X-Request-Id", "req_first")
				body := `{"error":{"message":"retry later"}}`
				if tc.truncated {
					w.Header().Set("Content-Length", "1024")
					body = `{"error":`
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, body)
			})
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			_, err := newClient(t, server, option.WithMaxRetries(1)).Email.Get(ctx, "em_x")
			if tc.wantRetry {
				if err != nil || attempts.Load() != 2 {
					t.Fatalf("got %v after %d attempts, want success on retry", err, attempts.Load())
				}
				return
			}
			var apiErr *bird.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.RequestID != "req_first" || attempts.Load() != 1 {
				t.Fatalf("got %v after %d attempts, want the first HTTP %d refusal", err, attempts.Load(), tc.status)
			}
			seconds, _ := strconv.Atoi(tc.retryAfter)
			if apiErr.RetryAfter != time.Duration(seconds)*time.Second {
				t.Fatalf("RetryAfter = %s, want %ds", apiErr.RetryAfter, seconds)
			}
			if tc.truncated {
				var limited *bird.RateLimitError
				if !errors.As(err, &limited) || limited.RetryAfter != 120*time.Second {
					t.Fatalf("got %#v, want the advertised rate-limit interval", err)
				}
			}
		})
	}
}

// emailPage renders a one-message list page; nextCursor is the literal JSON for
// "next_cursor" (a quoted cursor or null).
func emailPage(id, subject, nextCursor string) string {
	return `{"data":[{"id":"` + id + `","from":{"email":"a@b.com"},"to":[{"email":"c@d.com"}],"subject":"` + subject + `","category":"transactional","track_clicks":false,"track_opens":false}],"next_cursor":` + nextCursor + `}`
}

func TestListPaginatesAcrossPages(t *testing.T) {
	var cursors []string
	var endingBefore []string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		cursors = append(cursors, r.URL.Query().Get("starting_after"))
		endingBefore = append(endingBefore, r.URL.Query().Get("ending_before"))
		if r.URL.Query().Get("starting_after") == "" {
			_, _ = io.WriteString(w, emailPage("em_1", "1", `"cur2"`))
			return
		}
		_, _ = io.WriteString(w, emailPage("em_2", "2", `null`))
	})

	client := newClient(t, server)
	var ids []string
	for msg, err := range client.Email.List(context.Background(), bird.EmailListParams{Status: bird.EmailStatusBounced, EndingBefore: "previous"}) {
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		ids = append(ids, msg.Id)
	}
	if strings.Join(ids, ",") != "em_1,em_2" {
		t.Errorf("ids = %v, want [em_1 em_2]", ids)
	}
	if len(cursors) != 2 || cursors[1] != "cur2" {
		t.Errorf("cursors = %v, want second page to use cur2", cursors)
	}
	if len(endingBefore) != 2 || endingBefore[0] != "previous" || endingBefore[1] != "" {
		t.Errorf("ending_before = %v", endingBefore)
	}
}

func TestListStopsEarlyOnBreak(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, emailPage("em_1", "1", `"never"`))
	})

	client := newClient(t, server)
	count := 0
	for _, err := range client.Email.List(context.Background(), bird.EmailListParams{}) {
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		count++
		break // must not fetch the (infinite) next page
	}
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestContextCancellationSurfacesVerbatim(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, messageJSON)
	})

	client := newClient(t, server)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Email.Get(ctx, "em_x")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("want context.Canceled, got %v", err)
	}
}

func TestNewClientRequiresResolvableKey(t *testing.T) {
	if _, err := bird.NewClient(); err == nil {
		t.Error("want error without an API key")
	}
	if _, err := bird.NewClient(option.WithAPIKey("not-a-bird-key")); err == nil {
		t.Error("want error for an unresolvable region")
	}
	for _, key := range []string{"bk_eu1_token", "bm_eu1_token"} {
		if _, err := bird.NewClient(option.WithAPIKey(key)); err != nil {
			t.Errorf("region inference from key should succeed: %v", err)
		}
	}
	if _, err := bird.NewClient(option.WithAPIKey("rawkey"), option.WithRegion("eu1")); err != nil {
		t.Errorf("WithRegion should resolve the base URL: %v", err)
	}
}

func TestClientOnlyOptionsRejectedPerCall(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, messageJSON)
	})

	client := newClient(t, server)
	if _, err := client.Email.Get(context.Background(), "em_x", option.WithBaseURL("http://evil")); err == nil {
		t.Error("WithBaseURL applied per call should error")
	}
}

const webhookSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func sign(t *testing.T, id, timestamp string, body []byte) string {
	t.Helper()
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(webhookSecret, "whsec_"))
	if err != nil {
		t.Fatalf("decode secret: %v", err)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestWebhookUnwrap(t *testing.T) {
	client, err := bird.NewClient(option.WithAPIKey("bk_eu1_x"), option.WithWebhookSecret(webhookSecret))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	payload := []byte(`{"type":"email.delivered","email_id":"em_1","recipient":"c@d.com"}`)
	id := "msg_2KWPBgLlAfxdpx2AI54pPJ85f4W"
	ts := strconv.FormatInt(time.Now().Unix(), 10)

	headers := http.Header{}
	headers.Set("webhook-id", id)
	headers.Set("webhook-timestamp", ts)
	validSig := sign(t, id, ts, payload)
	headers.Set("webhook-signature", validSig)

	event, err := client.Webhooks.Unwrap(payload, headers)
	if err != nil {
		t.Fatalf("Unwrap: %v", err)
	}
	if event.Type() != bird.EventTypeEmailDelivered {
		t.Errorf("Type = %q, want email.delivered", event.Type())
	}
	payloadAny, err := event.AsAny()
	if err != nil {
		t.Fatalf("AsAny: %v", err)
	}
	if _, ok := payloadAny.(bird.EmailDeliveredEvent); !ok {
		t.Errorf("AsAny returned %T, want EmailDeliveredEvent", payloadAny)
	}

	// A tampered signature must fail with a typed verification error.
	headers.Set("webhook-signature", "v1,deadbeef")
	_, err = client.Webhooks.Unwrap(payload, headers)
	var verr *bird.WebhookVerificationError
	if !errors.As(err, &verr) {
		t.Errorf("want *WebhookVerificationError, got %v", err)
	}

	// Only a v1-tagged entry counts: the same bytes under a v2 tag are rejected.
	b64 := strings.TrimPrefix(validSig, "v1,")
	headers.Set("webhook-signature", "v2,"+b64)
	if _, err := client.Webhooks.Unwrap(payload, headers); !errors.As(err, &verr) {
		t.Errorf("a v2-tagged signature should be rejected, got %v", err)
	}

	// A mixed header with a junk v2 entry and the valid v1 entry still verifies.
	headers.Set("webhook-signature", "v2,junk "+validSig)
	if _, err := client.Webhooks.Unwrap(payload, headers); err != nil {
		t.Errorf("mixed v2+v1 header should verify: %v", err)
	}
}

// Retries and replays resend the stored body, so an email.opened recorded
// before is_prefetched existed arrives without the key and must still unwrap.
func TestWebhookUnwrapEmailOpenedIsPrefetched(t *testing.T) {
	client, err := bird.NewClient(option.WithAPIKey("bk_eu1_x"), option.WithWebhookSecret(webhookSecret))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	const data = `"email_id":"em_01m9xfg591e7pa79ftk1fz736a","recipient_id":"er_01ky7qc398fmwsc96nt6anrbqs",` +
		`"workspace_id":"ws_01krdgeqcxet5s7t44vh8rt9mg","recipient":"alice@example.com","recipient_role":"to",` +
		`"tags":null,"metadata":null,"broadcast_id":null,"ip_address":"203.0.113.9","user_agent":"Mozilla/5.0"`
	for _, tc := range []struct {
		name, field string
		want        *bool
	}{
		{name: "recorded before the field", field: ""},
		{name: "true", field: `,"is_prefetched":true`, want: bird.Bool(true)},
		{name: "false", field: `,"is_prefetched":false`, want: bird.Bool(false)},
		{name: "null", field: `,"is_prefetched":null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := []byte(`{"type":"email.opened","timestamp":"2026-06-01T17:00:12Z","data":{` + data + tc.field + `}}`)
			id := "msg_2KWPBgLlAfxdpx2AI54pPJ85f4W"
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			headers := http.Header{}
			headers.Set("webhook-id", id)
			headers.Set("webhook-timestamp", ts)
			headers.Set("webhook-signature", sign(t, id, ts, payload))

			event, err := client.Webhooks.Unwrap(payload, headers)
			if err != nil {
				t.Fatalf("Unwrap: %v", err)
			}
			payloadAny, err := event.AsAny()
			if err != nil {
				t.Fatalf("AsAny: %v", err)
			}
			opened, ok := payloadAny.(bird.EmailOpenedEvent)
			if !ok {
				t.Fatalf("AsAny returned %T, want EmailOpenedEvent", payloadAny)
			}
			got := opened.Data.IsPrefetched
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Errorf("is_prefetched = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSDKHeadersWinOverCallerHeaders(t *testing.T) {
	var gotAuth, gotIdem, gotUA, gotCustom string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotIdem = r.Header.Get("Idempotency-Key")
		gotUA = r.Header.Get("User-Agent")
		gotCustom = r.Header.Get("X-Trace-Id")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, messageJSON)
	})

	client := newClient(t, server)
	_, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		From: "a@b.com", To: []string{"c@d.com"}, Subject: "x", Text: "y",
	},
		option.WithHeader("Authorization", "Bearer attacker"),
		option.WithHeader("Idempotency-Key", "caller-key"),
		option.WithHeader("User-Agent", "evil/1.0"),
		option.WithHeader("X-Trace-Id", "trace-123"),
	)
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gotAuth != "Bearer bk_eu1_test" {
		t.Errorf("caller overrode Authorization: %q", gotAuth)
	}
	if gotIdem == "caller-key" || gotIdem == "" {
		t.Errorf("caller overrode Idempotency-Key: %q", gotIdem)
	}
	if !strings.HasPrefix(gotUA, "bird-sdk-go/") {
		t.Errorf("caller overrode User-Agent: %q", gotUA)
	}
	if gotCustom != "trace-123" {
		t.Errorf("non-reserved custom header should be forwarded: %q", gotCustom)
	}
	raw, err := os.ReadFile("testdata/caller-detection-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		Cases []struct {
			Env map[string]string `json:"env"`
		} `json:"cases"`
		EnrichmentCases []struct {
			Name    string            `json:"name"`
			Env     map[string]string `json:"env"`
			Headers map[string]string `json:"headers"`
			Want    map[string]string `json:"want"`
		} `json:"enrichment_cases"`
	}
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	envKeys := map[string]bool{"DO_NOT_TRACK": true, "BIRD_TELEMETRY": true, "BIRD_CLIENT_ENRICHMENT": true}
	for _, tc := range fixtures.Cases {
		for key := range tc.Env {
			envKeys[key] = true
		}
	}
	for _, tc := range fixtures.EnrichmentCases {
		t.Run(tc.Name, func(t *testing.T) {
			for key := range envKeys {
				t.Setenv(key, "")
			}
			for key, value := range tc.Env {
				t.Setenv(key, value)
			}
			var seen http.Header
			target := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				seen = r.Header.Clone()
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, messageJSON)
			})
			opts := []option.RequestOption{}
			headers := make(http.Header)
			for key, value := range tc.Headers {
				opts = append(opts, option.WithHeader(key, value))
				headers.Set(key, value)
			}
			var clientOpts []option.RequestOption
			if headers.Get("Bird-Enrichment") == "0" {
				clientOpts = append(clientOpts, option.WithHeader("Bird-Enrichment", "0"))
				opts = append(opts, option.WithHeader("Bird-Enrichment", "1"))
			}
			_, err := newClient(t, target, clientOpts...).Email.Send(context.Background(), bird.EmailSendParams{From: "a@example.invalid", To: []string{"b@example.invalid"}, Subject: "fixture", Text: "fixture"}, opts...)
			if err != nil {
				t.Fatal(err)
			}
			for key, want := range tc.Want {
				if got := seen.Get(key); got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}
			for _, values := range seen {
				for _, value := range values {
					if strings.Contains(value, "private-") {
						t.Fatal("raw private model metadata reached the wire")
					}
				}
			}
		})
	}

}

func TestVerbMethodsEscapeHatch(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotBody, gotIdem string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotIdem = r.Header.Get("Idempotency-Key")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = io.WriteString(w, `{"ok":true,"metadata":{"correlation_id":9007199254740993,"ratio":0.1234567890123456789}}`)
	})

	client := newClient(t, server)
	ctx := context.Background()

	var out struct {
		OK       bool                       `json:"ok"`
		Metadata map[string]json.RawMessage `json:"metadata"`
	}
	if err := client.Get(ctx, "/v1/anything", &out); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !out.OK {
		t.Error("Get did not decode the body")
	}
	if string(out.Metadata["correlation_id"]) != "9007199254740993" || string(out.Metadata["ratio"]) != "0.1234567890123456789" {
		t.Error("typed escape-hatch metadata must preserve JSON numbers exactly")
	}
	if gotMethod != http.MethodGet || gotPath != "/v1/anything" {
		t.Errorf("method/path = %q %q", gotMethod, gotPath)
	}
	if gotAuth != "Bearer bk_eu1_test" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if err := client.Get(ctx, "/v1/nil-body", nil); err != nil {
		t.Fatalf("Get nil out: %v", err)
	}
	if gotMethod != http.MethodGet || gotPath != "/v1/nil-body" || gotAuth != "Bearer bk_eu1_test" {
		t.Errorf("nil-out Get = %q %q auth=%q", gotMethod, gotPath, gotAuth)
	}

	// Post marshals the body and, being a mutation, sends an idempotency key.
	if err := client.Post(ctx, "/v1/anything", map[string]string{"hello": "world"}, &out); err != nil {
		t.Fatalf("Post: %v", err)
	}
	if !strings.Contains(gotBody, `"hello":"world"`) {
		t.Errorf("post body = %q", gotBody)
	}
	if gotIdem == "" {
		t.Error("Post should send a generated idempotency key")
	}
}

func TestVerbMethodRejectsOffOriginPaths(t *testing.T) {
	// A crafted path must be rejected before any request is sent, so the API
	// key can never reach a host other than the configured origin.
	for _, path := range []string{
		"@attacker.example/collect",  // userinfo: host becomes attacker.example
		"//attacker.example/collect", // protocol-relative authority
		"https://attacker.example/x", // absolute URL
		"v1/email/domains",           // bare-relative, no leading slash
	} {
		t.Run(path, func(t *testing.T) {
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("Get(%q) sent a request; the API key may have leaked off-origin", path)
			})
			if err := newClient(t, server).Get(context.Background(), path, nil); err == nil {
				t.Fatalf("Get(%q) = nil error, want rejection", path)
			}
		})
	}
}

func TestEmailChannelDefaults(t *testing.T) {
	var gotFrom, gotCategory string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			From     string `json:"from"`
			Category string `json:"category"`
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		gotFrom, gotCategory = body.From, body.Category
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, messageJSON)
	})

	client := newClient(t, server, option.WithEmailDefaults(bird.EmailDefaults{
		From:     "default@acme.com",
		Category: bird.CategoryTransactional,
	}))
	ctx := context.Background()

	if _, err := client.Email.Send(ctx, bird.EmailSendParams{
		To: []string{"c@example.com"}, Subject: "Hi", Text: "y",
	}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gotFrom != "default@acme.com" || gotCategory != "transactional" {
		t.Errorf("defaults not applied: from=%q category=%q", gotFrom, gotCategory)
	}

	if _, err := client.Email.Send(ctx, bird.EmailSendParams{
		From: "override@acme.com", To: []string{"c@example.com"}, Subject: "Hi", Text: "y",
	}); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gotFrom != "override@acme.com" {
		t.Errorf("per-send From should win: %q", gotFrom)
	}
}

func TestReceiverOnlyClient(t *testing.T) {
	client, err := bird.NewClient(option.WithWebhookSecret(webhookSecret))
	if err != nil {
		t.Fatalf("NewClient(WithWebhookSecret): %v", err)
	}

	payload := []byte(`{"type":"email.delivered","email_id":"em_1","recipient":"c@d.com"}`)
	id := "msg_2KWPBgLlAfxdpx2AI54pPJ85f4W"
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	headers := http.Header{}
	headers.Set("webhook-id", id)
	headers.Set("webhook-timestamp", ts)
	headers.Set("webhook-signature", sign(t, id, ts, payload))
	event, err := client.Webhooks.Unwrap(payload, headers)
	if err != nil {
		t.Fatalf("Unwrap on a keyless client: %v", err)
	}
	if event.Type() != bird.EventTypeEmailDelivered {
		t.Errorf("Type = %q, want email.delivered", event.Type())
	}

	if _, err := client.Webhooks.Get(context.Background(), "whk_x"); !errors.Is(err, bird.ErrMissingAPIKey) {
		t.Errorf("Webhooks.Get on a keyless client = %v, want ErrMissingAPIKey", err)
	}
	if err := client.Get(context.Background(), "/v1/workspace", nil); !errors.Is(err, bird.ErrMissingAPIKey) {
		t.Errorf("raw Get on a keyless client = %v, want ErrMissingAPIKey", err)
	}
}

func TestBroadcastChannelDefaults(t *testing.T) {
	var body map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		body = nil
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"eb_01krdgeqcxet5s7t44vh8rt9mg","category":"marketing","status":"draft","recipient_count":0,"created_at":"2026-01-01T00:00:00Z","sent_at":null}`)
	})

	client := newClient(t, server, option.WithEmailDefaults(bird.EmailDefaults{
		From:     "default@acme.com",
		Category: bird.CategoryTransactional,
		Headers:  map[string]string{"X-Default": "y"},
	}))
	ctx := context.Background()

	// Unset fields take the configured defaults: a broadcast is an email send.
	if _, err := client.Broadcasts.Create(ctx, bird.BroadcastsCreateParams{
		AudienceID: "adn_01krdgeqcxet5s7t44vh8rt9mg",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if body["from"] != "default@acme.com" || body["category"] != "transactional" {
		t.Errorf("defaults not applied: from=%v category=%v", body["from"], body["category"])
	}

	// Per-call value wins.
	if _, err := client.Broadcasts.Create(ctx, bird.BroadcastsCreateParams{
		AudienceID: "adn_01krdgeqcxet5s7t44vh8rt9mg", From: "override@acme.com",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if body["from"] != "override@acme.com" {
		t.Errorf("per-call From should win: %v", body["from"])
	}

	// An explicit empty map is a value the caller set, not an absence: the
	// configured headers must not fill it. optMap drops the empty map from the
	// wire, so the assertion is that the default never arrives.
	if _, err := client.Broadcasts.Create(ctx, bird.BroadcastsCreateParams{
		AudienceID: "adn_01krdgeqcxet5s7t44vh8rt9mg",
		Headers:    map[string]string{},
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if h, ok := body["headers"]; ok {
		t.Errorf("an explicit empty Headers must not take the configured default: %v", h)
	}

	// A nil map is an absence, so the default does fill it.
	if _, err := client.Broadcasts.Create(ctx, bird.BroadcastsCreateParams{
		AudienceID: "adn_01krdgeqcxet5s7t44vh8rt9mg",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if h, _ := body["headers"].(map[string]any); h["X-Default"] != "y" {
		t.Errorf("a nil Headers should take the configured default: %v", body["headers"])
	}

	// An update never takes a default: an unset field keeps what the draft holds.
	if _, err := client.Broadcasts.Update(ctx, "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsUpdateParams{
		AudienceID: "adn_01krdgeqcxet5s7t44vh8rt9mg",
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, ok := body["from"]; ok {
		t.Errorf("update must not take the configured From: %v", body["from"])
	}
}

package bird_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	bird "github.com/messagebird/bird-sdk-go"
	"github.com/messagebird/bird-sdk-go/option"
)

// TestBroadcastsUpdateClearsCollections pins the three-state semantics on
// Headers, Tags and Metadata: an empty collection is how the update body
// clears them, so a nil has to stay off the wire while a pointer to an empty
// one has to reach it. Sending nothing for an intended clear returns a 200
// with the field still set, which the caller cannot tell from success.
func TestBroadcastsUpdateClearsCollections(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		params bird.BroadcastsUpdateParams
		want   map[string]any
		absent []string
	}{
		{
			name: "an empty collection is sent so the server clears it",
			params: bird.BroadcastsUpdateParams{
				Headers:  &map[string]string{},
				Tags:     &[]bird.EmailTag{},
				Metadata: &map[string]any{},
			},
			want: map[string]any{
				"headers":  map[string]any{},
				"tags":     []any{},
				"metadata": map[string]any{},
			},
		},
		{
			name:   "a nil collection stays absent so the server leaves it alone",
			params: bird.BroadcastsUpdateParams{AudienceID: "adn_01krdgeqcxet5s7t44vh8rt9mg"},
			absent: []string{"headers", "tags", "metadata"},
		},
		{
			// The Go idiom for building a clear is to declare the collection and
			// never append to it, which leaves the pointer non-nil over a nil
			// value. encoding/json writes that as null, and the request schema
			// has no null branch for either field, so it was a 400 rather than a
			// clear.
			name: "a pointer to a nil collection still clears rather than sending null",
			params: func() bird.BroadcastsUpdateParams {
				var headers map[string]string
				var tags []bird.EmailTag
				var metadata map[string]any
				return bird.BroadcastsUpdateParams{Headers: &headers, Tags: &tags, Metadata: &metadata}
			}(),
			want: map[string]any{
				"headers":  map[string]any{},
				"tags":     []any{},
				"metadata": map[string]any{},
			},
		},
		{
			name: "a populated collection is sent through unchanged",
			params: bird.BroadcastsUpdateParams{
				Headers: &map[string]string{"x-campaign-id": "spring"},
				Tags:    &[]bird.EmailTag{{Name: "team", Value: "growth"}},
			},
			want: map[string]any{
				"headers": map[string]any{"x-campaign-id": "spring"},
				"tags":    []any{map[string]any{"name": "team", "value": "growth"}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got map[string]any
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(body, &got)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"eb_01krdgeqcxet5s7t44vh8rt9mg"}`))
			})

			_, err := newClient(t, server).Broadcasts.Update(
				context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", tc.params)
			if err != nil {
				t.Fatalf("Update: %v", err)
			}

			for field, want := range tc.want {
				gotJSON, _ := json.Marshal(got[field])
				wantJSON, _ := json.Marshal(want)
				if string(gotJSON) != string(wantJSON) {
					t.Errorf("%s: got %s, want %s", field, gotJSON, wantJSON)
				}
			}
			for _, field := range tc.absent {
				if _, ok := got[field]; ok {
					t.Errorf("%s present when unset: %v", field, got[field])
				}
			}
		})
	}
}

// Overrides travel inside the template reference, so a create without one has
// nowhere to put them; the SDK refuses rather than sending a legacy draft.
func TestBroadcastsCreateRefusesParameterOverridesWithoutATemplate(t *testing.T) {
	t.Parallel()

	for name, overrides := range map[string]map[string]map[string]json.RawMessage{
		"empty":     {},
		"populated": {"es": {"first_name": json.RawMessage(`"Ana"`)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
				t.Error("request reached the server")
				w.WriteHeader(http.StatusInternalServerError)
			})

			_, err := newClient(t, server).Broadcasts.Create(context.Background(), bird.BroadcastsCreateParams{
				AudienceID:         "adn_01krdgeqcxet5s7t44vh8rt9mg",
				ParameterOverrides: overrides,
			})
			if err == nil || !strings.Contains(err.Error(), "ParameterOverrides need a Template") {
				t.Fatalf("Create: got %v, want a ParameterOverrides need a Template error", err)
			}
		})
	}
}

func canonicalTokens(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var decoded any
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestBroadcastParameterNumericWire(t *testing.T) {
	t.Parallel()
	parameters := map[string]json.RawMessage{
		"integer":  json.RawMessage(`9007199254740993`),
		"decimal":  json.RawMessage(`1.2300`),
		"exponent": json.RawMessage(`1e+30`),
		"nested":   json.RawMessage(`[{"literal":9007199254740993},null,false,{},[]]`),
	}
	calls := 0
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Idempotency-Key") == "" {
			t.Error("logical POST key missing")
		}
		if strings.HasSuffix(r.URL.Path, "/test") && r.Header.Get("Idempotency-Key") != "broadcast-member-test" {
			t.Errorf("Test intent key: got %q", r.Header.Get("Idempotency-Key"))
		}
		var body struct {
			Template struct {
				Parameters         map[string]json.RawMessage            `json:"parameters"`
				ParameterOverrides map[string]map[string]json.RawMessage `json:"parameter_overrides"`
			} `json:"template"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if got := string(body.Template.ParameterOverrides["it"]["integer"]); got != "9007199254740995" {
			t.Errorf("override raw token: got %s", got)
		}
		if es, ok := body.Template.ParameterOverrides["es"]; !ok || es == nil {
			t.Errorf("a nil language map must reach the wire as an object, got %v", body.Template.ParameterOverrides)
		}
		if len(body.Template.Parameters) != len(parameters) {
			t.Fatalf("parameter count: %d", len(body.Template.Parameters))
		}
		for key, want := range parameters {
			if actual, expected := canonicalTokens(t, body.Template.Parameters[key]), canonicalTokens(t, want); actual != expected {
				t.Errorf("%s raw tokens: got %s want %s", key, actual, expected)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{}`))
	})
	client := newClient(t, server)
	ctx := context.Background()
	template := "emt_01krdgeqcxet5s7t44vh8rt9mg"
	overrides := map[string]map[string]json.RawMessage{"it": {"integer": json.RawMessage(`9007199254740995`)}, "es": nil}
	selected := bird.BroadcastsValidateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{ID: &template, Parameters: &parameters, ParameterOverrides: &overrides})}
	preview := bird.BroadcastsPreviewParams{BroadcastsValidateParams: selected}
	for _, call := range []func() error{
		func() error {
			_, err := client.Broadcasts.Create(ctx, bird.BroadcastsCreateParams{Template: template, Parameters: parameters, ParameterOverrides: overrides})
			return err
		},
		func() error {
			_, err := client.Broadcasts.Update(ctx, "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsUpdateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{ID: &template, Parameters: &parameters, ParameterOverrides: &overrides})})
			return err
		},
		func() error {
			_, err := client.Broadcasts.Validate(ctx, "eb_01krdgeqcxet5s7t44vh8rt9mg", selected)
			return err
		},
		func() error {
			_, err := client.Broadcasts.Preview(ctx, "eb_01krdgeqcxet5s7t44vh8rt9mg", preview)
			return err
		},
		func() error {
			_, err := client.Broadcasts.Test(ctx, "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsTestParams{BroadcastsPreviewParams: preview, To: "member@example.com", PreviewFingerprint: "matching"}, option.WithIdempotencyKey("broadcast-member-test"))
			return err
		},
	} {
		if err := call(); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 5 {
		t.Fatalf("captured calls: %d", calls)
	}
}

func TestBroadcastTestRequiresCallerIntentKey(t *testing.T) {
	t.Parallel()
	for _, opts := range [][]option.RequestOption{nil, {option.WithIdempotencyKey("")}} {
		calls := 0
		server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"em_1"}`))
		})
		client := newClient(t, server)
		_, err := client.Broadcasts.Test(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsTestParams{To: "member@example.com", PreviewFingerprint: "matching"}, opts...)
		if err == nil || !strings.Contains(err.Error(), "idempotency") {
			t.Errorf("expected caller intent key error, got %v", err)
		}
		if calls != 0 {
			t.Errorf("sent %d requests without caller intent key", calls)
		}
	}
}

func TestBroadcastsUpdateNestedTemplatePresence(t *testing.T) {
	for _, tc := range []struct {
		name     string
		template bird.Nullable[bird.BroadcastsParameterTemplate]
		want     string
	}{
		{"unset", nil, `{}`},
		{"empty object", bird.Value(bird.BroadcastsParameterTemplate{}), `{"template":{}}`},
		{"null", bird.Null[bird.BroadcastsParameterTemplate](), `{"template":null}`},
		{"language unset", bird.Value(bird.BroadcastsParameterTemplate{ID: bird.Ptr("emt_123")}), `{"template":{"id":"emt_123"}}`},
		{"language null", bird.Value(bird.BroadcastsParameterTemplate{Language: bird.Null[string]()}), `{"template":{"language":null}}`},
		{"language value", bird.Value(bird.BroadcastsParameterTemplate{Language: bird.Value("nl")}), `{"template":{"language":"nl"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent map[string]any
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
					t.Error(err)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"id":"eb_123"}`)
			})
			_, err := newClient(t, server).Broadcasts.Update(context.Background(), "eb_123", bird.BroadcastsUpdateParams{Template: tc.template})
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(sent)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("body = %s, want %s", got, tc.want)
			}
		})
	}
}

// A caller that leaves Validation unset keeps the 422, and a test send must
// never carry it, since the test request refuses unknown fields.
func TestBroadcastPreviewSendsValidationOnlyWhenSet(t *testing.T) {
	t.Parallel()
	var bodies []map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	client := newClient(t, server)
	ctx := context.Background()
	id := "eb_01krdgeqcxet5s7t44vh8rt9mg"
	if _, err := client.Broadcasts.Preview(ctx, id, bird.BroadcastsPreviewParams{}); err != nil {
		t.Fatal(err)
	}
	relaxed := bird.BroadcastsPreviewParams{Validation: bird.EmailBroadcastPreviewValidationRelaxed}
	if _, err := client.Broadcasts.Preview(ctx, id, relaxed); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Broadcasts.Test(ctx, id, bird.BroadcastsTestParams{BroadcastsPreviewParams: relaxed, To: "member@example.com", PreviewFingerprint: "matching"}, option.WithIdempotencyKey("preview-validation")); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 3 {
		t.Fatalf("captured calls: %d", len(bodies))
	}
	if _, ok := bodies[0]["validation"]; ok {
		t.Errorf("unset option was sent: %v", bodies[0])
	}
	if got := bodies[1]["validation"]; got != "relaxed" {
		t.Errorf("preview validation: got %v", got)
	}
	if _, ok := bodies[2]["validation"]; ok {
		t.Errorf("test send carried the preview option: %v", bodies[2])
	}
}

// Bindings follow the parameter maps: a supplied empty map reaches the wire as
// {} on every operation, since {} clears and null is refused.
func TestBroadcastParameterBindingsWire(t *testing.T) {
	t.Parallel()
	const id = "eb_01krdgeqcxet5s7t44vh8rt9mg"
	template := "emt_01krdgeqcxet5s7t44vh8rt9mg"
	bindings := map[string]string{"full_name": "{{ bird.contact.first_name }} {{ bird.contact.last_name }}"}
	overrides := map[string]map[string]string{"es": {"full_name": "{{ bird.contact.first_name }}"}, "fr": nil}
	wantPopulated := `{"parameter_binding_overrides":{"es":{"full_name":"{{ bird.contact.first_name }}"},"fr":{}},"parameter_bindings":{"full_name":"{{ bird.contact.first_name }} {{ bird.contact.last_name }}"}}`
	var nilBindings map[string]string
	var nilOverrides map[string]map[string]string
	wantEmpty := `{"parameter_binding_overrides":{},"parameter_bindings":{}}`

	for _, tc := range []struct {
		name      string
		bindings  *map[string]string
		overrides *map[string]map[string]string
		want      string
	}{
		{"populated", &bindings, &overrides, wantPopulated},
		{"empty clears", &map[string]string{}, &map[string]map[string]string{}, wantEmpty},
		{"pointer to nil clears", &nilBindings, &nilOverrides, wantEmpty},
		{"unset is omitted", nil, nil, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var bodies []string
			server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Template map[string]json.RawMessage `json:"template"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				picked := map[string]json.RawMessage{}
				for _, key := range []string{"parameter_bindings", "parameter_binding_overrides"} {
					if raw, ok := body.Template[key]; ok {
						picked[key] = raw
					}
				}
				got, _ := json.Marshal(picked)
				bodies = append(bodies, string(got))
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, `{"id":"eb_123"}`)
			})
			client := newClient(t, server)
			ctx := context.Background()
			selected := bird.BroadcastsParameterTemplate{ID: &template, ParameterBindings: tc.bindings, ParameterBindingOverrides: tc.overrides}
			validate := bird.BroadcastsValidateParams{Template: bird.Value(selected)}
			preview := bird.BroadcastsPreviewParams{BroadcastsValidateParams: validate}
			create := bird.BroadcastsCreateParams{Template: template}
			if tc.bindings != nil {
				create.ParameterBindings = *tc.bindings
				if create.ParameterBindings == nil {
					create.ParameterBindings = map[string]string{}
				}
			}
			if tc.overrides != nil {
				create.ParameterBindingOverrides = *tc.overrides
				if create.ParameterBindingOverrides == nil {
					create.ParameterBindingOverrides = map[string]map[string]string{}
				}
			}
			calls := []func() error{
				func() error { _, err := client.Broadcasts.Create(ctx, create); return err },
				func() error {
					_, err := client.Broadcasts.Update(ctx, id, bird.BroadcastsUpdateParams{Template: bird.Value(selected)})
					return err
				},
				func() error { _, err := client.Broadcasts.Validate(ctx, id, validate); return err },
				func() error { _, err := client.Broadcasts.Preview(ctx, id, preview); return err },
				func() error {
					_, err := client.Broadcasts.Test(ctx, id, bird.BroadcastsTestParams{BroadcastsPreviewParams: preview, To: "member@example.com", PreviewFingerprint: "matching"}, option.WithIdempotencyKey("bindings-test"))
					return err
				},
			}
			for _, call := range calls {
				if err := call(); err != nil {
					t.Fatal(err)
				}
			}
			if len(bodies) != len(calls) {
				t.Fatalf("captured calls: %d", len(bodies))
			}
			for i, got := range bodies {
				if got != tc.want {
					t.Errorf("call %d: template bindings = %s, want %s", i, got, tc.want)
				}
			}
		})
	}
}

func TestBroadcastsCreateRefusesParameterBindingsWithoutATemplate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		params bird.BroadcastsCreateParams
		want   string
	}{
		{"empty bindings", bird.BroadcastsCreateParams{ParameterBindings: map[string]string{}}, "ParameterBindings need a Template"},
		{"bindings", bird.BroadcastsCreateParams{ParameterBindings: map[string]string{"full_name": "{{ bird.contact.first_name }}"}}, "ParameterBindings need a Template"},
		{"empty binding overrides", bird.BroadcastsCreateParams{ParameterBindingOverrides: map[string]map[string]string{}}, "ParameterBindingOverrides need a Template"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			server := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
				t.Error("request reached the server")
				w.WriteHeader(http.StatusInternalServerError)
			})
			_, err := newClient(t, server).Broadcasts.Create(context.Background(), tc.params)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Create: got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestBroadcastReadsParameterBindings(t *testing.T) {
	t.Parallel()
	server := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"eb_123","template":{"id":"emt_123","parameter_bindings":{"full_name":"{{ bird.contact.first_name }}"},"parameter_binding_overrides":{"es":{"full_name":"{{ bird.contact.last_name }}"}}}}`)
	})
	broadcast, err := newClient(t, server).Broadcasts.Get(context.Background(), "eb_123")
	if err != nil {
		t.Fatal(err)
	}
	if broadcast.Template == nil || broadcast.Template.ParameterBindings == nil || broadcast.Template.ParameterBindingOverrides == nil {
		t.Fatalf("template bindings missing: %+v", broadcast.Template)
	}
	if got := (*broadcast.Template.ParameterBindings)["full_name"]; got != "{{ bird.contact.first_name }}" {
		t.Errorf("parameter_bindings.full_name = %q", got)
	}
	if got := (*broadcast.Template.ParameterBindingOverrides)["es"]["full_name"]; got != "{{ bird.contact.last_name }}" {
		t.Errorf("parameter_binding_overrides.es.full_name = %q", got)
	}
}

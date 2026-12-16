package bird_test

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"

	bird "github.com/messagebird/bird-sdk-go"
)

// An open-enum field is a defined type carrying its known values, and it must still
// decode a value this SDK version has never heard of. Closing the enum would break
// every client the first time the server adds one, so both halves are asserted
// together.
func TestOpenEnumFieldStaysOpen(t *testing.T) {
	t.Parallel()

	var event struct {
		Type bird.EmailEventType `json:"type"`
	}

	if err := json.Unmarshal([]byte(`{"type":"email.invented_in_2030"}`), &event); err != nil {
		t.Fatalf("a value added by a newer server must still decode: %v", err)
	}
	if got := string(event.Type); got != "email.invented_in_2030" {
		t.Fatalf("unknown value not preserved: %q", got)
	}
	if event.Type.Valid() {
		t.Fatal("Valid() must report an unrecognized value as unknown")
	}

	if err := json.Unmarshal([]byte(`{"type":"email.bounced"}`), &event); err != nil {
		t.Fatal(err)
	}
	if event.Type != bird.EmailEventTypeEmailBounced {
		t.Fatalf("known value should equal its constant, got %q", event.Type)
	}
	if !event.Type.Valid() {
		t.Fatal("Valid() must accept a known value")
	}
}

// The re-exported constant carries the facade's enum type, not a bare string —
// asserted at compile time, since that is where the distinction lives.
var _ bird.VerificationChannel = bird.VerificationChannelSms

func TestPasscodeOptionsKeepExistingChannelSlice(t *testing.T) {
	t.Parallel()
	channels := []bird.VerificationChannel{bird.VerificationChannelSms, bird.VerificationChannelEmail}
	var body []byte
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":{"type":"validation_error","code":"E13017","message":"No channel configured in this fixture"}}`))
	})
	_, err := newClient(t, server).Verify.Verifications.Create(t.Context(), bird.VerifyVerificationsCreateParams{
		To:      bird.VerificationTo{PhoneNumber: bird.String("+14155552671")},
		Options: &bird.VerificationOptions{Channels: &channels},
	})
	if err == nil {
		t.Fatal("expected the fixture's channel refusal")
	}
	var request struct {
		Options struct {
			Channels []string `json:"channels"`
		} `json:"options"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(request.Options.Channels, []string{"sms", "email"}) {
		t.Fatalf("existing typed passcode options changed on the wire: %s", body)
	}
}

// A named open enum is a DEFINED Go type, not a `type X = string` alias — a source
// break for callers assigning the field to a string. Which one the generator emits
// is stated in backend/openapi/BEST_PRACTICES.md §Open vs Closed Enums, only there.
func TestNamedOpenEnumIsADefinedTypeAndInlineOneIsNot(t *testing.T) {
	t.Parallel()

	named := reflect.TypeOf(bird.VerificationChannel(""))
	if named.Kind() != reflect.String {
		t.Fatalf("open enums are string-kinded on the wire, got %s", named.Kind())
	}
	if named.Name() != "VerificationChannel" {
		t.Fatalf("a named open enum must keep its own type identity; an alias reports %q", named.Name())
	}

	// last_channel inlines the same vocabulary rather than referencing the
	// component, so it generates a plain string with no constants to hang off.
	inline := reflect.TypeOf(bird.Verification{}.LastChannel)
	if got := inline.String(); got != "*string" {
		t.Fatalf("inline open enum should generate a plain string, got %s", got)
	}
}

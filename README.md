<!-- The hero is served from bird.com so PyPI, pkg.go.dev, Packagist, and GitHub load the same file. -->
<a href="https://bird.com/docs/sdks/go">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://bird.com/images/sdks/readme-hero/go-dark.png">
    <img alt="Send email, SMS, and WhatsApp from Go: a Bird SDK code sample that sends an email and prints its ID with the status accepted" src="https://bird.com/images/sdks/readme-hero/go-light.png" width="100%">
  </picture>
</a>

<p align="center">
  <a href="https://bird.com/docs/get-started/quickstarts/go/email"><b>Quickstart</b></a> ·
  <a href="https://bird.com/docs/sdks/go"><b>SDK docs</b></a> ·
  <a href="https://bird.com/docs/api"><b>API reference</b></a>
</p>

<p align="center">
  Framework guides:
  <a href="https://bird.com/docs/get-started/quickstarts/go/gin/email">Gin</a>
</p>

# Bird Go SDK

The official Go SDK for the [Bird](https://bird.com) API. Send email, SMS, and WhatsApp, reply to customers in Apple Messages for Business, place voice calls, verify customers, look up phone numbers and email addresses, and publish Realtime events from one typed client. Requests and responses are Go structs generated from Bird's public API, and failures are typed errors you branch on with `errors.As`. Automatic retries reuse one [idempotency key](https://bird.com/docs/guides/idempotency), so a retried send is accepted only once. The client picks the region from the API key's prefix.

```bash
go get github.com/messagebird/bird-sdk-go
```

Requires Go 1.24+.

> This repository is a read-only release mirror tracking tagged releases. Code generation runs upstream, so `make generate` does not run from a clone here. See [CONTRIBUTING.md](https://github.com/messagebird/bird-sdk-go/blob/main/CONTRIBUTING.md).

## Overview

`bird.NewClient(option.WithAPIKey(...))` returns a client whose region is inferred from the API key's prefix (`bk_{region}_…` or `bm_{region}_…`); pass `option.WithBaseURL` or `option.WithRegion` to override. `option.WithClientCertificate(certFile, keyFile)` presents a client certificate on every request and resolves the region to its mTLS endpoint; it cannot be combined with `option.WithHTTPClient`. From there:

- **`client.Email`**: `Send`, `Get`, and `List` (auto-paginating; `ListPage` for manual cursors).
- **`client.Sms`**: `Send` (free text or a stored template), `SendBatch`, `Get`, and `List` (auto-paginating; `ListPage` for manual cursors). `client.SmsTemplates` (`List`, `Get`) browses the templates a send can name.
- **`client.Whatsapp`**: `Send` (a template, or free-form text/media/location), `Get`, `List` (auto-paginating; `ListPage` for manual cursors), and `ListEvents` (a message's delivery timeline). `client.Whatsapp.Templates` (`List`, `Get`) browses the templates a send can name.
- **`client.Verify`**: `Verifications.Create` (send a one-time passcode) and `Verifications.Check` (validate the code a recipient submitted).
- **`client.Lookup`**: `PhoneNumber` (what a number is: country, serving network, line type, plus paid properties named in `Type`) and `Email` (whether an address is worth sending to). Every answer is billed: the base number lookup once plus once per **delivered** property, an email lookup once per answered address. Only a property block whose `Status` is `"ok"` carries a value, and only that one is billed, so read the status before the value.
- **`client.Realtime`**: `Publish`, `PublishBatch`, plus `Channels` (`List`, `Get`, `Members`) and `Members.Disconnect`. Every call takes the Realtime app ID and needs the app's own credentials on top of the API key: `option.WithRealtimeCredentials(key, secret)`, at construction or per call.
- **`client.Contacts`**: `Create`, `Get`, `Update`, `Delete`, `Batch`, and `List` (auto-paginating). `client.Audiences` groups them (`Create`, `Get`, `Update`, `Delete`, `List`, plus `ListContacts`, `AddContacts`, `RemoveContacts`, `RemoveContact`), and `client.ContactProperties` defines the fields a contact carries (`Create`, `Get`, `Update`, `List`, `Archive`, `Unarchive`).
- **`client.Domains`**: `Create`, `Get`, `Update`, `Delete`, `List`, and `Verify` (check a sending domain's DNS).
- **`client.Webhooks`**: `Create`, `Get`, `List`, `Update`, `Delete`, `Test`, `Attempts`, `Replay`, `RotateSecret`, and `Unwrap` (verify a signed event into a typed value).
- **Typed errors.** A failure from the API is a `*bird.APIError` (or a richer `*bird.RateLimitError` / `*bird.ValidationError`) you branch on with `errors.As`; a network failure is a `*bird.ConnectionError` or `*bird.TimeoutError`, and an unset [required nullable field](#nullable-request-fields) fails before sending with `*bird.RequestValidationError`; other missing fields are checked by the API. An error from the Bird API carries a readable `Message`, a stable `Code` such as `E01001`, and a `DocURL` to that code's page, which says what went wrong and what to do. Every code is listed at [bird.com/docs/api/errors](https://bird.com/docs/api/errors). When a response has no code or docs link, such as one from a proxy, `Code` and `DocURL` are empty. Transient failures (network errors, timeouts, 408, 429, 500, 502, 503, 504) are retried automatically, twice by default (`option.WithMaxRetries`), with a reused idempotency key. If a retryable response asks you to wait more than 60 seconds or until your context deadline or later, the SDK returns that response's error immediately. `APIError.RetryAfter` gives the requested wait for HTTP errors, including 429 and 503. A media or recording download retries its Bird API request this way; the storage download that follows is one attempt within the call's timeout.
- **Options** configure the client and override per call (`option.WithEmailDefaults`, `WithTimeout`, `WithIdempotencyKey`, …).
- **`client.Get/Post/Put/Patch/Delete`** reach endpoints outside the curated surface.

Optional collection fields in generated request params distinguish `nil` from an empty value: `nil` omits the field, while `[]string{}` or `map[string]any{}` sends an empty collection. The API decides whether that clears a value or is rejected.

## Nullable request fields

Nullable request fields use `bird.Nullable[T]` so you can distinguish omitting a field from sending JSON `null`:

- Use `bird.Value(value)` to send a value and `bird.Null[T]()` to send JSON `null`.
- Leave an optional `Nullable[T]` field at its zero value to omit it.
- Initialize required nullable fields (such as `VoiceInboundConfigurationPut.Route`, `VoiceVerifiedNumbersUpdateParams.Name`, `VoiceDailySpendLimitUpdate.WorkspaceLimit`, and `VoiceDestinationDailySpendLimitUpdate.Limit`) with `bird.Value(...)` or `bird.Null[T]()`. Leaving a required nullable field unset returns `*bird.RequestValidationError` with its `Field` path before sending, without retrying.
- For untyped nullable fields such as `ContactPropertyCreateParams.FallbackValue` or `RealtimePublishParams.Data`, use `bird.Value[any](value)` or `bird.Null[any]()`.
- When a `Nullable[T]` type is shared between requests and responses (such as Apple Messages list-picker types), test presence with `IsSpecified()`, test null with `IsNull()`, and read a non-null value with `MustGet()`.

If you are upgrading from before `v0.127.0`, see the [v0.127.0 nullable-field migration table](https://github.com/messagebird/bird-sdk-go/blob/v0.127.0/README.md#nullable-request-fields) for the list of fields that moved from pointers or `any` to `Nullable[T]`.

## Broadcast template updates

Set `BroadcastsUpdateParams.Template` to `bird.Value(bird.BroadcastsParameterTemplate{...})` to update a broadcast's template, language, parameters, or parameter overrides, `bird.Null[bird.BroadcastsParameterTemplate]()` to clear the template on a draft broadcast (scheduled broadcasts must keep a template), or leave it unset to keep the existing template:

```go
templateID := "emt_…"
params := bird.BroadcastsUpdateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{
    ID: &templateID, Language: bird.Value("en"),
})}
// Sends {"template":{}}
empty := bird.BroadcastsUpdateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{})}
```

`ParameterBindings` fills an input for each recipient from their contact fields instead of a fixed value, and `ParameterBindingOverrides` does the same per language. A pointer to an empty map clears that whole map. A non-empty `ParameterBindingOverrides` entry for the template's default language is kept but not used.

```go
bindings := map[string]string{"full_name": "{{ bird.contact.first_name }} {{ bird.contact.last_name }}"}
params := bird.BroadcastsUpdateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{
    ParameterBindings: &bindings,
})}
```

## Examples

Runnable, per-method examples live in [`example_test.go`](https://github.com/messagebird/bird-sdk-go/blob/main/example_test.go) and render under each method on [pkg.go.dev](https://pkg.go.dev/github.com/messagebird/bird-sdk-go): sending (simple and rich), error handling, get, pagination, channel defaults, the webhook receiver, and the escape hatch.

## Design

The API request and response types and a low-level client are generated from the OpenAPI spec into `internal/oapi`; this package is the hand-written idiomatic layer on top.

## Apple Messages quickstart

Use `client.Amb.Send` to reply to an open, customer-initiated conversation as a configured, connected business account. Set `BIRD_API_KEY` and `AMB_CONVERSATION_ID`, then run the [Apple Messages example](https://github.com/messagebird/bird-sdk-go/blob/main/examples/quickstart-amb/main.go). The key needs `amb:read`, `amb:write`, and `amb_management:read`.

The example sends a real reply. Verify the recipient and content before running it. `accepted` means queued; `sent` means Apple gateway acceptance, not device delivery or a read receipt. Request authentication with `client.Amb.Conversations.RequestAuthentication` and read the result with `GetAuthentication`, or request Apple Pay with `RequestPayment` and inspect outcomes with `ListPayments`. Invitation requests are not part of this public channel release.

## Client enrichment

Requests can include caller provenance and **configured model (self-reported)** for matched Claude Code and Gemini environments. Only known public model IDs/aliases or `other` are sent. Set `BIRD_CLIENT_ENRICHMENT=0` to opt out; `DO_NOT_TRACK` and `BIRD_TELEMETRY=0` also disable enrichment. Existing header options accept a per-request `Bird-Model` declaration or `Bird-Enrichment: 0` opt-out; model declarations are normalized before sending.

## Media library

Browse assets, organize folders, and inspect permitted references with the media-library resources. Upload files through the [HTTP API or CLI](https://bird.com/docs/guides/media-library), then use their IDs with the SDK. Deleting a library entry leaves its public URL serving.

See the [media-library example](https://github.com/messagebird/bird-sdk-go/blob/main/examples/quickstart-media-library/main.go).

## Flash Call

Flash Call verifies a phone number from the incoming caller number. Bird enables it per organization. Read Flash settings first, create one call, then check the recipient's digits. Preserve leading zeroes and keep the verification ID to recover a lost check response. Flash Call does not automatically switch to SMS or another passcode channel.

See [the Flash Call guide](https://bird.com/docs/guides/verify/flash-calls) for access, destination selection, spending limits, and the create/check flow.

Use strings for correlation IDs in `metadata`. Typed resource methods decode arbitrary JSON numbers as `float64`, which can round large integers and precise decimals. If you need exact JSON numbers from an existing verification, use the verb helper with a typed response and `encoding/json.RawMessage`:

```go
var result struct {
    ID       string                     `json:"id"`
    Metadata map[string]json.RawMessage `json:"metadata"`
}
err := client.Get(ctx, "/v1/verify/verifications/vrf_01krdgeqcxet5s7t44vh8rt9mg", &result)
```

Run the [Flash Call example](examples/quickstart-verify-flash-call/main.go) with `BIRD_API_KEY`, `BIRD_FLASH_PHONE` set to your own test number, and `BIRD_FLASH_IDEMPOTENCY_KEY` set to a unique key for this call. Retain that key and the time of the first creation request. Reuse the key with the same phone number only within three hours of that first request. Later retries or lost responses do not restart the window. After that deadline, even the same key can place another billable call: reconcile the original outcome by recipient and creation time before creating another call. Use a new key only for a deliberately requested new call. Run it again within the verification window with `BIRD_FLASH_CODE` set to the received caller number or suffix.

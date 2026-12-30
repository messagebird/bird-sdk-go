package bird_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	bird "github.com/messagebird/bird-sdk-go"
	"github.com/messagebird/bird-sdk-go/option"
)

// Example constructs a client and sends an email. The region is taken from the
// API key's prefix; pass option.WithBaseURL or option.WithRegion to override.
func Example() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		From:    "onboarding@messagebird.dev",
		To:      []string{"delivered@messagebird.dev"},
		Subject: "Hello from Bird",
		HTML:    "<p>My first Bird email.</p>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id)
}

func ExampleEmailService_Send() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		From:    "onboarding@messagebird.dev",
		To:      []string{"delivered@messagebird.dev"},
		Subject: "Hello from Bird",
		HTML:    "<p>My first Bird email.</p>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

// Sending to the sandbox bounce address, which hard-bounces every time. The
// tag and metadata are what make the resulting event findable in the logs.
func ExampleEmailService_Send_bounce() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		From:     "onboarding@messagebird.dev",
		To:       []string{"bounce+signup-flow@messagebird.dev"},
		Subject:  "Sandbox bounce test",
		HTML:     "<p>This message will hard-bounce.</p>",
		Tags:     []bird.Tag{{Name: "flow", Value: "signup"}},
		Metadata: map[string]any{"test_run": "docs-capture-1"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

// A richer send: cc/bcc, reply-to, tags, metadata, opt-out of click tracking,
// and an idempotency key. The server deduplicates the request, so it is safe to retry.
// Send a published template in place of inline content. The template supplies
// the subject and bodies; Parameters fills its variables.
func ExampleEmailService_Send_template() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		From:       "onboarding@messagebird.dev",
		To:         []string{"delivered@messagebird.dev"},
		Category:   "transactional",
		Template:   "welcome-email",
		Parameters: map[string]any{"first_name": "Jane"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

func ExampleEmailService_Send_rich() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Email.Send(context.Background(), bird.EmailSendParams{
		From:        "hello@acme.com",
		To:          []string{"a@example.com", "b@example.com"},
		Cc:          []string{"manager@example.com"},
		ReplyTo:     []string{"support@acme.com"},
		Subject:     "Your March invoice",
		HTML:        "<p>Attached.</p>",
		Tags:        []bird.EmailTag{{Name: "category", Value: "billing"}},
		Metadata:    map[string]any{"invoice_id": "inv_123"},
		TrackClicks: bird.Bool(false),
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Send with display names: "Name <addr>" syntax in From and To.
func ExampleEmailService_Send_displayNames() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Email.Send(context.Background(), bird.EmailSendParams{
		From:    "Bird Support <support@acme.com>",
		To:      []string{"Jane Doe <jane@example.com>", "bob@example.com"},
		Subject: "Your order is confirmed",
		HTML:    "<p>Thanks for your order!</p>",
	})
	if err != nil {
		log.Fatal(err)
	}
}

// SendBatch queues several emails in one request and returns one result item
// per message, in submission order.
func ExampleEmailService_SendBatch() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	batch, err := client.Email.SendBatch(context.Background(), bird.EmailSendBatchParams{
		Messages: []bird.EmailSendParams{
			{
				From:    "onboarding@messagebird.dev",
				To:      []string{"alice@example.com"},
				Subject: "Hello, Alice",
				HTML:    "<p>Welcome!</p>",
			},
			{
				From:    "onboarding@messagebird.dev",
				To:      []string{"bob@example.com"},
				Subject: "Hello, Bob",
				HTML:    "<p>Welcome!</p>",
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range batch.Data {
		fmt.Println(item.Id)
	}
}

// Branch on the typed error hierarchy. The SDK already retries transient
// failures (timeouts, 429, 5xx), so a returned error is terminal. Propagate it
// unless you need to act on a category.
func ExampleEmailService_Send_errors() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Email.Send(context.Background(), bird.EmailSendParams{
		From: "onboarding@messagebird.dev", To: []string{"delivered@messagebird.dev"}, Subject: "Hello from Bird", HTML: "<p>My first Bird email.</p>",
	})
	if err != nil {
		var rle *bird.RateLimitError
		var ve *bird.ValidationError
		var ae *bird.APIError
		switch {
		case errors.As(err, &rle):
			fmt.Println("rate limited; retry after", rle.RetryAfter)
		case errors.As(err, &ve):
			for _, d := range ve.Details {
				fmt.Printf("%s: %s\n", d.Param, d.Message)
			}
		case errors.As(err, &ae):
			fmt.Printf("API error %s (status %d, request %s)\n", ae.Code, ae.StatusCode, ae.RequestID)
		default:
			log.Print(err) // transport: *bird.ConnectionError or *bird.TimeoutError
		}
	}
}

func ExampleEmailService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Get(context.Background(), "em_abc123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*msg.Status, *msg.DeliveredCount)
	fmt.Println(msg.Subject)
	if msg.SubjectRecipientId != nil {
		fmt.Println(*msg.SubjectRecipientId)
	}
}

// Cancel stops a message that has not left yet, including a scheduled send
// before its send time or a queued message still awaiting delivery.
func ExampleEmailService_Cancel() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Email.Cancel(context.Background(), "em_abc123"); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailService_Health() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	health, err := client.Email.Health(context.Background(), bird.EmailHealthParams{
		From: time.Now().AddDate(0, 0, -30),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*health.Status)
	for _, signal := range *health.Signals {
		fmt.Println(*signal.Metric, *signal.Status)
	}
}

// List auto-paginates: it lazily fetches each page and yields every matching
// message across all of them.
func ExampleEmailService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for msg, err := range client.Email.List(context.Background(), bird.EmailListParams{Status: bird.EmailStatusBounced}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(msg.Id)
	}
	page, err := client.Email.ListPage(context.Background(), bird.EmailListParams{}, "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(page.Data)) // page.NextCursor carries the next starting_after
}

// EmailDefaults set common send fields once; a per-send value always wins.
func ExampleEmailDefaults() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithEmailDefaults(bird.EmailDefaults{
			From:     "hello@acme.com",
			Category: bird.CategoryTransactional,
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	// From is filled from the default.
	if _, err := client.Email.Send(context.Background(), bird.EmailSendParams{
		To: []string{"customer@example.com"}, Subject: "Hi", HTML: "<p>hi</p>",
	}); err != nil {
		log.Fatal(err)
	}
}

// Unwrap verifies the Standard Webhooks signature over the raw request body and
// returns a typed event to dispatch on.
func ExampleWebhooksService_Unwrap() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithWebhookSecret(os.Getenv("BIRD_WEBHOOK_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/webhooks/bird", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		event, err := client.Webhooks.Unwrap(
			body,
			r.Header,
			option.WithWebhookSecret(os.Getenv("BIRD_WEBHOOK_SECRET")),
		)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent) // ack fast, then process

		payload, _ := event.AsAny()
		switch p := payload.(type) {
		case bird.EmailDeliveredEvent:
			fmt.Println("delivered:", p.Data.EmailId, p.Data.Recipient)
		case bird.EmailBouncedEvent:
			fmt.Println("bounced:", p.Type)
		}
	})
}

// The verb methods reach endpoints outside the curated surface, decoding the
// response into a value you provide.
func ExampleClient_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	var out struct {
		Data []struct {
			Recipient string `json:"recipient"`
		} `json:"data"`
	}
	if err := client.Get(context.Background(), "/v1/email/suppressions", &out); err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(out.Data))
}

// Send a free-text SMS.
func ExampleSmsService_Send() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Sms.Send(context.Background(), bird.SmsSendParams{
		From:     "+15557654321",
		To:       "+15551234567",
		Text:     "Your verification code is 123456.",
		Category: bird.SMSCategoryAuthentication,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

// Send up to 100 independent messages in one call. Acceptance is
// all-or-nothing: every message is validated before any of them queue.
func ExampleSmsService_SendBatch() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	batch, err := client.Sms.SendBatch(context.Background(), bird.SmsSendBatchParams{
		Messages: []bird.SmsSendParams{
			{
				From: "+15557654321", To: "+15551111111",
				Text: "Hi Alice!", Category: bird.SMSCategoryMarketing,
			},
			{
				From: "+15557654321", To: "+15552222222",
				Text: "Hi Bob!", Category: bird.SMSCategoryMarketing,
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, msg := range batch.Data {
		fmt.Println(msg.Id, *msg.Status)
	}
}

// Send an SMS from a stored template, supplying its variables.
func ExampleSmsService_Send_template() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Sms.Send(context.Background(), bird.SmsSendParams{
		To:         "+14155550100",
		Template:   "bird_otp_verification",
		Parameters: map[string]any{"code": "123456"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id)
}

// List the SMS templates available to the workspace.
func ExampleSmsTemplatesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for tpl, err := range client.SmsTemplates.List(context.Background(), bird.SMSTemplateListParams{
		Scope: "system",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tpl.Id, *tpl.Slug)
	}
}

// Read one SMS template's identity and live version.
func ExampleSmsTemplatesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	tpl, err := client.SmsTemplates.Get(context.Background(), "bird_otp_verification")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tpl.DefaultLanguage, *tpl.LiveVersionId)
}

// Walk one SMS template's versions, newest first.
func ExampleSmsTemplatesVersionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for version, err := range client.SmsTemplates.Versions.List(context.Background(), "bird_otp_verification", bird.SmsTemplatesVersionsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(version.Id, *version.VersionNumber)
	}
}

// Read one SMS template version with all language content.
func ExampleSmsTemplatesVersionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	version, err := client.SmsTemplates.Versions.Get(context.Background(), "bird_otp_verification", "smv_01ky4x8e4genzb7way45txfkm1")
	if err != nil {
		log.Fatal(err)
	}
	if version.Languages == nil {
		log.Fatal("version has no languages")
	}
	fmt.Println(version.Id, len(*version.Languages))
}

// List the languages one SMS template version contains.
func ExampleSmsTemplatesVersionsLanguagesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	languages, err := client.SmsTemplates.Versions.Languages.List(context.Background(), "bird_otp_verification", "smv_01ky4x8e4genzb7way45txfkm1")
	if err != nil {
		log.Fatal(err)
	}
	for _, language := range languages.Data {
		fmt.Println(language.Language, *language.Revision)
	}
}

// Read one language's SMS template text.
func ExampleSmsTemplatesVersionsLanguagesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	language, err := client.SmsTemplates.Versions.Languages.Get(context.Background(), "bird_otp_verification", "smv_01ky4x8e4genzb7way45txfkm1", "en")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(language.Language, language.Text)
}

// Send a WhatsApp template message.
func ExampleWhatsappService_Send() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Whatsapp.Send(context.Background(), bird.WhatsappSendParams{
		To:         "+15551234567",
		Template:   "bird_otp",
		Language:   "en",
		Parameters: map[string]any{"code": "123456"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

// Download the media on a received WhatsApp message.
func ExampleWhatsappMessagesService_Media() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	media, err := client.Whatsapp.Messages.Media(context.Background(),
		"wam_01kya19eknftrs2s6p82asmvnh", "waf_01kyb2m4xq7whs0d8n3prv6tez")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(media.ContentType, media.ContentLength)
}

// Upload a file once to send it to many recipients by id.
func ExampleWhatsappFilesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	invoice, err := os.Open("invoice-4821.pdf")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = invoice.Close() }()
	file, err := client.Whatsapp.Files.Create(context.Background(), bird.WhatsappFilesCreateParams{
		From:     "+13124495648",
		File:     invoice,
		Filename: "invoice-4821.pdf",
	})
	if err != nil {
		log.Fatal(err)
	}
	// Send it from the same number as a document's FileId.
	fmt.Println(file.Id, file.MimeType, file.ExpiresAt)
}

// Read a stored file's name, media type, size and expiry.
func ExampleWhatsappFilesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	file, err := client.Whatsapp.Files.Get(context.Background(), "waf_01kyb2m4xq7whs0d8n3prv6tez")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(file.Name, file.MimeType, file.Size, file.ExpiresAt)
}

// Download a stored file's bytes.
func ExampleWhatsappFilesService_Download() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	content, err := client.Whatsapp.Files.Download(context.Background(), "waf_01kyb2m4xq7whs0d8n3prv6tez")
	if err != nil {
		log.Fatal(err)
	}
	// Save it under a name you choose: the stored name may match a file you already have.
	if err := os.WriteFile("invoice-4821-copy.pdf", content.Data, 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Println(content.ContentType, len(content.Data))
}

// Send a stored file as a document, from the number it was uploaded with.
func ExampleWhatsappService_Send_storedFile() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Whatsapp.Send(context.Background(), bird.WhatsappSendParams{
		To:   "+15551234567",
		From: "+13124495648",
		Document: &bird.WhatsAppDocumentSend{
			FileId:  bird.String("waf_01kyb2m4xq7whs0d8n3prv6tez"),
			Caption: bird.String("Your invoice for order 4821"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

func ExampleWhatsappService_Send_freeForm() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Whatsapp.Send(context.Background(), bird.WhatsappSendParams{
		To:   "+15551234567",
		From: "+15557654321",
		Text: &bird.WhatsAppTextSend{Body: "Your order has shipped!"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

// Read a single WhatsApp message by id.
func ExampleWhatsappService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Whatsapp.Get(context.Background(), "wam_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, *msg.Status)
}

// List WhatsApp messages to a given contact, paginating lazily.
func ExampleWhatsappService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for msg, err := range client.Whatsapp.List(context.Background(), bird.WhatsappListParams{PhoneNumber: "+15551234567"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(msg.Id)
	}
}

// List the lifecycle events for a WhatsApp message, in chronological order.
func ExampleWhatsappService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	events, err := client.Whatsapp.ListEvents(context.Background(), "wam_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappListEventsParams{})
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range events.Data {
		fmt.Println(e.Id, e.Type)
	}
}

// Acknowledge a received WhatsApp message, showing a typing indicator while a
// reply is composed.
func ExampleWhatsappService_MarkRead() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ack, err := client.Whatsapp.MarkRead(context.Background(), "wam_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappMarkReadParams{
		TypingIndicator: bird.Ptr(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ack.TypingIndicator)
}

// React to a received WhatsApp message.
func ExampleWhatsappReactionService_Set() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	reaction, err := client.Whatsapp.Reaction.Set(context.Background(), "wam_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappReactionSetParams{
		Emoji: "\U0001F44D",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reaction.Id, reaction.Emoji)
}

// Take back the reaction this workspace placed on a message.
func ExampleWhatsappReactionService_Remove() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.Reaction.Remove(context.Background(), "wam_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// Read what became of each change to a message's reactions, newest first.
func ExampleWhatsappReactionService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for event, err := range client.Whatsapp.Reaction.ListEvents(context.Background(), "wam_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappReactionListEventsParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(event.Id, event.Emoji, event.Status)
	}
}

// Create a contact. Unset optional fields are omitted from the request.
func ExampleContactsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	contact, err := client.Contacts.Create(context.Background(), bird.ContactCreateParams{
		Email:     bird.Ptr("jane@acme.com"),
		FirstName: bird.Ptr("Jane"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(contact.Id)
}

// Get returns a single contact by id.
func ExampleContactsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	contact, err := client.Contacts.Get(context.Background(), "con_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(contact.Email)
}

// List auto-paginates: it lazily fetches each page and yields every matching
// contact across all of them.
func ExampleContactsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for contact, err := range client.Contacts.List(context.Background(), bird.ContactListParams{Limit: 50}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(contact.Id, contact.Email)
	}
}

// Update changes only the fields set in params; every other field is left
// unchanged.
func ExampleContactsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Set the first name and clear the last name (Null sends an explicit JSON
	// null); omit a field to leave it unchanged.
	contact, err := client.Contacts.Update(context.Background(), "con_123", bird.ContactUpdateParams{
		FirstName: bird.Value("Jane"),
		LastName:  bird.Null[string](),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(contact.Id)
}

// Delete removes a contact.
func ExampleContactsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Contacts.Delete(context.Background(), "con_123"); err != nil {
		log.Fatal(err)
	}
}

// Batch creates or updates several contacts, matched by email address, in one
// request.
func ExampleContactsService_Batch() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Contacts.Batch(context.Background(), bird.ContactBatchParams{
		Contacts: []bird.ContactBatchEntry{
			{Email: bird.Ptr("a@x.com")},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range result.Data {
		email := ""
		if item.Entry.Email != nil {
			email = *item.Entry.Email
		}
		fmt.Println(email, item.Status)
	}
}

func ExampleAudiencesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	audience, err := client.Audiences.Create(context.Background(), bird.AudienceCreateParams{
		Name: "Newsletter subscribers",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(audience.Id)
}

// Get returns a single audience by id.
func ExampleAudiencesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	audience, err := client.Audiences.Get(context.Background(), "adn_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(audience.Name)
}

// List auto-paginates: it lazily fetches each page and yields every matching
// audience across all of them.
func ExampleAudiencesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for audience, err := range client.Audiences.List(context.Background(), bird.AudienceListParams{Limit: 50}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(audience.Id, audience.Name)
	}
}

// Update changes only the fields set in params; every other field is left
// unchanged.
func ExampleAudiencesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Rename the audience and clear its description (Null sends an explicit JSON
	// null). Omit a field to leave it unchanged; bird.Value(...) sets a new value.
	audience, err := client.Audiences.Update(context.Background(), "adn_123", bird.AudienceUpdateParams{
		Name:        bird.Ptr("Renamed"),
		Description: bird.Null[string](),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(audience.Id)
}

// Delete removes an audience. The contacts themselves are not deleted.
func ExampleAudiencesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Audiences.Delete(context.Background(), "adn_123"); err != nil {
		log.Fatal(err)
	}
}

// ListContacts auto-paginates: it lazily fetches each page and yields every
// member of the audience across all of them.
func ExampleAudiencesService_ListContacts() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for member, err := range client.Audiences.ListContacts(context.Background(), "adn_123", bird.AudienceListContactsParams{Limit: 50}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(member.Contact.Id, member.Contact.Email)
	}
}

// AddContacts adds up to 1,000 existing contacts to a static audience.
func ExampleAudiencesService_AddContacts() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	err = client.Audiences.AddContacts(context.Background(), "adn_123", bird.AudienceAddContactsParams{
		ContactIDs: []string{"con_1", "con_2"},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// RemoveContacts removes up to 1,000 contacts from a static audience. The
// contacts themselves are not deleted.
func ExampleAudiencesService_RemoveContacts() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	err = client.Audiences.RemoveContacts(context.Background(), "adn_123", bird.AudienceRemoveContactsParams{
		ContactIDs: []string{"con_1", "con_2"},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// RemoveContact removes one contact's membership in an audience. The contact
// itself is not deleted and remains a member of any other audiences.
func ExampleAudiencesService_RemoveContact() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Audiences.RemoveContact(context.Background(), "adn_123", "con_1"); err != nil {
		log.Fatal(err)
	}
}

func ExampleBroadcastsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	broadcast, err := client.Broadcasts.Create(context.Background(), bird.BroadcastsCreateParams{
		From:              "newsletter@example.com",
		AudienceID:        "adn_01krdgeqcxet5s7t44vh8rt9mg",
		Template:          "emt_01krdgeqcxet5s7t44vh8rt9mg",
		Parameters:        map[string]json.RawMessage{"title": json.RawMessage(`"Welcome"`), "offer": json.RawMessage(`"OCTOBER20"`), "discount": json.RawMessage(`20`), "featured": json.RawMessage(`false`)},
		ParameterBindings: map[string]string{"full_name": "{{ bird.contact.first_name }} {{ bird.contact.last_name }}"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*broadcast.Id, *broadcast.Status)
}

func ExampleBroadcastsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	broadcast, err := client.Broadcasts.Get(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*broadcast.Status)
	// The counters are omitted when the event store is unavailable, which still reads 200.
	if broadcast.SentCount != nil && broadcast.DeliveredCount != nil {
		fmt.Println(*broadcast.SentCount, *broadcast.DeliveredCount)
	}
}

func ExampleBroadcastsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	broadcast, err := client.Broadcasts.Update(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg",
		bird.BroadcastsUpdateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{ID: bird.Ptr("emt_01krdgeqcxet5s7t44vh8rt9mg"), Parameters: &map[string]json.RawMessage{}})})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*broadcast.Status)
}

func ExampleBroadcastsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Broadcasts.Delete(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleBroadcastsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for broadcast, err := range client.Broadcasts.List(context.Background(),
		bird.BroadcastsListParams{Status: []bird.EmailBroadcastStatus{bird.EmailBroadcastStatusSent}}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(*broadcast.Id, *broadcast.Status)
	}
}

func ExampleBroadcastsService_Send() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	broadcast, err := client.Broadcasts.Send(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg",
		bird.BroadcastsSendParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*broadcast.Status)
}

func ExampleBroadcastsService_Cancel() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	broadcast, err := client.Broadcasts.Cancel(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*broadcast.Status)
}

func ExampleBroadcastsService_Resume() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Confirm only after verifying the content remaining recipients will receive and started_at. Leave unverifiable content paused.
	broadcast, err := client.Broadcasts.Resume(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsResumeParams{Confirm: bird.Bool(true)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*broadcast.Status)
}

func ExampleBroadcastsService_SendQuota() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	quota, err := client.Broadcasts.SendQuota(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsSendQuotaParams{})
	if err != nil {
		log.Fatal(err)
	}
	if *quota.Allowed < *quota.Recipients {
		fmt.Println(quota.LimitedBy, "allowance covers only", *quota.Allowed)
	}
}

func ExampleBroadcastsService_Counts() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	counts, err := client.Broadcasts.Counts(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*counts.Total, *counts.Addressable, *counts.Sendable)
}

func ExampleBroadcastsService_ListRecipients() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for recipient, err := range client.Broadcasts.ListRecipients(context.Background(),
		"eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsListRecipientsParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(recipient.Recipient, *recipient.Status)
	}
}

func ExampleBroadcastsService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for event, err := range client.Broadcasts.ListEvents(context.Background(),
		"eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsListEventsParams{Type: "email.bounced"}) {
		if err != nil {
			log.Fatal(err)
		}
		// bounce_type is absent unless the event is a bounce the server classified.
		if event.BounceType != nil {
			fmt.Println(event.Type, event.RecipientId, *event.BounceType)
		}
	}
}

func ExampleBroadcastsService_ListClickedLinks() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	links, err := client.Broadcasts.ListClickedLinks(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	for _, link := range links.Data {
		fmt.Println(*link.Url, *link.ClickCount, *link.RecipientCount)
	}
}

func ExampleContactPropertiesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	property, err := client.ContactProperties.Create(context.Background(), bird.ContactPropertyCreateParams{
		Key:  "plan",
		Type: "string",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(property.Id)
}

func ExampleEmailService_Content() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	content, err := client.Email.Content(context.Background(), "em_01krdgeqcxet5s7t44vh8rt9mg", bird.EmailContentParams{
		RecipientID: "er_01krdgeqcxet5s7t44vh8rt9mg",
	})
	if err != nil {
		log.Fatal(err)
	}
	if content.Html != nil {
		fmt.Println(*content.Html)
	}
	if content.Text != nil {
		fmt.Println(*content.Text)
	}
}

func ExampleEmailService_Recipients() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for recipient, err := range client.Email.Recipients(context.Background(), "em_01krdgeqcxet5s7t44vh8rt9mg", bird.EmailRecipientsParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(recipient.Id)
		if recipient.Subject != nil {
			fmt.Println(*recipient.Subject)
		}
	}
}

// Get returns a single contact property by id.
func ExampleContactPropertiesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	property, err := client.ContactProperties.Get(context.Background(), "prp_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(property.Key)
}

// List auto-paginates: it lazily fetches each page and yields every matching
// contact property across all of them.
func ExampleContactPropertiesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for property, err := range client.ContactProperties.List(context.Background(), bird.ContactPropertyListParams{Limit: 50}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(property.Id, property.Key)
	}
}

// Update changes a contact property's fallback value.
func ExampleContactPropertiesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	property, err := client.ContactProperties.Update(context.Background(), "prp_123", bird.ContactPropertyUpdateParams{
		FallbackValue: bird.Value[any]("free"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(property.Id)
}

// Archive removes a property from pickers, and a new template version that
// uses it cannot be published. Contacts keep their values, and published
// templates keep sending.
func ExampleContactPropertiesService_Archive() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	property, err := client.ContactProperties.Archive(context.Background(), "prp_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(property.Archived)
}

// Unarchive restores an archived contact property with its stored values.
func ExampleContactPropertiesService_Unarchive() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	property, err := client.ContactProperties.Unarchive(context.Background(), "prp_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(property.Archived)
}

// Start a verification: send a one-time passcode over SMS.
func ExampleVerifyVerificationsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	verification, err := client.Verify.Verifications.Create(context.Background(), bird.VerifyVerificationsCreateParams{
		To: bird.VerificationTo{PhoneNumber: bird.String("+15551234567")},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verification.Id, *verification.Status)
}

// Check the passcode a recipient submitted, identified by the same recipient.
func ExampleVerifyVerificationsService_Check() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Verify.Verifications.Check(context.Background(), bird.VerifyVerificationsCheckParams{
		To:   bird.VerificationTo{PhoneNumber: bird.String("+15551234567")},
		Code: "123456",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*result.Success)
}

// Send a fresh passcode on the next channel when the recipient never got the first.
func ExampleVerifyVerificationsService_NextChannel() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	verification, err := client.Verify.Verifications.NextChannel(context.Background(), bird.VerifyVerificationsNextChannelParams{
		To: bird.VerificationTo{PhoneNumber: bird.String("+15551234567")},
	})
	if err != nil {
		log.Fatal(err)
	}
	if verification.LastChannel != nil {
		fmt.Println(*verification.LastChannel)
	}
}

// Summary returns the delivery, engagement, and latency totals for a window.
func ExampleEmailStatsService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	summary, err := client.Email.Stats.Summary(context.Background(), bird.EmailStatsSummaryParams{
		From: "2026-05-01", // a calendar day for a day-grain window (up to 365 days), or
		To:   "2026-05-31", // an RFC 3339 instant (e.g. "2026-05-01T00:00:00Z") for hour-grain (up to 720 hours)
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(summary.SendsAccepted)
}

// Daily returns one row per calendar day in the window.
func ExampleEmailStatsService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Email.Stats.Daily(context.Background(), bird.EmailStatsDailyParams{
		From: time.Now().AddDate(0, 0, -7),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(series.Data)
}

// Hourly returns one row per hour in the window (max 720 hours).
func ExampleEmailStatsService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Email.Stats.Hourly(context.Background(), bird.EmailStatsHourlyParams{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(series.Data)
}

// ByTag ranks statistics per tag.
func ExampleEmailStatsService_ByTag() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByTag(context.Background(), bird.EmailStatsByTagParams{
		Sort:  "opens",
		Limit: 10,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByCategory ranks statistics per category.
func ExampleEmailStatsService_ByCategory() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByCategory(context.Background(), bird.EmailStatsByCategoryParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// BySendingIP ranks delivery statistics per sending IP.
func ExampleEmailStatsService_BySendingIP() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.BySendingIP(context.Background(), bird.EmailStatsBySendingIPParams{
		Sort: "bounced",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// BySendingDomain ranks statistics per sending domain.
func ExampleEmailStatsService_BySendingDomain() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.BySendingDomain(context.Background(), bird.EmailStatsBySendingDomainParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByRecipientDomain ranks statistics per recipient mailbox domain.
func ExampleEmailStatsService_ByRecipientDomain() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByRecipientDomain(context.Background(), bird.EmailStatsByRecipientDomainParams{
		Limit: 20,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByMailboxProvider ranks post-delivery statistics per mailbox provider.
func ExampleEmailStatsService_ByMailboxProvider() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByMailboxProvider(context.Background(), bird.EmailStatsByMailboxProviderParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByMailboxProviderRegion ranks post-delivery statistics per provider region.
func ExampleEmailStatsService_ByMailboxProviderRegion() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByMailboxProviderRegion(context.Background(), bird.EmailStatsByMailboxProviderRegionParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByTemplate ranks statistics per template.
func ExampleEmailStatsService_ByTemplate() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByTemplate(context.Background(), bird.EmailStatsByTemplateParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByBrand ranks statistics per Brand over the default 30-day window.
func ExampleEmailStatsService_ByBrand() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByBrand(context.Background(), bird.EmailStatsByBrandParams{
		Sort: "open_rate",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByLocation ranks engagement statistics per geographic location.
func ExampleEmailStatsService_ByLocation() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByLocation(context.Background(), bird.EmailStatsByLocationParams{
		GroupBy: "country",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByClient ranks engagement statistics per reading environment.
func ExampleEmailStatsService_ByClient() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByClient(context.Background(), bird.EmailStatsByClientParams{
		GroupBy: "email_client",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByBounceCode ranks bounce counts per SMTP error code.
func ExampleEmailStatsService_ByBounceCode() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByBounceCode(context.Background(), bird.EmailStatsByBounceCodeParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByComplaintType ranks complaint counts per complaint type.
func ExampleEmailStatsService_ByComplaintType() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByComplaintType(context.Background(), bird.EmailStatsByComplaintTypeParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// ByBroadcast ranks statistics per broadcast.
func ExampleEmailStatsService_ByBroadcast() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.ByBroadcast(context.Background(), bird.EmailStatsByBroadcastParams{
		Limit: 25,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(stats.Data)
}

// Unsubscribes breaks down distinct unsubscribed recipients by email topic and all-marketing.
func ExampleEmailStatsService_Unsubscribes() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.Unsubscribes(context.Background(), bird.EmailStatsUnsubscribesParams{
		From: "2026-12-01",
		To:   "2026-12-28",
	})
	if err != nil {
		log.Fatal(err)
	}
	if stats.Data != nil {
		for _, row := range *stats.Data {
			scope := "all_marketing"
			if row.TopicName != nil {
				scope = *row.TopicName
			}
			if row.Unsubscribes != nil {
				fmt.Println(scope, *row.Unsubscribes)
			}
		}
	}
}

// List iterates active marketing email topics in the workspace.
func ExampleEmailTopicsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for topic, err := range client.Email.Topics.List(context.Background(), bird.EmailTopicsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(topic.Id, topic.Name, topic.Default)
	}
}

// Get fetches a single marketing email topic by ID.
func ExampleEmailTopicsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	topic, err := client.Email.Topics.Get(context.Background(), "etp_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(topic.Name, topic.Default)
	if topic.OptOutCount != nil && topic.OptInCount != nil {
		fmt.Println(*topic.OptOutCount, *topic.OptInCount)
	}
}

// Create registers a new active marketing email topic.
func ExampleEmailTopicsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	topic, err := client.Email.Topics.Create(context.Background(), bird.EmailTopicsCreateParams{
		Name:        "Product newsletter",
		Description: bird.Value("Monthly product releases and roadmap updates."),
		Default:     bird.EmailTopicDefaultSubscribed,
		OneClick:    bird.EmailTopicOneClickTopic,
		Visibility:  bird.Ptr(bird.EmailTopicVisibilityPublic),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(topic.Id, topic.Name)
}

// Update changes an active marketing email topic's metadata or one-click scope.
func ExampleEmailTopicsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	topic, err := client.Email.Topics.Update(context.Background(), "etp_01krdgeqcxet5s7t44vh8rt9mg", bird.EmailTopicsUpdateParams{
		Description: bird.Value("Monthly release notes and roadmap updates."),
		OneClick:    bird.Ptr(bird.EmailTopicOneClickTopic),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(topic.Id, topic.Name)
}

// Archive archives an active marketing email topic while preserving recipient preferences.
func ExampleEmailTopicsService_Archive() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	topic, err := client.Email.Topics.Archive(context.Background(), "etp_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(topic.Id, topic.ArchivedAt)
}

// Unarchive restores an archived marketing email topic to active status.
func ExampleEmailTopicsService_Unarchive() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	topic, err := client.Email.Topics.Unarchive(context.Background(), "etp_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(topic.Id, topic.ArchivedAt)
}

// ValidateRecipient checks whether a recipient's preferences allow email for a topic.
func ExampleEmailTopicsService_ValidateRecipient() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	check, err := client.Email.Topics.ValidateRecipient(context.Background(), "etp_01krdgeqcxet5s7t44vh8rt9mg", bird.EmailTopicsValidateRecipientParams{
		Email: "alex@example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	if check.Eligible != nil {
		fmt.Println(*check.Eligible)
	}
	if check.Reason != nil {
		fmt.Println(*check.Reason)
	}
}

// Register a sending domain. It returns in "pending" with the DNS records to
// publish; call Verify once they are in place.
func ExampleDomainsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	domain, err := client.Domains.Create(context.Background(), bird.DomainCreateParams{
		Domain: "mail.acme.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(domain.Id, *domain.Status)
}

// Get returns a single sending domain by id, with its DNS records.
func ExampleDomainsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	domain, err := client.Domains.Get(context.Background(), "dom_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*domain.Domain)
}

// List auto-paginates: it lazily fetches each page and yields every sending
// domain across all of them.
func ExampleDomainsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for domain, err := range client.Domains.List(context.Background(), bird.DomainListParams{Limit: 50}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(domain.Id, *domain.Status)
	}
}

// Update edits a sending domain. Only the fields you set change.
func ExampleDomainsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	domain, err := client.Domains.Update(context.Background(), "dom_123", bird.DomainUpdateParams{
		Settings: &bird.DomainSettings{ClickTracking: bird.Bool(true), OpenTracking: bird.Bool(true)},
		Tracking: bird.Value(bird.DomainTrackingConfig{Name: "links"}),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(domain.Id)
}

// Delete removes a sending domain.
func ExampleDomainsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Domains.Delete(context.Background(), "dom_123"); err != nil {
		log.Fatal(err)
	}
}

// Verify triggers a fresh DNS check and returns the refreshed domain. Safe to
// repeat while waiting for DNS to propagate.
func ExampleDomainsService_Verify() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	domain, err := client.Domains.Verify(context.Background(), "dom_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*domain.Status)
}

func ExampleSuppressionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for suppression, err := range client.Suppressions.List(context.Background(), bird.SuppressionsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(suppression.Email, suppression.Reason)
	}
}

func ExampleSuppressionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	suppression, err := client.Suppressions.Get(context.Background(), "sup_abc123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(suppression.Reason, suppression.AppliesTo)
}

func ExampleSuppressionsService_Add() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Adding is idempotent: an address already suppressed manually returns that record.
	suppression, err := client.Suppressions.Add(context.Background(), bird.SuppressionsAddParams{
		Email: "blocked@example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(suppression.Id)
}

func ExampleSuppressionsService_Remove() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Check for remaining blocking records before resuming delivery.
	if err := client.Suppressions.Remove(context.Background(), "sup_abc123"); err != nil {
		log.Fatal(err)
	}
}

// List auto-paginates across all mailboxes in the workspace.
func ExampleEmailMailboxesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for mailbox, err := range client.Email.Mailboxes.List(context.Background(), bird.EmailMailboxesListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(mailbox.Id)
	}
}

func ExampleEmailMailboxesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	mailbox, err := client.Email.Mailboxes.Create(context.Background(), bird.EmailMailboxesCreateParams{
		Name: bird.Ptr("Support"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mailbox.Id, *mailbox.Address)
}

func ExampleEmailMailboxesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	mailbox, err := client.Email.Mailboxes.Get(context.Background(), "mbx_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*mailbox.Address)
}

func ExampleEmailMailboxesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	mailbox, err := client.Email.Mailboxes.Update(context.Background(), "mbx_123", bird.EmailMailboxesUpdateParams{
		Name: bird.Value("Sales"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mailbox.Id)
}

func ExampleEmailMailboxesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Email.Mailboxes.Delete(context.Background(), "mbx_123"); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailMailboxesService_Restore() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	mailbox, err := client.Email.Mailboxes.Restore(context.Background(), "mbx_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mailbox.Id)
}

func ExampleEmailMailboxesService_Resume() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	mailbox, err := client.Email.Mailboxes.Resume(context.Background(), "mbx_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mailbox.Id)
}

func ExampleEmailMailboxesForwardingAddressService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	mailbox, err := client.Email.Mailboxes.ForwardingAddress.Create(context.Background(), "mbx_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*mailbox.ForwardingAddress)
}

func ExampleEmailMailboxesService_Stats() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Mailboxes.Stats(context.Background(), "mbx_123", bird.EmailMailboxesStatsParams{})
	if err != nil {
		log.Fatal(err)
	}
	if stats.Summary != nil {
		if d := stats.Summary.Delivery; d != nil {
			fmt.Println(d.Delivered, d.Bounced)
		}
	}
}

func ExampleEmailMailboxesMessagesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Mailboxes.Messages.Create(context.Background(), "mbx_123", bird.EmailMailboxesMessagesCreateParams{
		To:      []string{"customer@example.com"},
		Subject: "Following up",
		HTML:    "<p>Hi, just checking in.</p>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id)
}

func ExampleEmailMailboxesReceiveRulesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rule, err := range client.Email.Mailboxes.ReceiveRules.List(context.Background(), "mbx_123", bird.EmailMailboxesReceiveRulesListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(rule.Id, rule.Action, rule.Entry)
	}
}

func ExampleEmailMailboxesReceiveRulesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rule, err := client.Email.Mailboxes.ReceiveRules.Create(context.Background(), "mbx_123", bird.EmailMailboxesReceiveRulesCreateParams{
		Action: "block",
		Entry:  "spam.example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rule.Id)
}

func ExampleEmailMailboxesReceiveRulesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Email.Mailboxes.ReceiveRules.Delete(context.Background(), "mbx_123", "erl_456"); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailThreadsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for thread, err := range client.Email.Threads.List(context.Background(), bird.EmailThreadsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(thread.Id)
	}
}

func ExampleEmailThreadsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	thread, err := client.Email.Threads.Get(context.Background(), "thr_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(thread.Id)
}

func ExampleEmailThreadsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	thread, err := client.Email.Threads.Update(context.Background(), "thr_123", bird.EmailThreadsUpdateParams{
		Labels: &bird.EmailThreadLabelsUpdate{Add: &[]string{"urgent"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(thread.Id)
}

func ExampleEmailThreadsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Email.Threads.Delete(context.Background(), "thr_123", bird.EmailThreadsDeleteParams{Permanent: true}); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailThreadsService_Restore() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	thread, err := client.Email.Threads.Restore(context.Background(), "thr_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(thread.Id)
}

func ExampleEmailThreadsMessagesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for msg, err := range client.Email.Threads.Messages.List(context.Background(), "thr_123", bird.EmailThreadsMessagesListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(msg.Id, msg.Direction)
	}
}

func ExampleEmailThreadsMessagesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	msg, err := client.Email.Threads.Messages.Get(context.Background(), "thr_123", "rem_456")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(msg.Id, msg.Direction)
}

func ExampleEmailThreadsMessagesService_Body() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	body, err := client.Email.Threads.Messages.Body(context.Background(), "thr_123", "rem_456")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(body.Text)
}

func ExampleEmailThreadsMessagesService_Reply() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	reply, err := client.Email.Threads.Messages.Reply(context.Background(), "thr_123", "rem_456", bird.EmailThreadsMessagesReplyParams{
		Text: bird.Ptr("Thanks for reaching out!"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.Id)
}

func ExampleEmailThreadsMessagesService_Attachments() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Email.Threads.Messages.Attachments(context.Background(), "thr_123", "rem_456")
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range result.Data {
		fmt.Println(a.Filename, a.Size)
	}
}

// Publish delivers one event to one or more channels. The Realtime app's own
// key and secret authenticate the call, alongside the workspace API key.
func ExampleRealtimeService_Publish() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Realtime.Publish(context.Background(), "rap_123", bird.RealtimePublishParams{
		Event:    "order.created",
		Channels: []string{"orders", "presence-lobby"},
		Data:     bird.Value[any](map[string]any{"order_id": "ord_1", "total": 4200}),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Data)
}

// PublishBatch sends several events, each to a single channel, in one request.
func ExampleRealtimeService_PublishBatch() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Realtime.PublishBatch(context.Background(), "rap_123", bird.RealtimePublishBatchParams{
		Events: []bird.RealtimeBatchEventParams{
			{Event: "order.created", Channel: "orders", Data: bird.Value[any](map[string]any{"id": 1})},
			{Event: "order.updated", Channel: "orders", Data: bird.Value[any](map[string]any{"id": 2})},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Data)
}

// AuthorizeChannel signs a subscription for a browser client locally. Authorize
// only after checking that the user may join the channel. The signature is the
// edge's only evidence that they may. On a private-encrypted channel, the
// response also carries that channel's shared_secret, so the client can decrypt.
func ExampleRealtimeService_AuthorizeChannel() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
		option.WithRealtimeEncryptionMasterKey(os.Getenv("BIRD_REALTIME_ENCRYPTION_MASTER_KEY")),
	)
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("/bird/auth", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ConnectionID string `json:"connection_id"`
			ChannelName  string `json:"channel_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		auth, err := client.Realtime.AuthorizeChannel(bird.RealtimeChannelAuthorizationParams{
			ConnectionID: req.ConnectionID,
			ChannelName:  req.ChannelName,
		})
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(auth)
	})
}

// List returns the app's occupied channels. The Realtime service does not
// paginate this listing, so one response holds every occupied channel.
func ExampleRealtimeChannelsService_List() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	channels, err := client.Realtime.Channels.List(context.Background(), "rap_123", bird.RealtimeChannelListParams{
		Prefix:  "presence-",
		Include: []bird.RealtimeChannelInclude{bird.RealtimeIncludeMemberCount},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, ch := range channels.Data {
		fmt.Println(ch.Name, ch.MemberCount)
	}
}

// Get reads one channel's occupancy, plus any counts named in Include.
func ExampleRealtimeChannelsService_Get() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	channel, err := client.Realtime.Channels.Get(context.Background(), "rap_123", "presence-lobby", bird.RealtimeChannelGetParams{
		Include: []bird.RealtimeChannelInclude{bird.RealtimeIncludeMemberCount},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(channel.Occupied, channel.MemberCount)
}

// Members lists the members present on a presence channel.
func ExampleRealtimeChannelsService_Members() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	members, err := client.Realtime.Channels.Members(context.Background(), "rap_123", "presence-lobby")
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range members.Members {
		fmt.Println(m.MemberId)
	}
}

// Send delivers one event to every connection a single member holds, without
// putting it on a channel anyone else can subscribe to.
func ExampleRealtimeMembersService_Send() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = client.Realtime.Members.Send(context.Background(), "rap_01krdgeqcxet5s7t44vh8rt9mg", "user_42", bird.RealtimeMemberSendParams{
		Event: "order-shipped",
		Data:  bird.Value[any](map[string]any{"order_id": "ord_123"}),
	})
	if err != nil {
		log.Fatal(err)
	}
}

// Disconnect closes every connection belonging to one member. Use it for a
// sign-out or ban flow.
func ExampleRealtimeMembersService_Disconnect() {
	client, err := bird.NewClient(
		option.WithAPIKey(os.Getenv("BIRD_API_KEY")),
		option.WithRealtimeCredentials(os.Getenv("BIRD_REALTIME_KEY"), os.Getenv("BIRD_REALTIME_SECRET")),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Realtime.Members.Disconnect(context.Background(), "rap_123", "member:42"); err != nil {
		log.Fatal(err)
	}
}

// List the workspace's completed legs.
func ExampleVoiceLegsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for leg, err := range client.Voice.Legs.List(context.Background(), bird.VoiceLegsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(leg.Id, leg.Status)
	}
}

// Get returns one call at any point in its lifecycle, settled or still up.
func ExampleVoiceLegsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	call, err := client.Voice.Legs.Get(context.Background(), "vcl_01k0p3v9wera3v6q6xw3e9y2mh")
	if err != nil {
		log.Fatal(err)
	}
	// A call still ringing or connected carries no economics yet.
	fmt.Println(call.Status, call.DurationMs)
}

// List the workspace's SIP trunks.
func ExampleVoiceTrunksService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for trunk, err := range client.Voice.Trunks.List(context.Background(), bird.VoiceTrunksListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		// A trunk with no allow list and no session credentials admits nothing.
		fmt.Println(trunk.Id, trunk.Domain, trunk.DidDeliveryEnabled)
	}
}

// Update replaces a trunk's access lists wholesale.
func ExampleVoiceTrunksService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	trunk, err := client.Voice.Trunks.Update(context.Background(), "spt_01krdgeqcxet5s7t44vh8rt9mg", bird.VoiceTrunksUpdateParams{
		// Each list replaces the previous one, so send what you want to end up with.
		IPACLs: []bird.VoiceTrunkIPACLCreate{{Cidr: "203.0.113.0/24"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(trunk.IpAcls)
}

// List the destination countries and your workspace's setting for each.
func ExampleVoiceDestinationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	destinations, err := client.Voice.Destinations.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, destination := range destinations.Data {
		fmt.Println(destination.CountryCode, destination.Enabled, destination.Status)
	}
}

// Create mints a short-lived SIP digest credential.
func ExampleVoiceSessionCredentialsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	credential, err := client.Voice.SessionCredentials.Create(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	// The password is returned once. Until ExpiresAt it can place billed calls.
	fmt.Println(credential.Username, credential.Realm, credential.ExpiresAt)
}

// Summary aggregates call quality over one window.

// Email tells you whether an address is worth sending to before you send.
func ExampleLookupService_Email() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	answer, err := client.Lookup.Email(context.Background(), bird.LookupEmailParams{
		Email: "aisha.khan@example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	// result is an open vocabulary; delivery_confidence is always comparable.
	fmt.Println(*answer.Result, *answer.DeliveryConfidence)
}

// PhoneNumber returns the free baseline plus whichever paid blocks you ask for.
func ExampleLookupService_PhoneNumber() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	answer, err := client.Lookup.PhoneNumber(context.Background(), bird.LookupPhoneNumberParams{
		PhoneNumber: "+31612345678",
		Type:        []bird.LookupProperty{"classification", "score"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*answer.CountryCode, *answer.LineType)
	// Only a block whose status is ok carries a value, and only that one is billed.
	if answer.Score != nil && *answer.Score.Status == "ok" {
		fmt.Println(*answer.Score.Value)
	}
}

// ListEvents returns the lifecycle timeline for one message.
func ExampleSmsService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	events, err := client.Sms.ListEvents(context.Background(), "sms_01j9x2k3m4n5p6q7r8s9t0v1w2", bird.SmsListEventsParams{})
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range events.Data {
		fmt.Println(*e.Type, *e.OccurredAt)
	}
}

// Summary returns the delivery and latency totals for a window.
func ExampleSmsStatsService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	summary, err := client.Sms.Stats.Summary(context.Background(), bird.SmsStatsSummaryParams{
		From: "2026-05-01", // a calendar day for a day-grain window (up to 365 days), or
		To:   "2026-05-31", // an RFC 3339 instant (e.g. "2026-05-01T00:00:00Z") for hour-grain (up to 720 hours)
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*summary.Delivery.Accepted, *summary.Delivery.DeliveryRate)
}

// Daily returns one row per calendar day in the window.
func ExampleSmsStatsService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Sms.Stats.Daily(context.Background(), bird.SmsStatsDailyParams{
		From: time.Now().AddDate(0, 0, -7),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Delivery.Accepted)
	}
}

// Hourly returns one row per hour, for a window of at most 30 days.
func ExampleSmsStatsService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Sms.Stats.Hourly(context.Background(), bird.SmsStatsHourlyParams{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Delivery.Accepted)
	}
}

// ByCountry ranks destination countries by the sort metric.
func ExampleSmsStatsService_ByCountry() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByCountry(context.Background(), bird.SmsStatsByCountryParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
		Sort: "delivery_rate", // worst delivery first is Sort plus a read of the tail
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Country, *row.Delivery.Accepted, *row.Delivery.DeliveryRate)
	}
}

// ByCarrier compares delivery across the carriers that handled the traffic.
func ExampleSmsStatsService_ByCarrier() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByCarrier(context.Background(), bird.SmsStatsByCarrierParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Carrier, *row.Delivery.Delivered)
	}
}

// ByCategory splits the window by the category messages were sent under.
func ExampleSmsStatsService_ByCategory() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByCategory(context.Background(), bird.SmsStatsByCategoryParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Category, *row.Delivery.Accepted)
	}
}

func ExampleSmsStatsService_ByContentType() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByContentType(context.Background(), bird.SmsStatsByContentTypeParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.ContentType, *row.Delivery.Accepted)
	}
}

// ByOriginator compares how each sender address performs.
func ExampleSmsStatsService_ByOriginator() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByOriginator(context.Background(), bird.SmsStatsByOriginatorParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Originator, *row.Delivery.DeliveryRate)
	}
}

// ByStatus shows where the window's messages ended up.
func ExampleSmsStatsService_ByStatus() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByStatus(context.Background(), bird.SmsStatsByStatusParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Status, *row.Count)
	}
}

// ByErrorCode ranks the failure reasons behind undelivered traffic.
func ExampleSmsStatsService_ByErrorCode() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByErrorCode(context.Background(), bird.SmsStatsByErrorCodeParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		// The same value as the error_code filter on Sms.List, so a row joins to its messages.
		fmt.Println(*row.ErrorCode, *row.Delivery.Failed)
	}
}

// ByTag ranks the campaigns and segments sends are tagged with.
func ExampleSmsStatsService_ByTag() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByTag(context.Background(), bird.SmsStatsByTagParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		// A message carrying several tags counts once under each, so rows do not
		// sum to the period total.
		fmt.Println(*row.Tag, *row.Delivery.Accepted)
	}
}

// ByCostCenter ranks the cost centers sends were billed to.
func ExampleSmsStatsService_ByCostCenter() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.ByCostCenter(context.Background(), bird.SmsStatsByCostCenterParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range stats.Data {
		// Messages sent without a cost center are not counted, so rows do not
		// sum to the period total.
		fmt.Println(row.CostCenter, *row.Delivery.Accepted)
	}
}

// Summary returns how many messages the workspace's numbers received.
func ExampleSmsStatsInboundService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	summary, err := client.Sms.Stats.Inbound.Summary(context.Background(), bird.SmsStatsInboundSummaryParams{
		From: "2026-05-01",
		To:   "2026-05-31",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*summary.Received)
}

// Daily returns received-message counts, one row per calendar day.
func ExampleSmsStatsInboundService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Sms.Stats.Inbound.Daily(context.Background(), bird.SmsStatsInboundDailyParams{
		From: time.Now().AddDate(0, 0, -7),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Received)
	}
}

// Hourly returns received-message counts, one row per hour.
func ExampleSmsStatsInboundService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Sms.Stats.Inbound.Hourly(context.Background(), bird.SmsStatsInboundHourlyParams{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Received)
	}
}

// ByCountry groups received messages by where the sender messaged from.
func ExampleSmsStatsInboundService_ByCountry() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.Inbound.ByCountry(context.Background(), bird.SmsStatsInboundByCountryParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Country, *row.Received)
	}
}

func ExampleSmsStatsInboundService_ByContentType() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.Inbound.ByContentType(context.Background(), bird.SmsStatsInboundByContentTypeParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.ContentType, *row.Received)
	}
}

// ByOperator groups received messages by the sender's mobile operator.
func ExampleSmsStatsInboundService_ByOperator() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.Inbound.ByOperator(context.Background(), bird.SmsStatsInboundByOperatorParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		// Messages whose operator the carrier did not report are excluded, so
		// these rows can sum to less than the inbound summary for the same period.
		fmt.Println(*row.MccMnc, *row.Received)
	}
}

// ByNumber shows which of the workspace's numbers took the traffic.
func ExampleSmsStatsInboundService_ByNumber() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Sms.Stats.Inbound.ByNumber(context.Background(), bird.SmsStatsInboundByNumberParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Number, *row.Received)
	}
}

// List iterates every suppression currently stopping the workspace's messages.
func ExampleSmsSuppressionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for suppression, err := range client.SmsSuppressions.List(context.Background(), bird.SmsSuppressionsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(suppression.Originator, suppression.Destination, *suppression.Reason)
	}
}

// Get reads one suppression by id.
func ExampleSmsSuppressionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	suppression, err := client.SmsSuppressions.Get(context.Background(), "sup_01j9x2k3m4n5p6q7r8s9t0v1w2")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(suppression.Originator, suppression.Destination, *suppression.Blocking)
}

// Add stops one sender from messaging one subscriber.
func ExampleSmsSuppressionsService_Add() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// A suppression covers one sender and one subscriber, so stopping every
	// sender means one call per sender.
	suppression, err := client.SmsSuppressions.Add(context.Background(), bird.SmsSuppressionsAddParams{
		Destination: "+15550001234",
		Originator:  "+15557654321",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(suppression.Id)
}

// Remove ends a manual suppression.
func ExampleSmsSuppressionsService_Remove() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Only a `manual` suppression can be ended: a subscriber's own stop keyword
	// and a carrier's opt-out are refused.
	if err := client.SmsSuppressions.Remove(context.Background(), "sup_01j9x2k3m4n5p6q7r8s9t0v1w2"); err != nil {
		log.Fatal(err)
	}
}

// List shows what a reply to the workspace's numbers does.
func ExampleSmsKeywordRulesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rules, err := client.SmsKeywordRules.List(context.Background(), bird.SmsKeywordRulesListParams{
		Country: "NL", // omit for every country Bird's catalogue covers, plus your own rules
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, rule := range rules.Data {
		fmt.Println(rule.Operation, rule.Keywords)
	}
}

// Get reads one rule, Bird's or the workspace's own.
func ExampleSmsKeywordRulesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rule, err := client.SmsKeywordRules.Get(context.Background(), "skr_01j9x2k3m4n5p6q7r8s9t0v1w2")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rule.Operation, *rule.Reply)
}

// Create overrides Bird's default reply for one country.
func ExampleSmsKeywordRulesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rule, err := client.SmsKeywordRules.Create(context.Background(), bird.SmsKeywordRulesCreateParams{
		Operation: bird.SMSKeywordOperationStop,
		Country:   bird.Value("NL"),
		Reply:     bird.Value("You are unsubscribed from MyBrand. Reply START to resume."),
	})
	if err != nil {
		log.Fatal(err)
	}
	// EffectiveKeywords is Bird's set plus any of your own.
	fmt.Println(rule.Id, *rule.EffectiveKeywords)
}

// Update changes a rule the workspace created.
func ExampleSmsKeywordRulesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Omitting Keywords leaves the set alone; an empty slice clears your
	// additions back to Bird's.
	rule, err := client.SmsKeywordRules.Update(context.Background(), "skr_01j9x2k3m4n5p6q7r8s9t0v1w2", bird.SmsKeywordRulesUpdateParams{
		Reply: bird.Value("You are unsubscribed. Reply START to resume."),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*rule.Reply)
}

// Delete restores Bird's default for that country and operation.
func ExampleSmsKeywordRulesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.SmsKeywordRules.Delete(context.Background(), "skr_01j9x2k3m4n5p6q7r8s9t0v1w2"); err != nil {
		log.Fatal(err)
	}
}

// AvailableList finds numbers on sale in one country. The search is always
// country-scoped, so CountryCode is required.
func ExampleNumbersAvailableService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for candidate, err := range client.Numbers.Available.List(context.Background(), bird.NumbersAvailableListParams{
		CountryCode:  "GB",
		Capabilities: []string{"sms", "voice"},
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(candidate.Number, candidate.NumberType)
	}
}

// Get checks one number is still for sale. A number a carrier supplies is only
// on sale while the carrier still has it, so a 404 means someone else took it.
func ExampleNumbersAvailableService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	candidate, err := client.Numbers.Available.Get(context.Background(), "+447700900201")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(candidate.CountryCode)
}

// Create buys a number. Most orders finish inside the request.
func ExampleNumbersOrdersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	order, err := client.Numbers.Orders.Create(context.Background(), bird.NumbersOrdersCreateParams{
		Number: "+447700900201",
	})
	if err != nil {
		log.Fatal(err)
	}
	// An order that has to wait on a carrier comes back without a NumberId.
	// Poll it until it is completed or failed.
	fmt.Println(order.Status, order.Id)
}

// Get polls an order that did not finish inline.
func ExampleNumbersOrdersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	order, err := client.Numbers.Orders.Get(context.Background(), "nor_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	// FailureReason says what went wrong, and only ever on a failed order.
	fmt.Println(order.Status)
}

// List finds the purchases that did not complete.
func ExampleNumbersOrdersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for order, err := range client.Numbers.Orders.List(context.Background(), bird.NumbersOrdersListParams{
		Status: "failed",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(order.Number)
	}
}

// List walks the numbers allocated to the workspace.
func ExampleNumbersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for allocated, err := range client.Numbers.List(context.Background(), bird.NumbersListParams{
		CountryCode: "GB",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(allocated.Number, allocated.Kind, allocated.Status)
	}
}

// Get reads one number allocated to the workspace.
func ExampleNumbersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	allocated, err := client.Numbers.Get(context.Background(), "nda_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	// A country that asks for ownership paperwork answers on Ownership; most
	// answer nil.
	fmt.Println(allocated.Status)
}

// Release gives a dedicated number back, stopping its recurring charge.
func ExampleNumbersService_Release() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Only a dedicated number can be released; a shared one answers E14002.
	if err := client.Numbers.Release(context.Background(), "nda_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// Cancel releases a dedicated number at the end of its billing period.
func ExampleNumbersService_Cancel() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// A billed number stays yours until its paid period ends, then is released;
	// releases_at says when. One with no subscription is released now.
	allocated, err := client.Numbers.Cancel(context.Background(), "nda_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(allocated.ReleasesAt)
}

// List looks up the messaging preferences recorded for one handle on one
// channel.
func ExamplePreferencesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for pref, err := range client.Preferences.List(context.Background(), bird.PreferencesListParams{
		Channel: bird.PreferenceChannelSms,
		Handle:  "+15550001234",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(pref.Id, *pref.Status)
	}
}

// Get reads one recorded preference by ID.
func ExamplePreferencesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	pref, err := client.Preferences.Get(context.Background(), "prf_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*pref.Status, *pref.Coverage)
}

// Create records a consent grant, with the evidence needed to override a
// stored opt-out on the same number.
func ExamplePreferencesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Preferences.Create(context.Background(), bird.PreferencesCreateParams{
		Channel:     bird.PreferenceChannelEmail,
		Handle:      "recipient@example.com",
		Status:      bird.PreferenceStatusGranted,
		Source:      "signup-form-v2",
		ConsentedAt: time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	// A surviving opt-out or deletion answers Applied false instead of an error.
	if result.Applied != nil && *result.Applied && result.Preference != nil && result.Preference.Status != nil && *result.Preference.Status == bird.PreferenceStatusGranted {
		fmt.Println("grant recorded")
	}
}

// Delete removes a preference statement by ID.
func ExamplePreferencesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Preferences.Delete(context.Background(), "prf_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	// A newer statement recorded since refuses the delete: Applied comes back
	// false and Preference carries the statement that survived.
	switch {
	case result.Applied == nil:
	case !*result.Applied && result.Preference != nil:
		fmt.Println("delete refused, surviving statement:", result.Preference.Id)
	default:
		fmt.Println("deleted")
	}
}

func ExampleLabelsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	labels, err := client.Labels.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, l := range labels.Data {
		fmt.Println(l.Id, l.Name)
	}
}

func ExampleLabelsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	label, err := client.Labels.Get(context.Background(), "lbl_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(label.Name)
}

func ExampleLabelsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	label, err := client.Labels.Create(context.Background(), bird.LabelsCreateParams{
		Name:        "refund-request",
		Color:       bird.Ptr("#E5484D"),
		Description: bird.Ptr("The customer asks for their money back."),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(label.Id)
}

func ExampleLabelsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	label, err := client.Labels.Update(context.Background(), "lbl_01krdgeqcxet5s7t44vh8rt9mg", bird.LabelsUpdateParams{
		Name:  bird.Ptr("refund"),
		Color: bird.Null[string](),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(label.Name)
}

func ExampleLabelsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Labels.Delete(context.Background(), "lbl_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// List reads the messaging preferences recorded for a contact's own handles
// across every channel.
func ExampleContactsPreferencesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for pref, err := range client.Contacts.Preferences.List(context.Background(), "con_01krdgeqcxet5s7t44vh8rt9mg", bird.ContactsPreferencesListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(*pref.Channel, *pref.Status)
	}
}

func ExampleWorkspaceService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	workspace, err := client.Workspace.Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(workspace.Id, workspace.Name)
}

func ExampleWorkspaceRateLimitsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Workspace limits matter with several workspaces, or one that kept a limit after a deletion.
	limits, err := client.Workspace.RateLimits.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, policy := range limits.Data {
		fmt.Println(policy.Key, policy.Limit, policy.OrganizationLimit)
	}
}

func ExampleWorkspaceQuotasService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	quotas, err := client.Workspace.Quotas.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, quota := range quotas.Data {
		fmt.Println(quota.Key, quota.Limit, quota.OrganizationLimit)
	}
}

// Create returns the signing secret, which is never readable again.
func ExampleWebhooksService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	created, err := client.Webhooks.Create(context.Background(), bird.WebhooksCreateParams{
		URL:         "https://acme.com/hooks/bird",
		Events:      []bird.WebhookEventType{"email.delivered", "email.bounced"},
		Description: bird.Ptr("Delivery pipeline"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(created.Id, created.Secret)
}

// List iterates every webhook endpoint in the workspace.
func ExampleWebhooksService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for endpoint, err := range client.Webhooks.List(context.Background(), bird.WebhooksListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(endpoint.Id, endpoint.Url)
	}
}

// Get returns one endpoint's URL, subscribed events, and delivery status.
func ExampleWebhooksService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	endpoint, err := client.Webhooks.Get(context.Background(), "whk_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(endpoint.Url)
}

// Update replaces the whole subscription set rather than adding to it.
func ExampleWebhooksService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	endpoint, err := client.Webhooks.Update(context.Background(), "whk_123", bird.WebhooksUpdateParams{
		Events: []bird.WebhookEventType{"email.delivered"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(endpoint.Events)
}

// Test delivers a synthetic event to the endpoint.
func ExampleWebhooksService_Test() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Webhooks.Test(context.Background(), "whk_123", bird.WebhooksTestParams{
		EventType: bird.Ptr("email.delivered"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Status)
}

// Attempts is one endpoint's delivery log.
func ExampleWebhooksService_Attempts() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for attempt, err := range client.Webhooks.Attempts(context.Background(), "whk_123", bird.WebhooksAttemptsParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(attempt.Status)
	}
}

// Replay queues redelivery of the endpoint's failed attempts in a window; it
// returns nothing, so the outcome is read back from Attempts.
func ExampleWebhooksService_Replay() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	err = client.Webhooks.Replay(context.Background(), "whk_123", bird.WebhooksReplayParams{
		Since: time.Now().Add(-6 * time.Hour),
	})
	if err != nil {
		log.Fatal(err)
	}
}

// RotateSecret mints a new secret; both old and new sign deliveries for 24
// hours, after which the old one stops.
func ExampleWebhooksService_RotateSecret() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rotated, err := client.Webhooks.RotateSecret(context.Background(), "whk_123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rotated.Secret)
}

// Delete stops delivery to the endpoint.
func ExampleWebhooksService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Webhooks.Delete(context.Background(), "whk_123"); err != nil {
		log.Fatal(err)
	}
}

// List the WhatsApp templates a send can name, with the languages each resolves.
func ExampleWhatsappTemplatesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for tpl, err := range client.Whatsapp.Templates.List(context.Background(), bird.WhatsappTemplatesListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tpl.Id, *tpl.Slug, *tpl.Status)
	}
}

// Read one WhatsApp template by its slug.
func ExampleWhatsappTemplatesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	tpl, err := client.Whatsapp.Templates.Get(context.Background(), "bird_otp")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tpl.DefaultLanguage, *tpl.AvailableLanguages)
}

// Walk one template's submissions, newest first.
func ExampleWhatsappTemplatesVersionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for version, err := range client.Whatsapp.Templates.Versions.List(context.Background(), "bird_otp", bird.WhatsappTemplatesVersionsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(version.Id, len(version.Languages))
	}
}

// Read one version of one template.
func ExampleWhatsappTemplatesVersionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	version, err := client.Whatsapp.Templates.Versions.Get(context.Background(), "bird_otp", "wav_01ky4x8e4genzb7way45txfkm1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(version.Id, len(version.Languages))
}

// See which languages one version holds, without fetching their content.
func ExampleWhatsappTemplatesVersionsLanguagesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	languages, err := client.Whatsapp.Templates.Versions.Languages.List(context.Background(), "bird_otp", "wav_01ky4x8e4genzb7way45txfkm1")
	if err != nil {
		log.Fatal(err)
	}
	for _, l := range languages.Data {
		fmt.Println(l.Language, l.Revision)
	}
}

// Read one language's content blocks.
func ExampleWhatsappTemplatesVersionsLanguagesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	language, err := client.Whatsapp.Templates.Versions.Languages.Get(context.Background(), "bird_otp", "wav_01ky4x8e4genzb7way45txfkm1", "nl-BE")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(language.Language, len(language.Components))
}

// Create a template with its first draft.
func ExampleWhatsappTemplatesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	template, err := client.Whatsapp.Templates.Create(context.Background(), bird.WhatsappTemplatesCreateParams{
		Waba:            "102290129340398",
		Slug:            "order_update",
		Name:            bird.String("Order update"),
		Category:        "utility",
		DefaultLanguage: "en",
		Languages: map[string]bird.WhatsAppTemplateLanguageUpsert{
			"en": {Components: &[]bird.WhatsAppTemplateComponentWrite{{
				Type: "body",
				Text: bird.String("Your order {{order_id}} has shipped."),
				ExampleParameters: &[]bird.WhatsAppTemplateExampleParameterWrite{
					{Type: "text", Name: bird.String("order_id"), Text: bird.String("A-4192")},
				},
			}}},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(template.Id, template.Name)
}

// Rename a template.
func ExampleWhatsappTemplatesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	template, err := client.Whatsapp.Templates.Update(context.Background(), "order_update", bird.WhatsappTemplatesUpdateParams{
		Name: bird.String("Order shipped"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(template.Id, template.Name)
}

// Delete a template.
func ExampleWhatsappTemplatesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.Templates.Delete(context.Background(), "order_update"); err != nil {
		log.Fatal(err)
	}
}

// See when WhatsApp paused a template language or changed its quality rating.
func ExampleWhatsappTemplatesService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for event, err := range client.Whatsapp.Templates.ListEvents(context.Background(), "order_update", bird.WhatsappTemplatesListEventsParams{Language: "en-US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(event.CreatedAt, event.Type, event.Summary)
	}
}

// Copy a built-in template onto your own account.
func ExampleWhatsappTemplatesService_Duplicate() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	copied, err := client.Whatsapp.Templates.Duplicate(context.Background(), "bird_otp", bird.WhatsappTemplatesDuplicateParams{
		Waba: "102290129340398",
		Slug: bird.String("acme_otp"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(copied.Id, copied.Name)
}

// Open a draft to edit.
func ExampleWhatsappTemplatesVersionsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	draft, err := client.Whatsapp.Templates.Versions.Create(context.Background(), "order_update")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(draft.Id)
}

// Discard the open draft.
func ExampleWhatsappTemplatesVersionsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.Templates.Versions.Delete(context.Background(), "order_update", "wav_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// Check the draft, then submit it for review.
func ExampleWhatsappTemplatesVersionsService_Submit() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	draftID := "wav_01krdgeqcxet5s7t44vh8rt9mg"
	check, err := client.Whatsapp.Templates.Versions.Submit(ctx, "order_update", draftID,
		bird.WhatsappTemplatesVersionsSubmitParams{ValidateOnly: bird.Bool(true)})
	if err != nil {
		log.Fatal(err)
	}
	if check.Errors != nil {
		for _, problem := range *check.Errors {
			fmt.Println(*problem.Message)
		}
	}
	if check.Valid != nil && *check.Valid {
		submitted, err := client.Whatsapp.Templates.Versions.Submit(ctx, "order_update", draftID,
			bird.WhatsappTemplatesVersionsSubmitParams{})
		if err != nil {
			log.Fatal(err)
		}
		if submitted.Version != nil {
			fmt.Println(submitted.Version.Id)
		}
	}
}

// Write one language's content.
func ExampleWhatsappTemplatesVersionsLanguagesService_Set() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	saved, err := client.Whatsapp.Templates.Versions.Languages.Set(context.Background(), "order_update", "wav_01krdgeqcxet5s7t44vh8rt9mg", "es",
		bird.WhatsappTemplatesVersionsLanguagesSetParams{
			Components: []bird.WhatsAppTemplateComponentWrite{{
				Type: "body",
				Text: bird.String("Tu pedido {{order_id}} ya fue enviado."),
				ExampleParameters: &[]bird.WhatsAppTemplateExampleParameterWrite{
					{Type: "text", Name: bird.String("order_id"), Text: bird.String("A-4192")},
				},
			}},
		})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*saved.Language, *saved.Revision)
}

// Remove a language from the draft.
func ExampleWhatsappTemplatesVersionsLanguagesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.Templates.Versions.Languages.Delete(context.Background(), "order_update", "wav_01krdgeqcxet5s7t44vh8rt9mg", "es"); err != nil {
		log.Fatal(err)
	}
}

// Undo a language's draft edits.
func ExampleWhatsappTemplatesVersionsLanguagesService_Discard() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	restored, err := client.Whatsapp.Templates.Versions.Languages.Discard(context.Background(), "order_update", "wav_01krdgeqcxet5s7t44vh8rt9mg", "en",
		bird.WhatsappTemplatesVersionsLanguagesDiscardParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*restored.Language, *restored.Revision)
}

// Summary returns outbound delivery and latency totals for a window.
func ExampleWhatsappStatsService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	summary, err := client.Whatsapp.Stats.Summary(context.Background(), bird.WhatsappStatsSummaryParams{
		From:     "2026-08-01",
		To:       "2026-08-31",
		Timezone: "Europe/Amsterdam",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*summary.Delivery.Accepted, *summary.Delivery.Delivered)
}

// Daily returns one row per calendar day in the window.
func ExampleWhatsappStatsService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Whatsapp.Stats.Daily(context.Background(), bird.WhatsappStatsDailyParams{
		From: time.Now().AddDate(0, 0, -7),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Delivery.Accepted)
	}
}

// Hourly returns one row per hour, for a window of at most 30 days.
func ExampleWhatsappStatsService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Whatsapp.Stats.Hourly(context.Background(), bird.WhatsappStatsHourlyParams{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Delivery.Accepted)
	}
}

// ByErrorCode ranks the failure reasons behind undelivered traffic.
func ExampleWhatsappStatsService_ByErrorCode() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.ByErrorCode(context.Background(), bird.WhatsappStatsByErrorCodeParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.ErrorCode, *row.Count)
	}
}

// ByTemplate ranks templates by accepted volume.
func ExampleWhatsappStatsService_ByTemplate() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.ByTemplate(context.Background(), bird.WhatsappStatsByTemplateParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.TemplateId, *row.Delivery.Accepted)
	}
}

// ByTemplateCategory groups outbound counts by Meta's template category.
func ExampleWhatsappStatsService_ByTemplateCategory() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.ByTemplateCategory(context.Background(), bird.WhatsappStatsByTemplateCategoryParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Category, *row.Delivery.Accepted)
	}
}

// ByTag ranks the campaigns and segments sends are tagged with.
func ExampleWhatsappStatsService_ByTag() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.ByTag(context.Background(), bird.WhatsappStatsByTagParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Tag, *row.Delivery.Accepted)
	}
}

// ByPhoneNumber compares how each business sender number performs.
func ExampleWhatsappStatsService_ByPhoneNumber() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.ByPhoneNumber(context.Background(), bird.WhatsappStatsByPhoneNumberParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.PhoneNumber, *row.Delivery.Accepted)
	}
}

// ByCountry ranks destination markets by accepted volume.
func ExampleWhatsappStatsService_ByCountry() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.ByCountry(context.Background(), bird.WhatsappStatsByCountryParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.Country, *row.Delivery.Accepted)
	}
}

// Summary returns how many messages the workspace's numbers received.
func ExampleWhatsappStatsInboundService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	summary, err := client.Whatsapp.Stats.Inbound.Summary(context.Background(), bird.WhatsappStatsInboundSummaryParams{
		From: "2026-05-01",
		To:   "2026-05-31",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*summary.Received)
}

// Daily returns received-message counts, one row per calendar day.
func ExampleWhatsappStatsInboundService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Whatsapp.Stats.Inbound.Daily(context.Background(), bird.WhatsappStatsInboundDailyParams{
		From: time.Now().AddDate(0, 0, -7),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Received)
	}
}

// Hourly returns received-message counts, one row per hour.
func ExampleWhatsappStatsInboundService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	series, err := client.Whatsapp.Stats.Inbound.Hourly(context.Background(), bird.WhatsappStatsInboundHourlyParams{
		From: time.Now().Add(-24 * time.Hour),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, point := range *series.Data {
		fmt.Println(*point.Bucket, *point.Received)
	}
}

// ByPhoneNumber shows which of the workspace's numbers took the traffic.
func ExampleWhatsappStatsInboundService_ByPhoneNumber() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.Inbound.ByPhoneNumber(context.Background(), bird.WhatsappStatsInboundByPhoneNumberParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range *stats.Data {
		fmt.Println(*row.PhoneNumber, *row.Received)
	}
}

// ByAd shows which Click-to-WhatsApp ads started conversations. A post referral
// counts in ByPost instead.
func ExampleWhatsappStatsInboundService_ByAd() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.Inbound.ByAd(context.Background(), bird.WhatsappStatsInboundByAdParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range stats.Data {
		fmt.Println(row.AdId, row.Received)
	}
}

// ByPost shows which posts started conversations. Only referrals whose source
// type is post count. Ads are in ByAd.
func ExampleWhatsappStatsInboundService_ByPost() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Whatsapp.Stats.Inbound.ByPost(context.Background(), bird.WhatsappStatsInboundByPostParams{
		From: time.Now().AddDate(0, -1, 0),
		To:   time.Now(),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range stats.Data {
		fmt.Println(row.PostId, row.Received)
	}
}

// List the workspace's own email templates.
func ExampleEmailTemplatesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for tpl, err := range client.Email.Templates.List(context.Background(), bird.EmailTemplatesListParams{Scope: "workspace"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(*tpl.Slug, tpl.Name)
	}
}

func ExampleEmailTemplatesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	template, err := client.Email.Templates.Create(context.Background(), bird.EmailTemplatesCreateParams{
		Slug:     "welcome-email",
		Category: "transactional",
		Source:   "html",
		Languages: map[string]bird.EmailTemplateLanguageContent{
			"en": {
				Subject:     bird.String("Welcome, {{ first_name }}"),
				PreviewText: bird.String("Your account is ready"),
				Html:        bird.String("<!DOCTYPE html>\n<html>\n<body>\n<p>Hi {{ first_name }}, thanks for signing up.</p>\n</body>\n</html>\n"),
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(template.Id, *template.DraftVersionId)
}

func ExampleEmailTemplatesVersionsLanguagesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	language, err := client.Email.Templates.Versions.Languages.Get(context.Background(),
		"TEMPLATE_ID", "DRAFT_VERSION_ID", "en", bird.EmailTemplatesVersionsLanguagesGetParams{})
	if err != nil {
		log.Fatal(err)
	}
	if language.Content != nil && language.Content.Html != nil {
		fmt.Println(*language.Content.Html)
	}
}

func ExampleEmailTemplatesVersionsService_Submit() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	templateID := "TEMPLATE_ID"
	draftVersionID := "DRAFT_VERSION_ID"
	check, err := client.Email.Templates.Versions.Submit(ctx, templateID, draftVersionID,
		bird.EmailTemplatesVersionsSubmitParams{ValidateOnly: bird.Bool(true)})
	if err != nil {
		log.Fatal(err)
	}
	if check.Errors != nil {
		for _, problem := range *check.Errors {
			fmt.Println(*problem.Message)
		}
	}
	if check.Valid != nil && *check.Valid {
		result, err := client.Email.Templates.Versions.Submit(ctx, templateID, draftVersionID,
			bird.EmailTemplatesVersionsSubmitParams{})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(*result.Version.VersionNumber)
	}
}

// List the WhatsApp numbers this workspace can send from.
func ExampleWhatsappNumbersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for number, err := range client.Whatsapp.Numbers.List(context.Background(), bird.WhatsappNumbersListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(number.Id, number.PhoneNumber, number.Status)
	}
}

// Read one WhatsApp number and the state WhatsApp reports for it.
func ExampleWhatsappNumbersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	number, err := client.Whatsapp.Numbers.Get(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(number.PhoneNumber, number.Status)
}

// Connect a number the workspace holds with Bird to WhatsApp.
func ExampleWhatsappNumbersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	number, err := client.Whatsapp.Numbers.Create(context.Background(), bird.WhatsappNumbersCreateParams{
		NumberID: "nda_01krdgeqcxet5s7t44vh8rt9mg",
		Name:     bird.String("Support US"),
	})
	if err != nil {
		log.Fatal(err)
	}
	// preparing; read it back until awaiting_signup, then open finish_setup_url.
	fmt.Println(*number.Id, *number.Status)
}

// Rename a WhatsApp number and turn conversations on for it.
func ExampleWhatsappNumbersService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	number, err := client.Whatsapp.Numbers.Update(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappNumbersUpdateParams{
		Name:                 bird.String("Support US"),
		ConversationsEnabled: bird.Bool(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*number.Name, *number.ConversationsEnabled)
}

// Disconnect a WhatsApp number from the workspace.
func ExampleWhatsappNumbersService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.Numbers.Delete(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// Read the business profile WhatsApp shows to people a number messages.
func ExampleWhatsappNumbersProfileService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	profile, err := client.Whatsapp.Numbers.Profile.Get(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	if profile.Description != nil {
		fmt.Println(*profile.Description)
	}
}

// Check whether people can call a WhatsApp number.
func ExampleWhatsappNumbersCallingService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	calling, err := client.Whatsapp.Numbers.Calling.Get(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(calling.Enabled, calling.PermissionMode)
}

// Turn calling on for a WhatsApp number and show its call button in two countries.
func ExampleWhatsappNumbersCallingService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	calling, err := client.Whatsapp.Numbers.Calling.Update(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappNumbersCallingUpdateParams{
		Enabled: bird.Bool(true),
		CallButton: &bird.WhatsAppNumberCallButton{
			Enabled:   true,
			Countries: bird.Value([]bird.CountryCode{"NL", "BE"}),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(calling.Enabled)
}

// Follow how a WhatsApp number reached its current state.
func ExampleWhatsappNumbersService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for event, err := range client.Whatsapp.Numbers.ListEvents(context.Background(), "wan_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappNumbersListEventsParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(event.CreatedAt, event.Type, event.Summary)
	}
}

// List the WhatsApp Business Accounts this workspace holds.
func ExampleWhatsappBusinessAccountsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for account, err := range client.Whatsapp.BusinessAccounts.List(context.Background(), bird.WhatsappBusinessAccountsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(account.Id, account.Name, account.Status)
	}
}

// Read one WhatsApp Business Account and Meta's reviews of the business.
func ExampleWhatsappBusinessAccountsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	account, err := client.Whatsapp.BusinessAccounts.Get(context.Background(), "waa_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(account.Name, account.Status)
}

func ExampleWhatsappKeywordRulesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rules, err := client.Whatsapp.KeywordRules.List(context.Background(), bird.WhatsappKeywordRulesListParams{
		Operation: "opt_out", // omit for both operations, Bird's rules and your own
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, rule := range rules.Data {
		fmt.Println(rule.Scope, rule.EffectiveKeywords)
	}
}

// Bird's own rules and a workspace's share the wkr_ id space; Scope tells them apart.
func ExampleWhatsappKeywordRulesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rule, err := client.Whatsapp.KeywordRules.Get(context.Background(), "wkr_01m2kj8x4te9p0rr7e5w2n1abc")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rule.Scope, rule.Reply)
}

func ExampleWhatsappKeywordRulesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	rule, err := client.Whatsapp.KeywordRules.Create(context.Background(), bird.WhatsappKeywordRulesCreateParams{
		Operation: "opt_out",
		Country:   bird.String("US"), // the SENDER's country, from their own number
		Reply:     bird.String("You're off the list. ACME Courier won't message you again."),
	})
	if err != nil {
		log.Fatal(err)
	}
	// EffectiveKeywords is Bird's set plus any of your own.
	fmt.Println(rule.Id, rule.EffectiveKeywords)
}

func ExampleWhatsappKeywordRulesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Omitting keywords leaves the set alone; an empty slice clears your
	// additions back to Bird's.
	rule, err := client.Whatsapp.KeywordRules.Update(context.Background(),
		"wkr_01m2kj8x4te9p0rr7e5w2n1abc", bird.WhatsappKeywordRulesUpdateParams{
			Keywords: []string{"no more texts", "remove me"},
		})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rule.EffectiveKeywords)
}

// The next rule in the ladder answers the scope, which is another rule of yours if you
// hold a less specific one.
func ExampleWhatsappKeywordRulesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.KeywordRules.Delete(context.Background(),
		"wkr_01m2kj8x4te9p0rr7e5w2n1abc"); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailCompetitiveBrandsService_Search() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	report, err := client.Email.Competitive.Brands.Search(ctx, bird.EmailCompetitiveBrandsSearchParams{Q: "Everlane"})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveWatchlistService_Get() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	report, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveWatchlistBrandsService_Create() {
	// Requires competitive:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	matches, err := client.Email.Competitive.Brands.Search(ctx, bird.EmailCompetitiveBrandsSearchParams{Q: "Everlane"})
	if err != nil {
		log.Fatal(err)
	}
	brandID := ""
	if matches.Data != nil {
		for _, match := range *matches.Data {
			if match.Name != nil && *match.Name == "Everlane" && match.BrandId != nil {
				brandID = string(*match.BrandId)
				break
			}
		}
	}
	if brandID == "" {
		log.Fatal("No exact Everlane match")
	}
	report, err := client.Email.Competitive.Watchlist.Brands.Create(ctx, bird.EmailCompetitiveWatchlistBrandsCreateParams{BrandID: brandID})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveWatchlistBrandsService_Get() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	watchlist, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	watchlistBrandID := ""
	if watchlist.Data != nil {
		for _, row := range *watchlist.Data {
			if row.Name != nil && *row.Name == "Everlane" && row.WatchlistBrandId != nil {
				watchlistBrandID = string(*row.WatchlistBrandId)
				break
			}
		}
	}
	if watchlistBrandID == "" {
		log.Fatal("Add Everlane to the watchlist first")
	}
	report, err := client.Email.Competitive.Watchlist.Brands.Get(ctx, watchlistBrandID, bird.EmailCompetitiveWatchlistBrandsGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveWatchlistBrandsService_SendTime() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	watchlist, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	watchlistBrandID := ""
	if watchlist.Data != nil {
		for _, row := range *watchlist.Data {
			if row.Name != nil && *row.Name == "Everlane" && row.WatchlistBrandId != nil {
				watchlistBrandID = string(*row.WatchlistBrandId)
				break
			}
		}
	}
	if watchlistBrandID == "" {
		log.Fatal("Add Everlane to the watchlist first")
	}
	report, err := client.Email.Competitive.Watchlist.Brands.SendTime(ctx, watchlistBrandID, bird.EmailCompetitiveWatchlistBrandsSendTimeParams{Timezone: "UTC"})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveWatchlistBrandsService_Delete() {
	// Requires competitive:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	watchlist, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	watchlistBrandID := ""
	if watchlist.Data != nil {
		for _, row := range *watchlist.Data {
			if row.Name != nil && *row.Name == "Everlane" && row.WatchlistBrandId != nil {
				watchlistBrandID = string(*row.WatchlistBrandId)
				break
			}
		}
	}
	if watchlistBrandID == "" {
		log.Fatal("Add Everlane to the watchlist first")
	}
	err = client.Email.Competitive.Watchlist.Brands.Delete(ctx, watchlistBrandID)
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailCompetitiveWatchlistService_Notable() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	report, err := client.Email.Competitive.Watchlist.Notable(ctx, bird.EmailCompetitiveWatchlistNotableParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveService_VolumeSeries() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	watchlist, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	watchlistBrandID := ""
	if watchlist.Data != nil {
		for _, row := range *watchlist.Data {
			if row.Name != nil && *row.Name == "Everlane" && row.WatchlistBrandId != nil {
				watchlistBrandID = string(*row.WatchlistBrandId)
				break
			}
		}
	}
	if watchlistBrandID == "" {
		log.Fatal("Add Everlane to the watchlist first")
	}
	report, err := client.Email.Competitive.VolumeSeries(ctx, bird.EmailCompetitiveVolumeSeriesParams{Range: 30, BrandIDs: []bird.CompetitiveWatchlistBrandID{bird.CompetitiveWatchlistBrandID(watchlistBrandID)}})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveService_PricingEstimate() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	estimate, err := client.Email.Competitive.PricingEstimate(context.Background(), bird.EmailCompetitivePricingEstimateParams{Operation: "watchlist"})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(estimate, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveDeclarationService_Get() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	declaration, err := client.Email.Competitive.Declaration.Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(declaration, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveDeclarationService_Suggestions() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	found, err := client.Email.Competitive.Declaration.Suggestions(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, company := range found.Suggestions {
		fmt.Println(company.CompanyId, company.CompanyName, company.AnchorDomains)
	}
}

func ExampleEmailCompetitiveDeclarationService_Set() {
	// Requires competitive:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	found, err := client.Email.Competitive.Declaration.Suggestions(ctx)
	if err != nil {
		log.Fatal(err)
	}
	var companyID, anchor string
	for _, company := range found.Suggestions {
		if company.CompanyName == "Acme Group" && len(company.AnchorDomains) > 0 {
			companyID, anchor = company.CompanyId, company.AnchorDomains[0]
			break
		}
	}
	if companyID == "" {
		log.Fatal("Acme Group is not among the suggestions")
	}
	declaration, err := client.Email.Competitive.Declaration.Set(ctx, bird.EmailCompetitiveDeclarationSetParams{
		Status:       bird.EmailCompetitiveDeclarationUpdateStatusInPanel,
		CompanyID:    &companyID,
		AnchorDomain: &anchor,
	})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(declaration, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveExploreService_Search() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	found, err := client.Email.Competitive.Explore.Search(context.Background(), bird.EmailCompetitiveExploreSearchParams{Q: "J Crew"})
	if err != nil {
		log.Fatal(err)
	}
	for _, brand := range found.Brands {
		fmt.Println(brand.BrandId, brand.Name)
	}
}

func ExampleEmailCompetitiveExploreBrandsService_Get() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	brand, err := client.Email.Competitive.Explore.Brands.Get(context.Background(), "7558")
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range brand.Domains {
		fmt.Println(d.Domain, d.ProjectedVolume)
	}
}

func ExampleEmailCompetitiveExploreCompaniesBrandsService_List() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for brand, err := range client.Email.Competitive.Explore.Companies.Brands.List(context.Background(), "5048", bird.EmailCompetitiveExploreCompaniesBrandsListParams{Limit: 25}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(brand.BrandId, brand.Name)
	}
}

func ExampleEmailCompetitiveExploreIndustriesBrandsService_List() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	seen := 0
	for brand, err := range client.Email.Competitive.Explore.Industries.Brands.List(context.Background(), "8", bird.EmailCompetitiveExploreIndustriesBrandsListParams{Limit: 100}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(brand.BrandId, brand.Name)
		// An industry can hold over a thousand brands; search by name for a particular one.
		if seen++; seen == 100 {
			break
		}
	}
}

func ExampleEmailCompetitiveExploreService_EstimateRead() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	estimate, err := client.Email.Competitive.Explore.EstimateRead(context.Background(), bird.EmailCompetitiveExploreEstimateReadParams{
		Operation: "measure",
		Domain:    bird.Ptr("e.jcrew.com"),
		Metrics:   []bird.EmailCompetitiveExploreMetric{"volume", "placement"},
	})
	if err != nil {
		log.Fatal(err)
	}
	if estimate.BlockedBy != nil {
		fmt.Println("the run would be refused:", *estimate.BlockedBy)
	}
	if estimate.Price != nil {
		fmt.Println(estimate.Price.GrossAmount.Amount, estimate.Price.GrossAmount.CurrencyCode)
	}
}

func ExampleEmailCompetitiveExploreDomainsMeasuresService_Get() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit per metric: price it first with Explore.Estimate.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	measures, err := client.Email.Competitive.Explore.Domains.Measures.Get(context.Background(), "e.jcrew.com", bird.EmailCompetitiveExploreDomainsMeasuresGetParams{
		Metrics: []bird.EmailCompetitiveExploreMetric{"volume", "placement"},
	})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(measures, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveExploreDomainsOverlapService_Get() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit per named domain the panel answers for: price it first with Explore.Estimate.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	overlap, err := client.Email.Competitive.Explore.Domains.Overlap.Get(context.Background(), "mail.jcrew.com", bird.EmailCompetitiveExploreDomainsOverlapGetParams{
		With: []bird.EmailCompetitiveExploreDomain{"email.oldnavy.com", "e.loft.com"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range overlap.Data {
		fmt.Println(row.Domain, row.OverlapRate)
	}
	fmt.Println("not compared:", overlap.Missing)
}

func ExampleEmailCompetitiveExploreDomainsCompetingAudiencesService_Get() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit: price it first with Explore.Estimate.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	audiences, err := client.Email.Competitive.Explore.Domains.CompetingAudiences.Get(context.Background(), "mail.jcrew.com", bird.EmailCompetitiveExploreDomainsCompetingAudiencesGetParams{})
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range audiences.Data {
		fmt.Println(row.Domain, row.OverlapRate)
	}
}

func ExampleEmailCompetitiveExploreService_Research() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit for the whole list: price it first with Explore.EstimateRead with operation domain_research and the same domains.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	research, err := client.Email.Competitive.Explore.Research(context.Background(), bird.EmailCompetitiveExploreResearchParams{
		Domains: []bird.EmailCompetitiveExploreDomain{"mail.jcrew.com", "e.jcrew.com", "news.unknown-sender.com"},
	})
	if err != nil {
		log.Fatal(err)
	}
	// An average per day over research.Period, repeated for every domain of a brand: never add rows.
	for _, row := range research.Data {
		for _, brand := range row.Brands {
			fmt.Println(row.Domain, brand.Name, brand.ProjectedVolumeAverage)
		}
	}
}

func ExampleEmailCompetitiveExploreDomainsCampaignsService_ListPage() {
	// Requires competitive:read permission in the target workspace.
	// Each page is charged one unit: price it first with Explore.Estimate, then read one page.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	page, err := client.Email.Competitive.Explore.Domains.Campaigns.ListPage(context.Background(), "e.jcrew.com", bird.EmailCompetitiveExploreDomainsCampaignsListParams{Limit: 25}, "")
	if err != nil {
		log.Fatal(err)
	}
	for _, campaign := range page.Data {
		fmt.Println(*campaign.Id, *campaign.SentAt, *campaign.Subject)
	}
	// The next page is another charged read: pass page.NextCursor as startingAfter to buy it.
}

func ExampleEmailCompetitiveExploreCampaignsService_Get() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit: the campaign list already carries these figures.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	campaign, err := client.Email.Competitive.Explore.Campaigns.Get(context.Background(), "3914827265", bird.EmailCompetitiveExploreCampaignsGetParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(campaign.Subject, campaign.Reach)
}

func ExampleEmailCompetitiveExploreCampaignsService_Search() {
	// Requires competitive:read permission in the target workspace.
	// Reads one page, charged one unit: price it first with Explore.Estimate. Own campaigns
	// are left out, so a page can hold fewer rows than its size.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	page, err := client.Email.Competitive.Explore.Campaigns.SearchPage(context.Background(), bird.EmailCompetitiveExploreCampaignsSearchParams{Subject: "winter sale", OnlyCommercial: true, Limit: 25}, "")
	if err != nil {
		log.Fatal(err)
	}
	for _, campaign := range page.Data {
		fmt.Println(campaign.SendingDomain, campaign.Subject)
	}
}

func ExampleEmailCompetitiveExploreIPsService_Get() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit: price it first with Explore.Estimate.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ip, err := client.Email.Competitive.Explore.IPs.Get(context.Background(), "13.110.210.245", bird.EmailCompetitiveExploreIPsGetParams{})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(ip, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailCompetitiveExploreIPRangesTotalService_Get() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit: price it first with Explore.Estimate.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	total, err := client.Email.Competitive.Explore.IPRanges.Total.Get(context.Background(), "13.110.210.0", bird.EmailCompetitiveExploreIPRangesTotalGetParams{
		LastBlock: bird.Int(255),
	})
	if err != nil {
		log.Fatal(err)
	}
	if total.ProjectedInbox != nil {
		fmt.Println("projected inbox:", *total.ProjectedInbox)
	}
}

func ExampleEmailCompetitiveExploreIPRangesIPsService_List() {
	// Requires competitive:read permission in the target workspace.
	// Charged one unit for the whole range: price it first with Explore.Estimate.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	scan, err := client.Email.Competitive.Explore.IPRanges.IPs.List(context.Background(), "13.110.210.0", bird.EmailCompetitiveExploreIPRangesIPsListParams{
		LastBlock: bird.Int(255),
	})
	if err != nil {
		log.Fatal(err)
	}
	if scan.Data != nil {
		for _, row := range *scan.Data {
			if row.Ip != nil && row.Domains != nil {
				fmt.Println(*row.Ip, *row.Domains)
			}
		}
	}
}

func ExampleEmailCompetitiveWatchlistBrandsCampaignsService_List() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	watchlist, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	watchlistBrandID := ""
	if watchlist.Data != nil {
		for _, row := range *watchlist.Data {
			if row.Name != nil && *row.Name == "Everlane" && row.WatchlistBrandId != nil {
				watchlistBrandID = string(*row.WatchlistBrandId)
				break
			}
		}
	}
	if watchlistBrandID == "" {
		log.Fatal("Add Everlane to the watchlist first")
	}
	for campaign, err := range client.Email.Competitive.Watchlist.Brands.Campaigns.List(ctx, watchlistBrandID, bird.EmailCompetitiveWatchlistBrandsCampaignsListParams{Range: 30, Limit: 25}) {
		if err != nil {
			log.Fatal(err)
		}
		if campaign.Id != nil {
			fmt.Println(*campaign.Id)
		}
	}
}

func ExampleEmailCompetitiveWatchlistBrandsCampaignsService_Get() {
	// Requires competitive:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	watchlist, err := client.Email.Competitive.Watchlist.Get(ctx, bird.EmailCompetitiveWatchlistGetParams{Range: 30})
	if err != nil {
		log.Fatal(err)
	}
	watchlistBrandID := ""
	if watchlist.Data != nil {
		for _, row := range *watchlist.Data {
			if row.Name != nil && *row.Name == "Everlane" && row.WatchlistBrandId != nil {
				watchlistBrandID = string(*row.WatchlistBrandId)
				break
			}
		}
	}
	if watchlistBrandID == "" {
		log.Fatal("Add Everlane to the watchlist first")
	}
	campaignID := ""
	for campaign, err := range client.Email.Competitive.Watchlist.Brands.Campaigns.List(ctx, watchlistBrandID, bird.EmailCompetitiveWatchlistBrandsCampaignsListParams{Range: 30, Limit: 1}) {
		if err != nil {
			log.Fatal(err)
		}
		if campaign.Id != nil {
			campaignID = *campaign.Id
			break
		}
	}
	if campaignID == "" {
		log.Fatal("No captured campaigns")
	}
	report, err := client.Email.Competitive.Watchlist.Brands.Campaigns.Get(ctx, watchlistBrandID, campaignID, bird.EmailCompetitiveWatchlistBrandsCampaignsGetParams{})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsDomainsService_List() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Limit: 25}) {
		if err != nil {
			log.Fatal(err)
		}
		encoded, err := json.Marshal(domain)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(string(encoded))
	}
}

func ExampleEmailInboxInsightsDomainsService_Update() {
	// Requires inbox_insights:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.Domains.Update(ctx, sendingDomain, bird.EmailInboxInsightsDomainsUpdateParams{Monitored: bird.Bool(false)})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsDomainMonitoringService_Upsert() {
	// Requires inbox_insights:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	report, err := client.Email.InboxInsights.DomainMonitoring.Upsert(ctx)
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsService_Placement() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.Placement(ctx, bird.EmailInboxInsightsPlacementParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsService_Authentication() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.Authentication(ctx, bird.EmailInboxInsightsAuthenticationParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsService_Complaints() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.Complaints(ctx, bird.EmailInboxInsightsComplaintsParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsService_SpamTraps() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.SpamTraps(ctx, bird.EmailInboxInsightsSpamTrapsParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsService_Blocklists() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.Blocklists(ctx, bird.EmailInboxInsightsBlocklistsParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

func ExampleEmailInboxInsightsBenchmarksService_Industry() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.Benchmarks.Industry(ctx, bird.EmailInboxInsightsBenchmarksIndustryParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}

// Create a group on a business number that holds Official Business Account
// status; the group starts pending and gains its invite link when WhatsApp
// confirms it.
func ExampleWhatsappGroupsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Whatsapp.Groups.Create(context.Background(), bird.WhatsappGroupsCreateParams{
		WhatsappNumberID: "wan_01krdgeqcxet5s7t44vh8rt9mg",
		Subject:          "Norwood Fleet — Tuesday route",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.Id, group.Status) // pending; read it back for the invite link
}

// Walk the workspace's groups, newest first.
func ExampleWhatsappGroupsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for group, err := range client.Whatsapp.Groups.List(context.Background(), bird.WhatsappGroupsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(group.Id, group.Subject, group.ParticipantCount)
	}
}

// Read one group back until it is active, which is when the invite link exists.
func ExampleWhatsappGroupsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Whatsapp.Groups.Get(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.Status, len(*group.Participants))
}

// Rename a group. The change is accepted here and applied at WhatsApp, so read
// the group back to see it land.
func ExampleWhatsappGroupsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Whatsapp.Groups.Update(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappGroupsUpdateParams{
		Subject: bird.String("Norwood Fleet — Wednesday route"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.LastOperation.Status) // pending until WhatsApp reports back
}

// Delete a group. Everyone loses access, including your own business number.
func ExampleWhatsappGroupsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Whatsapp.Groups.Delete(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.LastOperation.Status)
}

// Issue a new invite link, invalidating every link handed out before.
func ExampleWhatsappGroupsInviteLinkService_Rotate() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	link, err := client.Whatsapp.Groups.InviteLink.Rotate(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(link.InviteLink) // every earlier link has stopped working
}

// Remove someone from a group. This cannot be undone: WhatsApp blocks them from
// rejoining by invite link, and nothing adds a participant back.
func ExampleWhatsappGroupsParticipantsService_Remove() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Whatsapp.Groups.Participants.Remove(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", "BR.1566655121691972")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(*group.Participants))
}

// List the people waiting to be let into a group, oldest first.
func ExampleWhatsappGroupsJoinRequestsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for request, err := range client.Whatsapp.Groups.JoinRequests.List(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappGroupsJoinRequestsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(request.Id, request.Bsuid)
	}
}

// Approve join requests in a batch. Each is decided on its own, so read the
// result rather than the status code.
func ExampleWhatsappGroupsJoinRequestsService_Approve() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Whatsapp.Groups.JoinRequests.Approve(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappGroupsJoinRequestsApproveParams{
		JoinRequestIDs: []string{"wgj_01krdgeqcxet5s7t44vh8rt9mg"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(*result.Decided), len(*result.Failed))
}

// Reject join requests in a batch, with the same part-applied result.
func ExampleWhatsappGroupsJoinRequestsService_Reject() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Whatsapp.Groups.JoinRequests.Reject(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappGroupsJoinRequestsRejectParams{
		JoinRequestIDs: []string{"wgj_01krdgeqcxet5s7t44vh8rt9mg"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, failure := range *result.Failed {
		fmt.Println(failure.JoinRequestId, failure.Error.Description)
	}
}

// Pin a message to the top of the group's chat. A group holds 3 pins; a fourth
// unpins the oldest rather than failing.
func ExampleWhatsappGroupsPinsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	pin, err := client.Whatsapp.Groups.Pins.Create(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappGroupsPinsCreateParams{
		MessageID: "wam_01kya19eknftrs2s6p82asmvnh",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(pin.PinnedUntil)
}

// Unpin a message early. Repeating the call is safe.
func ExampleWhatsappGroupsPinsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Whatsapp.Groups.Pins.Delete(context.Background(), "wag_01krdgeqcxet5s7t44vh8rt9mg", "wam_01kya19eknftrs2s6p82asmvnh")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(*group.PinnedMessages))
}

func ExampleWhatsappSuppressionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for suppression, err := range client.Whatsapp.Suppressions.List(context.Background(), bird.WhatsappSuppressionsListParams{
		Address: "+15550001234", // one complete address, matched exactly; a partial number returns nothing
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(suppression.Address, suppression.Reason)
	}
}

// Resolves a record that has already ended, which the list leaves out.
func ExampleWhatsappSuppressionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	suppression, err := client.Whatsapp.Suppressions.Get(context.Background(), "was_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(suppression.Reason, suppression.EndedAt)
}

// Checks whether one contact agreed to calls from one of your numbers. An empty
// list only means none matches this identifier: try the contact's other one
// (phone number or BSUID) before asking again.
func ExampleWhatsappCallingPermissionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for permission, err := range client.Whatsapp.CallingPermissions.List(context.Background(), bird.WhatsappCallingPermissionsListParams{
		From: "+15550001234", // your WhatsApp number
		To:   "+15550001111", // the contact's phone number or BSUID
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(permission.Id, permission.IsPermanent, permission.ExpiresAt)
	}
}

func ExampleWhatsappCallingPermissionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	permission, err := client.Whatsapp.CallingPermissions.Get(context.Background(), "wacp_01kc3m9z7ffqsv5d0c4cwg8xhn")
	if err != nil {
		log.Fatal(err) // a rejected, withdrawn or expired permission is a not-found error
	}
	fmt.Println(permission.From, permission.IsPermanent, permission.ExpiresAt)
}

func ExampleWhatsappSuppressionsService_Add() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	waba := "102290129340398"
	suppression, err := client.Whatsapp.Suppressions.Add(context.Background(), bird.WhatsappSuppressionsAddParams{
		Address: "+15550001234",
		// Omit Waba to block the address for the whole workspace, whichever account
		// sends. With it, your other accounts keep reaching them, and the same
		// address for two accounts is two records.
		Waba: &waba,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(suppression.Id, suppression.AppliesTo)
}

// Only a manual suppression can be ended; a recipient's own opt-out is theirs
// to reverse. The record is kept and still reads back by id.
func ExampleWhatsappSuppressionsService_Remove() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Whatsapp.Suppressions.Remove(context.Background(), "was_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleLookupService_EmailBatch() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	answer, err := client.Lookup.EmailBatch(context.Background(), bird.LookupEmailBatchParams{
		Emails: []string{"aisha.khan@example.com", "not-an-email"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range *answer.Data {
		fmt.Println(*item.Email, *item.Result)
	}
}

func ExampleVoiceTrunksService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	trunk, err := client.Voice.Trunks.Create(context.Background(), bird.VoiceTrunksCreateParams{
		Name:               "Lisbon office",
		SipTrunkingEnabled: bird.Ptr(true),
		DidDeliveryEnabled: bird.Ptr(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(trunk.Id, trunk.Domain)
}

func ExampleVoiceTrunksService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	trunk, err := client.Voice.Trunks.Get(context.Background(), "trunk-id")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(trunk.Name, trunk.DidDeliveryEnabled, trunk.SipTrunkingEnabled)
}

func ExampleVoiceTrunksService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Voice.Trunks.Delete(context.Background(), "trunk-id"); err != nil {
		log.Fatal(err)
	}
}

func ExampleVoiceTrunksGatewaysService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	gateways, err := client.Voice.Trunks.Gateways.List(context.Background(), "TRUNK_ID")
	if err != nil {
		log.Fatal(err)
	}
	for _, gateway := range gateways.Data {
		fmt.Println(gateway.Id, gateway.Priority)
	}
}

func ExampleVoiceTrunksGatewaysService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	gateway, err := client.Voice.Trunks.Gateways.Get(context.Background(), "TRUNK_ID", "GATEWAY_ID")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(gateway.Id, gateway.Priority)
}

func ExampleVoiceTrunksGatewaysService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	gateway, err := client.Voice.Trunks.Gateways.Create(context.Background(), "TRUNK_ID", bird.VoiceTrunksGatewaysCreateParams{
		SipURI:            "sip:pbx.example.com:5060",
		Priority:          0,
		DestinationFormat: bird.Ptr("1234#{number}"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(gateway.Id, gateway.Priority)
}

func ExampleVoiceTrunksGatewaysService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	gateway, err := client.Voice.Trunks.Gateways.Update(context.Background(), "TRUNK_ID", "GATEWAY_ID", bird.VoiceTrunksGatewaysUpdateParams{
		Priority: bird.Ptr(10),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(gateway.Id, gateway.Priority)
}

func ExampleVoiceTrunksGatewaysService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Voice.Trunks.Gateways.Delete(context.Background(), "TRUNK_ID", "GATEWAY_ID"); err != nil {
		log.Fatal(err)
	}
}

func ExampleVoiceRingGroupsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	groups, err := client.Voice.RingGroups.List(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	for _, group := range groups.Data {
		fmt.Println(group.Id, group.Name, group.OnlineMemberCount)
	}
}

func ExampleVoiceRingGroupsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Voice.RingGroups.Get(context.Background(), "RING_GROUP_ID")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.Id, group.Name, group.OnlineMemberCount)
}

func ExampleVoiceRingGroupsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Voice.RingGroups.Create(context.Background(), bird.VoiceRingGroupsCreateParams{
		Name: "Support",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.Id, group.Name)
}

func ExampleVoiceRingGroupsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	group, err := client.Voice.RingGroups.Update(context.Background(), "RING_GROUP_ID", bird.VoiceRingGroupsUpdateParams{
		Name: "Tier 2 support",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(group.Id, group.Name)
}

func ExampleVoiceRingGroupsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Voice.RingGroups.Delete(context.Background(), "RING_GROUP_ID"); err != nil {
		log.Fatal(err)
	}
}

func ExampleVoiceRingGroupsMembersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	members, err := client.Voice.RingGroups.Members.List(context.Background(), "RING_GROUP_ID")
	if err != nil {
		log.Fatal(err)
	}
	for _, member := range members.Data {
		user, err := member.AsVoiceRingGroupUserMember()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(user.UserId)
	}
}

func ExampleVoiceRingGroupsMembersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	member, err := client.Voice.RingGroups.Members.Create(context.Background(), "RING_GROUP_ID", bird.VoiceRingGroupsMembersCreateParams{
		UserID: "USER_ID",
	})
	if err != nil {
		log.Fatal(err)
	}
	user, err := member.AsVoiceRingGroupUserMember()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.UserId)
}

func ExampleVoiceRingGroupsMembersService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Voice.RingGroups.Members.Delete(context.Background(), "RING_GROUP_ID", "USER_ID"); err != nil {
		log.Fatal(err)
	}
}

func ExampleVoiceNumbersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for number, err := range client.Voice.Numbers.List(context.Background(), bird.VoiceNumbersListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(number.Id, number.PhoneNumber, number.CountryCode)
	}
}

func ExampleVoiceNumbersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	number, err := client.Voice.Numbers.Get(context.Background(), "number-id")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(number.PhoneNumber, number.Directions)
}

func ExampleVoiceNumbersService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	number, err := client.Voice.Numbers.Update(context.Background(), "number-id", bird.VoiceNumbersUpdateParams{
		Name: bird.Value("Support line"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(number.Id, number.Name)
}

func ExampleVoiceVerifiedNumbersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for verifiedNumber, err := range client.Voice.VerifiedNumbers.List(context.Background(), bird.VoiceVerifiedNumbersListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(verifiedNumber.Id, verifiedNumber.PhoneNumber, verifiedNumber.Status)
	}
}

func ExampleVoiceVerifiedNumbersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	verifiedNumber, err := client.Voice.VerifiedNumbers.Get(context.Background(), "vvn_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verifiedNumber.PhoneNumber, verifiedNumber.Status, verifiedNumber.VerifiedAt)
}

func ExampleVoiceVerifiedNumbersService_Verify() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	verifiedNumber, err := client.Voice.VerifiedNumbers.Verify(context.Background(), "vvn_01krdgeqcxet5s7t44vh8rt9mg", bird.VoiceVerifiedNumbersVerifyParams{
		Code: bird.Ptr("123456"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verifiedNumber.Id, verifiedNumber.Status)
}

func ExampleVoiceVerifiedNumbersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// This places a verification call to the number that reads out a code.
	verifiedNumber, err := client.Voice.VerifiedNumbers.Create(context.Background(), bird.VoiceVerifiedNumbersCreateParams{
		PhoneNumber: "+14155551234",
		Name:        bird.Ptr("Support line"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verifiedNumber.Id, verifiedNumber.Status)
}

func ExampleVoiceVerifiedNumbersService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	verifiedNumber, err := client.Voice.VerifiedNumbers.Update(context.Background(), "vvn_01krdgeqcxet5s7t44vh8rt9mg", bird.VoiceVerifiedNumbersUpdateParams{
		Name: bird.Value("Sales line"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if verifiedNumber.Name != nil {
		fmt.Println(*verifiedNumber.Name)
	}
}

func ExampleVoiceVerifiedNumbersService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Voice.VerifiedNumbers.Delete(context.Background(), "vvn_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleVoiceDestinationsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	destinations, err := client.Voice.Destinations.Update(context.Background(), bird.VoiceDestinationsUpdateParams{
		Destinations: []bird.DestinationSetting{{CountryCode: "PT", Enabled: bird.Bool(true)}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(destinations.Data))
}

func ExampleVoiceCallsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	call, err := client.Voice.Calls.Create(context.Background(), bird.VoiceCallsCreateParams{
		From: "+12025550100",
		To:   "+12025550101",
		Sequence: bird.CreateVoiceCallSequenceRequest{
			Id:          bird.Ptr("vsq_01krdgeqcxet5s7t44vh8rt9mg"),
			EntryNodeId: "start",
			TriggerData: map[string]any{},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(call.Id, call.InitialLegId)
}

func ExampleEmailStatsService_QueryPage() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	stats, err := client.Email.Stats.QueryPage(context.Background(), bird.EmailStatsQueryParams{
		From:    "2026-09-23",
		To:      "2026-09-24",
		Metrics: []bird.EmailStatsQueryMetric{"delivered", "bounce_rate"},
		GroupBy: bird.Ptr(bird.EmailStatsQueryDimension("recipient_domain")),
		Grain:   bird.Ptr(bird.EmailStatsQueryGrain("week")),
		Limit:   bird.Ptr(25),
	}, "")
	if err != nil {
		log.Fatal(err)
	}
	for _, group := range stats.Data {
		fmt.Println(group.Dimensions, group.Metrics, group.Series)
	}
}

func ExampleAmbBusinessAccountsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Amb.BusinessAccounts.Delete(context.Background(), "abz_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleAmbBusinessAccountsService_Reconnect() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Amb.BusinessAccounts.Reconnect(context.Background(), "abz_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbBusinessAccountsEventsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for item, err := range client.Amb.BusinessAccounts.Events.List(context.Background(), "abz_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbBusinessAccountsEventsListParams{Limit: 20}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbBusinessAccountsSettingsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.BusinessAccounts.Settings.Get(ctx, "abz_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbBusinessAccountsSettingsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.BusinessAccounts.Settings.Update(ctx, "abz_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbBusinessAccountsSettingsUpdateParams{BrandName: bird.Ptr("Acme Support"), LogoAssetID: bird.Null[string]()})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbBusinessAccountsSubmissionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.BusinessAccounts.Submissions.List(ctx, "abz_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbBusinessAccountsSubmissionsListParams{Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbBusinessAccountsSubmissionsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.BusinessAccounts.Submissions.Create(ctx, "abz_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbBusinessAccountsSubmissionsCreateParams{
		ReadinessAttachmentID: "tca_01krdgeqcxet5s7t44vh8rt9mg",
		UseCasesAttachmentID:  "tca_01krdgeqcxet5s7t44vh8rt9mh",
		VideoAttachmentID:     "tca_01krdgeqcxet5s7t44vh8rt9mj",
		BusinessWebsite:       "https://www.example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbBusinessAccountsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.BusinessAccounts.Get(ctx, "abz_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbBusinessAccountsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.BusinessAccounts.Update(ctx, "abz_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbBusinessAccountsUpdateParams{Name: bird.Ptr("Acme Support")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbBusinessAccountsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.BusinessAccounts.List(ctx, bird.AmbBusinessAccountsListParams{Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbBusinessAccountsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.BusinessAccounts.Create(ctx, bird.AmbBusinessAccountsCreateParams{Name: "Acme Retail", AppleBusinessID: bird.Ptr("b52d6267-2b62-4f8a-8842-0533d0f1dc07")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbConversationsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Conversations.Get(ctx, "acv_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbConversationsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Conversations.Update(ctx, "acv_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbConversationsUpdateParams{AssignedTo: bird.Null[string](), Labels: []string{}, InboxStatus: bird.Ptr(bird.ConversationInboxStatus("resolved"))})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbConversationsService_ListMessages() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.Conversations.ListMessages(ctx, "acv_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbConversationsListMessagesParams{Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbConversationsService_Typing() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := client.Amb.Conversations.Typing(ctx, "acv_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbConversationsTypingParams{Event: "typing_start"}); err != nil {
		log.Fatal(err)
	}
}

func ExampleAmbConversationsService_RequestAuthentication() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	auth, err := client.Amb.Conversations.RequestAuthentication(
		ctx,
		"acv_01krdgeqcxet5s7t44vh8rt9mg",
		bird.AmbConversationsRequestAuthenticationParams{},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(auth.Id, auth.Status)
}

func ExampleAmbConversationsService_RequestPayment() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	payment, err := client.Amb.Conversations.RequestPayment(
		ctx,
		"acv_01krdgeqcxet5s7t44vh8rt9mg",
		bird.AmbConversationsRequestPaymentParams{
			Environment:    "test",
			OrderReference: "FL-4821",
			Amount:         "120.00",
			CurrencyCode:   "USD",
			Description:    bird.String("Spring bouquet"),
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(payment.Id, payment.Status)
}

func ExampleAmbConversationsService_ListPayments() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.Conversations.ListPayments(ctx, "acv_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbConversationsListPaymentsParams{Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbConversationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.Conversations.List(ctx, bird.AmbConversationsListParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg", Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.ListEvents(ctx, "amb_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbListEventsParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Get(ctx, "amb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.List(ctx, bird.AmbListParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg", Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbService_Send() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Send(ctx, bird.AmbSendParams{From: "b52d6267-2b62-4f8a-8842-0533d0f1dc07", To: "opaque-customer", Text: &bird.AMBText{Body: bird.String("Your order is ready.")}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbRoutingRulesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.RoutingRules.Get(ctx, "arr_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbRoutingRulesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.RoutingRules.Update(ctx, "arr_01krdgeqcxet5s7t44vh8rt9mg", bird.AmbRoutingRulesUpdateParams{Queue: bird.Ptr("sales"), Precedence: bird.Ptr(0), IsDefault: bird.Ptr(false)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbRoutingRulesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := client.Amb.RoutingRules.Delete(ctx, "arr_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleAmbRoutingRulesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.RoutingRules.List(ctx, bird.AmbRoutingRulesListParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbRoutingRulesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.RoutingRules.Create(ctx, bird.AmbRoutingRulesCreateParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg", MatchKind: "intent", MatchIntentID: bird.Value("support"), Queue: "support", Precedence: bird.Ptr(0), IsDefault: bird.Ptr(false), MatchGroupID: bird.Null[string]()})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByBusiness() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByBusiness(ctx, bird.AmbStatsByBusinessParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByCategory() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByCategory(ctx, bird.AmbStatsByCategoryParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsConversationsService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Conversations.Daily(ctx, bird.AmbStatsConversationsDailyParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsConversationsService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Conversations.Hourly(ctx, bird.AmbStatsConversationsHourlyParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsConversationsService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Conversations.Summary(ctx, bird.AmbStatsConversationsSummaryParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Daily(ctx, bird.AmbStatsDailyParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByErrorCode() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByErrorCode(ctx, bird.AmbStatsByErrorCodeParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByGroup() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByGroup(ctx, bird.AmbStatsByGroupParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Hourly(ctx, bird.AmbStatsHourlyParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsInboundService_ByBusiness() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Inbound.ByBusiness(ctx, bird.AmbStatsInboundByBusinessParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsInboundService_Daily() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Inbound.Daily(ctx, bird.AmbStatsInboundDailyParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsInboundService_Hourly() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Inbound.Hourly(ctx, bird.AmbStatsInboundHourlyParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsInboundService_ByIntent() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Inbound.ByIntent(ctx, bird.AmbStatsInboundByIntentParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsInboundService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Inbound.Summary(ctx, bird.AmbStatsInboundSummaryParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByIntent() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByIntent(ctx, bird.AmbStatsByIntentParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByMessageKind() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByMessageKind(ctx, bird.AmbStatsByMessageKindParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_Summary() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.Summary(ctx, bird.AmbStatsSummaryParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbStatsService_ByTag() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Stats.ByTag(ctx, bird.AmbStatsByTagParams{Limit: 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbSuppressionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Suppressions.Get(ctx, "asp_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbSuppressionsService_Remove() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := client.Amb.Suppressions.Remove(ctx, "asp_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleAmbSuppressionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.Suppressions.List(ctx, bird.AmbSuppressionsListParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg", Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbSuppressionsService_Add() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Suppressions.Add(ctx, bird.AmbSuppressionsAddParams{Address: "opaque-customer", AddressType: "opaque_user_id"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbInvitationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for item, err := range client.Amb.Invitations.List(ctx, bird.AmbInvitationsListParams{BusinessAccountID: "abz_01krdgeqcxet5s7t44vh8rt9mg", Limit: 2}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(item)
	}
}

func ExampleAmbInvitationsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Invitations.Get(ctx, "ain_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleAmbInvitationsService_Send() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.Amb.Invitations.Send(ctx, bird.AmbInvitationsSendParams{
		From: "b52d6267-2b62-4f8a-8842-0533d0f1dc07",
		To:   "+14155550100",
		Notification: bird.AMBInvitationNotification{
			TemplateId:  "binaryChoice.engage.withImage",
			ReferenceId: "case-1009273616",
			Parameters:  map[string]any{"brandName": "Acme Retail", "brandLogo": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleNumbersService_Update() {
	ctx := context.Background()
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	allocated, err := client.Numbers.Update(ctx, "nda_01krdgeqcxet5s7t44vh8rt9mg", bird.NumbersUpdateParams{
		Name:      bird.Value("Support line"),
		Reference: bird.Value("STORE-042"),
	})
	if err != nil {
		log.Fatal(err)
	}
	if allocated.Name != nil {
		fmt.Println(*allocated.Name)
	}
	if allocated.Reference != nil {
		fmt.Println(*allocated.Reference)
	}
}

// The agent decides whether and how to tell the contact. The answer reads
// accepted; read it back to see whether the agent acted on it.
func ExampleWhatsappAgentsNotificationsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	notification, err := client.Whatsapp.Agents.Notifications.Create(context.Background(), bird.WhatsappAgentsNotificationsCreateParams{
		From:        "+13124495648",
		To:          "+14155551234",
		Name:        "order_shipped",
		Description: "Order 88213 left the warehouse and arrives on Thursday.",
		Payload:     `{"order_id":"88213","carrier":"ACME Courier"}`,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*notification.Id, *notification.Status)
}

func ExampleWhatsappAgentsNotificationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for notification, err := range client.Whatsapp.Agents.Notifications.List(context.Background(), bird.WhatsappAgentsNotificationsListParams{
		From:   "+13124495648",
		Status: bird.WhatsAppAgentNotificationStatusSkipped,
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(*notification.Name, *notification.SkippedReason) // skipped always carries a reason
	}
}

// A notification still on its way to WhatsApp is not readable yet, so a read
// straight after Create can return a not-found error.
func ExampleWhatsappAgentsNotificationsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	notification, err := client.Whatsapp.Agents.Notifications.Get(context.Background(), "waan_01krdgeqcxet5s7t44vh8rt9m7")
	if err != nil {
		log.Fatal(err)
	}
	if notification.SkippedReason != nil {
		fmt.Println(*notification.Status, *notification.SkippedReason)
	} else if notification.Error != nil {
		fmt.Println(*notification.Status, *notification.Error.Description)
	} else {
		fmt.Println(*notification.Status)
	}
}

func ExampleWhatsappConversationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for conversation, err := range client.Whatsapp.Conversations.List(context.Background(), bird.WhatsappConversationsListParams{
		InboxStatus: "open",
		Control:     "bird",
		AssignedTo:  "unassigned",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(conversation.Id, conversation.UnreadCount)
	}
}

func ExampleWhatsappConversationsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	conversation, err := client.Whatsapp.Conversations.Get(context.Background(), "wacv_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(conversation.Control, conversation.Labels)
}

func ExampleWhatsappConversationsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Labels replaces the whole set, so send every label to keep.
	conversation, err := client.Whatsapp.Conversations.Update(context.Background(), "wacv_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappConversationsUpdateParams{
		AssignedTo:  bird.Value("usr_01krdgeqcxet5s7t44vh8rt9mg"),
		Labels:      []string{"billing", "vip"},
		InboxStatus: bird.Ptr(bird.ConversationInboxStatus("resolved")),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(conversation.InboxStatus)
}

func ExampleWhatsappConversationsService_ListEvents() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for event, err := range client.Whatsapp.Conversations.ListEvents(context.Background(), "wacv_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappConversationsListEventsParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(event.CreatedAt, event.Type, event.Summary)
	}
}

func ExampleWhatsappConversationsService_ListMessages() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for message, err := range client.Whatsapp.Conversations.ListMessages(context.Background(), "wacv_01krdgeqcxet5s7t44vh8rt9mg", bird.WhatsappConversationsListMessagesParams{
		Direction: "inbound",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(message.Id, message.CreatedAt)
	}
}

func ExampleWhatsappConversationsService_GetMessage() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	message, err := client.Whatsapp.Conversations.GetMessage(context.Background(), "wacv_01krdgeqcxet5s7t44vh8rt9mg", "wam_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message.Direction, message.Status)
}

// A connector endpoint has no URL of its own: Bird builds it from the
// connector and its config. Credentials are write-only and never read back.
func ExampleWebhooksService_Create_connector() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	config := bird.ConnectionConfig{"agent_id": "agent_123", "environment_id": "env_123"}
	credentials := bird.ConnectionCredentials{"api_key": os.Getenv("ANTHROPIC_API_KEY")}
	var destination bird.WebhookDestinationCreate
	if err := destination.FromWebhookConnectorDestinationCreate(bird.WebhookConnectorDestinationCreate{
		Connector: bird.WebhookConnectorSetup{
			ConnectorId: "claude_managed_agents",
			Config:      &config,
			Credentials: &credentials,
		},
	}); err != nil {
		log.Fatal(err)
	}
	endpoint, err := client.Webhooks.Create(context.Background(), bird.WebhooksCreateParams{
		Events:      []bird.WebhookEventType{"sms.received"},
		Destination: &destination,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(endpoint.Id)
}

func ExampleBroadcastsService_Validate() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	parameters := map[string]json.RawMessage{"title": json.RawMessage(`"Welcome"`), "offer": json.RawMessage(`"OCTOBER20"`), "discount": json.RawMessage(`20`), "featured": json.RawMessage(`false`)}
	params := bird.BroadcastsValidateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{Parameters: &parameters})}
	result, err := client.Broadcasts.Validate(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", params)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.ReadyForAdmission, result.Problems)
}

func ExampleBroadcastsService_Preview() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	parameters := map[string]json.RawMessage{"title": json.RawMessage(`"Welcome"`), "offer": json.RawMessage(`"OCTOBER20"`), "discount": json.RawMessage(`20`), "featured": json.RawMessage(`false`)}
	params := bird.BroadcastsValidateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{Parameters: &parameters})}
	previewParams := bird.BroadcastsPreviewParams{BroadcastsValidateParams: params, ContactID: "con_01krdgeqcxet5s7t44vh8rt9mg"}
	preview, err := client.Broadcasts.Preview(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", previewParams)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(preview.Subject, preview.PreviewFingerprint)
}

func ExampleBroadcastsService_Test() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	parameters := map[string]json.RawMessage{"title": json.RawMessage(`"Welcome"`), "offer": json.RawMessage(`"OCTOBER20"`), "discount": json.RawMessage(`20`), "featured": json.RawMessage(`false`)}
	params := bird.BroadcastsValidateParams{Template: bird.Value(bird.BroadcastsParameterTemplate{Parameters: &parameters})}
	previewParams := bird.BroadcastsPreviewParams{BroadcastsValidateParams: params, ContactID: "con_01krdgeqcxet5s7t44vh8rt9mg"}
	preview, err := client.Broadcasts.Preview(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", previewParams)
	if err != nil {
		log.Fatal(err)
	}
	accepted, err := client.Broadcasts.Test(context.Background(), "eb_01krdgeqcxet5s7t44vh8rt9mg", bird.BroadcastsTestParams{BroadcastsPreviewParams: previewParams, To: "member@example.com", PreviewFingerprint: preview.PreviewFingerprint}, option.WithIdempotencyKey("broadcast-preview-intent-1"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(accepted.Id, *accepted.Status)
}

func ExampleEmailTemplatesService_Parameters() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	discovery, err := client.Email.Templates.Parameters(context.Background(), "emt_01krdgeqcxet5s7t44vh8rt9mg", bird.EmailTemplatesParametersParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(discovery.Parameters, discovery.Variables)
}

func ExampleEmailInboxInsightsSeedTestsConfigurationService_Get() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.SeedTests.Configuration.Get(ctx, bird.EmailInboxInsightsSeedTestsConfigurationGetParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(report)
}

func ExampleEmailInboxInsightsSeedTestsService_Preview() {
	// Requires inbox_insights:read permission in the target workspace. Spends no allowance.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	preview, err := client.Email.InboxInsights.SeedTests.Preview(context.Background(), bird.EmailInboxInsightsSeedTestsPreviewParams{
		SendingDomain:     "mail.example.com",
		ListType:          bird.EmailInboxInsightsSeedListType("private"),
		EngagementProfile: bird.EmailInboxInsightsSeedEngagementProfile("all"),
		Regions:           []string{"Primary Webmail", "Europe - UK"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, provider := range preview.Providers {
		fmt.Println(provider.MailboxProvider, provider.SeedCount)
	}
}

func ExampleEmailInboxInsightsSeedTestsService_List() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	report, err := client.Email.InboxInsights.SeedTests.List(ctx, bird.EmailInboxInsightsSeedTestsListParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(report)
}

func ExampleEmailInboxInsightsSeedTestsService_Get() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	test, err := client.Email.InboxInsights.SeedTests.Get(context.Background(), "91901", bird.EmailInboxInsightsSeedTestsGetParams{
		SendingDomain: "mail.example.com",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(test)
}

func ExampleEmailInboxInsightsSeedTestsService_Create() {
	// Requires inbox_insights:write permission in the target workspace.
	idempotencyKey := os.Getenv("IDEMPOTENCY_KEY")
	if idempotencyKey == "" {
		log.Fatal("Set IDEMPOTENCY_KEY to a unique key for this registration and retain it for retries")
	}
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	sendingDomain := ""
	for domain, err := range client.Email.InboxInsights.Domains.List(ctx, bird.EmailInboxInsightsDomainsListParams{Search: "mail.example.com"}) {
		if err != nil {
			log.Fatal(err)
		}
		if domain.Domain != nil && *domain.Domain == "mail.example.com" {
			sendingDomain = *domain.Domain
			break
		}
	}
	if sendingDomain == "" {
		log.Fatal("Verify mail.example.com in this workspace first")
	}
	configuration, err := client.Email.InboxInsights.SeedTests.Configuration.Get(ctx, bird.EmailInboxInsightsSeedTestsConfigurationGetParams{SendingDomain: sendingDomain})
	if err != nil {
		log.Fatal(err)
	}
	var pool, profile string
	for _, choice := range *configuration.ListTypes {
		if choice.Available != nil && *choice.Available {
			pool = string(choice.Value)
			break
		}
	}
	for _, choice := range *configuration.EngagementProfiles {
		if choice.Available != nil && *choice.Available {
			profile = string(choice.Value)
			break
		}
	}
	if pool == "" || profile == "" || configuration.Regions == nil || len(*configuration.Regions) == 0 {
		log.Fatal("No seed-test options available")
	}

	report, err := client.Email.InboxInsights.SeedTests.Create(ctx, bird.EmailInboxInsightsSeedTestsCreateParams{SendingDomain: sendingDomain, ListType: bird.EmailInboxInsightsSeedListType(pool), EngagementProfile: bird.EmailInboxInsightsSeedEngagementProfile(profile), Regions: []string{*(*configuration.Regions)[0].Value}}, option.WithIdempotencyKey(idempotencyKey))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(report)
}

func ExampleAudiencesService_Membership() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Audiences.Membership(context.Background(), "adn_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	if result.Membership != nil {
		fmt.Println(result.Membership.Total, result.Membership.DataAsOf)
	}
}

func ExampleAudiencesService_MembershipHistory() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	history, err := client.Audiences.MembershipHistory(context.Background(), "adn_01krdgeqcxet5s7t44vh8rt9mg", bird.AudienceMembershipHistoryParams{
		From: time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		log.Fatal(err)
	}
	data, err := json.Marshal(history)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
}

// List the Apple Messages templates available to the workspace.
func ExampleAmbTemplatesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for tpl, err := range client.Amb.Templates.List(context.Background(), bird.AmbTemplatesListParams{
		Scope: "system",
	}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tpl.Id, tpl.DefaultLanguage)
	}
}

// Read one Apple Messages template's identity and live version.
func ExampleAmbTemplatesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	tpl, err := client.Amb.Templates.Get(context.Background(), "bird_order_update")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tpl.DefaultLanguage, *tpl.LiveVersionId)
}

// Walk one Apple Messages template's versions, newest first.
func ExampleAmbTemplatesVersionsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for version, err := range client.Amb.Templates.Versions.List(context.Background(), "bird_order_update", bird.AmbTemplatesVersionsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(version.Id, *version.VersionNumber)
	}
}

// Read one Apple Messages template version with all language content.
func ExampleAmbTemplatesVersionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	version, err := client.Amb.Templates.Versions.Get(context.Background(), "bird_order_update", "amv_01ky4x8e4genzb7way45txfkm1")
	if err != nil {
		log.Fatal(err)
	}
	if version.Languages == nil {
		log.Fatal("version has no languages")
	}
	fmt.Println(version.Id, len(*version.Languages))
}

// List the languages one Apple Messages template version contains.
func ExampleAmbTemplatesVersionsLanguagesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	languages, err := client.Amb.Templates.Versions.Languages.List(context.Background(), "bird_order_update", "amv_01ky4x8e4genzb7way45txfkm1")
	if err != nil {
		log.Fatal(err)
	}
	for _, language := range languages.Data {
		fmt.Println(language.Language, *language.Revision)
	}
}

// Read one language's Apple Messages template content.
func ExampleAmbTemplatesVersionsLanguagesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	language, err := client.Amb.Templates.Versions.Languages.Get(context.Background(), "bird_order_update", "amv_01ky4x8e4genzb7way45txfkm1", "en")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(language.Language, language.Text)
}

func ExampleAssetsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for asset, err := range client.Assets.List(context.Background(), bird.AssetsListParams{Kind: "image"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(asset.Id, *asset.Url)
	}
}

func ExampleAssetsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	asset, err := client.Assets.Get(context.Background(), "ast_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*asset.Url)
}

func ExampleAssetsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	asset, err := client.Assets.Update(context.Background(), "ast_01krdgeqcxet5s7t44vh8rt9mg", bird.AssetsUpdateParams{Name: bird.Ptr("Summer banner")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(asset.Name)
}

func ExampleAssetsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Assets.Delete(context.Background(), "ast_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleAssetsReferencesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	references, err := client.Assets.References.List(context.Background(), "ast_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(references.Data, references.Truncated)
}

func ExampleAssetsFoldersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	folder, err := client.Assets.Folders.Create(context.Background(), bird.AssetsFoldersCreateParams{Name: "Campaign images"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(folder.Id)
}

func ExampleAssetsFoldersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for folder, err := range client.Assets.Folders.List(context.Background(), bird.AssetsFoldersListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(folder.Id, *folder.Path)
	}
}

func ExampleAssetsFoldersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	folder, err := client.Assets.Folders.Get(context.Background(), "asf_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*folder.Path)
}

func ExampleAssetsFoldersService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	folder, err := client.Assets.Folders.Update(context.Background(), "asf_01krdgeqcxet5s7t44vh8rt9mg", bird.AssetsFoldersUpdateParams{Name: bird.Ptr("Autumn campaign")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*folder.Path)
}

func ExampleAssetsFoldersService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Assets.Folders.Delete(context.Background(), "asf_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// Get reads what a country asks for before it approves a number's ownership.
func ExampleComplianceRequirementsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	req, err := client.ComplianceRequirements.Get(context.Background(), bird.ComplianceRequirementsGetParams{
		SubjectKind: "number",
		SubjectID:   "nda_01krdgeqcxet5s7t44vh8rt9mg",
		CountryCode: "US",
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, f := range *req.Fields {
		fmt.Println(*f.Key, *f.State)
	}
}

// Create files every answer a number's ownership asks for in one call.
func ExampleComplianceSubmissionsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	submission, err := client.ComplianceSubmissions.Create(context.Background(), bird.ComplianceSubmissionsCreateParams{
		SubjectKind: "number",
		SubjectID:   "nda_01krdgeqcxet5s7t44vh8rt9mg",
		Program:     bird.ComplianceProgramLocal,
		CountryCode: "US",
		Answers: []bird.ComplianceAnswer{
			{Key: "legal_entity_name", Value: bird.Ptr("Goldcrest Communications Inc")},
			{Key: "business_registration_number", Value: bird.Ptr("90012768")},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	// There is no draft: the answers are filed for review as of this call.
	fmt.Println(*submission.Id, *submission.Satisfied)
}

// Get reads back how each filed answer was judged.
func ExampleComplianceSubmissionsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	submission, err := client.ComplianceSubmissions.Get(context.Background(), "csb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range *submission.Items {
		fmt.Println(*item.Key, *item.State)
	}
}

// Resupply replaces an answer review rejected.
func ExampleComplianceSubmissionsService_Resupply() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	submission, err := client.ComplianceSubmissions.Resupply(context.Background(), "csb_01krdgeqcxet5s7t44vh8rt9mg", bird.ComplianceSubmissionsResupplyParams{
		Answers: []bird.ComplianceAnswer{
			{Key: "business_registration_number", Value: bird.Ptr("90012769")},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*submission.Satisfied)
}

// SendContactConfirmation emails a waiting business contact a new confirmation link.
func ExampleComplianceSubmissionsService_SendContactConfirmation() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	submission, err := client.ComplianceSubmissions.SendContactConfirmation(context.Background(), "csb_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*submission.Id)
}

// List finds a document already uploaded, to cite it again.
func ExampleComplianceAttachmentsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for attachment, err := range client.ComplianceAttachments.List(context.Background(), bird.ComplianceAttachmentsListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(attachment.Id, attachment.Status)
	}
}

// Delete withdraws an upload no registration cites yet.
func ExampleComplianceAttachmentsService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Once a registration cites the attachment, this returns a 409.
	if err := client.ComplianceAttachments.Delete(context.Background(), "tca_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

// List finds the party a registration is for.
func ExampleComplianceIdentitiesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for identity, err := range client.ComplianceIdentities.List(context.Background(), bird.ComplianceIdentitiesListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(identity.Id, identity.Name)
	}
}

// Get reads the business details one party holds.
func ExampleComplianceIdentitiesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	identity, err := client.ComplianceIdentities.Get(context.Background(), "cid_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(identity.Name, len(*identity.Answers))
}

func ExampleComplianceIdentitiesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.ComplianceIdentities.Create(ctx, bird.ComplianceIdentitiesCreateParams{Name: "Goldcrest"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleComplianceIdentitiesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.ComplianceIdentities.Update(ctx, "cid_01krdgeqcxet5s7t44vh8rt9mg", bird.ComplianceIdentitiesUpdateParams{Name: "Goldcrest SAS"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleComplianceIdentitiesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := client.ComplianceIdentities.Delete(ctx, "cid_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleSmsSendersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for sender, err := range client.SmsSenders.List(ctx, bird.SmsSendersListParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(sender.Id)
	}
}

func ExampleSmsSendersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.SmsSenders.Get(ctx, "snd_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleSmsSendersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.SmsSenders.Create(ctx, bird.SmsSendersCreateParams{Type: "alpha", Sender: "GOLDCREST"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleSmsSenderRequirementsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.SmsSenderRequirements.List(ctx, "snd_01krdgeqcxet5s7t44vh8rt9mg", bird.SmsSenderRequirementsListParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleSmsSenderRegistrationsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.SmsSenderRegistrations.Create(ctx, "snd_01krdgeqcxet5s7t44vh8rt9mg", bird.SmsSenderRegistrationsCreateParams{CountryCode: "NL"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

func ExampleBillingWalletsService_List() {
	// Use a delegated user OAuth token with org:billing:read in its issuing region.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_OAUTH_ACCESS_TOKEN")), option.WithRegion("eu1"))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	result, err := client.BillingWallets.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}

// Create uploads a document a requirement asks for, to cite by id in a submission.
func ExampleComplianceAttachmentsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	file, err := os.Open("proof-of-address.pdf")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	attachment, err := client.ComplianceAttachments.Create(context.Background(), bird.ComplianceAttachmentsCreateParams{
		File:        file,
		Filename:    "proof-of-address.pdf",
		Description: bird.Ptr("Utility bill for the registered address"),
	})
	if err != nil {
		log.Fatal(err)
	}
	// Cite this id as the answer's attachment_id in a submission.
	fmt.Println(attachment.Id, attachment.ContentType)
}

// Get downloads an uploaded attachment to check what it holds.
func ExampleComplianceAttachmentsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	file, err := client.ComplianceAttachments.Get(context.Background(), "tca_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(file.Filename, file.Data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println(file.ContentType, len(file.Data))
}

// Get downloads the blank form a requirement's template_url names.
func ExampleComplianceDocumentTemplatesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	form, err := client.ComplianceDocumentTemplates.Get(context.Background(), "cmt_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	// Complete the form, then upload it with ComplianceAttachments.Create.
	if err := os.WriteFile(form.Filename, form.Data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println(form.ContentType)
}

func ExampleOrganizationWorkspacesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_MASTER_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	workspace, err := client.Organization.Workspaces.Create(context.Background(), bird.OrganizationWorkspacesCreateParams{Name: "Staging"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(workspace.Id)
}

func ExampleOrganizationWorkspacesService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_MASTER_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for workspace, err := range client.Organization.Workspaces.List(context.Background(), bird.OrganizationWorkspacesListParams{Name: "Staging"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(workspace.Id, workspace.Name)
	}
}

func ExampleOrganizationWorkspacesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_MASTER_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	workspace, err := client.Organization.Workspaces.Get(context.Background(), "ws_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(workspace.Name)
}

func ExampleOrganizationWorkspacesService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_MASTER_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	workspace, err := client.Organization.Workspaces.Update(context.Background(), "ws_01krdgeqcxet5s7t44vh8rt9mg", bird.OrganizationWorkspacesUpdateParams{Name: bird.String("Production")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(workspace.Name)
}

func ExampleOrganizationWorkspacesService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_MASTER_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	err = client.Organization.Workspaces.Delete(context.Background(), "ws_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
}

// Connect a number your own Embedded Signup onboarded through your multi-partner solution.
func ExampleOrganizationWorkspacesWhatsappNumbersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_MASTER_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	number, err := client.Organization.Workspaces.WhatsappNumbers.Create(context.Background(), "ws_01krdgeqcxet5s7t44vh8rt9mg", bird.OrganizationWorkspacesWhatsappNumbersCreateParams{
		Waba:              "102290129340398",
		MetaPhoneNumberID: "109364591979012",
		Name:              bird.Ptr("Northwind Support"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(number.Id, number.Status)
}

func ExampleAssetsUploadsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	data, err := os.ReadFile("invoice.pdf")
	if err != nil {
		log.Fatal(err)
	}
	sum := sha256.Sum256(data)
	// Keep this reference and the same input when retrying this upload.
	reference := uuid.NewString()
	upload, err := client.Assets.Uploads.Create(context.Background(), bird.AssetsUploadsCreateParams{
		ClientReference: reference,
		File:            bird.AssetUploadFile{Filename: "invoice.pdf", ContentType: "application/pdf", SizeBytes: int64(len(data)), Sha256: hex.EncodeToString(sum[:])},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(upload.Id)
}

func ExampleAssetsUploadsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	upload, err := client.Assets.Uploads.Get(context.Background(), "aus_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(upload.State)
}

func ExampleAssetsUploadsService_Prepare() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	upload, err := client.Assets.Uploads.Prepare(context.Background(), "aus_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(upload.State)
}

func ExampleAssetsUploadsService_Complete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	upload, err := client.Assets.Uploads.Complete(context.Background(), "aus_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(upload.State)
}

func ExampleAssetsUploadsService_Cancel() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	upload, err := client.Assets.Uploads.Cancel(context.Background(), "aus_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(upload.State)
}

func ExampleAssetsUploadsService_Handoff() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	handoff, err := client.Assets.Uploads.Handoff(context.Background(), "aus_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	if handoff.BrowserUrl != nil {
		fmt.Println(*handoff.BrowserUrl)
	}
}

func ExampleVoiceCallsRecordingsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	inventory, err := client.Voice.Calls.Recordings.List(context.Background(), "vcs_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	for _, recording := range inventory.Recordings {
		fmt.Println(recording.LegId, recording.Id)
	}
}

func ExampleVoiceCallsService_Transcript() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	transcript, err := client.Voice.Calls.Transcript(context.Background(), "vcs_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	for _, cue := range transcript.Cues {
		fmt.Println(cue.Text)
	}
}

// Download one recording as a WAV file.
func ExampleVoiceLegsRecordingsService_Audio() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	audio, err := client.Voice.Legs.Recordings.Audio(context.Background(),
		"vcl_01krdgeqcxet5s7t44vh8rt9mg", "vrc_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("recording.wav", audio.Data, 0o600); err != nil {
		log.Fatal(err)
	}
}

func ExampleSmsMessagesService_Media() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	media, err := client.Sms.Messages.Media(context.Background(),
		"sms_01kya19eknftrs2s6p82asmvnh", "smf_01kyb2m4xq7whs0d8n3prv6tez")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(media.ContentType, media.ContentLength)
}

func ExampleEmailSeedingSettingsService_Get() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	settings, err := client.Email.Seeding.Settings.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings)
}

func ExampleEmailSeedingSettingsService_Update() {
	// Requires inbox_insights:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	current, err := client.Email.Seeding.Settings.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	settings, err := client.Email.Seeding.Settings.Update(ctx, bird.EmailSeedingSettingsUpdateParams{
		ExpectedRevision:  int(current.Revision),
		Enabled:           bird.Bool(true),
		ListType:          bird.Ptr(bird.EmailInboxInsightsSeedListTypePrivate),
		EngagementProfile: bird.Ptr(bird.EmailInboxInsightsSeedEngagementProfileAll),
		Regions:           []string{"North America - US"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings)
}

func ExampleEmailSeedingAddressService_Rotate() {
	// Requires inbox_insights:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	current, err := client.Email.Seeding.Settings.Get(ctx)
	if err != nil {
		log.Fatal(err)
	}
	settings, err := client.Email.Seeding.Address.Rotate(ctx, bird.EmailSeedingAddressRotateParams{ExpectedRevision: int(current.Revision)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings)
}

func ExampleEmailSeedingRunsService_List() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for run, err := range client.Email.Seeding.Runs.List(ctx, bird.EmailSeedingRunsListParams{Limit: 20}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(run)
	}
}

func ExampleEmailSeedingRunsService_Get() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	run, err := client.Email.Seeding.Runs.Get(ctx, "esrun_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(run)
}

func ExampleEmailSeedingRunsService_Cancel() {
	// Requires inbox_insights:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	run, err := client.Email.Seeding.Runs.Cancel(ctx, "esrun_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(run)
}

func ExampleEmailSeedingSourcesService_List() {
	// Requires inbox_insights:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	for source, err := range client.Email.Seeding.Sources.List(ctx, bird.EmailSeedingSourcesListParams{Limit: 20}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(source)
	}
}

func ExampleEmailBlocksService_List() {
	// Requires email_management:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for block, err := range client.Email.Blocks.List(context.Background(), bird.EmailBlocksListParams{Q: "footer"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(block.Id, block.Name, block.SourceLanguage)
	}
}

func ExampleEmailBlocksService_Get() {
	// Requires email_management:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	block, err := client.Email.Blocks.Get(context.Background(), "ebl_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(block.Name, block.Revision)
}

func ExampleEmailBlocksService_Create() {
	// Requires email_management:write permission in the target workspace.
	section := `<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tbody><tr>` +
		`<td lang="en" style="font-family: Arial, sans-serif; font-size: 14px; font-style: normal; font-weight: normal; ` +
		`line-height: 20px; letter-spacing: normal; text-align: left; text-transform: none; color: #333333; margin: 0; padding: 16px;">` +
		`<p style="margin: 0;">Offer valid until {{ expiry_date }}.</p></td></tr></tbody></table>`
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	block, err := client.Email.Blocks.Create(context.Background(), bird.EmailBlocksCreateParams{
		Name:           "Legal footer",
		SourceLanguage: "en",
		Fragment:       &bird.EmailBlockFragment{SerializerVersion: 2, FragmentHtml: section},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(block.Id, block.Revision)
}

func ExampleEmailBlocksService_Update() {
	// Requires email_management:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	current, err := client.Email.Blocks.Get(ctx, "ebl_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	block, err := client.Email.Blocks.Update(ctx, current.Id, bird.EmailBlocksUpdateParams{
		Revision: int(current.Revision),
		Archived: bird.Bool(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(block.ArchivedAt)
}

func ExampleEmailBlocksService_Duplicate() {
	// Requires email_management:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	source, err := client.Email.Blocks.Get(ctx, "ebl_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	block, err := client.Email.Blocks.Duplicate(ctx, source.Id, bird.EmailBlocksDuplicateParams{
		Revision: int(source.Revision),
		Name:     "Legal footer (EU)",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(block.Id)
}

func ExampleEmailBlocksService_Validate() {
	// Requires email_management:read permission in the target workspace.
	section := `<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tbody><tr>` +
		`<td lang="en" style="font-family: Arial, sans-serif; font-size: 14px; font-style: normal; font-weight: normal; ` +
		`line-height: 20px; letter-spacing: normal; text-align: left; text-transform: none; color: #333333; margin: 0; padding: 16px;">` +
		`<p style="margin: 0;">Offer valid until {{ expiry_date }}.</p></td></tr></tbody></table>`
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Email.Blocks.Validate(context.Background(), bird.EmailBlocksValidateParams{
		Language: "en",
		Fragment: bird.EmailBlockFragment{SerializerVersion: 2, FragmentHtml: section},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Text)
}

func ExampleEmailBlocksService_Publish() {
	// Requires email_management:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	blockID := "ebl_01krdgeqcxet5s7t44vh8rt9mg"
	draft, err := client.Email.Blocks.Languages.Get(ctx, blockID, "en")
	if err != nil {
		log.Fatal(err)
	}
	submission, err := client.Email.Blocks.Publish(ctx, blockID, bird.EmailBlocksPublishParams{
		Languages: []bird.EmailBlockPublishLanguage{{Language: "en", Revision: draft.Revision}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(submission.Status, submission.PublishedRevisions)
}

func ExampleEmailBlocksLanguagesService_List() {
	// Requires email_management:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	languages, err := client.Email.Blocks.Languages.List(context.Background(), "ebl_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	for _, language := range languages.Data {
		fmt.Println(language.Language, language.Revision)
	}
}

func ExampleEmailBlocksLanguagesService_Get() {
	// Requires email_management:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	draft, err := client.Email.Blocks.Languages.Get(context.Background(), "ebl_01krdgeqcxet5s7t44vh8rt9mg", "en")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(draft.AuthoringMode, draft.Revision, draft.Fragment.FragmentHtml)
}

func ExampleEmailBlocksLanguagesService_Set() {
	// Requires email_management:write permission in the target workspace.
	section := `<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tbody><tr>` +
		`<td lang="fr" style="font-family: Arial, sans-serif; font-size: 14px; font-style: normal; font-weight: normal; ` +
		`line-height: 20px; letter-spacing: normal; text-align: left; text-transform: none; color: #333333; margin: 0; padding: 16px;">` +
		`<p style="margin: 0;">Offre valable jusqu'au {{ expiry_date }}.</p></td></tr></tbody></table>`
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	draft, err := client.Email.Blocks.Languages.Set(context.Background(), "ebl_01krdgeqcxet5s7t44vh8rt9mg", "fr",
		bird.EmailBlocksLanguagesSetParams{
			Revision: 0,
			Fragment: &bird.EmailBlockFragment{SerializerVersion: 2, FragmentHtml: section},
		})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(draft.Revision)
}

func ExampleEmailBlocksLanguagesService_Delete() {
	// Requires email_management:write permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	if err := client.Email.Blocks.Languages.Delete(context.Background(), "ebl_01krdgeqcxet5s7t44vh8rt9mg", "fr"); err != nil {
		log.Fatal(err)
	}
}

func ExampleEmailBlocksLanguagesRevisionsService_List() {
	// Requires email_management:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	revisions := client.Email.Blocks.Languages.Revisions.List(context.Background(),
		"ebl_01krdgeqcxet5s7t44vh8rt9mg", "en", bird.EmailBlocksLanguagesRevisionsListParams{})
	for revision, err := range revisions {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(revision.Id, revision.VersionNumber, revision.PublishedAt)
	}
}

func ExampleEmailBlocksLanguagesRevisionsService_Get() {
	// Requires email_management:read permission in the target workspace.
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	revision, err := client.Email.Blocks.Languages.Revisions.Get(context.Background(),
		"ebl_01krdgeqcxet5s7t44vh8rt9mg", "en", "ebr_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(revision.VersionNumber, revision.Fragment.FragmentHtml)
}

func ExampleBillingRatesService_SmsOutbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.SmsOutbound(context.Background(), bird.BillingRatesSmsOutboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_SmsInbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.SmsInbound(context.Background(), bird.BillingRatesSmsInboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_SmsSenders() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.SmsSenders(context.Background(), bird.BillingRatesSmsSendersParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_Sms10dlc() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.Sms10dlc(context.Background(), bird.BillingRatesSms10dlcParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_MmsOutbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.MmsOutbound(context.Background(), bird.BillingRatesMmsOutboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_MmsInbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.MmsInbound(context.Background(), bird.BillingRatesMmsInboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_WhatsappOutbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.WhatsappOutbound(context.Background(), bird.BillingRatesWhatsappOutboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_WhatsappCallingOutbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.WhatsappCallingOutbound(context.Background(), bird.BillingRatesWhatsappCallingOutboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_WhatsappCallingInbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.WhatsappCallingInbound(context.Background(), bird.BillingRatesWhatsappCallingInboundParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_VoiceOutbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.VoiceOutbound(context.Background(), bird.BillingRatesVoiceOutboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_VoiceInbound() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.VoiceInbound(context.Background(), bird.BillingRatesVoiceInboundParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_VoiceFeatures() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.VoiceFeatures(context.Background(), bird.BillingRatesVoiceFeaturesParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_Numbers() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.Numbers(context.Background(), bird.BillingRatesNumbersParams{CountryCode: "US"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_Email() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.Email(context.Background(), bird.BillingRatesEmailParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_Amb() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.Amb(context.Background(), bird.BillingRatesAmbParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_LookupPhoneNumber() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.LookupPhoneNumber(context.Background(), bird.BillingRatesLookupPhoneNumberParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_LookupEmail() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for rate, err := range client.BillingRates.LookupEmail(context.Background(), bird.BillingRatesLookupEmailParams{}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%+v\n", *rate)
	}
}

func ExampleBillingRatesService_OperatorNetworks() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	networks, err := client.BillingRates.OperatorNetworks(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(networks.Data))
}

func ExampleNumbersService_CancelBulk() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	answer, err := client.Numbers.CancelBulk(context.Background(), bird.NumbersCancelBulkParams{
		NumberIDs: []string{"nda_01krdgeqcxet5s7t44vh8rt9mg", "nda_01krdgeqcxet5s7t44vh8rt9mh"},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range answer.Data {
		fmt.Println(item.NumberId, item.Outcome)
	}
}

// SignSIPUserToken signs a credential for a browser or app on your backend, with
// no request to Bird. Take the external ID from your own authenticated session.
func ExampleSignSIPUserToken() {
	// Take the external ID from your authenticated session, never from the request.
	externalID := "agent-1042"
	credential, err := bird.SignSIPUserToken(bird.SIPUserTokenParams{
		Secret:      os.Getenv("BIRD_SIP_SIGNING_KEY"),
		TrunkDomain: "01kxp5bb9qf878642atrf0xy5r.trunk.eu1.sip.bird.com",
		ExternalID:  externalID,
		Lifetime:    time.Hour,
	})
	if err != nil {
		log.Fatal(err)
	}
	// Return the credential to the signed-in user's browser or app as JSON.
	_ = json.NewEncoder(os.Stdout).Encode(credential)
}

func ExampleVerifyFlashCallsService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Save a unique key and the first request time. Reuse the key for retries
	// within three hours of that first request. Later retries or lost responses
	// do not restart the window. An expired key can place another billable call.
	verification, err := client.Verify.FlashCalls.Create(context.Background(), bird.VerifyFlashCallsCreateParams{
		To: bird.FlashCallTo{PhoneNumber: "+14155552671"},
	}, option.WithIdempotencyKey("signup-flash-123"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verification.Id, verification.FlashCall)
}

func ExampleVerifyFlashCallsService_Check() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Verify.FlashCalls.Check(context.Background(), bird.VerifyFlashCallsCheckParams{
		To: bird.FlashCallTo{PhoneNumber: "+14155552671"}, Code: "0042",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*result.Success)
}

func ExampleVerifyFlashCallsSettingsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	settings, err := client.Verify.FlashCalls.Settings.Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings.Enabled, settings.Countries, settings.SpendLimit)
}

func ExampleVerifyVerificationsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	verification, err := client.Verify.Verifications.Get(context.Background(), "vrf_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(verification.Status, verification.FlashCall)
}

func ExampleVerifyVerificationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// For an uncertain request at 10:00 UTC, include the preceding 120 seconds.
	// Iteration follows pagination. Do not filter by the last-used channel.
	for verification, err := range client.Verify.Verifications.List(context.Background(), bird.VerifyVerificationsListParams{
		PhoneNumber:   "+14155552671",
		CreatedAfter:  time.Date(2026, time.December, 15, 9, 58, 0, 0, time.UTC),
		CreatedBefore: time.Date(2026, time.December, 15, 10, 1, 0, 0, time.UTC),
		Limit:         100,
	}) {
		if err != nil {
			log.Fatal(err)
		}
		if verification.Channels == nil {
			continue
		}
		for _, entry := range *verification.Channels {
			if entry.Channel == "flash_call" {
				fmt.Println(verification.Id, verification.Status, verification.Metadata)
				break
			}
		}
	}
	// Correlate candidates with saved metadata or events. An empty or ambiguous
	// result does not prove no call occurred. Reads can lag recent changes.
}

func ExampleVerifyFlashCallsSettingsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Use a key with verify_management:write. Omit the limit to keep it.
	settings, err := client.Verify.FlashCalls.Settings.Update(context.Background(), bird.VerifyFlashCallsSettingsUpdateParams{
		AllowedCountries: bird.Value([]string{"US"}),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(settings.AllowedCountries, settings.WorkspaceSpendLimit)
}

func ExampleVoiceSipUsersService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for user, err := range client.Voice.SipUsers.List(context.Background(), bird.VoiceSipUsersListParams{ExternalID: "agent-1042"}) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(user.Id, user.ExternalId, user.Enabled)
	}
}

func ExampleVoiceSipUsersService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	user, err := client.Voice.SipUsers.Get(context.Background(), "vsu_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.ExternalId, user.Enabled, user.CredentialVersion)
}

func ExampleVoiceSipUsersService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	user, err := client.Voice.SipUsers.Create(context.Background(), bird.VoiceSipUsersCreateParams{
		ExternalID:  "agent-1042",
		DisplayName: bird.String("Ada Lovelace"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.Id, user.ExternalId)
}

func ExampleVoiceSipUsersService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Disabling refuses registration and removes the user's current registrations.
	user, err := client.Voice.SipUsers.Update(context.Background(), "vsu_01krdgeqcxet5s7t44vh8rt9mg", bird.VoiceSipUsersUpdateParams{
		Enabled: bird.Bool(false),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.Id, user.Enabled)
}

func ExampleVoiceSipUsersService_Delete() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Remove the user from its ring groups in the dashboard first.
	if err := client.Voice.SipUsers.Delete(context.Background(), "vsu_01krdgeqcxet5s7t44vh8rt9mg"); err != nil {
		log.Fatal(err)
	}
}

func ExampleVoiceSipUsersService_IssueCredential() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// A static credential is for a phone: enter username, password and domain, and leave its Auth ID blank.
	credential, err := client.Voice.SipUsers.IssueCredential(context.Background(), "vsu_01krdgeqcxet5s7t44vh8rt9mg", bird.VoiceSipUsersIssueCredentialParams{
		Type:    "static",
		TrunkID: bird.String("spt_01kxp5bb9qf878642atrf0xy5r"),
	})
	if err != nil {
		log.Fatal(err)
	}
	// The password is returned once: hand it to the phone's owner privately, never in logs.
	fmt.Println(credential.Username, credential.Domain)
}

func ExampleVoiceSipUsersService_RevokeCredentials() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Every static password stops working; issue a new one for the user's phones.
	user, err := client.Voice.SipUsers.RevokeCredentials(context.Background(), "vsu_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.CredentialVersion, user.NotBefore)
}

func ExampleVoiceRegistrationsService_List() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	for registration, err := range client.Voice.Registrations.List(context.Background(), bird.VoiceRegistrationsListParams{SipUserID: "vsu_01krdgeqcxet5s7t44vh8rt9mg"}) {
		if err != nil {
			log.Fatal(err)
		}
		device, err := registration.AsVoiceSIPUserRegistration()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(device.Id, device.TrunkId, device.Transport, device.Connected)
	}
}

func ExampleVoiceRegistrationsService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	registration, err := client.Voice.Registrations.Get(context.Background(), "vur_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	kind, err := registration.Discriminator()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(kind)
}

func ExampleVoiceRegistrationsService_Update() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	// Only a signed-in user can change their own browser-phone registration; an API key acts for no user and gets 403 Forbidden.
	registration, err := client.Voice.Registrations.Update(context.Background(), "vur_01krdgeqcxet5s7t44vh8rt9mg", bird.VoiceRegistrationsUpdateParams{
		AcceptingCalls: bird.Bool(false),
	})
	if err != nil {
		log.Fatal(err)
	}
	user, err := registration.AsVoiceUserRegistration()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.AcceptingCalls, user.NotAcceptingReason)
}

func ExampleEsimOrdersBatchesService_Create() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	offerID := "eof_01krdgeqcxet5s7t44vh8rt9mg"
	quote, err := client.Esim.Offers.CheckoutOptions(ctx, offerID)
	if err != nil {
		log.Fatal(err)
	}
	orders := make([]bird.EsimOrderBatchItem, 10)
	for i := range orders {
		orders[i] = bird.EsimOrderBatchItem{OfferId: offerID, OfferRevision: quote.OneTime.OfferRevision, ExpectedPrice: quote.OneTime.Price, DisplayName: bird.Ptr(fmt.Sprintf("Traveler %d", i+1))}
	}
	batch, err := client.Esim.Orders.Batches.Create(ctx, bird.EsimOrdersBatchesCreateParams{Orders: orders}, option.WithIdempotencyKey("trip-8812-esims"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(batch.Id, batch.Orders)
}

func ExampleEsimOrdersBatchesService_Get() {
	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	batch, err := client.Esim.Orders.Batches.Get(context.Background(), "eob_01krdgeqcxet5s7t44vh8rt9mg")
	if err != nil {
		log.Fatal(err)
	}
	for _, order := range batch.Orders {
		fmt.Println(order.Id, order.Status, order.EsimId, order.Funding, order.FailureCode)
	}
}

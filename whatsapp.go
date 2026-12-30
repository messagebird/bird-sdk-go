package bird

import (
	"context"
	"net/http"
	"strings"

	"github.com/messagebird/bird-sdk-go/internal/oapi"
	"github.com/messagebird/bird-sdk-go/option"
)

// WhatsappService sends WhatsApp messages and reads them back. Reach it
// via Client.Whatsapp.
type WhatsappService struct {
	resource

	// Stats reads aggregate statistics over the workspace's WhatsApp traffic.
	Stats *WhatsappStatsService
	// Messages reaches the subresources one message owns.
	Messages *WhatsappMessagesService

	// Templates reads the workspace's template registry.
	Templates *WhatsappTemplatesService

	// Groups creates and administers the workspace's WhatsApp groups.
	Groups *WhatsappGroupsService

	// Reaction places, removes and follows the emoji reactions on one message.
	Reaction *WhatsappReactionService

	// Numbers reads the workspace's WhatsApp senders and their business profiles.
	Numbers *WhatsappNumbersService

	// BusinessAccounts reads the WhatsApp Business Accounts behind those senders.
	BusinessAccounts *WhatsappBusinessAccountsService

	// KeywordRules reads and configures what a reply to one of those senders does.
	KeywordRules *WhatsappKeywordRulesService

	// Suppressions reads and edits the addresses the workspace will not message.
	Suppressions *WhatsappSuppressionsService

	// CallingPermissions reads which contacts let those senders call them.
	CallingPermissions *WhatsappCallingPermissionsService

	// Agents reaches the Business Agent on one of those senders.
	Agents *WhatsappAgentsService

	// Conversations reads and triages the inbox threads on those senders.
	Conversations *WhatsappConversationsService

	// Files uploads media once to send by id from one of those senders.
	Files *WhatsappFilesService
}

// WhatsappSendParams is a single WhatsApp message send. Carry exactly one kind
// of content — a template, or one free-form arm. Which arms a send may use, and
// whether From is required for it, are the server's to decide, so this type
// enforces neither. Zero-value fields are omitted from the request.
type WhatsappSendParams struct {
	To   string // required; recipient phone number in E.164 format, a business-scoped user ID, or a group id (wag_…)
	From string // the business number to send from; omit for a Bird-managed template or a group send

	Template   string                             // the template's id (wat_…) or its slug (e.g. bird_otp)
	Language   string                             // template language as a BCP-47 tag; omit when the template has a single language
	Components []WhatsAppMessageTemplateComponent // values that fill the template's placeholders
	// Parameters fills the template by name instead of Components, keyed by the
	// names in the version's variables. A language with parameter bindings, or
	// with named variables in a card or a button URL, takes only Parameters.
	Parameters map[string]any
	// BidMultiplier scales a marketing language's maximum price for this message
	// only, from 0.1 to 2. Nil sends at the language's own bid.
	BidMultiplier *float64

	Text     *WhatsAppTextSend
	Image    *WhatsAppImageSend
	Video    *WhatsAppVideoSend
	Audio    *WhatsAppAudioSend
	Sticker  *WhatsAppStickerSend
	Document *WhatsAppDocumentSend
	Location *WhatsAppLocationSend

	// Interactive is body text plus something for the recipient to tap: reply
	// buttons, a list menu, a link button, media cards, a call button, or a
	// request for their location, contact details or permission to call.
	Interactive *WhatsAppInteractiveSend

	// ContactCards sends up to five contact cards. A card's Name needs
	// FormattedName plus at least one other part, and a PhoneNumber in E.164 earns
	// the card a button that opens a chat with it.
	ContactCards []WhatsAppContactCardSend

	// InReplyToMessageID quotes an earlier message from the same conversation
	// above this one, the way replying in the WhatsApp client does.
	InReplyToMessageID string

	Tags     []WhatsAppTag  // structured {name, value} labels for filtering and analytics
	Metadata map[string]any // arbitrary JSON stored on the message and echoed in webhooks
}

func (p WhatsappSendParams) toWire() oapi.WhatsAppMessageSendRequest {
	body := oapi.WhatsAppMessageSendRequest{To: p.To}
	if p.From != "" {
		from := p.From
		body.From = &from
	}
	if p.Template != "" || p.Language != "" || len(p.Components) > 0 || p.Parameters != nil || p.BidMultiplier != nil {
		var tmpl oapi.WhatsAppTemplateSend
		if p.Template != "" {
			// A wat_-prefixed value is the id; anything else is the slug handle.
			if strings.HasPrefix(p.Template, "wat_") {
				id := oapi.WhatsAppTemplateID(p.Template)
				tmpl.Id = &id
			} else {
				slug := oapi.TemplateSlug(p.Template)
				tmpl.Slug = &slug
			}
		}
		if p.Language != "" {
			language := p.Language
			tmpl.Language = &language
		}
		if len(p.Components) > 0 {
			components := p.Components
			tmpl.Components = &components
		}
		if p.Parameters != nil {
			parameters := p.Parameters
			tmpl.Parameters = &parameters
		}
		if p.BidMultiplier != nil {
			multiplier := *p.BidMultiplier
			tmpl.BidMultiplier = &multiplier
		}
		body.Template = &tmpl
	}
	body.Text = p.Text
	body.Image = p.Image
	body.Video = p.Video
	body.Audio = p.Audio
	body.Sticker = p.Sticker
	body.Document = p.Document
	body.Location = p.Location
	body.Interactive = p.Interactive
	if len(p.ContactCards) > 0 {
		cards := p.ContactCards
		body.ContactCards = &cards
	}
	if p.InReplyToMessageID != "" {
		id := oapi.WhatsAppMessageID(p.InReplyToMessageID)
		body.InReplyToMessageId = &id
	}
	if len(p.Tags) > 0 {
		tags := p.Tags
		body.Tags = &tags
	}
	if len(p.Metadata) > 0 {
		metadata := p.Metadata
		body.Metadata = &metadata
	}
	return body
}

// Send sends one WhatsApp message. Retried safely: a single idempotency key is
// reused across attempts. Provide your own key with option.WithIdempotencyKey.
func (s *WhatsappService) Send(ctx context.Context, params WhatsappSendParams, opts ...option.RequestOption) (*WhatsAppMessage, error) {
	wire := params.toWire()
	body, err := s.post(ctx, opts, func(ctx context.Context, idempotencyKey string, cfg requestConfig) (*http.Response, error) {
		p := &oapi.CreateWhatsAppMessageParams{}
		if idempotencyKey != "" {
			p.IdempotencyKey = &idempotencyKey
		}
		return s.client.oapi.CreateWhatsAppMessage(ctx, p, wire, cfg...)
	})
	if err != nil {
		return nil, err
	}
	var out WhatsAppMessage
	if err := decodeBody(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

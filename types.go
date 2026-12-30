package bird

import (
	"github.com/messagebird/bird-sdk-go/internal/oapi"
	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// Ptr returns a pointer to v, for setting optional pointer fields inline. Bool,
// String, Int, and Email are typed shorthands for the common cases:
//
//	bird.EmailSendParams{TrackOpens: bird.Bool(false)}
func Ptr[T any](v T) *T { return &v }

// Bool returns a pointer to v.
func Bool(v bool) *bool { return &v }

// String returns a pointer to v.
func String(v string) *string { return &v }

// Int returns a pointer to v.
func Int(v int) *int { return &v }

// Email returns a pointer to v as an email-typed field. A schema's `format: email`
// property is its own type on the wire, so bird.String does not fit one and Ptr
// needs the conversion spelled out:
//
//	bird.VerificationTo{Email: bird.Email("user@example.com")}
func Email(v string) *openapi_types.Email {
	e := openapi_types.Email(v)
	return &e
}

// Date is a calendar date with no time of day, as a `format: date` field carries
// it. Build one from a time.Time:
//
//	bird.WhatsAppNumberCallHoliday{Date: bird.Date{Time: day}, Start: "00:00", End: "23:59"}
type Date = openapi_types.Date

// Nullable is a nullable/clearable request-param field. It carries one of three
// states: a value, an explicit JSON null (clears the field), or unspecified (the
// zero value). Optional fields omit an unspecified value; required fields reject
// it locally. Request/response-shared models also use it; response-only fields stay pointers.
// Build it with Value or Null:
//
//	bird.AudienceUpdateParams{Description: bird.Null[string]()}   // clear
//	bird.AudienceUpdateParams{Description: bird.Value("Q4 leads")} // set
type Nullable[T any] = nullable.Nullable[T]

// Value sets a Nullable request field to send v.
func Value[T any](v T) Nullable[T] { return nullable.NewNullableWithValue(v) }

// Null sets a Nullable request field to send an explicit JSON null, clearing it.
func Null[T any]() Nullable[T] { return nullable.NewNullNullable[T]() }

// Public type aliases — the semver-locked names for the SDK's response and
// enum types. Typed IDs are plain strings on the wire, so they need no alias.

// BulkRowErrorType classifies an individual row in a bulk response.
type BulkRowErrorType = oapi.ErrorType

// EmailMessage is a sent message with aggregate delivery status.
type EmailMessage = oapi.EmailMessage

// EmailMessageContent contains the stored bodies for the selected recipient.
type EmailMessageContent = oapi.EmailMessageContent

// EmailMessageList is one page of messages plus its pagination cursors.
type EmailMessageList = oapi.EmailMessageList

// EmailBatch is the result of a batch send: one item per submitted message, in
// submission order.
type EmailBatch = oapi.EmailMessageBatchResponse

// EmailBatchItem is a single message's entry in a batch send result.
type EmailBatchItem = oapi.EmailMessageBatchItem

// EmailTag is a structured {Name, Value} label.
type EmailTag = oapi.Tag

// EmailAttachment is a file attachment on a send.
type EmailAttachment = oapi.EmailAttachment

// EmailStatus is a message's aggregate delivery status.
type EmailStatus = oapi.EmailMessageStatus

// Broadcast reads, returned by the Client.Broadcasts methods.
type (
	// EmailBroadcast is one broadcast with its audience reference and counters.
	EmailBroadcast = oapi.EmailBroadcast
	// EmailBroadcastList is one page of broadcasts plus its pagination cursors.
	EmailBroadcastList = oapi.EmailBroadcastList
	// EmailBroadcastCounts is how many contacts a broadcast's audience holds,
	// how many of those have an address, and how many of those addressable ones
	// are not suppressed. They describe the audience, not delivery, and sending
	// does not change them.
	EmailBroadcastCounts = oapi.EmailBroadcastCounts
	// EmailBroadcastClickedLink is one link in a broadcast, with how many
	// recipients clicked it.
	EmailBroadcastClickedLink = oapi.EmailBroadcastClickedLink
	// EmailBroadcastClickedLinkList is the links a broadcast's recipients
	// clicked, with a click count each.
	EmailBroadcastClickedLinkList = oapi.EmailBroadcastClickedLinkList
	// EmailBroadcastSendQuota is how much of a broadcast the organization's
	// email send allowance covers, read before sending it.
	EmailBroadcastSendQuota         = oapi.EmailBroadcastSendQuota
	EmailBroadcastFundingHold       = oapi.EmailBroadcastFundingHold
	EmailBroadcastFundingHoldReason = oapi.EmailBroadcastFundingHoldReason
	// EmailBroadcastStatus is where a broadcast stands in its lifecycle, reported
	// as EmailBroadcast.Status and taken by the broadcast list filter.
	EmailBroadcastStatus = oapi.EmailBroadcastStatus
	// EmailRecipient is one address a broadcast sent to, with its own state.
	EmailRecipient = oapi.EmailRecipient
	// EmailRecipientList is one page of recipients plus its pagination cursors.
	EmailRecipientList = oapi.EmailRecipientList
	// EmailEvent is one entry in a delivery timeline.
	EmailEvent = oapi.EmailEvent
	// EmailEventList is one page of events plus its pagination cursors.
	EmailEventList = oapi.EmailEventList
	// EmailBroadcastCategory is a broadcast's suppression policy, as every read
	// reports it. It is a separate type from the shared Category, so passing a
	// read value where a Category is wanted converts: Category(b.Category).
	EmailBroadcastCategory = oapi.EmailBroadcastCategory
	// EmailBroadcastFailureReason is why a failed broadcast stopped.
	EmailBroadcastFailureReason = oapi.EmailBroadcastFailureReason
	// EmailSendAllowanceWindow is the period a send allowance is measured over,
	// reported as EmailBroadcastSendQuota.LimitedBy.
	EmailSendAllowanceWindow = oapi.EmailSendAllowanceWindow
	// EmailSendAllowanceLimitReason explains what sets the monthly email limit.
	// It is reported as EmailBroadcastSendQuota.LimitReason.
	EmailSendAllowanceLimitReason = oapi.EmailSendAllowanceLimitReason
	// EmailBroadcastCountAllowance is the organization's broadcast count allowance
	// for the current billing period, or the UTC day when no current billing period
	// is available.
	// It is reported as EmailBroadcastSendQuota.Broadcasts.
	EmailBroadcastCountAllowance = oapi.EmailBroadcastCountAllowance
	// EmailRecipientStatus is where one recipient of a broadcast has got to.
	EmailRecipientStatus = oapi.EmailRecipientStatus
	// EmailEventBounceType is how a receiving server refused a message.
	EmailEventBounceType = oapi.EmailEventBounceType
	// EmailRecipientBounceType is how a receiving server refused this recipient's
	// copy. Distinct from EmailEventBounceType: a recipient carries its own.
	EmailRecipientBounceType = oapi.EmailRecipientBounceType
	// EmailEventRejectionReason is why we stopped an event's send.
	EmailEventRejectionReason = oapi.EmailEventRejectionReason
	// EmailRecipientRejectionReason is why we stopped sending to this recipient.
	EmailRecipientRejectionReason = oapi.EmailRecipientRejectionReason
	// RecipientRole is which address field a recipient was named in.
	RecipientRole = oapi.RecipientRole
)

// Enum vocabularies the read filters expose. Each is a named type, so a params
// field carries it rather than a bare string.
type (
	SortOrder            = oapi.SortOrder
	SMSTemplateSortField = oapi.SMSTemplateSortField
	AMBTemplateSortField = oapi.AMBTemplateSortField
	// AMBTemplateCategory is why messages sent from this template exist.
	AMBTemplateCategory = oapi.AMBTemplateCategory
	// TemplateScope distinguishes Bird's built-in templates from a workspace's own.
	TemplateScope = oapi.TemplateScope
	// TemplateStatus is where a template stands as a whole, on every channel.
	TemplateStatus = oapi.TemplateStatus
	// EmailTemplateThemeFilter is the closed set of themes the template list filter
	// takes, with EmailTemplateThemeFilter* constants. EmailTemplateTheme, the value
	// a template reports back, is open and has its own EmailTemplateTheme* constants.
	EmailTemplateThemeFilter = oapi.EmailTemplateThemeFilter
	// EmailTemplateCategory is whether a template is transactional or marketing.
	EmailTemplateCategory = oapi.EmailTemplateCategory
	// EmailTemplateSourceWrite is the closed set of authoring formats a template
	// can be created in. EmailTemplateSource, the value a template reports back,
	// is open, because a format Bird adds later has to parse on a client that
	// shipped before it.
	EmailTemplateSourceWrite = oapi.EmailTemplateSourceWrite
	// SMSMessageCategory is an SMS's content classification.
	SMSMessageCategory = oapi.SMSMessageCategory
	// SMSTemplateCategory is the traffic class accepted by an SMS template.
	SMSTemplateCategory = oapi.SMSTemplateCategory
	// EmailStatsSortMetric is the metric an email-stats breakdown sorts by.
	EmailStatsSortMetric = oapi.EmailStatsSortMetric
	// EmailEngagementSortMetric is the engagement metric a breakdown sorts by.
	EmailEngagementSortMetric = oapi.EmailEngagementSortMetric
	// EmailMailboxProviderSortMetric is the metric a mailbox-provider breakdown
	// sorts by.
	EmailMailboxProviderSortMetric = oapi.EmailMailboxProviderSortMetric
	// StatsTrendGrain is the bucket grain of a stats trend series.
	StatsTrendGrain = oapi.StatsTrendGrain
	// MessageDirection is whether a message was sent or received.
	MessageDirection = oapi.MessageDirection
	// EmailMessageStatus is an alias of EmailStatus, used by the read filters.
	EmailMessageStatus = oapi.EmailMessageStatus
	// EmailMessageCategory is an alias of Category, used by the read filters.
	EmailMessageCategory = oapi.EmailMessageCategory
	// EmailMessageEngagement is what a recipient did after delivery, used by the read filters.
	EmailMessageEngagement = oapi.EmailMessageEngagement
	// ContactIdentifierFilter is which identifier a contact has on file, used by the read filters.
	ContactIdentifierFilter = oapi.ContactIdentifierFilter
	// SMSStatsSortMetric is the metric an SMS-stats breakdown sorts by, for the
	// breakdowns whose rows carry rates as well as counts.
	SMSStatsSortMetric = oapi.SMSStatsSortMetric
	// SMSStatsLifecycleSortMetric is the reduced sort vocabulary of a breakdown
	// whose rows carry lifecycle counts only.
	SMSStatsLifecycleSortMetric = oapi.SMSStatsLifecycleSortMetric
	// StatsComparePeriod asks a stats summary for the preceding window too. Not
	// SMS-specific: every channel's summary read takes the same one value, so the
	// four still declaring it inline can $ref this instead.
	StatsComparePeriod = oapi.StatsComparePeriod
	// SMSSuppressionReasonFilter is why a suppression exists, used by the read filters.
	SMSSuppressionReasonFilter = oapi.SMSSuppressionReasonFilter
	// WhatsAppSuppressionReasonFilter is the same filter for WhatsApp, closed where
	// the record's own reason is extensible: a reason the server does not know
	// matches nothing, and an empty page reads as "not suppressed".
	WhatsAppSuppressionReasonFilter = oapi.WhatsAppSuppressionReasonFilter
	// AMBSuppressionReasonFilter is the same closed filter for Apple Messages for Business.
	AMBSuppressionReasonFilter = oapi.AMBSuppressionReasonFilter
	// SMSKeywordRuleScope distinguishes Bird's default keyword rules from a
	// workspace's own.
	SMSKeywordRuleScope        = oapi.SMSKeywordRuleScope
	SuppressionReasonFilter    = oapi.SuppressionReasonFilter
	SuppressionScopeTypeFilter = oapi.SuppressionScopeTypeFilter
)

// Hand-written because closing the enum took TemplateStatus out of the
// open-enum generator's reach, and these five were already published.
const (
	TemplateStatusDraft    = oapi.TemplateStatusDraft
	TemplateStatusPending  = oapi.TemplateStatusPending
	TemplateStatusActive   = oapi.TemplateStatusActive
	TemplateStatusRejected = oapi.TemplateStatusRejected
	TemplateStatusInactive = oapi.TemplateStatusInactive
)

// Email statistics responses, returned by the Client.Email.Stats methods. Each
// is the read-side body for one breakdown.
type (
	// EmailStatsSummary is the delivery/engagement/latency totals for a window,
	// optionally with a previous-period comparison. Returned by Stats.Summary.
	EmailStatsSummary = oapi.EmailStatsSummary
	// EmailStatsResponse is a time series of per-bucket points. Returned by
	// Stats.Daily and Stats.Hourly.
	EmailStatsResponse = oapi.EmailStatsResponse
	// EmailStatsTagsResponse is the ranked tag breakdown. Returned by Stats.ByTag.
	EmailStatsTagsResponse                    = oapi.EmailStatsTagsResponse
	EmailStatsByCategoryResponse              = oapi.EmailStatsByCategoryResponse
	EmailStatsBySendingIPResponse             = oapi.EmailStatsBySendingIpResponse
	EmailStatsBySendingDomainResponse         = oapi.EmailStatsBySendingDomainResponse
	EmailStatsByRecipientDomainResponse       = oapi.EmailStatsByRecipientDomainResponse
	EmailStatsByMailboxProviderResponse       = oapi.EmailStatsByMailboxProviderResponse
	EmailStatsByMailboxProviderRegionResponse = oapi.EmailStatsByMailboxProviderRegionResponse
	EmailStatsByTemplateResponse              = oapi.EmailStatsByTemplateResponse
	EmailStatsByBrandResponse                 = oapi.EmailStatsByBrandResponse
	EmailStatsBrandPeriod                     = oapi.EmailStatsBrandPeriod
	EmailStatsByLocationResponse              = oapi.EmailStatsByLocationResponse
	EmailStatsByClientResponse                = oapi.EmailStatsByClientResponse
	EmailStatsByBounceCodeResponse            = oapi.EmailStatsByBounceCodeResponse
	EmailStatsByComplaintTypeResponse         = oapi.EmailStatsByComplaintTypeResponse
	EmailStatsByBroadcastResponse             = oapi.EmailStatsByBroadcastResponse
	EmailStatsUnsubscribesResponse            = oapi.EmailStatsUnsubscribesResponse
	EmailTopic                                = oapi.EmailTopic
	EmailTopicList                            = oapi.EmailTopicList
	EmailTopicRecipientCheckResponse          = oapi.EmailTopicRecipientCheckResponse
	EmailTopicSortField                       = oapi.EmailTopicSortField
	EmailStatsQueryResponse                   = oapi.EmailStatsQueryResponse
	EmailStatsQueryGroup                      = oapi.EmailStatsQueryGroup
	EmailStatsQueryDimensions                 = oapi.EmailStatsQueryDimensions
	EmailStatsQueryMetrics                    = oapi.EmailStatsQueryMetrics
	EmailStatsQueryPeriod                     = oapi.EmailStatsQueryPeriod
	EmailStatsQueryPoint                      = oapi.EmailStatsQueryPoint
	EmailStatsQueryStringFilter               = oapi.EmailStatsQueryStringFilter
	EmailStatsQueryCategoryFilter             = oapi.EmailStatsQueryCategoryFilter
	EmailStatsQueryTemplateFilter             = oapi.EmailStatsQueryTemplateFilter
	EmailStatsQueryBrandFilter                = oapi.EmailStatsQueryBrandFilter
	EmailStatsQueryIPPoolFilter               = oapi.EmailStatsQueryIPPoolFilter
	EmailStatsQueryBroadcastFilter            = oapi.EmailStatsQueryBroadcastFilter
	EmailStatsQueryTagFilter                  = oapi.EmailStatsQueryTagFilter
	EmailTagStatsPoint                        = oapi.EmailTagStatsPoint
	EmailCategoryStatsPoint                   = oapi.EmailCategoryStatsPoint
	EmailSendingIPStatsPoint                  = oapi.EmailSendingIpStatsPoint
	EmailSendingDomainStatsPoint              = oapi.EmailSendingDomainStatsPoint
	EmailRecipientDomainStatsPoint            = oapi.EmailRecipientDomainStatsPoint
	EmailMailboxProviderStatsPoint            = oapi.EmailMailboxProviderStatsPoint
	EmailMailboxProviderRegionStatsPoint      = oapi.EmailMailboxProviderRegionStatsPoint
	EmailTemplateStatsPoint                   = oapi.EmailTemplateStatsPoint
	EmailBrandStatsPoint                      = oapi.EmailBrandStatsPoint
	EmailLocationStatsPoint                   = oapi.EmailLocationStatsPoint
	EmailClientStatsPoint                     = oapi.EmailClientStatsPoint
	EmailBounceCodeStatsPoint                 = oapi.EmailBounceCodeStatsPoint
	EmailComplaintTypeStatsPoint              = oapi.EmailComplaintTypeStatsPoint
	EmailBroadcastStatsPoint                  = oapi.EmailBroadcastStatsPoint
)

type EmailHealth = oapi.EmailHealth

// Email template reads, returned by the Client.Email.Templates methods.
type (
	// EmailTemplate is one template with its draft and published versions.
	EmailTemplate = oapi.EmailTemplate
	// EmailTemplateSummary is a template's list row.
	EmailTemplateSummary = oapi.EmailTemplateSummary
	// EmailTemplateList is one page of templates plus its pagination cursors.
	EmailTemplateList = oapi.EmailTemplateList
	// EmailTemplatePreview is a template rendered with sample values, with the
	// client-compatibility findings the render turned up.
	EmailTemplatePreview = oapi.EmailTemplatePreview
	// EmailTemplateBroadcastSummary is one broadcast blocking a template delete.
	EmailTemplateBroadcastSummary = oapi.EmailTemplateBroadcastSummary
	// EmailTemplateBroadcastList is one page of those broadcasts plus its
	// pagination cursors.
	EmailTemplateBroadcastList = oapi.EmailTemplateBroadcastList
	// EmailTemplateVersion is one version of a template with its per-language
	// content.
	EmailTemplateVersion = oapi.EmailTemplateVersion
	// EmailTemplateVersionSummary is a version's list row.
	EmailTemplateVersionSummary = oapi.EmailTemplateVersionSummary
	// EmailTemplateVersionList is one page of versions plus its pagination
	// cursors.
	EmailTemplateVersionList = oapi.EmailTemplateVersionList
	// EmailTemplateSubmitResult is the outcome of submitting a draft: the frozen
	// version, or the problems that stopped it freezing.
	EmailTemplateSubmitResult = oapi.EmailTemplateSubmitResult
	// EmailTemplateLanguage is one language's subject and body on a version.
	EmailTemplateLanguage = oapi.EmailTemplateLanguage
	// EmailTemplateLanguageList is every language a version carries.
	EmailTemplateLanguageList = oapi.EmailTemplateLanguageList
	// EmailTemplateLanguageSaved is a written language and its new revision,
	// with the same advisory client-compatibility report the language read
	// carries.
	EmailTemplateLanguageSaved = oapi.EmailTemplateLanguageSaved
	// EmailTemplateLanguageContent is one language's subject and bodies, the
	// value side of the map Create takes.
	EmailTemplateLanguageContent = oapi.EmailTemplateLanguageContent
)

// Reusable email block reads and inputs, used by the Client.Email.Blocks
// methods.
type (
	// EmailBlock is one block's metadata; its content lives on its languages.
	EmailBlock = oapi.EmailBlock
	// EmailBlockList is one page of blocks plus its pagination cursors.
	EmailBlockList = oapi.EmailBlockList
	// EmailBlockSortField orders a block list.
	EmailBlockSortField = oapi.EmailBlockSortField
	// EmailBlockFragmentValidation is a passing check of an unsaved section,
	// with its derived plain text.
	EmailBlockFragmentValidation = oapi.EmailBlockFragmentValidation
	// EmailBlockLanguage is one language's draft section and revision.
	EmailBlockLanguage = oapi.EmailBlockLanguage
	// EmailBlockLanguageList is a block's languages, without content.
	EmailBlockLanguageList = oapi.EmailBlockLanguageList
	// EmailBlockSubmission is a publication and the revisions it made live.
	EmailBlockSubmission = oapi.EmailBlockSubmission
	// EmailBlockRevision is one published revision with its section.
	EmailBlockRevision = oapi.EmailBlockRevision
	// EmailBlockRevisionSummary is a published revision's list row.
	EmailBlockRevisionSummary = oapi.EmailBlockRevisionSummary
	// EmailBlockRevisionList is one page of a language's published revisions.
	EmailBlockRevisionList = oapi.EmailBlockRevisionList
	// EmailBlockRevisionSortField orders a published revision list.
	EmailBlockRevisionSortField = oapi.EmailBlockRevisionSortField
)

// SMS statistics responses, returned by the Client.Sms.Stats methods. Each is
// the read-side body for one breakdown; the Inbound set counts messages the
// workspace's own numbers received rather than what it sent.
type (
	// SMSStatsSummary is the delivery and latency totals for a window,
	// optionally with a previous-period comparison. Returned by Stats.Summary.
	SMSStatsSummary = oapi.SMSStatsSummary
	// SMSStatsResponse is a time series of per-bucket points. Returned by
	// Stats.Daily and Stats.Hourly.
	SMSStatsResponse              = oapi.SMSStatsResponse
	SMSStatsByContentTypeResponse = oapi.SMSStatsByContentTypeResponse
	SMSStatsByCountryResponse     = oapi.SMSStatsByCountryResponse
	SMSStatsByCarrierResponse     = oapi.SMSStatsByCarrierResponse
	SMSStatsByCategoryResponse    = oapi.SMSStatsByCategoryResponse
	SMSStatsByOriginatorResponse  = oapi.SMSStatsByOriginatorResponse
	SMSStatsByStatusResponse      = oapi.SMSStatsByStatusResponse
	SMSStatsByErrorCodeResponse   = oapi.SMSStatsByErrorCodeResponse
	SMSStatsByTagResponse         = oapi.SMSStatsByTagResponse
	SMSStatsByCostCenterResponse  = oapi.SMSStatsByCostCenterResponse

	SMSInboundStatsSummaryResponse       = oapi.SMSInboundStatsSummaryResponse
	SMSInboundStatsResponse              = oapi.SMSInboundStatsResponse
	SMSInboundStatsByContentTypeResponse = oapi.SMSInboundStatsByContentTypeResponse
	SMSInboundStatsByCountryResponse     = oapi.SMSInboundStatsByCountryResponse
	SMSInboundStatsByOperatorResponse    = oapi.SMSInboundStatsByOperatorResponse
	SMSInboundStatsByNumberResponse      = oapi.SMSInboundStatsByNumberResponse
)

// SMSEventList is the lifecycle timeline of one SMS, oldest first. Returned by
// Sms.ListEvents.
type SMSEventList = oapi.SMSEventList

// SMSKeywordRule is what one keyword does when a subscriber texts it, Bird's or
// the workspace's own; SMSKeywordRuleList is the (unpaginated) set of them.
type (
	SMSKeywordRule     = oapi.SMSKeywordRule
	SMSKeywordRuleList = oapi.SMSKeywordRuleList
)

// SMSSuppression is one sender-and-subscriber pair Bird will not deliver to;
// SMSSuppressionList is a page of them.
type (
	SMSSuppression     = oapi.SMSSuppression
	SMSSuppressionList = oapi.SMSSuppressionList
)

type (
	// SMSTemplate is one shallow template identity and its authoring state.
	// Version and language responses carry its variables and text.
	SMSTemplate                = oapi.SMSTemplate
	SMSTemplateSummary         = oapi.SMSTemplateSummary
	SMSTemplateList            = oapi.SMSTemplateList
	SMSTemplateVersion         = oapi.SMSTemplateVersion
	SMSTemplateVersionSummary  = oapi.SMSTemplateVersionSummary
	SMSTemplateVersionList     = oapi.SMSTemplateVersionList
	SMSTemplateVersionLanguage = oapi.SMSTemplateVersionLanguage
	SMSTemplateLanguage        = oapi.SMSTemplateLanguage
	SMSTemplateLanguageSummary = oapi.SMSTemplateLanguageSummary
	SMSTemplateLanguageList    = oapi.SMSTemplateLanguageList
)

// SMSMessage is a sent or received SMS with its status, segment breakdown, and
// cost; SMSMessageList is a page of messages; SMSBatch is a batch-send result.
type (
	SMSMessage     = oapi.SMSMessage
	SMSMessageList = oapi.SMSMessageList
	SMSBatch       = oapi.SMSMessageBatchResponse
)

// SMSTag is a structured {name, value} label on an SMS send.
type SMSTag = oapi.Tag

// SMSBinary is an 8-bit binary SMS payload: a hexadecimal user data header (Udh)
// and its hexadecimal Data.
type SMSBinary = oapi.SMSBinary

// SMSStatus is a message's delivery status.
type SMSStatus = oapi.SMSMessageStatus

// Contact is a workspace contact; ContactList is a page of contacts;
// ContactUpsertResult is the result of a bulk upsert, with one
// ContactUpsertResultItem per submitted contact in submission order.
type (
	Contact                 = oapi.Contact
	ContactList             = oapi.ContactList
	ContactUpsertResult     = oapi.ContactUpsertResult
	ContactUpsertResultItem = oapi.ContactUpsertResultItem
)

// Preference is one recorded consent grant or opt-out; PreferenceList is a
// page of them.
type (
	Preference     = oapi.Preference
	PreferenceList = oapi.PreferenceList
)

// Label is one label in the workspace's catalogue; LabelList is the whole
// catalogue.
type (
	Label     = oapi.Label
	LabelList = oapi.LabelList
)

// PreferenceStatus is what a statement says: granted records consent to
// receive messages, revoked records an opt-out.
type PreferenceStatus = oapi.PreferenceStatus

const (
	PreferenceStatusGranted PreferenceStatus = "granted"
	PreferenceStatusRevoked PreferenceStatus = "revoked"
)

// PreferenceCoverage is how much traffic a statement covers:
// non_transactional keeps transactional messages such as receipts and
// verification codes flowing; all covers every message.
type PreferenceCoverage = oapi.PreferenceCoverage

const (
	PreferenceCoverageAll              PreferenceCoverage = "all"
	PreferenceCoverageNonTransactional PreferenceCoverage = "non_transactional"
)

// PreferenceWriteResult is the outcome of a preference create or delete.
// Applied true means the write took effect; applied false means it was
// refused by causal ordering or complaint protection. Preference carries the
// surviving statement. A recorded individual consent can change protection
// while a later opt-out or deletion still applies.
type PreferenceWriteResult = oapi.PreferenceWriteResult

// Audience is a static audience of contacts; AudienceList is a page of
// audiences. AudienceMember pairs a contact with the time it joined;
// AudienceMemberList is a page of members.
type (
	Audience                             = oapi.Audience
	AudienceList                         = oapi.AudienceList
	AudienceMember                       = oapi.AudienceMember
	AudienceMemberList                   = oapi.AudienceMemberList
	AudienceMembershipResponse           = oapi.AudienceMembershipResponse
	AudienceMembershipStatisticsResponse = oapi.AudienceMembershipStatisticsResponse
)

// ContactProperty is a custom contact property definition; ContactPropertyList
// is a page of properties.
type (
	ContactProperty     = oapi.ContactProperty
	ContactPropertyList = oapi.ContactPropertyList
)

// Domain is a sending domain with its DNS records and per-capability status;
// DomainList is a page of domains. DNSRecord is one required DNS record and its
// verification state; DomainDKIM is the domain's active DKIM signing
// configuration; DomainCapabilities is the per-capability readiness breakdown.
// The write-side *Config aliases accompany DomainCreateParams / DomainUpdateParams.
type (
	Domain     = oapi.Domain
	DomainList = oapi.DomainList

	// Number is a number the workspace holds; NumberList is a page of them.
	// AvailableNumber is one on sale and AvailableNumberList a page of those.
	// NumbersOrder is a purchase and NumbersOrderList a page of purchases.
	Number                 = oapi.Number
	NumberList             = oapi.NumberList
	NumberBulkCancelResult = oapi.NumberBulkCancelResult
	AvailableNumber        = oapi.AvailableNumber
	AvailableNumberList    = oapi.AvailableNumberList
	NumbersOrder           = oapi.NumbersOrder
	NumbersOrderList       = oapi.NumbersOrderList
	DNSRecord              = oapi.DNSRecord
	DomainDKIM             = oapi.DomainDKIM
	DomainCapabilities     = oapi.DomainCapabilities
	DomainCapability       = oapi.DomainCapability
	DomainStatus           = oapi.DomainStatus
)

type (
	ComplianceRequirement       = oapi.ComplianceRequirement
	ComplianceSubmission        = oapi.ComplianceSubmission
	ComplianceDomainProof       = oapi.ComplianceDomainProof
	ComplianceIdentity          = oapi.ComplianceIdentity
	ComplianceIdentityList      = oapi.ComplianceIdentityList
	ComplianceIdentitySortField = oapi.ComplianceIdentitySortField
	Attachment                  = oapi.Attachment
	ComplianceAttachment        = oapi.Attachment
	AttachmentList              = oapi.AttachmentList
	AttachmentSortField         = oapi.AttachmentSortField
)

type (
	Suppression          = oapi.Suppression
	SuppressionList      = oapi.SuppressionList
	SuppressionScope     = oapi.SuppressionScope
	SuppressionScopeType = oapi.SuppressionScopeType
)

// WhatsAppMessage is a sent or received WhatsApp message; WhatsAppMessageList
// is a page of messages.
type (
	WhatsAppMessage     = oapi.WhatsAppMessage
	WhatsAppMessageList = oapi.WhatsAppMessageList
)

// WhatsAppFile is a file uploaded to send by id from one WhatsApp number.
type WhatsAppFile = oapi.WhatsAppFile

// WhatsAppMessageStatus is a message's delivery status.
type WhatsAppMessageStatus = oapi.WhatsAppMessageStatus

// WhatsAppReadReceipt is the acknowledgement Bird accepted for an inbound
// message. Nothing reports back afterwards: WhatsApp publishes no callback for
// one.
type WhatsAppReadReceipt = oapi.WhatsAppReadReceipt

// WhatsAppReaction is a reaction standing on a message right now, one per
// sender; WhatsAppReactionAccepted is the reaction a place request accepted,
// which names the log entry it created.
type (
	WhatsAppReaction         = oapi.WhatsAppReaction
	WhatsAppReactionAccepted = oapi.WhatsAppReactionAccepted
)

// WhatsAppReactionEvent is one change to a message's reactions — an emoji
// placed, replaced, or taken back; WhatsAppReactionEventList is a page of them.
type (
	WhatsAppReactionEvent     = oapi.WhatsAppReactionEvent
	WhatsAppReactionEventList = oapi.WhatsAppReactionEventList
)

// WhatsAppEvent is a single lifecycle event on a message's timeline;
// WhatsAppEventList is the (unpaginated) timeline for one message.
type (
	WhatsAppEvent     = oapi.WhatsAppEvent
	WhatsAppEventList = oapi.WhatsAppEventList
)

// A WhatsApp group and the three things hung off it: participants, join
// requests, and pinned messages.
type (
	WhatsAppGroup                          = oapi.WhatsAppGroup
	WhatsAppGroupList                      = oapi.WhatsAppGroupList
	WhatsAppGroupID                        = oapi.WhatsAppGroupID
	WhatsAppGroupCreate                    = oapi.WhatsAppGroupCreate
	WhatsAppGroupUpdate                    = oapi.WhatsAppGroupUpdate
	WhatsAppGroupStatus                    = oapi.WhatsAppGroupStatus
	WhatsAppGroupSortField                 = oapi.WhatsAppGroupSortField
	WhatsAppGroupInviteLink                = oapi.WhatsAppGroupInviteLink
	WhatsAppGroupJoinRequest               = oapi.WhatsAppGroupJoinRequest
	WhatsAppGroupJoinRequestID             = oapi.WhatsAppGroupJoinRequestID
	WhatsAppGroupJoinRequestList           = oapi.WhatsAppGroupJoinRequestList
	WhatsAppGroupJoinRequestSortField      = oapi.WhatsAppGroupJoinRequestSortField
	WhatsAppGroupJoinRequestDecision       = oapi.WhatsAppGroupJoinRequestDecision
	WhatsAppGroupJoinRequestDecisionResult = oapi.WhatsAppGroupJoinRequestDecisionResult
	WhatsAppGroupPinnedMessage             = oapi.WhatsAppGroupPinnedMessage
	WhatsAppGroupPinnedMessageCreate       = oapi.WhatsAppGroupPinnedMessageCreate
	WhatsAppGroupParticipant               = oapi.WhatsAppGroupParticipant
	WhatsAppGroupJoinRequestFailure        = oapi.WhatsAppGroupJoinRequestFailure
	WhatsAppGroupOperation                 = oapi.WhatsAppGroupOperation
	WhatsAppGroupOperationField            = oapi.WhatsAppGroupOperationField
	WhatsAppGroupOperationResult           = oapi.WhatsAppGroupOperationResult
	WhatsAppGroupOperationStatus           = oapi.WhatsAppGroupOperationStatus
	WhatsAppGroupOperationType             = oapi.WhatsAppGroupOperationType
	WhatsAppGroupError                     = oapi.WhatsAppGroupError
)

// The template registry, read at three levels: a template is the handle a send
// names, a version is one immutable submission of it, and a language is one
// language's content within a version. The Summary forms carry no content.
// Events are the history of a template's languages at WhatsApp.
type (
	WhatsAppTemplate                = oapi.WhatsAppTemplate
	WhatsAppTemplateList            = oapi.WhatsAppTemplateList
	WhatsAppTemplateVersion         = oapi.WhatsAppTemplateVersion
	WhatsAppTemplateVersionSummary  = oapi.WhatsAppTemplateVersionSummary
	WhatsAppTemplateVersionList     = oapi.WhatsAppTemplateVersionList
	WhatsAppTemplateLanguage        = oapi.WhatsAppTemplateLanguage
	WhatsAppTemplateLanguageSummary = oapi.WhatsAppTemplateLanguageSummary
	WhatsAppTemplateLanguageList    = oapi.WhatsAppTemplateLanguageList
	WhatsAppTemplateEvent           = oapi.WhatsAppTemplateEvent
	WhatsAppTemplateEventList       = oapi.WhatsAppTemplateEventList
)

// WhatsAppTemplateComponent is one content block of a language; the other four
// carry Meta's verdict on the language that holds them.
type (
	WhatsAppTemplateComponent       = oapi.WhatsAppTemplateComponent
	WhatsAppTemplatePause           = oapi.WhatsAppTemplatePause
	WhatsAppTemplateQuality         = oapi.WhatsAppTemplateQuality
	WhatsAppTemplateRejection       = oapi.WhatsAppTemplateRejection
	WhatsAppTemplateSubmissionError = oapi.WhatsAppTemplateSubmissionError
)

// What the authoring writes return, and the blocks nested inside a
// WhatsAppTemplateComponentWrite, which a caller has to name to build one.
type (
	WhatsAppTemplateSubmitResult           = oapi.WhatsAppTemplateSubmitResult
	WhatsAppTemplateSubmitProblem          = oapi.WhatsAppTemplateSubmitProblem
	WhatsAppTemplateLanguageSaved          = oapi.WhatsAppTemplateLanguageSaved
	WhatsAppTemplateExampleParameterWrite  = oapi.WhatsAppTemplateExampleParameterWrite
	WhatsAppTemplateParameterTypeWrite     = oapi.WhatsAppTemplateParameterTypeWrite
	WhatsAppTemplateButtonWrite            = oapi.WhatsAppTemplateButtonWrite
	WhatsAppTemplateButtonTypeWrite        = oapi.WhatsAppTemplateButtonTypeWrite
	WhatsAppTemplateButtonOtpTypeWrite     = oapi.WhatsAppTemplateButtonOtpTypeWrite
	WhatsAppTemplateCardWrite              = oapi.WhatsAppTemplateCardWrite
	WhatsAppTemplateCardComponentWrite     = oapi.WhatsAppTemplateCardComponentWrite
	WhatsAppTemplateCardComponentTypeWrite = oapi.WhatsAppTemplateCardComponentTypeWrite
	WhatsAppTemplateCardHeaderFormatWrite  = oapi.WhatsAppTemplateCardHeaderFormatWrite
)

// The senders a send can name: a WhatsAppNumber is one connected number and the
// state WhatsApp reports for it, WhatsAppNumberProfile is what people see about
// the business in WhatsApp, WhatsAppNumberCalling is whether and when people can
// call the number, and a WhatsAppNumberEvent is one step in how the number
// reached its current state.
type (
	WhatsAppNumber          = oapi.WhatsAppNumber
	WhatsAppNumberID        = oapi.WhatsAppNumberID
	WhatsAppNumberList      = oapi.WhatsAppNumberList
	WhatsAppNumberProfile   = oapi.WhatsAppNumberProfile
	WhatsAppNumberCalling   = oapi.WhatsAppNumberCalling
	WhatsAppNumberEvent     = oapi.WhatsAppNumberEvent
	WhatsAppNumberEventList = oapi.WhatsAppNumberEventList
)

// The filters a number or event list takes. WhatsAppNumberStatus is an open
// enum, so openenums.gen.go declares it in this package already.
type (
	WhatsAppNumberScope          = oapi.WhatsAppNumberScope
	WhatsAppNumberSortField      = oapi.WhatsAppNumberSortField
	WhatsAppNumberEventSortField = oapi.WhatsAppNumberEventSortField
)

// WhatsAppBusinessAccount is the account a number reports in its own Waba
// field, carrying Meta's reviews of the business rather than of the number.
type (
	WhatsAppBusinessAccount          = oapi.WhatsAppBusinessAccount
	WhatsAppBusinessAccountList      = oapi.WhatsAppBusinessAccountList
	WhatsAppBusinessAccountSortField = oapi.WhatsAppBusinessAccountSortField
)

// WhatsAppKeywordRule is one rule in the ladder that answers an inbound reply.
// Keywords carries only what the rule adds and ExcludedKeywords what it removes;
// EffectiveKeywords is what actually matches, Bird's set minus the exclusions
// plus the additions.
type (
	WhatsAppKeywordRule      = oapi.WhatsAppKeywordRule
	WhatsAppKeywordRuleList  = oapi.WhatsAppKeywordRuleList
	WhatsAppKeywordRuleScope = oapi.WhatsAppKeywordRuleScope
)

// WhatsAppSuppression is one period during which an address is not messaged;
// WhatsAppSuppressionList is a page of the periods in force. EndedAt being nil
// is what "in force" means, so an ended record reads back by ID but never from
// the list.
type (
	WhatsAppSuppression     = oapi.WhatsAppSuppression
	WhatsAppSuppressionList = oapi.WhatsAppSuppressionList
)

// WhatsAppCallingPermission is one contact's live permission for one of your
// numbers to call them; WhatsAppCallingPermissionList is a page of them.
// Neither the list nor Get returns a rejected, withdrawn or expired one.
type (
	WhatsAppCallingPermission     = oapi.WhatsAppCallingPermission
	WhatsAppCallingPermissionList = oapi.WhatsAppCallingPermissionList
)

// WhatsAppAgentNotification is one notification sent to a number's agent, with
// what came of it; WhatsAppAgentNotificationList is a page of them, newest first.
type (
	WhatsAppAgentNotification       = oapi.WhatsAppAgentNotification
	WhatsAppAgentNotificationList   = oapi.WhatsAppAgentNotificationList
	WhatsAppAgentNotificationStatus = oapi.WhatsAppAgentNotificationStatus
	WhatsAppAgentNotificationError  = oapi.WhatsAppAgentNotificationError
)

const (
	WhatsAppAgentNotificationStatusAccepted = oapi.WhatsAppAgentNotificationStatusAccepted
	WhatsAppAgentNotificationStatusSuccess  = oapi.WhatsAppAgentNotificationStatusSuccess
	WhatsAppAgentNotificationStatusSkipped  = oapi.WhatsAppAgentNotificationStatusSkipped
	WhatsAppAgentNotificationStatusFailed   = oapi.WhatsAppAgentNotificationStatusFailed
)

// WhatsAppConversation is one inbox thread with a contact or group, and
// WhatsAppConversationEvent one move of its control or assignment.
type (
	WhatsAppConversation                    = oapi.WhatsAppConversation
	WhatsAppConversationList                = oapi.WhatsAppConversationList
	WhatsAppConversationEvent               = oapi.WhatsAppConversationEvent
	WhatsAppConversationEventList           = oapi.WhatsAppConversationEventList
	WhatsAppConversationServiceWindowStatus = oapi.WhatsAppConversationServiceWindowStatus
)

// PhoneNumberLookup is what we know about a phone number; EmailLookup is the
// verdict on an email address. Every block a phone lookup carries reports its
// own status, so a partial answer is visible rather than silent.
type (
	PhoneNumberLookup        = oapi.PhoneNumberLookup
	EmailLookup              = oapi.EmailLookup
	EmailLookupBatchResponse = oapi.EmailLookupBatchResponse
	EmailLookupBatchItem     = oapi.EmailLookupBatchItem
)

// WhatsApp statistics responses, returned by the Client.Whatsapp.Stats methods.
// Each is the read-side body for one breakdown; the Inbound set counts
// messages the workspace's own numbers received rather than what it sent.
type (
	// WhatsAppStatsSummary is the delivery and latency totals for a window,
	// optionally with a previous-period comparison. Returned by Stats.Summary.
	WhatsAppStatsSummary = oapi.WhatsAppStatsSummary
	// WhatsAppStatsResponse is a time series of per-bucket points. Returned by
	// Stats.Daily and Stats.Hourly.
	WhatsAppStatsResponse                   = oapi.WhatsAppStatsResponse
	WhatsAppStatsByErrorCodeResponse        = oapi.WhatsAppStatsByErrorCodeResponse
	WhatsAppStatsByTemplateResponse         = oapi.WhatsAppStatsByTemplateResponse
	WhatsAppStatsByTemplateCategoryResponse = oapi.WhatsAppStatsByTemplateCategoryResponse
	WhatsAppStatsByTagResponse              = oapi.WhatsAppStatsByTagResponse
	WhatsAppStatsByPhoneNumberResponse      = oapi.WhatsAppStatsByPhoneNumberResponse
	WhatsAppStatsByCountryResponse          = oapi.WhatsAppStatsByCountryResponse

	WhatsAppInboundStatsSummaryResponse       = oapi.WhatsAppInboundStatsSummaryResponse
	WhatsAppInboundStatsResponse              = oapi.WhatsAppInboundStatsResponse
	WhatsAppInboundStatsByPhoneNumberResponse = oapi.WhatsAppInboundStatsByPhoneNumberResponse
	WhatsAppInboundStatsByAdResponse          = oapi.WhatsAppInboundStatsByAdResponse
	WhatsAppInboundStatsByPostResponse        = oapi.WhatsAppInboundStatsByPostResponse
)

// WhatsAppMessageTemplateComponent is a filled-in template component — supplied
// on a template send and echoed back on the sent message.
// WhatsAppMessageTemplateComponentParameter is one of its placeholder values.
type (
	WhatsAppMessageTemplateComponent          = oapi.WhatsAppMessageTemplateComponent
	WhatsAppMessageTemplateComponentParameter = oapi.WhatsAppMessageTemplateComponentParameter
)

// The content keys an Apple Messages send carries in place of a template, each
// the wire object verbatim.
type (
	AMBText        = oapi.AMBText
	AMBRichLink    = oapi.AMBRichLink
	AMBInteractive = oapi.AMBInteractive
)

// The wire objects nested inside the content keys, so a caller can build any
// message the keys carry.
type (
	AMBAttachmentID                = oapi.AMBAttachmentID
	AMBAuthenticationID            = oapi.AMBAuthenticationID
	AMBFormDatePickerOptions       = oapi.AMBFormDatePickerOptions
	AMBFormDatePickerPage          = oapi.AMBFormDatePickerPage
	AMBFormDatePickerPageType      = oapi.AMBFormDatePickerPageType
	AMBFormInputOptions            = oapi.AMBFormInputOptions
	AMBFormInputPage               = oapi.AMBFormInputPage
	AMBFormInputPageType           = oapi.AMBFormInputPageType
	AMBFormInputType               = oapi.AMBFormInputType
	AMBFormPage                    = oapi.AMBFormPage
	AMBFormPickerItem              = oapi.AMBFormPickerItem
	AMBFormPickerPage              = oapi.AMBFormPickerPage
	AMBFormPickerPageType          = oapi.AMBFormPickerPageType
	AMBFormSelectItem              = oapi.AMBFormSelectItem
	AMBFormSelectPage              = oapi.AMBFormSelectPage
	AMBFormSelectPageType          = oapi.AMBFormSelectPageType
	AMBFormSplash                  = oapi.AMBFormSplash
	AMBIMessageApp                 = oapi.AMBIMessageApp
	AMBLinkPreviews                = oapi.AMBLinkPreviews
	AMBListPickerItem              = oapi.AMBListPickerItem
	AMBListPickerSection           = oapi.AMBListPickerSection
	AMBLocation                    = oapi.AMBLocation
	AMBMessageBubble               = oapi.AMBMessageBubble
	AMBMessageBubbleStyle          = oapi.AMBMessageBubbleStyle
	AMBNativeAttachment            = oapi.AMBNativeAttachment
	AMBNativeAuthentication        = oapi.AMBNativeAuthentication
	AMBNativeDynamic               = oapi.AMBNativeDynamic
	AMBNativeEvent                 = oapi.AMBNativeEvent
	AMBNativeFormData              = oapi.AMBNativeFormData
	AMBNativeImage                 = oapi.AMBNativeImage
	AMBNativeListPicker            = oapi.AMBNativeListPicker
	AMBNativePayment               = oapi.AMBNativePayment
	AMBNativeQuickReply            = oapi.AMBNativeQuickReply
	AMBNativeRichLinkAssets        = oapi.AMBNativeRichLinkAssets
	AMBNativeRichLinkData          = oapi.AMBNativeRichLinkData
	AMBNativeRichLinkImage         = oapi.AMBNativeRichLinkImage
	AMBNativeRichLinkImageMimeType = oapi.AMBNativeRichLinkImageMimeType
	AMBNativeRichLinkVideo         = oapi.AMBNativeRichLinkVideo
	AMBPaymentID                   = oapi.AMBPaymentID
	AMBQuickReplyItem              = oapi.AMBQuickReplyItem
	AMBRichLinkConstruct           = oapi.AMBRichLinkConstruct
	AMBRichLinkLayout              = oapi.AMBRichLinkLayout
	AMBTimeSlot                    = oapi.AMBTimeSlot
	CountryCode                    = oapi.CountryCode
)

const (
	AMBRichLinkLayoutIcon   = oapi.AMBRichLinkLayoutIcon
	AMBRichLinkLayoutSquare = oapi.AMBRichLinkLayoutSquare
	AMBRichLinkLayoutLarge  = oapi.AMBRichLinkLayoutLarge
)

// The free-form content arms a send carries in place of a template. Each is the
// wire object verbatim: the SDK sugars only the template handle, because the
// server decides which single arm a send may carry and reports the verdict.
type (
	WhatsAppTextSend     = oapi.WhatsAppTextSend
	WhatsAppImageSend    = oapi.WhatsAppImageSend
	WhatsAppVideoSend    = oapi.WhatsAppVideoSend
	WhatsAppAudioSend    = oapi.WhatsAppAudioSend
	WhatsAppStickerSend  = oapi.WhatsAppStickerSend
	WhatsAppDocumentSend = oapi.WhatsAppDocumentSend
	WhatsAppLocationSend = oapi.WhatsAppLocationSend
)

// The interactive send arm and the shapes it nests. Each is the wire object
// verbatim: `Type` names the kind and the matching field carries it, and the
// server rejects a send that carries a second kind's field.
type (
	WhatsAppInteractiveSend                 = oapi.WhatsAppInteractiveSend
	WhatsAppInteractiveHeaderSend           = oapi.WhatsAppInteractiveHeaderSend
	WhatsAppInteractiveButtonSend           = oapi.WhatsAppInteractiveButtonSend
	WhatsAppInteractiveQuickReplyButtonSend = oapi.WhatsAppInteractiveQuickReplyButtonSend
	WhatsAppInteractiveCtaUrlSend           = oapi.WhatsAppInteractiveCtaUrlSend
	WhatsAppInteractiveVoiceCallSend        = oapi.WhatsAppInteractiveVoiceCallSend
	WhatsAppInteractiveListSend             = oapi.WhatsAppInteractiveListSend
	WhatsAppInteractiveListSectionSend      = oapi.WhatsAppInteractiveListSectionSend
	WhatsAppInteractiveListRowSend          = oapi.WhatsAppInteractiveListRowSend
	WhatsAppInteractiveCardSend             = oapi.WhatsAppInteractiveCardSend
	WhatsAppInteractiveCardHeaderSend       = oapi.WhatsAppInteractiveCardHeaderSend
)

// The contact-card send arm and the shapes it nests. Each is the wire object
// verbatim: a card's Name needs FormattedName plus at least one other part, and a
// PhoneNumber in E.164 earns the card a button that opens a chat with it.
type (
	WhatsAppContactCardSend    = oapi.WhatsAppContactCardSend
	WhatsAppContactNameSend    = oapi.WhatsAppContactNameSend
	WhatsAppContactOrgSend     = oapi.WhatsAppContactOrgSend
	WhatsAppContactPhoneSend   = oapi.WhatsAppContactPhoneSend
	WhatsAppContactEmailSend   = oapi.WhatsAppContactEmailSend
	WhatsAppContactUrlSend     = oapi.WhatsAppContactUrlSend
	WhatsAppContactAddressSend = oapi.WhatsAppContactAddressSend
)

// The kinds a send may name, and the kinds its header and buttons may name.
// Closed on the write side, unlike their read counterparts above: WhatsApp adds
// kinds we render back before we accept them on a send. The names carry the
// schemas' own `Write` infix so each constant reads against the field it sets.
type (
	WhatsAppInteractiveTypeWrite       = oapi.WhatsAppInteractiveTypeWrite
	WhatsAppInteractiveHeaderTypeWrite = oapi.WhatsAppInteractiveHeaderTypeWrite
	WhatsAppInteractiveButtonTypeWrite = oapi.WhatsAppInteractiveButtonTypeWrite
)

const (
	WhatsAppInteractiveTypeWriteButton                 = oapi.WhatsAppInteractiveTypeWriteButton
	WhatsAppInteractiveTypeWriteList                   = oapi.WhatsAppInteractiveTypeWriteList
	WhatsAppInteractiveTypeWriteCtaUrl                 = oapi.WhatsAppInteractiveTypeWriteCtaUrl
	WhatsAppInteractiveTypeWriteCarousel               = oapi.WhatsAppInteractiveTypeWriteCarousel
	WhatsAppInteractiveTypeWriteLocationRequestMessage = oapi.WhatsAppInteractiveTypeWriteLocationRequestMessage
	WhatsAppInteractiveTypeWriteRequestContactInfo     = oapi.WhatsAppInteractiveTypeWriteRequestContactInfo
	WhatsAppInteractiveTypeWriteCallPermissionRequest  = oapi.WhatsAppInteractiveTypeWriteCallPermissionRequest
	WhatsAppInteractiveTypeWriteVoiceCall              = oapi.WhatsAppInteractiveTypeWriteVoiceCall
)

const (
	WhatsAppInteractiveHeaderTypeWriteText     = oapi.WhatsAppInteractiveHeaderTypeWriteText
	WhatsAppInteractiveHeaderTypeWriteImage    = oapi.WhatsAppInteractiveHeaderTypeWriteImage
	WhatsAppInteractiveHeaderTypeWriteVideo    = oapi.WhatsAppInteractiveHeaderTypeWriteVideo
	WhatsAppInteractiveHeaderTypeWriteDocument = oapi.WhatsAppInteractiveHeaderTypeWriteDocument
)

const (
	WhatsAppInteractiveButtonTypeWriteQuickReply = oapi.WhatsAppInteractiveButtonTypeWriteQuickReply
	WhatsAppInteractiveButtonTypeWriteCtaUrl     = oapi.WhatsAppInteractiveButtonTypeWriteCtaUrl
)

// WhatsAppTag is a structured {name, value} label on a WhatsApp send.
type WhatsAppTag = oapi.Tag

type (
	VoiceActor            = oapi.VoiceActor
	VoiceLeg              = oapi.VoiceLeg
	VoiceLegList          = oapi.VoiceLegList
	VoiceTrunkGateway     = oapi.VoiceTrunkGateway
	VoiceTrunkGatewayList = oapi.VoiceTrunkGatewayList
)

// VoiceCallStatus is how a call ended, or that it is still ringing or connected.
// VoiceCallDirection is which way the call was placed.
type (
	VoiceCallStatus    = oapi.VoiceCallStatus
	VoiceCallDirection = oapi.VoiceCallDirection
)

// Verification is a verification's current state (id, status, channel plan);
// VerificationCheckResult is a check outcome plus the verification's state.
type (
	Verification               = oapi.Verification
	VerificationCheckResult    = oapi.VerificationCheckResult
	VerificationList           = oapi.VerificationList
	VerificationStatusFilter   = oapi.VerificationStatusFilter
	VerificationFlashCallSetup = oapi.VerificationFlashCallSetup
)

// Realtime read and publish results. RealtimePublishResult and
// RealtimeBatchPublishResult carry per-channel counts only when the call asked
// for them via Include. RealtimeChannelsList is the app's occupied channels
// (unpaginated); RealtimeChannelInfo is one channel's state;
// RealtimeChannelMembers is the members present on a presence channel.
type (
	RealtimePublishResult          = oapi.RealtimePublishResult
	RealtimeBatchPublishResult     = oapi.RealtimeBatchPublishResult
	RealtimeBatchPublishResultItem = oapi.RealtimeBatchPublishResultItem
	RealtimeChannelsList           = oapi.RealtimeChannelsList
	RealtimeChannelListItem        = oapi.RealtimeChannelListItem
	RealtimeChannelInfo            = oapi.RealtimeChannelInfo
	RealtimeChannelMembers         = oapi.RealtimeChannelMembers
	RealtimeChannelMember          = oapi.RealtimeChannelMember
)

// RealtimeChannelInclude names a per-channel attribute to return alongside a
// publish or channel read.
type RealtimeChannelInclude = oapi.RealtimeChannelInclude

const (
	// RealtimeIncludeMemberCount is presence-channels only.
	RealtimeIncludeMemberCount RealtimeChannelInclude = "member_count"
	// RealtimeIncludeConnectionCount requires the app's connection-counting flag.
	RealtimeIncludeConnectionCount RealtimeChannelInclude = "connection_count"
)

const (
	EmailStatusScheduled      EmailStatus = "scheduled"
	EmailStatusAccepted       EmailStatus = "accepted"
	EmailStatusProcessed      EmailStatus = "processed"
	EmailStatusDelivered      EmailStatus = "delivered"
	EmailStatusDeferred       EmailStatus = "deferred"
	EmailStatusBounced        EmailStatus = "bounced"
	EmailStatusComplained     EmailStatus = "complained"
	EmailStatusRejected       EmailStatus = "rejected"
	EmailStatusPartialFailure EmailStatus = "partial_failure"
	EmailStatusCanceled       EmailStatus = "canceled"
)

const (
	EmailBroadcastStatusDraft           EmailBroadcastStatus = "draft"
	EmailBroadcastStatusScheduled       EmailBroadcastStatus = "scheduled"
	EmailBroadcastStatusAccepted        EmailBroadcastStatus = "accepted"
	EmailBroadcastStatusSending         EmailBroadcastStatus = "sending"
	EmailBroadcastStatusWaitingForFunds EmailBroadcastStatus = "waiting_for_funds"
	EmailBroadcastStatusPaused          EmailBroadcastStatus = "paused"
	EmailBroadcastStatusSent            EmailBroadcastStatus = "sent"
	EmailBroadcastStatusCanceling       EmailBroadcastStatus = "canceling"
	EmailBroadcastStatusCanceled        EmailBroadcastStatus = "canceled"
	EmailBroadcastStatusFailed          EmailBroadcastStatus = "failed"
)

const (
	EmailBroadcastFundingHoldReasonAutomaticTopUp   EmailBroadcastFundingHoldReason = "automatic_top_up"
	EmailBroadcastFundingHoldReasonFundsRequired    EmailBroadcastFundingHoldReason = "funds_required"
	EmailBroadcastFundingHoldReasonWaitExpired      EmailBroadcastFundingHoldReason = "wait_expired"
	EmailBroadcastFundingHoldReasonSendLimitReached EmailBroadcastFundingHoldReason = "send_limit_reached"
)

const (
	EmailBroadcastCategoryMarketing     EmailBroadcastCategory = "marketing"
	EmailBroadcastCategoryTransactional EmailBroadcastCategory = "transactional"
)

const (
	EmailSendAllowanceWindowDaily   EmailSendAllowanceWindow = "daily"
	EmailSendAllowanceWindowMonthly EmailSendAllowanceWindow = "monthly"
	EmailSendAllowanceWindowNone    EmailSendAllowanceWindow = "none"
)

const (
	EmailSendAllowanceLimitReasonPlan           EmailSendAllowanceLimitReason = "plan"
	EmailSendAllowanceLimitReasonOverageOff     EmailSendAllowanceLimitReason = "overage_off"
	EmailSendAllowanceLimitReasonOverduePayment EmailSendAllowanceLimitReason = "overdue_payment"
	EmailSendAllowanceLimitReasonUnfunded       EmailSendAllowanceLimitReason = "unfunded"
	EmailSendAllowanceLimitReasonOverageCeiling EmailSendAllowanceLimitReason = "overage_ceiling"
	EmailSendAllowanceLimitReasonCustomLimit    EmailSendAllowanceLimitReason = "custom_limit"
)

const (
	EmailRecipientStatusAccepted   EmailRecipientStatus = "accepted"
	EmailRecipientStatusCanceled   EmailRecipientStatus = "canceled"
	EmailRecipientStatusProcessed  EmailRecipientStatus = "processed"
	EmailRecipientStatusDeferred   EmailRecipientStatus = "deferred"
	EmailRecipientStatusDelivered  EmailRecipientStatus = "delivered"
	EmailRecipientStatusBounced    EmailRecipientStatus = "bounced"
	EmailRecipientStatusComplained EmailRecipientStatus = "complained"
	EmailRecipientStatusRejected   EmailRecipientStatus = "rejected"
)

// failure_reason is null on a broadcast that has not failed, and the field is a
// plain pointer, so nil is the test. There is no constant for the generator's
// "<nil>" rendering of the schema's null.
const (
	EmailBroadcastFailureReasonEmptyAudience       EmailBroadcastFailureReason = "empty_audience"
	EmailBroadcastFailureReasonAudienceUnavailable EmailBroadcastFailureReason = "audience_unavailable"
	EmailBroadcastFailureReasonContentInvalid      EmailBroadcastFailureReason = "content_invalid"
	EmailBroadcastFailureReasonInsufficientFunds   EmailBroadcastFailureReason = "insufficient_funds"
	EmailBroadcastFailureReasonQuotaExceeded       EmailBroadcastFailureReason = "quota_exceeded"
	EmailBroadcastFailureReasonInternalError       EmailBroadcastFailureReason = "internal_error"
	EmailBroadcastFailureReasonWorkspaceSuspended  EmailBroadcastFailureReason = "workspace_suspended"
	EmailBroadcastFailureReasonPauseExpired        EmailBroadcastFailureReason = "pause_expired"
)

// An absent bounce_type is how the wire expresses "unclassified", so there is
// no constant for the generator's "<nil>" rendering of the schema's null.
const (
	EmailEventBounceTypeHard         EmailEventBounceType = "hard"
	EmailEventBounceTypeSoft         EmailEventBounceType = "soft"
	EmailEventBounceTypeBlock        EmailEventBounceType = "block"
	EmailEventBounceTypeAdmin        EmailEventBounceType = "admin"
	EmailEventBounceTypeUndetermined EmailEventBounceType = "undetermined"
)

// A recipient carries its own bounce vocabulary, identical in values to the
// event's. They are separate types on the wire, so a constant from one does not
// compile against the other.
const (
	EmailRecipientBounceTypeHard         EmailRecipientBounceType = "hard"
	EmailRecipientBounceTypeSoft         EmailRecipientBounceType = "soft"
	EmailRecipientBounceTypeBlock        EmailRecipientBounceType = "block"
	EmailRecipientBounceTypeAdmin        EmailRecipientBounceType = "admin"
	EmailRecipientBounceTypeUndetermined EmailRecipientBounceType = "undetermined"
)

const (
	EmailEventRejectionReasonRecipientSuppressed EmailEventRejectionReason = "recipient_suppressed"
	EmailEventRejectionReasonTransmissionFailed  EmailEventRejectionReason = "transmission_failed"
	EmailEventRejectionReasonGenerationFailure   EmailEventRejectionReason = "generation_failure"
	EmailEventRejectionReasonPolicyRejection     EmailEventRejectionReason = "policy_rejection"
	EmailEventRejectionReasonDomainUnverified    EmailEventRejectionReason = "domain_unverified"
	EmailEventRejectionReasonQuotaExceeded       EmailEventRejectionReason = "quota_exceeded"
	EmailEventRejectionReasonRecipientNotAllowed EmailEventRejectionReason = "recipient_not_allowed"
	EmailEventRejectionReasonTopicUnsubscribed   EmailEventRejectionReason = "topic_unsubscribed"
	EmailEventRejectionReasonTopicNotSubscribed  EmailEventRejectionReason = "topic_not_subscribed"
	EmailEventRejectionReasonWorkspaceSuspended  EmailEventRejectionReason = "workspace_suspended"
)

const (
	EmailRecipientRejectionReasonRecipientSuppressed EmailRecipientRejectionReason = "recipient_suppressed"
	EmailRecipientRejectionReasonTransmissionFailed  EmailRecipientRejectionReason = "transmission_failed"
	EmailRecipientRejectionReasonGenerationFailure   EmailRecipientRejectionReason = "generation_failure"
	EmailRecipientRejectionReasonPolicyRejection     EmailRecipientRejectionReason = "policy_rejection"
	EmailRecipientRejectionReasonDomainUnverified    EmailRecipientRejectionReason = "domain_unverified"
	EmailRecipientRejectionReasonQuotaExceeded       EmailRecipientRejectionReason = "quota_exceeded"
	EmailRecipientRejectionReasonRecipientNotAllowed EmailRecipientRejectionReason = "recipient_not_allowed"
	EmailRecipientRejectionReasonTopicUnsubscribed   EmailRecipientRejectionReason = "topic_unsubscribed"
	EmailRecipientRejectionReasonTopicNotSubscribed  EmailRecipientRejectionReason = "topic_not_subscribed"
	EmailRecipientRejectionReasonWorkspaceSuspended  EmailRecipientRejectionReason = "workspace_suspended"
)

const (
	RecipientRoleTo  RecipientRole = "to"
	RecipientRoleCc  RecipientRole = "cc"
	RecipientRoleBcc RecipientRole = "bcc"
)

// Category classifies a send's suppression policy.
type Category = oapi.EmailMessageCategory

const (
	CategoryTransactional Category = "transactional"
	CategoryMarketing     Category = "marketing"
)

// Webhook event payloads, returned by Event.AsAny. Type-switch on these.
type (
	AMBAcceptedEvent             = oapi.EventAMBAccepted
	AMBConversationClosedEvent   = oapi.EventAMBConversationClosed
	AMBConversationReopenedEvent = oapi.EventAMBConversationReopened
	AMBConversationStartedEvent  = oapi.EventAMBConversationStarted
	AMBReceivedEvent             = oapi.EventAMBReceived
	AMBRejectedEvent             = oapi.EventAMBRejected
	AMBSendFailedEvent           = oapi.EventAMBSendFailed
	AMBSentEvent                 = oapi.EventAMBSent
	DomainFailedEvent            = oapi.EventDomainFailed
	DomainVerifiedEvent          = oapi.EventDomainVerified
	EmailAcceptedEvent           = oapi.EventEmailAccepted
	EmailBouncedEvent            = oapi.EventEmailBounced
	EmailClickedEvent            = oapi.EventEmailClicked
	EmailComplainedEvent         = oapi.EventEmailComplained
	EmailDeferredEvent           = oapi.EventEmailDeferred
	EmailDeliveredEvent          = oapi.EventEmailDelivered
	EmailListUnsubscribedEvent   = oapi.EventEmailListUnsubscribed
	EmailOpenedEvent             = oapi.EventEmailOpened
	EmailOutOfBandBounceEvent    = oapi.EventEmailOutOfBandBounce
	EmailProcessedEvent          = oapi.EventEmailProcessed
	EmailReceivedEvent           = oapi.EventEmailReceived
	EmailRejectedEvent           = oapi.EventEmailRejected
	EmailSuppressionCreatedEvent = oapi.EventEmailSuppressionCreated
	EmailUnsubscribedEvent       = oapi.EventEmailUnsubscribed
)

// Agent mailbox types.
type (
	// Mailbox is a durable inbox on inbox.ai or a custom domain.
	Mailbox = oapi.Mailbox
	// MailboxList is one page of mailboxes plus its pagination cursors.
	MailboxList = oapi.MailboxList
	// MailboxStatsResponse is the stats time series for a mailbox.
	MailboxStatsResponse = oapi.MailboxStatsResponse

	// ReceiveRule is a per-sender allow or block rule on a mailbox.
	ReceiveRule = oapi.ReceiveRule
	// ReceiveRuleList is one page of receive rules.
	ReceiveRuleList = oapi.ReceiveRuleList

	// EmailThread is a conversation: a group of messages on the same topic.
	EmailThread          = oapi.EmailThread
	EmailThreadFolder    = oapi.EmailThreadFolder
	EmailThreadReadState = oapi.EmailThreadReadState
	// EmailThreadList is one page of threads plus its pagination cursors.
	EmailThreadList = oapi.EmailThreadList

	// EmailThreadMessage is a single message in a conversation.
	EmailThreadMessage = oapi.EmailThreadMessage
	// EmailThreadMessageList is one page of messages.
	EmailThreadMessageList = oapi.EmailThreadMessageList
	// EmailThreadMessageBody is the parsed HTML and plain-text body.
	EmailThreadMessageBody = oapi.EmailThreadMessageBody
	// EmailThreadMessageAttachmentList is the attachment manifest.
	EmailThreadMessageAttachmentList = oapi.EmailThreadMessageAttachmentList

	// Workspace is the workspace a credential is scoped to: its id, name, and
	// organization.
	Workspace                 = oapi.Workspace
	OrganizationWorkspaceList = oapi.OrganizationWorkspaceList
	WorkspaceSortField        = oapi.WorkspaceSortField
	// WorkspaceRateLimitList is every rate-limit policy as it applies to the
	// workspace. A null remaining count is unknown, not zero.
	WorkspaceRateLimitList = oapi.WorkspaceRateLimitList
	// WorkspaceRateLimit is one policy: the shared organization limit, the
	// workspace's own limit when set, and observed remaining capacity.
	WorkspaceRateLimit = oapi.WorkspaceRateLimit
	// WorkspaceQuotaList is every resource and value quota as it applies to the
	// workspace. Null usage counts are unknown, not zero.
	WorkspaceQuotaList = oapi.WorkspaceQuotaList
	// WorkspaceQuota is one quota: the shared organization limit, the
	// workspace's own limit when set, and current usage.
	WorkspaceQuota = oapi.WorkspaceQuota

	// WebhookDestinationCreate is how an endpoint's deliveries are built: the raw
	// signed event, or a connector built from WebhookConnectorSetup.
	// WebhookDestination is the read shape, which never carries credentials.
	WebhookDestination                = oapi.WebhookDestination
	WebhookDestinationCreate          = oapi.WebhookDestinationCreate
	WebhookRawDestination             = oapi.WebhookRawDestination
	WebhookConnectorDestination       = oapi.WebhookConnectorDestination
	WebhookConnectorDestinationCreate = oapi.WebhookConnectorDestinationCreate
	WebhookConnectorSetup             = oapi.WebhookConnectorSetup
	WebhookConnectorBinding           = oapi.WebhookConnectorBinding
	ConnectionConfig                  = oapi.ConnectionConfig
	ConnectionCredentials             = oapi.ConnectionCredentials

	WebhookAttempt                    = oapi.WebhookAttempt
	WebhookAttemptList                = oapi.WebhookAttemptList
	WebhookCallbackOAuthHost          = oapi.WebhookCallbackOAuthHost
	WebhookCallbackOAuthHostList      = oapi.WebhookCallbackOAuthHostList
	WebhookCallbackOAuthHostSortField = oapi.WebhookCallbackOAuthHostSortField
	WebhookCallbackOAuthHostUpsert    = oapi.WebhookCallbackOAuthHostUpsert
	WebhookEndpoint                   = oapi.WebhookEndpoint
	WebhookEndpointCreate             = oapi.WebhookEndpointCreate
	WebhookEndpointCreated            = oapi.WebhookEndpointCreated
	WebhookEndpointID                 = oapi.WebhookEndpointID
	WebhookEndpointList               = oapi.WebhookEndpointList
	WebhookEndpointUpdate             = oapi.WebhookEndpointUpdate
	WebhookOAuthProfile               = oapi.WebhookOAuthProfile
	WebhookOAuthProfileCreate         = oapi.WebhookOAuthProfileCreate
	WebhookOAuthProfileID             = oapi.WebhookOAuthProfileID
	WebhookOAuthProfileList           = oapi.WebhookOAuthProfileList
	WebhookOAuthProfileSortField      = oapi.WebhookOAuthProfileSortField
	WebhookOAuthProfileTestResponse   = oapi.WebhookOAuthProfileTestResponse
	WebhookOAuthProfileUpdate         = oapi.WebhookOAuthProfileUpdate
	WebhookRotateSecretResponse       = oapi.WebhookRotateSecretResponse
	WebhookSortField                  = oapi.WebhookSortField
	WebhookTestRequest                = oapi.WebhookTestRequest
	WebhookTestResponse               = oapi.WebhookTestResponse
)

type (
	EmailCompetitiveBrandProfile              = oapi.EmailCompetitiveBrandProfile
	EmailCompetitiveBrandSearchResults        = oapi.EmailCompetitiveBrandSearchResults
	EmailCompetitiveCampaign                  = oapi.EmailCompetitiveCampaign
	EmailCompetitiveCampaignDetail            = oapi.EmailCompetitiveCampaignDetail
	EmailCompetitiveCampaignFeed              = oapi.EmailCompetitiveCampaignFeed
	EmailCompetitiveCampaignSort              = oapi.EmailCompetitiveCampaignSort
	EmailCompetitiveDeclaration               = oapi.EmailCompetitiveDeclaration
	EmailCompetitiveDeclarationSuggestions    = oapi.EmailCompetitiveDeclarationSuggestions
	EmailCompetitiveExploreBrand              = oapi.EmailCompetitiveExploreBrand
	EmailCompetitiveExploreBrandList          = oapi.EmailCompetitiveExploreBrandList
	EmailCompetitiveExploreCampaign           = oapi.EmailCompetitiveExploreCampaign
	EmailCompetitiveExploreCampaignDetail     = oapi.EmailCompetitiveExploreCampaignDetail
	EmailCompetitiveExploreCampaignList       = oapi.EmailCompetitiveExploreCampaignList
	EmailCompetitiveExploreCampaignSearchList = oapi.EmailCompetitiveExploreCampaignSearchList
	EmailCompetitiveExploreCompetingAudiences = oapi.EmailCompetitiveExploreCompetingAudiences
	EmailCompetitiveExploreDomain             = oapi.EmailCompetitiveExploreDomain
	EmailCompetitiveExploreDomainResearch     = oapi.EmailCompetitiveExploreDomainResearch
	EmailCompetitiveExploreEntities           = oapi.EmailCompetitiveExploreEntities
	EmailCompetitiveExploreEstimate           = oapi.EmailCompetitiveExploreEstimate
	EmailCompetitiveExploreIP                 = oapi.EmailCompetitiveExploreIp
	EmailCompetitiveExploreIPRangeScan        = oapi.EmailCompetitiveExploreIpRangeScan
	EmailCompetitiveExploreIPRangeTotal       = oapi.EmailCompetitiveExploreIpRangeTotal
	EmailCompetitiveExploreIPRow              = oapi.EmailCompetitiveExploreIpRow
	EmailCompetitiveExploreMeasures           = oapi.EmailCompetitiveExploreMeasures
	EmailCompetitiveExploreOverlap            = oapi.EmailCompetitiveExploreOverlap
	EmailCompetitiveNotableFeed               = oapi.EmailCompetitiveNotableFeed
	EmailCompetitivePricingEstimate           = oapi.EmailCompetitivePricingEstimate
	EmailCompetitiveReadOperation             = oapi.EmailCompetitiveReadOperation
	EmailCompetitiveSendTimeGrid              = oapi.EmailCompetitiveSendTimeGrid
	EmailCompetitiveVolumeSeries              = oapi.EmailCompetitiveVolumeSeries
	EmailCompetitiveWatchlist                 = oapi.EmailCompetitiveWatchlist
	EmailCompetitiveWatchlistBrand            = oapi.EmailCompetitiveWatchlistBrand
	EmailInboxInsightsAuthentication          = oapi.EmailInboxInsightsAuthentication
	EmailInboxInsightsBlocklists              = oapi.EmailInboxInsightsBlocklists
	EmailInboxInsightsCompare                 = oapi.EmailInboxInsightsCompare
	EmailInboxInsightsComplaints              = oapi.EmailInboxInsightsComplaints
	EmailInboxInsightsDomain                  = oapi.EmailInboxInsightsDomain
	EmailInboxInsightsDomainMonitoringResult  = oapi.EmailInboxInsightsDomainMonitoringResult
	EmailInboxInsightsDomainSort              = oapi.EmailInboxInsightsDomainSort
	EmailInboxInsightsDomains                 = oapi.EmailInboxInsightsDomains
	EmailInboxInsightsGroupBy                 = oapi.EmailInboxInsightsGroupBy
	EmailInboxInsightsIndustryBenchmark       = oapi.EmailInboxInsightsIndustryBenchmark
	EmailInboxInsightsPlacement               = oapi.EmailInboxInsightsPlacement
	EmailInboxInsightsSpamTraps               = oapi.EmailInboxInsightsSpamTraps
	EmailInboxInsightsSeedTest                = oapi.EmailInboxInsightsSeedTest
	EmailInboxInsightsSeedTestConfiguration   = oapi.EmailInboxInsightsSeedTestConfiguration
	EmailInboxInsightsSeedTestCoverage        = oapi.EmailInboxInsightsSeedTestCoverage
	EmailInboxInsightsSeedProviderCoverage    = oapi.EmailInboxInsightsSeedProviderCoverage
	EmailInboxInsightsSeedTestRegistration    = oapi.EmailInboxInsightsSeedTestRegistration
	EmailInboxInsightsSeedTests               = oapi.EmailInboxInsightsSeedTests

	AutomaticSeedingRun               = oapi.AutomaticSeedingRun
	AutomaticSeedingRunList           = oapi.AutomaticSeedingRunList
	AutomaticSeedingRunSort           = oapi.AutomaticSeedingRunSort
	AutomaticSeedingRunState          = oapi.AutomaticSeedingRunState
	AutomaticSeedingSettings          = oapi.AutomaticSeedingSettings
	AutomaticSeedingSourceKind        = oapi.AutomaticSeedingSourceKind
	AutomaticSeedingSourceList        = oapi.AutomaticSeedingSourceList
	AutomaticSeedingSourceObservation = oapi.AutomaticSeedingSourceObservation
	AutomaticSeedingSourceSort        = oapi.AutomaticSeedingSourceSort
	AutomaticSeedingSourceState       = oapi.AutomaticSeedingSourceState
)

type CompetitiveWatchlistBrandID = oapi.CompetitiveWatchlistBrandID

type VoiceCall = oapi.VoiceCall

type AMBBusinessAccount = oapi.AMBBusinessAccount
type AMBBusinessAccountEvent = oapi.AMBBusinessAccountEvent
type AMBBusinessAccountEventID = oapi.AMBBusinessAccountEventID
type AMBBusinessAccountEventList = oapi.AMBBusinessAccountEventList
type AMBBusinessAccountEventSort = oapi.AMBBusinessAccountEventSort
type AMBBusinessAccountList = oapi.AMBBusinessAccountList
type AMBBusinessAccountSort = oapi.AMBBusinessAccountSort
type AMBAuthentication = oapi.AMBAuthentication
type AMBBusinessAccountStatus = oapi.AMBBusinessAccountStatus
type AMBBusinessAccountSubmission = oapi.AMBBusinessAccountSubmission
type AMBBusinessAccountSubmissionList = oapi.AMBBusinessAccountSubmissionList
type AMBBusinessAccountSubmissionSort = oapi.AMBBusinessAccountSubmissionSort
type AMBBusinessAccountSubmissionStatus = oapi.AMBBusinessAccountSubmissionStatus
type AMBChannelSettings = oapi.AMBChannelSettings
type AMBContentKind = oapi.AMBContentKind
type AMBConversation = oapi.AMBConversation
type AMBConversationList = oapi.AMBConversationList
type AMBConversationStatsResponse = oapi.AMBConversationStatsResponse
type AMBConversationStatsSummary = oapi.AMBConversationStatsSummary
type AMBConversationStatus = oapi.AMBConversationStatus
type AMBInboundStatsByBusinessResponse = oapi.AMBInboundStatsByBusinessResponse
type AMBInboundStatsByIntentResponse = oapi.AMBInboundStatsByIntentResponse
type AMBInboundStatsResponse = oapi.AMBInboundStatsResponse
type AMBInboundStatsSummary = oapi.AMBInboundStatsSummary
type AMBInvitationList = oapi.AMBInvitationList
type AMBMessage = oapi.AMBMessage
type AMBMessageDirection = oapi.AMBMessageDirection
type AMBMessageEventList = oapi.AMBMessageEventList
type AMBMessageList = oapi.AMBMessageList
type AMBMessagePart = oapi.AMBMessagePart
type AMBMessageSource = oapi.AMBMessageSource
type AMBMessageStatus = oapi.AMBMessageStatus
type AMBPaymentList = oapi.AMBPaymentList
type AMBRoutingRule = oapi.AMBRoutingRule
type AMBRoutingRuleList = oapi.AMBRoutingRuleList
type AMBStatsByBusinessResponse = oapi.AMBStatsByBusinessResponse
type AMBStatsByCategoryResponse = oapi.AMBStatsByCategoryResponse
type AMBStatsByErrorCodeResponse = oapi.AMBStatsByErrorCodeResponse
type AMBStatsByGroupResponse = oapi.AMBStatsByGroupResponse
type AMBStatsByIntentResponse = oapi.AMBStatsByIntentResponse
type AMBStatsByMessageKindResponse = oapi.AMBStatsByMessageKindResponse
type AMBStatsByTagResponse = oapi.AMBStatsByTagResponse
type AMBStatsResponse = oapi.AMBStatsResponse
type AMBStatsSummary = oapi.AMBStatsSummary
type AMBSuppression = oapi.AMBSuppression
type AMBSuppressionList = oapi.AMBSuppressionList

type AMBRoutingRuleMatchKind = oapi.AMBRoutingRuleMatchKind

// AMBTemplate is one shallow Apple Messages template identity and its
// authoring state. Version and language responses carry its content and
// variables.
type (
	AMBTemplate                = oapi.AMBTemplate
	AMBTemplateSummary         = oapi.AMBTemplateSummary
	AMBTemplateList            = oapi.AMBTemplateList
	AMBTemplateVersion         = oapi.AMBTemplateVersion
	AMBTemplateVersionSummary  = oapi.AMBTemplateVersionSummary
	AMBTemplateVersionList     = oapi.AMBTemplateVersionList
	AMBTemplateVersionLanguage = oapi.AMBTemplateVersionLanguage
	AMBTemplateLanguage        = oapi.AMBTemplateLanguage
	AMBTemplateLanguageSummary = oapi.AMBTemplateLanguageSummary
	AMBTemplateLanguageList    = oapi.AMBTemplateLanguageList
)

type Asset = oapi.Asset
type AssetFolder = oapi.AssetFolder
type AssetReferenceList = oapi.AssetReferenceList
type AssetReference = oapi.AssetReference
type AssetSortField = oapi.AssetSortField
type AssetKindFilter = oapi.AssetKindFilter
type AssetContentTypeFilter = oapi.AssetContentTypeFilter
type AssetDeletedFilter = oapi.AssetDeletedFilter

type AssetList = oapi.AssetList
type AssetFolderList = oapi.AssetFolderList

type EmailBroadcastParameters = oapi.EmailBroadcastParameters
type EmailBroadcastValidationResult = oapi.EmailBroadcastValidationResult
type EmailBroadcastPreviewResult = oapi.EmailBroadcastPreviewResult
type EmailBroadcastPreviewValidation = oapi.EmailBroadcastPreviewValidation
type EmailTemplateParameters = oapi.EmailTemplateParameters

type (
	SMSSender                = oapi.SMSSender
	SMSSenderList            = oapi.SMSSenderList
	SMSSenderSortField       = oapi.SMSSenderSortField
	SMSSenderRequirementList = oapi.SMSSenderRequirementList
	SMSCountryRegistration   = oapi.SMSCountryRegistration
	BillingWallet            = oapi.BillingWallet
	BillingWalletList        = oapi.BillingWalletList
)

// The types the billing rates methods name; the types those reach are generated.
type (
	BillingAMBRate                         = oapi.BillingAMBRate
	BillingAMBRateItem                     = oapi.BillingAMBRateItem
	BillingAMBRateList                     = oapi.BillingAMBRateList
	BillingEmailRate                       = oapi.BillingEmailRate
	BillingEmailRateItem                   = oapi.BillingEmailRateItem
	BillingEmailRateList                   = oapi.BillingEmailRateList
	BillingLookupEmailRate                 = oapi.BillingLookupEmailRate
	BillingLookupEmailRateList             = oapi.BillingLookupEmailRateList
	BillingLookupPhoneNumberRate           = oapi.BillingLookupPhoneNumberRate
	BillingLookupPhoneNumberRateItem       = oapi.BillingLookupPhoneNumberRateItem
	BillingLookupPhoneNumberRateList       = oapi.BillingLookupPhoneNumberRateList
	BillingMMSInboundRate                  = oapi.BillingMMSInboundRate
	BillingMMSInboundRateList              = oapi.BillingMMSInboundRateList
	BillingMMSOutboundRate                 = oapi.BillingMMSOutboundRate
	BillingMMSOutboundRateList             = oapi.BillingMMSOutboundRateList
	BillingNumberRate                      = oapi.BillingNumberRate
	BillingNumberRateList                  = oapi.BillingNumberRateList
	BillingOperatorNetworkList             = oapi.BillingOperatorNetworkList
	BillingRateCountrySortField            = oapi.BillingRateCountrySortField
	BillingRateItemSortField               = oapi.BillingRateItemSortField
	BillingRateUnitSortField               = oapi.BillingRateUnitSortField
	BillingSMS10DLCRate                    = oapi.BillingSMS10DLCRate
	BillingSMS10DLCRateItem                = oapi.BillingSMS10DLCRateItem
	BillingSMS10DLCRateList                = oapi.BillingSMS10DLCRateList
	BillingSMSInboundRate                  = oapi.BillingSMSInboundRate
	BillingSMSInboundRateList              = oapi.BillingSMSInboundRateList
	BillingSMSOutboundRate                 = oapi.BillingSMSOutboundRate
	BillingSMSOutboundRateList             = oapi.BillingSMSOutboundRateList
	BillingSMSSenderRate                   = oapi.BillingSMSSenderRate
	BillingSMSSenderRateList               = oapi.BillingSMSSenderRateList
	BillingVoiceCallerLineType             = oapi.BillingVoiceCallerLineType
	BillingVoiceCallZone                   = oapi.BillingVoiceCallZone
	BillingVoiceDestinationType            = oapi.BillingVoiceDestinationType
	BillingVoiceFeature                    = oapi.BillingVoiceFeature
	BillingVoiceFeatureRate                = oapi.BillingVoiceFeatureRate
	BillingVoiceFeatureRateList            = oapi.BillingVoiceFeatureRateList
	BillingVoiceInboundRate                = oapi.BillingVoiceInboundRate
	BillingVoiceInboundRateList            = oapi.BillingVoiceInboundRateList
	BillingVoiceOutboundRate               = oapi.BillingVoiceOutboundRate
	BillingVoiceOutboundRateList           = oapi.BillingVoiceOutboundRateList
	BillingWhatsAppCallingInboundRate      = oapi.BillingWhatsAppCallingInboundRate
	BillingWhatsAppCallingInboundRateList  = oapi.BillingWhatsAppCallingInboundRateList
	BillingWhatsAppCallingOutboundRate     = oapi.BillingWhatsAppCallingOutboundRate
	BillingWhatsAppCallingOutboundRateList = oapi.BillingWhatsAppCallingOutboundRateList
	BillingWhatsAppOutboundRate            = oapi.BillingWhatsAppOutboundRate
	BillingWhatsAppOutboundRateList        = oapi.BillingWhatsAppOutboundRateList
	BillingWhatsAppRateCategory            = oapi.BillingWhatsAppRateCategory
	TCRCampaignUseCase                     = oapi.TCRCampaignUseCase
	TCREntityType                          = oapi.TCREntityType
)

type Actor = oapi.Actor
type EmailMailboxScheduledMessageStatus = oapi.EmailMailboxScheduledMessageStatus
type EmailMailboxScheduledMessage = oapi.EmailMailboxScheduledMessage
type EmailMailboxScheduledMessageList = oapi.EmailMailboxScheduledMessageList

type AssetUploadFile = oapi.AssetUploadFile
type AssetUploadSessionInstruction = oapi.AssetUploadSessionInstruction
type AssetUploadSessionPrepared = oapi.AssetUploadSessionPrepared
type AssetUploadBrowserHandoff = oapi.AssetUploadBrowserHandoff

type AssetUploadSessionDetails = oapi.AssetUploadSessionDetails

type AssetUploadInstruction = oapi.AssetUploadInstruction
type AssetUploadReceipt = oapi.AssetUploadReceipt
type AssetUploadSession = oapi.AssetUploadSession
type AssetUploadSessionState = oapi.AssetUploadSessionState
type AssetUploadSessionPreparedState = oapi.AssetUploadSessionPreparedState

const AssetUploadSessionPreparedStatePending = oapi.AssetUploadSessionPreparedStatePending

const (
	AssetUploadSessionStateCancelled  = oapi.AssetUploadSessionStateCancelled
	AssetUploadSessionStateCompleted  = oapi.AssetUploadSessionStateCompleted
	AssetUploadSessionStateExpired    = oapi.AssetUploadSessionStateExpired
	AssetUploadSessionStateFinalizing = oapi.AssetUploadSessionStateFinalizing
	AssetUploadSessionStatePending    = oapi.AssetUploadSessionStatePending
	AssetUploadSessionStateRejected   = oapi.AssetUploadSessionStateRejected
)

// These aliases let callers construct nested nullable request values without
// importing internal wire models.
type (
	VoiceDestinationDailySpendLimitUpdate = oapi.VoiceDestinationDailySpendLimitUpdate
	VoiceSequenceSavedExecutionCallSample = oapi.VoiceSequenceSavedExecutionCallSample
	VoiceSequenceSavedExecutionParty      = oapi.VoiceSequenceSavedExecutionParty
)

// ResourceNextAction is a step a resource reports in its next field, and
// ErrorBodyDetail is one per-field failure in a per-row error. They are the
// wire shapes: optional fields are pointers and the URL field is Url, unlike
// NextAction on *APIError and ErrorDetail on *ValidationError, which keep
// those names.
type (
	ResourceNextAction = oapi.NextAction
	ErrorBodyDetail    = oapi.ErrorDetail
)

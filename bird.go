// Package bird is the official Go SDK for the Bird API.
//
// It covers email, SMS, WhatsApp, Apple Messages for Business, voice calls,
// verification, lookup, and Realtime on one typed client, and offers a curated
// resource surface, a typed error hierarchy, context cancellation, functional
// options, safe retries with reused idempotency keys, range-over-func
// pagination, and webhook verification.
//
//	client, err := bird.NewClient(option.WithAPIKey(os.Getenv("BIRD_API_KEY")))
//	if err != nil { ... }
//	msg, err := client.Email.Send(ctx, bird.EmailSendParams{
//		From: "hello@example.com", To: []string{"customer@example.com"},
//		Subject: "Welcome", HTML: "<h1>Hi</h1>",
//	})
package bird

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/messagebird/bird-sdk-go/internal/oapi"
	"github.com/messagebird/bird-sdk-go/internal/requestconfig"
	"github.com/messagebird/bird-sdk-go/option"
)

const (
	version = "0.187.0"
	// userAgent is human-readable only; the API attributes the SDK from the
	// Bird-* headers set in callEditors, not the UA.
	userAgent = "bird-sdk-go/" + version
)

const (
	defaultMaxRetries = 2
	defaultTimeout    = 60 * time.Second
)

// Response is the transport metadata for one call, captured via
// option.WithResponseInto.
type Response = requestconfig.Response

// EmailDefaults are values applied to an email send when the per-send params
// leave the field unset. Configure with option.WithEmailDefaults.
type EmailDefaults = requestconfig.EmailDefaults

// Client is the entry point to the SDK. Construct it with NewClient and reach
// the API through its resource fields.
type Client struct {
	cfg  requestconfig.Config
	oapi *oapi.Client
	// oapiNoRedirect is oapi with redirect-following off, for the operations
	// whose success IS a redirect the caller must take without our credentials.
	oapiNoRedirect *oapi.Client

	Email             *EmailService
	Amb               *AmbService
	Esim              *EsimService
	Sms               *SmsService
	SmsTemplates      *SmsTemplatesService
	SmsSuppressions   *SmsSuppressionsService
	SmsKeywordRules   *SmsKeywordRulesService
	Whatsapp          *WhatsappService
	Voice             *VoiceService
	Verify            *VerifyService
	Webhooks          *WebhooksService
	WebhookCallbacks  *WebhookCallbacksService
	Contacts          *ContactsService
	Audiences         *AudiencesService
	ContactProperties *ContactPropertiesService
	Domains           *DomainsService
	Suppressions      *SuppressionsService
	Realtime          *RealtimeService
	Lookup            *LookupService
	Numbers           *NumbersService
	Assets            *AssetsService
	Preferences       *PreferencesService
	Labels            *LabelsService
	Broadcasts        *BroadcastsService
	Workspace         *WorkspaceService
	Organization      *OrganizationService

	ComplianceRequirements *ComplianceRequirementsService
	ComplianceSubmissions  *ComplianceSubmissionsService
	ComplianceAttachments  *ComplianceAttachmentsService
	ComplianceIdentities   *ComplianceIdentitiesService
	SmsSenders             *SmsSendersService
	SmsSenderRequirements  *SmsSenderRequirementsService
	SmsSenderRegistrations *SmsSenderRegistrationsService
	BillingRates           *BillingRatesService
	BillingWallets         *BillingWalletsService

	ComplianceDocumentTemplates *ComplianceDocumentTemplatesService
}

// ErrMissingAPIKey is returned by every API method of a client constructed
// without option.WithAPIKey (a receiver-only client, which can still Unwrap).
var ErrMissingAPIKey = errors.New("bird: this client has no API key (webhook verification only); pass option.WithAPIKey to call the API")

// NewClient builds a Client. An API key (option.WithAPIKey) is required for API
// calls; a webhook receiver may instead pass only option.WithWebhookSecret and
// use Client.Webhooks.Unwrap. The base URL is derived from the key's region
// prefix unless option.WithBaseURL or option.WithRegion is given.
func NewClient(opts ...option.RequestOption) (*Client, error) {
	cfg := requestconfig.Config{MaxRetries: defaultMaxRetries, Timeout: defaultTimeout}
	for _, o := range opts {
		if err := o(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.APIKey == "" && cfg.WebhookSecret == "" {
		return nil, errors.New("bird: pass option.WithAPIKey for API calls, or option.WithWebhookSecret for a receiver-only client")
	}
	mtls := cfg.ClientCertFile != "" || cfg.ClientKeyFile != ""
	if cfg.BaseURL == "" && cfg.APIKey != "" {
		region := cfg.Region
		if region == "" {
			region = regionFromAPIKey(cfg.APIKey)
		}
		if region == "" {
			return nil, errors.New("bird: cannot determine region; pass option.WithRegion or option.WithBaseURL (or use a bk_{region}_{token} or bm_{region}_{token} key)")
		}
		if mtls {
			cfg.BaseURL = mtlsBaseURLForRegion(region)
		} else {
			cfg.BaseURL = baseURLForRegion(region)
		}
	}
	if mtls {
		if cfg.HTTPClient != nil {
			return nil, errors.New("bird: option.WithClientCertificate cannot apply to a client from option.WithHTTPClient; set the certificate on that client's transport instead")
		}
		if cfg.ClientCertFile == "" {
			return nil, errors.New("bird: option.WithClientCertificate needs a certificate file")
		}
		if cfg.ClientKeyFile == "" {
			return nil, errors.New("bird: option.WithClientCertificate needs a key file")
		}
		pair, err := tls.LoadX509KeyPair(cfg.ClientCertFile, cfg.ClientKeyFile)
		if err != nil {
			return nil, fmt.Errorf("bird: option.WithClientCertificate: load %s with key %s: %w", cfg.ClientCertFile, cfg.ClientKeyFile, err)
		}
		transport := defaultTransport()
		transport.TLSClientConfig = &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}
		cfg.HTTPClient = &http.Client{Transport: transport}
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{}
	}

	oc, err := oapi.NewClient(cfg.BaseURL, oapi.WithHTTPClient(cfg.HTTPClient))
	if err != nil {
		return nil, err
	}
	// A second client that stops at a redirect instead of following it. Go
	// strips Authorization only across a differing DOMAIN, so a presigned URL on
	// the same host — or any host Go reads as the same domain — would otherwise
	// receive this client's credentials on the hop, which both leaks the key and
	// fails the request (a presigned URL refuses a second auth mechanism).
	noRedirect := *cfg.HTTPClient
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	noRedirectOC, err := oapi.NewClient(cfg.BaseURL, oapi.WithHTTPClient(&noRedirect))
	if err != nil {
		return nil, err
	}

	c := &Client{cfg: cfg, oapi: oc, oapiNoRedirect: noRedirectOC}
	c.Email = &EmailService{resource: resource{client: c}}
	c.Email.Stats = &EmailStatsService{resource{client: c}}
	c.Email.Topics = &EmailTopicsService{resource{client: c}}
	c.Email.Competitive = &EmailCompetitiveService{resource: resource{client: c}}
	c.Email.Competitive.Brands = &EmailCompetitiveBrandsService{resource: resource{client: c}}
	c.Email.Competitive.Declaration = &EmailCompetitiveDeclarationService{resource: resource{client: c}}
	c.Email.Competitive.Explore = &EmailCompetitiveExploreService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Brands = &EmailCompetitiveExploreBrandsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Campaigns = &EmailCompetitiveExploreCampaignsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Companies = &EmailCompetitiveExploreCompaniesService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Domains = &EmailCompetitiveExploreDomainsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Domains.Campaigns = &EmailCompetitiveExploreDomainsCampaignsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Domains.CompetingAudiences = &EmailCompetitiveExploreDomainsCompetingAudiencesService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Domains.Measures = &EmailCompetitiveExploreDomainsMeasuresService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Domains.Overlap = &EmailCompetitiveExploreDomainsOverlapService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Industries = &EmailCompetitiveExploreIndustriesService{resource: resource{client: c}}
	c.Email.Competitive.Explore.IPs = &EmailCompetitiveExploreIPsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.IPRanges = &EmailCompetitiveExploreIPRangesService{resource: resource{client: c}}
	c.Email.Competitive.Explore.IPRanges.Total = &EmailCompetitiveExploreIPRangesTotalService{resource: resource{client: c}}
	c.Email.Competitive.Explore.IPRanges.IPs = &EmailCompetitiveExploreIPRangesIPsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Companies.Brands = &EmailCompetitiveExploreCompaniesBrandsService{resource: resource{client: c}}
	c.Email.Competitive.Explore.Industries.Brands = &EmailCompetitiveExploreIndustriesBrandsService{resource: resource{client: c}}
	c.Email.Competitive.Watchlist = &EmailCompetitiveWatchlistService{resource: resource{client: c}}
	c.Email.Competitive.Watchlist.Brands = &EmailCompetitiveWatchlistBrandsService{resource: resource{client: c}}
	c.Email.Competitive.Watchlist.Brands.Campaigns = &EmailCompetitiveWatchlistBrandsCampaignsService{resource: resource{client: c}}
	c.Email.InboxInsights = &EmailInboxInsightsService{resource: resource{client: c}}
	c.Email.InboxInsights.Benchmarks = &EmailInboxInsightsBenchmarksService{resource: resource{client: c}}
	c.Email.InboxInsights.DomainMonitoring = &EmailInboxInsightsDomainMonitoringService{resource: resource{client: c}}
	c.Email.InboxInsights.Domains = &EmailInboxInsightsDomainsService{resource: resource{client: c}}
	c.Email.InboxInsights.SeedTests = &EmailInboxInsightsSeedTestsService{resource: resource{client: c}}
	c.Email.InboxInsights.SeedTests.Configuration = &EmailInboxInsightsSeedTestsConfigurationService{resource: resource{client: c}}
	c.Email.Seeding = &EmailSeedingService{resource: resource{client: c}}
	c.Email.Seeding.Settings = &EmailSeedingSettingsService{resource: resource{client: c}}
	c.Email.Seeding.Address = &EmailSeedingAddressService{resource: resource{client: c}}
	c.Email.Seeding.Runs = &EmailSeedingRunsService{resource: resource{client: c}}
	c.Email.Seeding.Sources = &EmailSeedingSourcesService{resource: resource{client: c}}
	c.Amb = &AmbService{resource: resource{client: c}}
	c.Esim = &EsimService{resource: resource{client: c}}
	c.Esim.Assignment = &EsimAssignmentService{resource: resource{client: c}}
	c.Esim.Credentials = &EsimCredentialsService{resource: resource{client: c}}
	c.Esim.Deliveries = &EsimDeliveriesService{resource: resource{client: c}}
	c.Esim.InstallLinks = &EsimInstallLinksService{resource: resource{client: c}}
	c.Esim.Offers = &EsimOffersService{resource: resource{client: c}}
	c.Esim.Orders = &EsimOrdersService{resource: resource{client: c}, Batches: &EsimOrdersBatchesService{resource: resource{client: c}}}
	c.Esim.Packages = &EsimPackagesService{resource: resource{client: c}}
	c.Esim.RecurringSubscriptions = &EsimRecurringSubscriptionsService{resource: resource{client: c}}
	c.Esim.Settings = &EsimSettingsService{resource: resource{client: c}}
	c.Esim.Subscribers = &EsimSubscribersService{resource: resource{client: c}}
	c.Esim.Zones = &EsimZonesService{resource: resource{client: c}}
	c.Amb.BusinessAccounts = &AmbBusinessAccountsService{resource: resource{client: c}}
	c.Amb.BusinessAccounts.Events = &AmbBusinessAccountsEventsService{resource: resource{client: c}}
	c.Amb.Conversations = &AmbConversationsService{resource: resource{client: c}}
	c.Amb.Invitations = &AmbInvitationsService{resource: resource{client: c}}
	c.Amb.RoutingRules = &AmbRoutingRulesService{resource: resource{client: c}}
	c.Amb.Stats = &AmbStatsService{resource: resource{client: c}}
	c.Amb.Suppressions = &AmbSuppressionsService{resource: resource{client: c}}
	c.Amb.BusinessAccounts.Settings = &AmbBusinessAccountsSettingsService{resource: resource{client: c}}
	c.Amb.BusinessAccounts.Submissions = &AmbBusinessAccountsSubmissionsService{resource: resource{client: c}}
	c.Amb.Stats.Conversations = &AmbStatsConversationsService{resource: resource{client: c}}
	c.Amb.Stats.Inbound = &AmbStatsInboundService{resource: resource{client: c}}
	c.Amb.Templates = &AmbTemplatesService{resource: resource{client: c}}
	c.Amb.Templates.Versions = &AmbTemplatesVersionsService{resource: resource{client: c}}
	c.Amb.Templates.Versions.Languages = &AmbTemplatesVersionsLanguagesService{resource{client: c}}
	c.Sms = &SmsService{resource: resource{client: c}}
	c.Sms.Messages = &SmsMessagesService{resource{client: c}}
	c.Sms.Stats = &SmsStatsService{resource: resource{client: c}}
	c.Sms.Stats.Inbound = &SmsStatsInboundService{resource{client: c}}
	c.SmsTemplates = &SmsTemplatesService{resource: resource{client: c}}
	c.SmsTemplates.Versions = &SmsTemplatesVersionsService{resource: resource{client: c}}
	c.SmsTemplates.Versions.Languages = &SmsTemplatesVersionsLanguagesService{resource{client: c}}
	c.SmsSuppressions = &SmsSuppressionsService{resource{client: c}}
	c.SmsKeywordRules = &SmsKeywordRulesService{resource{client: c}}
	c.Whatsapp = &WhatsappService{resource: resource{client: c}}
	c.Whatsapp.Stats = &WhatsappStatsService{resource: resource{client: c}}
	c.Whatsapp.Stats.Inbound = &WhatsappStatsInboundService{resource{client: c}}
	c.Whatsapp.Messages = &WhatsappMessagesService{resource{client: c}}
	c.Whatsapp.Reaction = &WhatsappReactionService{resource{client: c}}
	c.Whatsapp.Templates = &WhatsappTemplatesService{resource: resource{client: c}}
	c.Whatsapp.Templates.Versions = &WhatsappTemplatesVersionsService{resource: resource{client: c}}
	c.Whatsapp.Templates.Versions.Languages = &WhatsappTemplatesVersionsLanguagesService{resource{client: c}}
	c.Whatsapp.Groups = &WhatsappGroupsService{resource: resource{client: c}}
	c.Whatsapp.Groups.InviteLink = &WhatsappGroupsInviteLinkService{resource{client: c}}
	c.Whatsapp.Groups.JoinRequests = &WhatsappGroupsJoinRequestsService{resource{client: c}}
	c.Whatsapp.Groups.Participants = &WhatsappGroupsParticipantsService{resource{client: c}}
	c.Whatsapp.Groups.Pins = &WhatsappGroupsPinsService{resource{client: c}}
	c.Whatsapp.Numbers = &WhatsappNumbersService{resource: resource{client: c}}
	c.Whatsapp.Numbers.Profile = &WhatsappNumbersProfileService{resource{client: c}}
	c.Whatsapp.Numbers.Calling = &WhatsappNumbersCallingService{resource{client: c}}
	c.Whatsapp.BusinessAccounts = &WhatsappBusinessAccountsService{resource{client: c}}
	c.Whatsapp.KeywordRules = &WhatsappKeywordRulesService{resource{client: c}}
	c.Whatsapp.Suppressions = &WhatsappSuppressionsService{resource{client: c}}
	c.Whatsapp.CallingPermissions = &WhatsappCallingPermissionsService{resource{client: c}}
	c.Whatsapp.Agents = &WhatsappAgentsService{resource: resource{client: c}}
	c.Whatsapp.Agents.Notifications = &WhatsappAgentsNotificationsService{resource{client: c}}
	c.Whatsapp.Conversations = &WhatsappConversationsService{resource{client: c}}
	c.Whatsapp.Files = &WhatsappFilesService{resource{client: c}}
	c.Voice = &VoiceService{
		Legs: &VoiceLegsService{
			resource:   resource{client: c},
			Recordings: &VoiceLegsRecordingsService{resource{client: c}},
		},
		Trunks: &VoiceTrunksService{
			resource: resource{client: c},
			Gateways: &VoiceTrunksGatewaysService{resource{client: c}},
		},
		Numbers:            &VoiceNumbersService{resource{client: c}},
		Settings:           &VoiceSettingsService{resource{client: c}},
		VerifiedNumbers:    &VoiceVerifiedNumbersService{resource{client: c}},
		Destinations:       &VoiceDestinationsService{resource{client: c}},
		SessionCredentials: &VoiceSessionCredentialsService{resource{client: c}},
		Calls: &VoiceCallsService{
			resource:   resource{client: c},
			Recordings: &VoiceCallsRecordingsService{resource{client: c}},
		},
		RingGroups: &VoiceRingGroupsService{
			resource: resource{client: c},
			Members:  &VoiceRingGroupsMembersService{resource{client: c}},
		},
		SipUsers:      &VoiceSipUsersService{resource{client: c}},
		Registrations: &VoiceRegistrationsService{resource{client: c}},
	}
	c.Verify = &VerifyService{
		Verifications: &VerifyVerificationsService{resource{client: c}},
		FlashCalls: &VerifyFlashCallsService{
			resource: resource{client: c},
			Settings: &VerifyFlashCallsSettingsService{resource{client: c}},
		},
	}
	c.Webhooks = &WebhooksService{
		resource: resource{client: c},
		Oauth:    &WebhooksOauthService{resource{client: c}},
	}
	c.WebhookCallbacks = &WebhookCallbacksService{
		OauthHosts: &WebhookCallbacksOauthHostsService{resource{client: c}},
	}
	c.Contacts = &ContactsService{resource: resource{client: c}}
	c.Contacts.Preferences = &ContactsPreferencesService{resource{client: c}}
	c.Audiences = &AudiencesService{resource{client: c}}
	c.ContactProperties = &ContactPropertiesService{resource{client: c}}
	c.Domains = &DomainsService{resource{client: c}}
	c.Suppressions = &SuppressionsService{resource{client: c}}
	c.Email.Mailboxes = &EmailMailboxesService{resource: resource{client: c}}
	c.Email.Mailboxes.ForwardingAddress = &EmailMailboxesForwardingAddressService{resource{client: c}}
	c.Email.Mailboxes.ScheduledMessages = &EmailMailboxesScheduledMessagesService{resource{client: c}}
	c.Email.Mailboxes.Messages = &EmailMailboxesMessagesService{resource{client: c}}
	c.Email.Mailboxes.ReceiveRules = &EmailMailboxesReceiveRulesService{resource{client: c}}
	c.Email.Threads = &EmailThreadsService{resource: resource{client: c}}
	c.Email.Threads.Messages = &EmailThreadsMessagesService{resource{client: c}}
	c.Email.Templates = &EmailTemplatesService{resource: resource{client: c}}
	c.Email.Templates.Versions = &EmailTemplatesVersionsService{resource: resource{client: c}}
	c.Email.Templates.Versions.Languages = &EmailTemplatesVersionsLanguagesService{resource{client: c}}
	c.Email.Templates.Broadcasts = &EmailTemplatesBroadcastsService{resource{client: c}}
	c.Email.Blocks = &EmailBlocksService{resource: resource{client: c}}
	c.Email.Blocks.Languages = &EmailBlocksLanguagesService{resource: resource{client: c}}
	c.Email.Blocks.Languages.Revisions = &EmailBlocksLanguagesRevisionsService{resource{client: c}}
	c.Realtime = &RealtimeService{
		resource: resource{client: c},
		Channels: &RealtimeChannelsService{resource{client: c}},
		Members:  &RealtimeMembersService{resource{client: c}},
	}
	c.Lookup = &LookupService{resource{client: c}}
	c.Numbers = &NumbersService{resource: resource{client: c}}
	c.Numbers.Available = &NumbersAvailableService{resource{client: c}}
	c.Numbers.Orders = &NumbersOrdersService{resource{client: c}}
	c.Assets = &AssetsService{resource: resource{client: c}, Uploads: &AssetsUploadsService{resource{client: c}}, Folders: &AssetsFoldersService{resource{client: c}}, References: &AssetsReferencesService{resource{client: c}}}
	c.ComplianceRequirements = &ComplianceRequirementsService{resource{client: c}}
	c.ComplianceSubmissions = &ComplianceSubmissionsService{resource{client: c}}
	c.ComplianceAttachments = &ComplianceAttachmentsService{resource{client: c}}
	c.ComplianceIdentities = &ComplianceIdentitiesService{resource{client: c}}
	c.SmsSenders = &SmsSendersService{resource{client: c}}
	c.SmsSenderRequirements = &SmsSenderRequirementsService{resource{client: c}}
	c.SmsSenderRegistrations = &SmsSenderRegistrationsService{resource{client: c}}
	c.BillingRates = &BillingRatesService{resource{client: c}}
	c.BillingWallets = &BillingWalletsService{resource{client: c}}
	c.ComplianceDocumentTemplates = &ComplianceDocumentTemplatesService{resource{client: c}}
	c.Preferences = &PreferencesService{resource{client: c}}
	c.Labels = &LabelsService{resource{client: c}}
	c.Broadcasts = &BroadcastsService{resource{client: c}}
	c.Workspace = &WorkspaceService{resource: resource{client: c}}
	c.Workspace.RateLimits = &WorkspaceRateLimitsService{resource{client: c}}
	c.Workspace.Quotas = &WorkspaceQuotasService{resource{client: c}}
	c.Organization = &OrganizationService{Workspaces: &OrganizationWorkspacesService{resource: resource{client: c}}}
	c.Organization.Workspaces.WhatsappNumbers = &OrganizationWorkspacesWhatsappNumbersService{resource{client: c}}
	return c, nil
}

var regionPattern = regexp.MustCompile(`^[a-z]{2}[0-9]+$`)

// regionFromAPIKey extracts the region from a bk_{region}_{token} or bm_{region}_{token} key, or "".
func regionFromAPIKey(key string) string {
	parts := strings.SplitN(key, "_", 3)
	if len(parts) < 3 || (parts[0] != "bk" && parts[0] != "bm") || parts[2] == "" {
		return ""
	}
	if !regionPattern.MatchString(parts[1]) {
		return ""
	}
	return parts[1]
}

func baseURLForRegion(region string) string {
	return "https://" + region + ".platform.bird.com"
}

func mtlsBaseURLForRegion(region string) string {
	return "https://mtls." + region + ".platform.bird.com"
}

// defaultTransport clones http.DefaultTransport, which an application may have
// replaced with a wrapper, falling back to the standard library's settings.
func defaultTransport() *http.Transport {
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		return t.Clone()
	}
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

// resolveRawRequestURL validates a caller-supplied escape-hatch path before the
// API key is attached and the request is sent. The verb methods join the path
// onto the base URL, so a crafted path — "//host", "user@host", an absolute
// URL, or a bare-relative segment — could otherwise redirect the bearer token
// to a different host. It requires an absolute path with a single leading slash
// and asserts the resolved URL stays on the configured base-URL origin.
func resolveRawRequestURL(baseURL, path string) (string, error) {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return "", fmt.Errorf("bird: request path must be an absolute path starting with a single '/': got %q", path)
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("bird: invalid base URL %q: %w", baseURL, err)
	}
	full, err := url.Parse(baseURL + path)
	if err != nil {
		return "", fmt.Errorf("bird: invalid request path %q: %w", path, err)
	}
	if full.Scheme != base.Scheme || full.Host != base.Host {
		return "", fmt.Errorf("bird: request path %q must stay on the configured Bird API origin %s://%s", path, base.Scheme, base.Host)
	}
	return full.String(), nil
}

// resolve clones the client config and applies per-call options. The clone is
// sealed first, so construction-only options are rejected per call.
func (c *Client) resolve(opts []option.RequestOption) (requestconfig.Config, error) {
	cfg := c.cfg.Clone()
	cfg.Sealed = true
	for _, o := range opts {
		if err := o(&cfg); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}

// callEditors returns the per-request editors that stamp caller-supplied
// headers and then the SDK-owned headers. SDK-owned headers are applied last so
// a caller's option.WithHeader can never override auth, User-Agent, the API
// version, or the idempotency key.
func (c *Client) callEditors(cfg requestconfig.Config) []oapi.RequestEditorFn {
	return []oapi.RequestEditorFn{func(_ context.Context, req *http.Request) error {
		for k, vs := range cfg.Header {
			if isReservedHeader(k) {
				continue
			}
			req.Header[http.CanonicalHeaderKey(k)] = append([]string(nil), vs...)
		}
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		req.Header.Set("User-Agent", userAgent)
		// Bird-* client-identity headers — telemetry labels only.
		// Header keys are the canonical wire form http.Header.Set normalizes to.
		req.Header.Set("Bird-Surface", "sdk-go")
		req.Header.Set("Bird-Version", version)
		req.Header.Set("Bird-Lang", "go")
		req.Header.Set("Bird-Os", runtime.GOOS)
		req.Header.Set("Bird-Arch", runtime.GOARCH)
		if clientEnrichmentDisabled(os.Getenv) || c.cfg.Header.Get("Bird-Enrichment") == "0" || cfg.Header.Get("Bird-Enrichment") == "0" {
			req.Header.Set("Bird-Enrichment", "0")
		} else {
			info := detectCallerInfo(os.Getenv)
			if info.name != "" {
				req.Header.Set("Bird-Caller", info.name)
				req.Header.Set("Bird-Caller-Source", info.source)
				req.Header.Set("Bird-Caller-Execution", info.execution)
			}
			model, source := info.model, info.modelSource
			if values, ok := cfg.Header[http.CanonicalHeaderKey("Bird-Model")]; ok {
				model, source = "", "declared"
				if len(values) != 0 {
					model = normalizeModel(values[0])
				}
			}
			if model != "" {
				req.Header.Set("Bird-Model", model)
				req.Header.Set("Bird-Model-Source", source)
			}
		}
		if cfg.APIVersion != "" {
			req.Header.Set("X-Bird-API-Version", cfg.APIVersion)
		}
		return nil
	}}
}

// credentialScheme is one extra credential an operation can require: the header it
// travels in, the configured value, and how a caller supplies it.
type credentialScheme struct {
	header string
	value  string
	how    string
}

// credentialSchemeFor resolves a security-scheme name to its credential. One case
// per apiKey-in-header scheme the API declares; a generated method names the
// schemes its operation requires and never carries the values itself.
func credentialSchemeFor(cfg requestconfig.Config, scheme string) (credentialScheme, bool) {
	switch scheme {
	case "RealtimeKey":
		return credentialScheme{"X-Realtime-Key", cfg.RealtimeKey, "option.WithRealtimeCredentials"}, true
	case "RealtimeSecret":
		return credentialScheme{"X-Realtime-Secret", cfg.RealtimeSecret, "option.WithRealtimeCredentials"}, true
	}
	return credentialScheme{}, false
}

// credentialEditors are callEditors plus the extra credentials an operation
// declares. Resolving per operation keeps a credential off every other request —
// a client holding app credentials must not put the app secret on an email send —
// and failing here means a missing one is a named error, not a 401.
func (c *Client) credentialEditors(cfg requestconfig.Config, schemes []string) ([]oapi.RequestEditorFn, error) {
	if len(schemes) == 0 {
		return c.callEditors(cfg), nil
	}
	creds := make([]credentialScheme, 0, len(schemes))
	for _, name := range schemes {
		cred, known := credentialSchemeFor(cfg, name)
		if !known {
			return nil, fmt.Errorf("bird: unknown credential scheme %q", name)
		}
		if cred.value == "" {
			return nil, fmt.Errorf("bird: %s is required for this operation; pass %s", cred.header, cred.how)
		}
		creds = append(creds, cred)
	}
	return append(c.callEditors(cfg), func(_ context.Context, req *http.Request) error {
		for _, cred := range creds {
			req.Header.Set(cred.header, cred.value)
		}
		return nil
	}), nil
}

// isReservedHeader reports whether a header is owned by the SDK and so must not
// be set from a caller's option.WithHeader.
func isReservedHeader(key string) bool {
	switch http.CanonicalHeaderKey(key) {
	case "Authorization", "User-Agent", "X-Bird-Api-Version", "Idempotency-Key",
		"Bird-Surface", "Bird-Version", "Bird-Lang", "Bird-Os", "Bird-Arch", "Bird-Caller", "Bird-Caller-Source", "Bird-Caller-Execution", "Bird-Model", "Bird-Model-Source", "Bird-Enrichment",
		// Realtime app credentials come from option.WithRealtimeCredentials and are
		// stamped by the generated request builder; the editors below must not
		// overwrite them from a caller's option.WithHeader.
		"X-Realtime-Key", "X-Realtime-Secret":
		return true
	default:
		return false
	}
}

// Get, Post, Put, Patch, and Delete are the escape hatch for endpoints outside
// the curated surface. They run through the same auth, retry, idempotency, and
// base-URL handling as the typed methods. body (if non-nil) is sent as JSON; a
// 2xx response is decoded into out (if non-nil).
//
//	var out SuppressionList
//	err := client.Get(ctx, "/v1/email/suppressions", &out)
func (c *Client) Get(ctx context.Context, path string, out any, opts ...option.RequestOption) error {
	return c.Do(ctx, http.MethodGet, path, nil, out, opts...)
}

func (c *Client) Post(ctx context.Context, path string, body, out any, opts ...option.RequestOption) error {
	return c.Do(ctx, http.MethodPost, path, body, out, opts...)
}

func (c *Client) Put(ctx context.Context, path string, body, out any, opts ...option.RequestOption) error {
	return c.Do(ctx, http.MethodPut, path, body, out, opts...)
}

func (c *Client) Patch(ctx context.Context, path string, body, out any, opts ...option.RequestOption) error {
	return c.Do(ctx, http.MethodPatch, path, body, out, opts...)
}

func (c *Client) Delete(ctx context.Context, path string, out any, opts ...option.RequestOption) error {
	return c.Do(ctx, http.MethodDelete, path, nil, out, opts...)
}

// Do is the low-level call the verb methods build on: it marshals body as JSON
// (when non-nil), runs the request lifecycle, and decodes a 2xx body into out
// (when non-nil).
func (c *Client) Do(ctx context.Context, method, path string, body, out any, opts ...option.RequestOption) error {
	cfg, err := c.resolve(opts)
	if err != nil {
		return err
	}
	if cfg.APIKey == "" {
		return ErrMissingAPIKey
	}
	reqURL, err := resolveRawRequestURL(cfg.BaseURL, path)
	if err != nil {
		return err
	}
	var bodyBytes []byte
	if body != nil {
		if bodyBytes, err = json.Marshal(body); err != nil {
			return fmt.Errorf("bird: encoding request: %w", err)
		}
	}
	respBody, err := cfg.Execute(ctx, isMutation(method), func(ctx context.Context, idempotencyKey string) (*http.Response, error) {
		var reader io.Reader
		if bodyBytes != nil {
			reader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, reqURL, reader)
		if err != nil {
			return nil, err
		}
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}
		for _, edit := range c.callEditors(cfg) {
			if err := edit(ctx, req); err != nil {
				return nil, err
			}
		}
		return cfg.HTTPClient.Do(req)
	})
	if err != nil {
		return err
	}
	return decodeBody(respBody, out)
}

func isMutation(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

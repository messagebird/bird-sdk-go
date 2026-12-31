# Changelog

## 0.188.0

- Add optional `topic_id` to mailbox compose and thread message reply requests.
- Add `whatsapp_manager_url` to each language on WhatsApp templates and their version summaries. Use the link to open the language in WhatsApp Manager if you have access to the business portfolio.
- Replacing a WhatsApp draft language that contains a Flow button now returns E15126 to protect the button configuration. Edit that language in the Bird Dashboard.

## 0.187.0

- Add email topic methods (list, get, create, update, archive, unarchive, and recipient eligibility check) and unsubscribe breakdown by scope under email stats across the Go, TypeScript, Python, and PHP SDKs.
- Add an optional `email` filter to listing verifications.
- Add optional `leg_id` to `voice_call.initiated`, `voice_call.answered`, and `voice_call.ended` webhook payloads.
- Add optional `organization_unlimited` and `unlimited` booleans to workspace quota responses so callers can detect unlimited caps without hitting JavaScript's safe-integer limit.
- Add support for fetching an individual email Inbox Insights seed test by sending domain and test ID.
- WhatsApp interactive messages now accept the `call_permission_request` and `voice_call` types, to ask a contact for permission to call them or to send a button that calls your number. WhatsApp templates accept a `voice_call` button with `ttl_minutes` and a `call_permission_request` component, and the contact's answer reads back on `interactive_reply.call_permission`.
- Add `whatsapp.numbers.calling.get` and `update`: read whether people can call a WhatsApp number, turn calling on or off, and change its call button, call hours, callback prompt and permission mode. WhatsApp numbers now report `calling_enabled`, and a number's events can carry `whatsapp_number.calling_updated`.

## 0.186.0

- Add optional `topic_id` support to email sends, broadcasts, and preferences, plus email topic webhook event types.

## 0.185.0

- `voice.calls.create` also accepts WhatsApp addresses: write both `from` and `to` as `wa+<E.164>`, such as `wa+447700900123`, to place a WhatsApp call. Phone calls need no change.
- Voice call reads, call and leg transcripts, and leg recording media can return `whatsapp` as a party's `endpoint.type`, for the WhatsApp user on a WhatsApp call.

## 0.184.1

- Clarify on `ownership_registration_required` that ownership paperwork must be approved before a number can make or receive calls or send SMS.

## 0.184.0

- Add `is_prefetched` to the `email.opened` webhook event so you can filter known automated pixel fetches without calling the events API. The field is `true` for automated loads such as Apple Mail Privacy Protection or Gmail pre-display prefetching, `false` when not identified as automated (including standard Gmail image-proxy opens), and `null` when unclassified. `false` does not prove a person opened the message, and events recorded before the field existed omit it on retry or replay.
- Add `esim_id` and `acknowledge_shortened_validity` to eSIM batch purchase items to top up existing profiles alongside new purchases.
- Inbox Insights seed-test descriptions now clarify that `share_percent` on `gmail_category` covers messages with category data across inbox and spam, so use `inbox_rate_percent` on the Gmail row to measure inbox placement.

## 0.183.0

- Seed-test results now include `spam_concentration` when provider measurements are available. It shows which providers account for the most spam placements and how many occurred across the test. If you validate responses against a saved schema that rejects new fields, update it before processing these results.

## 0.182.0

- Purchase up to 20 new eSIMs in a batch and track each order's outcome. CLI and MCP purchases use one browser confirmation for the batch.
- Voice leg responses now report `dialer_attempt_invalid` in `rejection_reason` when the dialer attempt is invalid and `dialer_outside_window` when local calling hours prevent the call.
- Creating or updating a SIP trunk gateway now accepts a `sip_uri` that another gateway on the trunk uses, as long as their `name` values differ.

## 0.181.0

- Add `topic_unsubscribed` and `topic_not_subscribed` as email `rejection_reason` values on email events, email recipients, and `email.rejected` webhook events.
- Add `fraud` (`category`, `score`, `reason`) to outbound SMS messages and outbound SMS webhook events; assessments currently return `unknown` with score -1 and no reason while fraud scoring rolls out.
- Compliance correction help now explains when to resubmit a truthful unchanged `not_applicable` answer for registration review: include its value when `editable_for_verifier_repair` is true.
- Inbox Insights guidance now explains how to read each authentication check’s `source` and `status` and compare domain reports with one seed test.
- Inbox Insights seed-test guidance explains how to interpret `gap_pts` alongside both seed counts and distinguish a missing comparison from equal inbox rates.
- Inbox Insights guidance now explains how to compare seed tests with weighted placement and how to interpret `measurement.weighting.source` when reading industry benchmarks.
- Voice leg responses include `suppressed` in `rejection_reason` when an outbound call is refused because the number must not be called.

## 0.180.0

- Add `plan_payment_id` to wallet `payments_under_review`: the plan payment a held payment was made for, when it was made for one.
- Request region types and example mailbox providers with `include_region_details` when reading seed test configuration. Update saved response schemas before opting in. Existing requests still return only the region value.
- Clarify that an activated eSIM can have an unknown service end when its supplier lifetime is unspecified.
- Hosted MCP now skips Bird’s automatic retries for overlap, competing audiences and bulk domain research refreshes. An HTTP resend can still incur another charge even with the same idempotency key. Disable SDK retries before the first paid read. If a refresh result is uncertain, retry only if another charge is authorized. Clear `refresh` and keep SDK retries disabled. Hosted MCP can retry automatically without `refresh`. If only one send is authorized, use a client that rules out both retries and HTTP resends.

## 0.179.0

- API error responses and client error types support E01038 (`incomplete_period`, with `from`, `to`, `reason`, `window`, and optional `tag_name`) when tag-value statistics have incomplete per-value coverage.
- Add SIP user methods under voice (list, get, create, update, delete, issue credential, revoke credentials) and registration methods (list, get, update) to manage SIP users and their credentials and read the browser phones and devices registered to receive calls. Updating a registration works only for a signed-in user changing their own browser phone; an API key gets 403.

## 0.178.0

- Add an optional `code` to each validation error detail for fields that can be refused for several reasons.
- Disable SDK retries before the first paid watched-brand or Explore read. Retry without `refresh=true` only if another charge is authorized. A matching saved answer replays free for 24 hours, but overlapping requests can both charge. Zero retries stops Bird’s retry loop. If only one send is authorized, stop unless you verify that the HTTP transport cannot resend the request.

## 0.177.0

- Add purchase `metadata` to eSIM order responses, including top-ups, while preserving the existing eSIM metadata.
- **Breaking:** New top-up orders now validate `metadata`. Keep it within 2 KB serialized and remove reserved keys reported by the API, or omit metadata.
- Email broadcast templates now accept `parameter_bindings` and `parameter_binding_overrides`. Use them to fill a template input for each recipient from their contact fields, such as `{{ bird.contact.first_name }} {{ bird.contact.last_name }}`.
- Creating a voice call, in the SDKs, `bird voice calls create` and the `voice_calls_create` MCP tool, now needs only `voice:write`; `voice_management:write` is no longer required.

## 0.176.0

- Add Explore audience overlap, competing audiences and bulk domain research for Competitive Insights in the CLI, MCP and SDKs. `email competitive explore domains overlap get` compares a domain's audience with up to 20 named domains, charged one unit per domain the panel answers for. `email competitive explore domains competing-audiences get` lists up to 100 domains whose audiences overlap most with a domain's, charged as one unit. `email competitive explore research` returns each of up to 100 domains' matched brands, with each brand's average daily projected volume over the last 30 days and detected email service providers, charged as one unit for the list. Domains of the same brand repeat its volume, so do not add those rows together. Overlap refuses owned inputs. Competing audiences refuses an owned subject and filters owned result rows. Research omits owned inputs, or refuses the request if all inputs are owned. The Explore estimate prices all three.
- Research takes a JSON POST body for lists of up to 100 domains. The Explore estimate accepts a JSON POST body alongside its existing GET route. CLI domain-list flags accept comma-separated values or repeated flags, such as `--domains a.example.com,b.example.org` or `--domains a.example.com --domains b.example.org`.
- For overlap, competing audiences, and bulk domain research, set CLI/SDK automatic retries to zero before requesting `refresh=true`. A repeated refresh can charge again even with the same idempotency key. Hosted MCP can retry within one tool call and has no caller control to disable those retries; leave `refresh` off there and use CLI or an SDK with automatic retries disabled for fresh results.
- After an uncertain result, repeat without `refresh` only if another charge is authorized. A matching paid answer retained for 24 hours replays free (`replayed=true`, zero `cost` when available). If none is retained, the request can buy another answer while the original request finishes; this does not query purchase status. A new purchase has `replayed=false` and reports its cost; a null `cost` means the amount is unavailable. Use `fetched_at` to judge the answer's age.
- Keep the existing GET-based Explore estimate methods and parameters. Add a POST-based Explore estimate that accepts a JSON body for long domain lists: TypeScript and PHP call `estimateRead(...)`, Go calls `EstimateRead(...)`, and Python calls `estimate_read(...)`.
- Verify phone numbers with Flash Call and recover verification results with get and list operations. Read workspace Flash settings with `verify:read` and update them with `verify_management:write`. Bird enables Flash Call per organization; public availability does not activate it for every customer.
- Competitive Insights help for overlap, competing audiences, and domain research now explains when retries can charge again and which clients can disable automatic retries.

## 0.175.0

- Add `payments_under_review` to billing wallets: the payments Bird is reviewing, which reach the balance only if the review approves them. Each lists its `amount`, `currency_code`, saved card details when a saved card paid, and `decides_by`.
- Compliance requirements now identify the business used for the returned answers and offer `reusable_documents` for eligible fields. Select existing attachments when submitting a registration; availability and approval are checked again on submission.
- Contact creates past the contacts quota now fail with error E10034, and a failed batch entry names the quota that refused it in `quota`.
- Expose eSIM balance check time and confirmed unavailability separately from the last measurement.

## 0.174.0

- Add the Explore campaign list and opening a campaign for Competitive Insights in the CLI, MCP and SDKs. `email competitive explore domains campaigns list` pages through a domain the workspace does not watch, newest first over the window its first page pinned, each page charged as one unit from the wallet. `email competitive explore campaigns get` opens one campaign, charged as one unit; one last seen before the plan's history, or sent from the workspace's own or a watched domain, is refused for free. The Explore estimate prices both, and the campaign-not-found error now covers Explore campaigns too.
- Opened Explore campaigns include `sending_domain`, matching their list rows.
- Add the free Explore search and lookups for Competitive Insights in the CLI, MCP and SDKs: `email competitive explore search` finds brands, companies, email service providers and industries by name, `email competitive explore brands get` lists the domains a brand sends from in the panel's rank order, and `email competitive explore companies brands list` and `email competitive explore industries brands list` page through a company's or an industry's brands. Explore needs the workspace's company declared first (E24011).
- Add Explore IP research for Competitive Insights in the CLI, MCP and SDKs. `email competitive explore ips get` reads what the email panel saw sent from one IPv4 address: its volume, campaigns, sending domains, blocklisting, placement by mailbox provider and sample campaigns. `email competitive explore ip-ranges total get` reads a range's total volume, and `email competitive explore ip-ranges ips list` lists each address in a range that had traffic; a range stays within one /24. Each read is charged as one unit from the wallet, and `email competitive explore estimate` prices all three with the operations `ip`, `ip_range_total` and `ip_range_scan`. The organization's own dedicated IPs are refused or left out, and the workspace's own domains are left out of the results.
- Add Explore Measure and the Explore estimate for Competitive Insights in the CLI, MCP and SDKs. `email competitive explore domains measures get` reads a domain the workspace does not watch: its volume in total and as a series, placement by mailbox provider, campaign cadence, read rate and email service providers, each metric charged as one unit from the wallet. `email competitive explore estimate` prices an Explore read for free, without reading the panel, and reports what would refuse it now: the exploration day limit, the wallet or a spend cap.
- Add Explore campaign search for Competitive Insights in the CLI, MCP and SDKs. `email competitive explore campaigns search` searches every sender's campaigns by subject or by body, optionally narrowed to a brand, sending domain or from address, or widened to an industry or email service provider, newest first over the window its first page pinned. Each page is charged as one unit from the wallet, at the body search price when it searches by body. Campaigns from the workspace's own domains are left out. The Explore estimate prices both kinds of search.
- Read the server’s requested retry delay from the API error, including when a service returns HTTP 503.
- Add the `name` field to SIP trunk gateway create, update, and response payloads.
- When Retry-After exceeds the automatic retry budget, the SDK now returns the original API error so you can schedule the next attempt.

## 0.173.0

- Add `amb.invitations.send`, `amb.invitations.list`, and `amb.invitations.get` for sending phone-addressed Apple Messages for Business invitations and inspecting invitation history. Add the `amb.invitation.sent`, `amb.invitation.send_failed`, `amb.invitation.rejected`, `amb.invitation.accepted`, and `amb.invitation.declined` webhook event types.
- **Breaking:** Getting one campaign of a watched brand now takes a params argument, with `refresh`, after the campaign ID and returns an `EmailCompetitiveCampaignDetail`; pass empty params to keep the previous call.
- Add `email.competitive.declaration.get`, `email.competitive.declaration.suggestions` and `email.competitive.declaration.set` to declare the panel company your workspace is, or that the panel does not list it. Declaring a company makes the sending domains of all its brands count as your own, so those brands cannot be watched. Declaring a company also stops the renewal of watched brands that send from its domains, with no refund (they leave when their paid period ends), and removes at once any such brand watched before rentals. Suggestions list the companies behind your verified sending domains, each with the `company_id` and anchor domains a declaration takes. The declared company's brands are read again daily; when the anchor domain no longer leads to that company or is no longer verified, the declaration keeps its domains and reports why in `refresh_issue`, which a new declaration or a later clean refresh clears.
- Add `own_results_excluded` to the Competitive Insights brand search results and `own_brands` to the watchlist. Search leaves out brands that send from your own domains, and the watchlist lists a watched brand that now does in `own_brands`, with no figures and no charge. Reads that name such a brand fail with error E24010.
- **Breaking:** Competitive Insights reads now use each watched brand's monthly included requests and are charged to your organization's wallet for brands that have none left, returning 402 when the wallet cannot pay; top up and retry. An answer with no data is charged; one a panel failure cut short is free. Responses include `cost` (what the request was charged, zero when free), `fetched_at` and `replayed`: the same request within 24 hours returns the saved answer for free, and the new `refresh` option reads the panel again.
- Add `inbox_placement_rank`, `inbox_placement_ranked_brands` and `inbox_placement_gap_points` to the Competitive Insights watchlist summary: where your inbox placement ranks among the brands you watch, and how far it sits from their median, in percentage points.
- Added `email competitive pricing-estimate`, which estimates what one fresh Competitive Insights read would cost before you make it: how many of its brands would be charged, and the price with tax in your wallet currency.
- **Breaking:** Adding a watched brand now starts a recurring charge, monthly by default, to your organization's wallet for each brand your plan does not include. The API returns 402 when the wallet cannot pay the first billing period; top up and retry. Bird periodically buys back eligible paused brands in any of your organization's workspaces once the wallet can pay, so a top-up can pay for one of them before your retry; check the paused brands list in the dashboard, which is free to view, and remove the ones you no longer want before topping up. In the CLI, `email competitive watchlist brands create` now needs an OAuth login and your approval of the request in the browser, so it no longer runs with an API key.
- Watched brands and watchlist rows now include a `rental` object with its `state` (`active`, `held` or `paused`) and `ends_at`, watchlist rows include the brand's `brand_id`, and the watchlist includes `paused_brands`.
- **Breaking:** Removing an active watched brand, including one your plan includes, now stops its renewal with no refund and keeps it as `held`, still counting toward your organization's watched-brand limit, until its current billing period ends; removing it again changes nothing, and adding it again before then keeps it at no charge. A paused brand, or one you started watching before watched brands were paid, is removed at once and frees its slot, and adding it again starts a new rental, charged unless your plan includes it.
- Add a seed-test preview method under Inbox Insights seed tests that counts seed addresses per mailbox provider for a pool, engagement profile and regions before registration, without spending allowance.

## 0.172.0

- Add webhook OAuth 2.0 profile and direct-callback host allowlist methods.
- The email broadcast send quota now includes `concurrent` when a limit on broadcasts in progress at once applies, with that limit and how many other broadcasts are in progress. If you can read billing, a reached limit may include a `resolution` suggesting how to raise it.
- Add list and get methods for WhatsApp calling permissions on the `whatsapp` resource, to read which contacts currently let your WhatsApp numbers call them.
- The email rejection descriptions (the `rejected` status, the `email.rejected` event and the rejection reasons) now say sending was stopped rather than promising no delivery was attempted, and `transmission_failed` now covers a transmission the email provider never confirmed.

## 0.171.0

- Add the `amb.payment.updated` webhook event type for Apple Pay requests in Apple Messages conversations. Each event has the payment's new status and version, so you can learn whether the customer paid.
- Add Apple Messages for Business payment methods (`amb.conversations.request_payment`/`amb.conversations.list_payments` in Python, `amb.conversations.requestPayment`/`amb.conversations.listPayments` in TypeScript and PHP, and `Amb.Conversations.RequestPayment`/`Amb.Conversations.ListPayments` in Go) to request an Apple Pay payment in a conversation and list the conversation's payments and their outcomes. A payment request can name an Apple Pay message template in `template`, by `id` or `slug`, with an optional `language` and with `parameters` for the template's other required variables (Bird fills `amount`, `currency_code`, and `order_reference` from the payment, so leave those out, and omit `parameters` when nothing else is required), to send that template's bubbles, image, total label, and checkout defaults.
- Add the `live_content_kind` and `has_required_variables` filters to the Apple Messages template list. Both match a template's live version, by its content kind and by whether it has variables the caller must fill, for example to find Apple Pay templates for a payment request's `template`. A matching starter template marked `customize_before_use` still needs customizing before a request can send it.
- **Breaking:** Apple Messages business account submissions require `business_website`, the brand's public website. The API refuses a submission without one on every client version, so send it with each submission.
- `ComplianceAttachments.Create` sends an MP4 recording up to 50,000,000 bytes for Apple Messages for Business review evidence. It refused anything over 25,000,000 bytes before the request.
- **Breaking:** `bird.SignSIPUserToken()` now reads the key number from the signing key's secret, which takes the form `bsk_<key number>_<key>` shown when the key is created, so pass that secret and drop the separate key number. For a key whose secret you stored without its number, join them as `bsk_<key number>_<secret>`.
- Update the README with a new header image, quickstart and framework guide links, and corrected code samples.
- Update package descriptions, keywords, and README documentation to reflect Apple Messages for Business, voice calls, lookup, and Apple Pay support.

## 0.170.0

- Add outbound and inbound WhatsApp calling rate card reads under billing rates.

## 0.169.0

- Add `bird.SignSIPUserToken()`, which signs a SIP user token credential for a browser or app with a trunk signing key, without a request to Bird, and returns the WebSocket URL, SIP address, Auth ID, password and expiry the client connects with.
- **Breaking:** deleting a WhatsApp template now returns a conflict while a new language is awaiting confirmation at WhatsApp, or when Bird cannot establish which template owns a registration. Retry the delete after the submission settles.

## 0.168.0

- **Breaking:** a voice leg's `actor` is now typed VoiceActor instead of Actor, so update code that names the Actor type for it. VoiceActor has the same fields and adds the `sip_user` type for a leg placed from a SIP user's device.

## 0.167.0

- Add the formatted `text` field to `VoiceCallTranscript` on `GET /v1/voice/calls/{call_id}/transcript`.
- Add the `voice_call.transcript_completed` webhook event for settled call transcripts.

## 0.166.0

- Add the `engagement` filter to listing email messages, to return only messages where a recipient opened, clicked, or unsubscribed.

## 0.165.0

- Apple Messages template version and language reads gain `apple_pay`, the payment bubble, reply bubble, image and total label of an Apple Pay message template, and its `shipping_contact_fields`, `billing_contact_fields` and `fallback_url` checkout defaults.
- Add `country_name` to the `sort` option on country-based billing rate cards so rates can be ordered alphabetically by English country name (`country_code` remains the default).
- Add `whatsapp.stats.inbound.by_ad`, which counts the received WhatsApp messages each Click-to-WhatsApp ad started.
- Add `whatsapp.stats.inbound.by_post`, which counts the received WhatsApp messages each post started.
- Add `whatsapp.numbers.create`, `update` and `delete`: connect a number you hold with Bird to WhatsApp, rename a number or turn its conversations on or off, and disconnect a number. WhatsApp numbers now report `conversations_enabled`, and a number's events can carry `whatsapp_number.conversations_updated`.
- Add `referral` to WhatsApp messages and to the `whatsapp.received` webhook event, and `last_referral` to WhatsApp conversations. They hold the Click-to-WhatsApp ad or post the contact tapped before writing. `last_referral` is always present on a conversation read and is `null` when no message had a referral, so a typed conversation fixture needs the key.

## 0.164.0

- Listing WhatsApp numbers now accepts `q` to search by name or number, a repeatable `quality_rating` filter, and `sort` by `name`, `phone_number`, or `quality_rating`.

## 0.163.0

- Listing outbound call rates gains a `number` filter, which returns the rates for a call to one dialled number.
- Add `no_route_cause` to voice legs when Bird can confirm why a call returned `no_route_found`.
- Describe the identity header a gateway receives when a number routes directly to its trunk, including ordinary calls where Bird sends neither P-Asserted-Identity nor Remote-Party-ID.
- You can now create, update, and delete gateways on a trunk with outbound calling enabled even when `did_delivery_enabled` is false. Gateway writes on a trunk with all caller types disabled return E21090. Assigning a number to a trunk still requires DID delivery and returns E21052 when disabled.

## 0.162.0

- **Breaking:** the billing prices resource and its resolve method are removed. The billing rates resource returns your organization's rates net of tax and works with an API key. It does not return a price with tax or a quote for a chosen plan.
- Add the billing rates resource, with one method per rate card and one for the operator grouping table, which reads the rates your organization pays for SMS, MMS, WhatsApp, voice, phone numbers, email, Apple Messages for Business and lookups.
- Previewing a broadcast accepts `validation`. The default `strict` returns the `422` naming a parameter with no value or contact data with no `contact_id`, and `relaxed` renders each missing value blank and lists it in `problems`. Contact property fallbacks apply first in both modes.
- Add `broadcast_id` to the email events returned by a broadcast's event timeline, naming the broadcast the send went out as part of.
- Add optional `limit`, `usage`, and `resets_at` fields to `QuotaErrorContext` on quota refusal responses.

## 0.161.0

- Cancel up to 25 workspace numbers in one request and read the cancellation outcome for each number.
- Add `whatsapp.files.create`, `whatsapp.files.get` and `whatsapp.files.download` to upload a file once, read it back and download it, and send it by its `file_id` as a free-form message's image, video, audio, sticker or document, or as a template's media header, from the number it was uploaded with.

## 0.160.0

- Listing SMS senders gains a `q` filter that matches part of the sender, ignoring case.
- Add `insufficient_quality_or_bid` as a WhatsApp message `last_error.code` (`error.code` on its events), reported instead of `undeliverable`. WhatsApp reports it when it did not deliver a marketing message because of the template's quality or, for a template with a maximum price, its bid.
- The Update a voice number description no longer says that binding a sequence with recording needs preview access, and the Create a voice call description says how to look up the call's sequence run.

## 0.159.0

- Add the `uifn` value to the number types and the compliance programs, for universal international freephone numbers (+800).

## 0.158.1

- Describe that a WhatsApp message Bird sent from a stored file serves that file alongside received media: the file expires 30 days after it was uploaded, so the download returns `410` while the message still exists and `404` once the message is gone; a message sent by `url` carries no stored file.

## 0.158.0

- Add `offered_when` to the options of a compliance requirement, naming the other requirement and the answers to it that an option is offered for. It is set on the `business_registration_type` options of a business verification form that asks for the registration country.
- An email broadcast whose audience is larger than a daily or monthly sending limit now sends what the limits allow, then waits or pauses, so a broadcast's send quota reports `allowed` as the part that fits and `can_start` as true when any of it fits.

## 0.157.0

- Add `expires_at`, `limit` and `resolution` to an email broadcast's `funding_hold`, for when a paused broadcast stops for good, which limit stopped it and a suggested way to raise that limit. Servers start filling them in a later release, `limit` and `resolution` only for callers who can read the organization's billing.
- An email broadcast's `failure_reason` can now be `pause_expired`, for a broadcast that stayed paused for 35 days without a resume. Servers start reporting it in a later release, and a paused broadcast does not expire before then. Treat a `failure_reason` you do not recognize as a failure rather than an error.
- Listing SMS messages gains a `messaging_profile_id` filter for the messages sent or received under one messaging profile.
- Document that downloading an Apple Messages attachment you sent or uploaded returns `410` once Apple refuses it past its expiry, and reword the attachment-gone error message so a refusal is not described as Apple deleting the file.
- Clarify when Bird sends an identity header alongside From in the SIP trunk gateway field descriptions.

## 0.156.0

- Compliance attachment uploads now accept MP4 recordings up to 25,000,000 bytes, for Apple Messages for Business review evidence, and return a `preview_url` for PDFs and MP4s.

## 0.155.1

- Resolving an externally collected product plan price now returns HTTP 404 (E03007) when no price is published in the requested currency instead of converting from USD.
- The descriptions of claiming an SMS sender, registering a sender in a country and submitting a toll-free verification now say these need the organization's business verification as well as its identity verification. The compliance submission create and resupply descriptions say reopening a closed SMS sender registration needs them too.

## 0.155.0

- Add `ownership_requirements` to available numbers: the operation and parameters that return the ownership form for the number's country and number type, so you can read it before you buy. Numbers with no form to read omit it.
- Add `ownership` to number orders: once an order is completed, creating or reading it can report the bought number's ownership status and next steps, the same object the number itself reports. When it is empty, no report is available, which does not mean the number needs no paperwork; when a completed order omits it, read the order again.
- WhatsApp templates now include `quality` for each live language that Meta has rated. Read `current_score` to compare languages in one response.

## 0.154.0

- WhatsApp authentication template `otp` buttons accept `one_tap` and `zero_tap` as `otp_type`, with the Android apps that receive the code in `supported_apps` and, for `zero_tap`, your acceptance in `zero_tap_terms_accepted`.

## 0.153.0

- Voice sequence dial traces can include the selected SIP user ID on the command span.

## 0.152.0

- **Breaking:** a ring group member is now a union discriminated by `type`, so read a workspace user member's `user_id` through `AsVoiceRingGroupUserMember()`.

## 0.151.0

- **Breaking:** listing or exporting a broadcast's recipients, for email and WhatsApp, now fails with a gone error once the broadcast finished more than 30 days ago; save any recipient rows you need before then, and treat the error as permanent.
- **Breaking:** EmailBroadcastSendQuota.OnInsufficientFunds, EmailBroadcastInsufficientFundsBehavior, EmailBroadcastInsufficientFundsBehaviorPause and EmailBroadcastInsufficientFundsBehaviorWaitForTopUp are removed. Use the required `can_start` response field to check whether email limits permit starting.
- Add the `EmailBroadcastFundingHoldReason` constant for `send_limit_reached`, the email broadcast `funding_hold.reason` for a sending limit.
- An email broadcast whose next batch would go over an email sending limit, such as the daily limit, now waits as `waiting_for_funds` with `funding_hold.reason` set to `send_limit_reached` instead of failing with `quota_exceeded`; it continues if the limit allows the next batch before `funding_hold.wait_until`, and otherwise becomes `paused` and needs a resume.
- Add per-Brand email statistics breakdown and `brand_id` support in `group_by` and `filters.brand_id` (`include` and `exclude`) on email statistics queries.
- Add `sip_trunking_enabled`, `did_delivery_enabled` and `workspace_users_enabled` to voice trunks: each trunk reports them, and you can set them when you create or update one.
- Voice trunk `outbound_enabled`, `inbound_enabled` and `session_credentials_enabled` are now deprecated in favor of those fields, and a request that sets one to a value its replacement contradicts is rejected.
- Setting voice trunk `outbound_enabled` to `false` turns off every caller that places calls, and setting it back to `true` turns on `sip_trunking_enabled` alone. To pause and resume a trunk that has `workspace_users_enabled` on, set the switches themselves.
- Turning on `workspace_users_enabled` or `session_credentials_enabled` no longer requires outbound calling on the trunk.
- **Breaking:** WhatsApp maximum-price inputs are narrower. A template language's `optimization_spec.bid_amount` accepts at most 50000 per 1,000 deliveries (0.50 per delivery), country overrides and a send's `bid_multiplier` accept 0.1 to 2, and a send is refused when its multiplier takes the recipient country's maximum price above 0.50 per delivery. Requests outside these ranges that were accepted before now return 422; lower the value to stay within them.
- Clarify recovery guidance for calls blocked by number ownership or activation checks.
- The email broadcast `failure_reason` description now says a failed broadcast cannot be sent again and should be replaced by a new broadcast.

## 0.150.0

- Add a `number_id` filter to number order lists to find attempts associated with an allocation. Clarify that completed orders retain that historical association after the number is released.
- Preferences expose the email ID of the most recent recorded spam complaint as `complaint_message_id`.
- Email event documentation clarifies that unsubscribe events can have null tags and metadata even when the send included them. Use workspace and message IDs to correlate those events.
- Broadcast create and update accept `automatic_seeding`, which sends seed copies with the broadcast for an automatic seed test. Without an `example_contact_id`, personal fields in the seed copies use their fallback values; on update, null seeds only when the audience contains a contact at the trigger address.
- Broadcast validation problems can now have the severity `warning`, which never blocks sending, with the codes `seed_example_value_missing`, `seeding_not_configured` and `seed_tests_exhausted` for a seeded broadcast whose seed test will not run.
- Add reusable email block methods on the email client: list, read, create, update, duplicate, check and publish blocks, edit and delete their per-language drafts, and read their published revisions.
- Template language reads and saves gain `shared_blocks`, `has_shared_blocks`, `replace_custom_text` and `authoring_mode`, and the language read takes `authoring`, so an HTML template language can link reusable email blocks and be read back with its links.
- **Breaking:** reading one template language (`email.templates.versions.languages.get`) takes a parameters argument after the language, so existing calls must add it; pass empty parameters for an ordinary read, or set Authoring to read the HTML with its reusable block markers and `shared_blocks`.
- Asset reference lists (including `bird assets references list`) now include reusable email blocks with `resource_type` set to `email_block` when the caller has both `assets:read` and `email_management:read`. Without email-management read access, those references are omitted.
- **Breaking:** The encryption member of the trunk media update is optional; replace `Encryption: mode` with `Encryption: bird.Ptr(mode)`. Set `media.sites` to select permitted media sites.
- `data_as_of` on email statistics is now described as a best-effort refresh time, which can trail the latest events by a minute or more.
- The send broadcast reference now documents the 409 conflict a reschedule can return while the broadcast is being prepared to send now, in which case its schedule does not change.

## 0.149.0

- List a WhatsApp template's history, newest first: each status WhatsApp gave a language, such as a pause or a reinstatement, and each change in its quality rating, recorded from this release on. Pass `language` to read one language.
- Creating a verification or advancing it to its next channel now fails with VerificationBlockedByFraudProtection (E13029) when fraud protection blocks every channel that send would use, where it failed with NoAvailableChannel (E13017) before.
- A nullable enum's `Valid()` method no longer accepts `"<nil>"`.

## 0.148.1

- Clarify Brand selection and default behavior in public API and SDK documentation.

## 0.148.0

- **Breaking:** requesting Apple Messages conversation authentication takes a parameters argument after the conversation ID, so existing calls must add it; pass empty parameters to send the business's sign-in message. Its optional `template` names the sign-in message template to send in place of the business's sign-in message.
- Apple Messages template version and language reads gain `sign_in`, the request bubble, reply bubble, images and confirmation text of a sign-in message template.
- **Breaking:** an email broadcast whose used input value contains Liquid, such as `{{` or `{%`, still saves as a draft but no longer sends (enforced server-side regardless of SDK version; individual single sends are unaffected): validate reports `parameter_liquid_unsupported` with `ready_for_admission` false, and preview, test and send fail with `422` naming the input in `param`, so move the Liquid into the template and pass a plain value. For broadcasts scheduled before enforcement, unbound schedules with a used Liquid input fail asynchronously at due time without a synchronous `422` (`failure_reason: content_invalid`, with the refusing input in `failure_parameters.code` and `failure_parameters.pointer` on a single broadcast `get`), while broadcasts with a frozen binding still send their prior content subject to normal send-time checks — validate and repair affected schedules before due time, and inspect `get`/status and failure fields (accounting for recipients already reached) before replacing a failed campaign.
- Add automatic email seeding methods on the email client: read and replace the workspace's seeding settings, rotate its trigger address, list and read seed runs, stop a run, and list source observations (including scheduled, skipped, or failed examples that did not create a run).
- **Breaking:** a label write that would pass the workspace's 100 labels now fails with E17057 instead of E17058; handle both E17057 and E17058 until all target regions converge (and through any rollback).
- Add `labels` methods to list, get, create, update and delete the workspace's labels, each with a name, a colour and a description of when to apply it. Listing and getting need `workspace` read access, creating and updating need `mailbox` write access, and deleting needs `mailbox_management` write access.
- **Breaking:** the method that listed a mailbox's labels is removed, with its EmailMailboxLabelList response type. List the workspace's labels with `labels.list` instead, which returns a `LabelList` of custom labels only, without the fixed mailbox system labels or their type field. A scoped API key needs `workspace` read access to call it. Because the server retires the old route independently of SDK upgrades, package rollback does not restore it — callers that cannot upgrade yet can call `GET https://{region}.platform.bird.com/v1/labels` directly with `workspace:read`.
- A `rich_link` part of an Apple Messages message that Apple built from its URL no longer records a web address Apple returned as its `title`. It records the linked page's title when Bird can read one, and omits `title` otherwise.

## 0.147.0

- Listing email templates gains a `status` filter: `active` returns only the templates you can send now, every built-in template included, and `draft` returns your workspace's templates that have never been published.
- WhatsApp keyword rules gain `excluded_keywords`. Set it on `whatsapp.keywordRules.create` or `update` to remove Bird's keywords for the rule's scope: a message that is exactly one of them opts no one in or out and gets no reply.
- The Apple Messages for Business suppression `last_asserted_at` description says it also moves when the customer closes the conversation again while the suppression is in force.
- Submitting or resupplying a business verification can return 412 Precondition Failed while the organization is not eligible to verify a business.
- `Sms.Messages.Media`, `Whatsapp.Messages.Media` and `Voice.Legs.Recordings.Audio` now apply the request's timeout to the storage download as well, and no longer send the signed download link to a storage redirect target in a Referer header. The storage download is one attempt within that timeout. The retry budget covers the Bird API request only, so call the method again to retry a failed download.
- SMS statistics filter descriptions explain that a late MMS delivery can appear under MMS while its earlier send remains attributed to SMS.

## 0.146.0

- Add the `amb.authentication.updated` webhook event type for Apple Messages sign-in outcomes. Its data includes workspace and business account identifiers alongside the authentication request.
- Add Apple Messages conversation methods that request a customer sign-in and read one authentication request.
- A business verification whose domain no member's login or SSO domain proves now waits for its contact to confirm a link we email them, instead of being refused. While it waits, `contact_email` reports the item state `awaiting_confirmation`; resupplying `contact_email` sends a link to the new address, and a new operation, send contact confirmation, sends the same address a new one. A confirmed domain is recorded as the `domain_proof` method `contact_confirmation`.
- Download received MMS attachments with `sms.messages.media` in the SDKs. The storage request omits Bird credentials.
- **Breaking:** SMS message and event responses can now report `MMS` in `segments.encoding`, and carry a new `content_type` of `sms` or `mms`. Update exhaustive encoding checks to accept `MMS`, treat an MMS as one billable message, and read `content_type` to tell the two apart. Upgrade before you send or receive MMS: an earlier Python SDK rejects a message or event that reports `MMS`.
- Add MMS support to existing SMS send and batch methods with an optional subject and media URLs, including media-only sends to +1 recipients.
- A `rich_link` part of an Apple Messages message that Apple accepted and built from its URL now records a `title` when Apple or the linked page supplies one, and an `image_url` when the linked page offers an image. The image is the page's own, so it can differ from the card on the device.
- Email broadcast counter documentation now explains periodic refreshes, initial zero values, and omitted counters for unavailable history.

## 0.145.0

- Add optional `brand_id` to email broadcast creation and updates, with request-only overrides for validation, preview and test sends, and return the retained Brand on broadcast responses. Brand selection is in preview and unavailable until enabled; explicit selection while unavailable returns `422`. Unattributed broadcasts and drafts without a selection return null.
- Add optional Brand selection and filtering for email preferences in the Brands preview. Explicit selection returns 422 where unavailable; omitted or null selection preserves existing behavior.
- Preference origins can include `complaint`. Clear a Brand complaint through an individual preference grant with newer `consented_at`; bulk writes and imports cannot clear it. The optional `source` note can describe where consent came from. Check `applied` and the returned preference before treating a grant as effective.

## 0.144.0

- Add `parts` to Apple Messages message reads and to the `amb.sent` and `amb.send_failed` webhook events: the parts an outbound message was sent as, in order. Each part has its `kind` and `sent`, which says whether Bird saw Apple accept it. A `link_preview` also has its `url` and, when recorded, the `title`, `image_url` and `layout` it showed; a `rich_link` has its `layout` when recorded. A `false` part may still have arrived, so do not resend it on that alone.
- Compliance submissions for a business verification report how your organization proved it controls the business's domain (`domain_proof`) and the member who completed the ID check and acts for the business (`verifying_user_id`).
- WhatsApp and Apple Messages for Business suppression records now carry `last_asserted_at`, when the suppression was last stated. Adding an address that already has a `manual` suppression for that scope moves `last_asserted_at` on that record to the call and opens nothing; an address suppressed for another reason still gets its own `manual` record.
- Workspace quota `organization_limit`, `limit` and `usage.organization_limit` now document that `9223372036854775807` means no limit.

## 0.143.0

- Apple Messages for Business suppression records now carry `blocking`, which says whether the suppression is in force right now; `applies_to` says what it blocks.
- **Breaking:** on Apple Messages for Business suppressions, `applies_to` is typed `AMBSuppressionCoverage` and `ended_reason` is typed `AMBSuppressionEndReason` rather than plain strings; code that assigns or compares them as `string` needs a conversion.
- **Breaking:** Apple Messages for Business suppression records now always carry `source_message_id`, `source_event_id` and `source_end_message_id`, as `null` when they do not apply; callers that read an absent field as the only "none" state need to accept `null` too.
- **Breaking:** `amb.suppressions.add` and `amb.suppressions.remove` replace the former create and delete methods, matching the SMS and WhatsApp suppression methods; rename the call sites, and in Go, TypeScript and Python the parameters type AmbSuppressionsAddParams replaces AmbSuppressionsCreateParams.
- **Breaking:** the `address` filter on listing Apple Messages for Business suppressions now matches one exact address, as on SMS and WhatsApp, instead of every address starting with the value, case-insensitively; a partial value returns an empty page. A phone number is matched in its canonical E.164 form, and an opaque identifier exactly as Apple supplied it.
- Listing Apple Messages for Business suppressions now orders them by `effective_at`, most recent first, as the SMS list does.
- **Breaking:** listing Apple Messages for Business suppressions now refuses a `reason` filter other than `manual` or `opted_out` with `422` instead of returning an empty page.
- **Breaking:** on the Apple Messages for Business suppressions list parameters, the Reason field is typed AMBSuppressionReasonFilter, a closed set of `manual` and `opted_out`, rather than AMBSuppressionReason; code that passed an AMBSuppressionReason value needs the filter type.
- Add `activation_window_days` to eSIM offer responses, and populate `ready_until` on purchased eSIMs when the initial offer has a confirmed activation window.
- WhatsApp suppression records now carry `blocking`, `effective_at` and `ended_effective_at`, so a record fetched by ID says whether it still stops messages and when its end took effect; `waba`, `ended_at` and `ended_reason` are present on every record, null when they do not apply.
- **Breaking:** on WhatsApp suppressions, `reason`, `origin`, `applies_to` and `ended_reason` are typed `WhatsAppSuppressionReason`, `WhatsAppSuppressionOrigin`, `WhatsAppSuppressionCoverage` and `WhatsAppSuppressionEndReason` rather than plain strings; code that assigns or compares them as `string` needs a conversion. The `whatsapp_suppression.created` webhook event's `reason` is typed `WhatsAppSuppressionReason` too.
- **Breaking:** WhatsApp suppression records now always carry `source_whatsapp_id`, as `null` when it does not apply, instead of omitting it; callers that read an absent field as the only "none" state need to accept `null` too.
- **Breaking:** the `address` filter on listing WhatsApp suppressions now matches one exact address, as the SMS `destination` filter does, instead of every address starting with the value; a partial number returns an empty page. A full phone number is matched in its canonical E.164 form, so spacing and punctuation still do not matter.
- Listing WhatsApp suppressions now orders them by `effective_at`, most recent first, as the SMS list does.
- Listing WhatsApp suppressions with `waba` also accepts the `waa_` ID, and returns the same suppressions as the WhatsApp-issued ID.
- Listing WhatsApp suppressions gains a `waba` filter, which returns that business account's suppressions together with the workspace-wide ones that block it too.
- **Breaking:** adding a WhatsApp suppression scoped to a `waba` now checks that the WhatsApp Business Account is one of yours: a single add returns `404`, and a bulk row reports `error`, where before the value was stored unchecked. The account can be named by its WhatsApp-issued ID or by its `waa_` ID; the record carries the WhatsApp-issued one.

## 0.142.0

- Add optional `brand_id` to individual and batch email requests. Brand selection is in preview. Explicit input returns `422` when selection is unavailable; omitted or null input preserves existing behavior.
- Expose `brand_id` on email message responses and outbound lifecycle events. Brand attribution is in preview.
- Nested types and enums that methods and webhook payloads hand you now have exported names in the package, with constants for each enum value, so you can declare variables, parameters and comparisons for fields such as a contact batch result's `status` (ContactUpsertResultItemStatus). Two types take new names because the package already uses theirs: a resource's `next` steps are ResourceNextAction, since NextAction stays the step type on an API error, and a per-row error's `details` entries are ErrorBodyDetail, since ErrorDetail stays the field failure on a validation error. Webhook payloads that had no exported name, such as SMSDeliveredEvent and VoiceCallEndedEvent, are now exported under the existing `<Subject><Action>Event` naming. Webhook `data` structs are exported too, as `<Subject><Action>EventData` (SMSDeliveredEventData, EmailDeliveredEventData), or as `<Subject>EventData` when several actions share it (AMBMessageEventData, WhatsAppGroupJoinRequestEventData).

## 0.141.0

- Add ErrorTypeTooEarly, ErrorTypeGone and ErrorTypeClientClosed for `too_early_error` (425), `gone_error` (410) and `client_closed_request_error` (499); an error response with no body at those statuses now carries the matching Type instead of `bad_request_error`.
- Add `voice.calls.recordings.list` and `voice.calls.transcript`, which read what a call recorded and its transcript, and `voice.legs.recordings.audio`, which downloads a recording as a WAV file and takes the redirect hop for you without sending your API key to storage.
- Add `VoiceLegMediaState`, `VoiceLegChannel`, `VoiceLegTranscriptState`, `VoiceParty`, `VoicePartyEndpoint` and its endpoint shapes, and `VoiceInboundForwardAs`, with constants for each enum, so code outside the SDK can name the `state`, `channel` and `parties` of a call's recordings and transcripts.
- Before confirming a late `broadcasts.resume`, read the template with `email.templates.get` using the broadcast's `template.id`: only it returns `scope`, and `scope: system` marks a built-in template whose content may have changed since the original send. For a workspace template, then read the pinned version with `email.templates.versions.get`; a `404` on the template read means it was deleted, and its pinned version stays readable by ID.
- The number order `status` description now says a carrier number is usually charged on delivery, and that a delivered number that still cannot be charged is released no sooner than 72 hours after the order was placed.
- Creating a number order now documents that a carrier number is usually charged on delivery, setup fee included, and that a setup fee already taken, for an inventory number or a carrier number charged upfront, is kept when its order fails, unless a delivered carrier number that still cannot be charged is released at the 72-hour deadline. The setup fee charged on delivery is the amount held when the order was placed.
- More detail on the 0.140.0 WhatsApp label change: the `labels` of WhatsApp conversations come from the workspace's label list and match in any casing, on `client.Whatsapp.Conversations.Update` and the label filter of `client.Whatsapp.Conversations.List`. Setting or filtering by "Urgent" acts on the workspace's "urgent" label, names that differ only in casing in one update become one label, and responses return the workspace's spelling. The list's `q` search matches a label by its current name. A name the workspace doesn't have becomes a new label, and it stays in the workspace's list after it is cleared from the conversation. Email mailboxes and Apple Messages for Business conversations share that list and its limit of 100 labels, so labels made per order or per ticket use the limit up. A new label can't use a reserved name, which now also includes "archive", "blocked", "outbox", "scheduled" and "sent"; a label the workspace already has keeps working. Compare returned labels without case, and handle both refusals: a reserved name fails with a validation error on `labels` (rename the label), and the limit fails with E17058 (apply a label the workspace already has, or delete labels it no longer needs in the dashboard under Workspace settings > Labels).

## 0.140.0

- **Breaking:** the `labels` of Apple Messages for Business conversations now come from the workspace's label list and match in any casing, on `client.Amb.Conversations.Update` and the label filter of `client.Amb.Conversations.List`. Setting or filtering by "Urgent" acts on the workspace's "urgent" label, names that differ only in casing in one update become one label, and responses return the workspace's spelling. A name the workspace doesn't have becomes a new label, and it stays in the workspace's list after it is cleared from the conversation. Email mailboxes and WhatsApp conversations share that list and its limit of 100 labels, so labels made per order or per ticket use the limit up. A new label can't use a reserved name, which now also includes "archive", "blocked", "outbox", "scheduled" and "sent"; a label the workspace already has keeps working. Compare returned labels without case, and handle both refusals: a reserved name fails with a validation error on `labels` (rename the label), and the limit fails with E17058 (apply a label the workspace already has, or contact Bird support to delete labels it no longer needs).
- Add `ownership_address_area_name` to available numbers: for a local number whose `ownership_address_scope` is `number_area`, the name of the area that rule refers to, when the carrier names it. Other numbers omit it.
- Add `broadcasts.resume` to continue a paused email broadcast, using its saved template references for remaining eligible recipients. Remaining recipients pass the broadcast category's consent and suppression checks again; recipients those checks exclude are skipped. Late resumes require `confirm` set to `true` at least 24 hours after the original sending start, or for older broadcasts without a recorded start, after send authorization or creation if authorization is also missing. Callers must verify the message remaining recipients will receive before confirming, with an authorized teammate if they lack `email_management:read`.
- Built-in broadcasts with frozen content keep it, while older broadcasts may read current catalogue content when resumed. Neither a current lookup nor an earlier message alone proves what remaining recipients will receive; leave the broadcast paused unless that content can be verified.
- After a workspace is reactivated, resume refuses to continue if the suspension invalidated this broadcast's original authorization; reactivation cannot restore it. Cancel that broadcast instead of retrying; exclude recipients already sent to before arranging any replacement send. Resume is also refused while the workspace is suspended.
- **Breaking:** The `labels` of WhatsApp conversations now use the workspace's label list and match in any casing, on the conversation update (CLI `bird whatsapp conversations update --labels`) and on the conversation list's label filter (CLI `bird whatsapp conversations list --label`), in every SDK as in the CLI. Setting or filtering by "Urgent" acts on the workspace's "urgent" label, and responses return the workspace's spelling. The list's `q` search matches a label by its current name. A new label can't use a reserved name, which now also includes "archive", "blocked", "outbox", "scheduled" and "sent", or take the workspace past 100 labels; a label the workspace already has keeps working. Code that compares returned labels with the spelling it sent should compare without case. Code that creates labels by updating conversations should handle a validation error for a reserved name (rename the label) and the 100-label limit error (apply an existing label instead).
- `WhatsAppNumberErrorCode` gains `payment_method_conflict`, for a connection whose WhatsApp Business Account already pays through another payment method or another provider's credit line. Before, the number either failed with `invalid_request` or showed connected while WhatsApp refused every template message it sent. Repair does not clear it: the number has to connect again under a new WhatsApp Business Account.
- The broadcast send-quota response documents `can_start` and `on_insufficient_funds`: when the server omits them, check `allowed` and do not assume the broadcast can wait for a top-up or resume.
- Published workspace template versions can be read and previewed after their template is deleted. Pass the pinned template and published version IDs to the version read or preview operation; the deleted draft and slug lookup remain unavailable. Built-in templates return current catalogue content, which cannot verify a broadcast's original message.
- Broadcast resume documents sender and IP pool repair for `422` responses and sending limits for `429` responses. The send-quota operation declares `503` when email limits cannot be read; retry the check before deciding whether sending is allowed.
- `client.SmsSenderRegistrations.Create`: document that a number sender can be priced too, by country and sender type, and that a reviewed registration's setup fee is charged when its paperwork is submitted, or on approval if it needs none, with the recurring charge starting on approval.

## 0.139.2

- The SMS suppression model's `last_asserted_at` now says that it also moves when your workspace adds an already-suppressed subscriber again.

## 0.139.1

- The SMS suppression model now says that a subscriber who opts out, opts back in and opts out again has two suppression records on file, not three.

## 0.139.0

- Compliance `subject_kind` gains `number_emergency` for emergency calling on a dedicated number.
- Mailbox create and update responses now include a `next` action recommending a sender `name` when it is unset. The sender name remains optional.
- Trunk deletion can return E21077 when an emergency number is attached. Clear that number in the dashboard before deleting the trunk.
- Number route updates, workspace default updates, and trunk updates or deletions can return E21084 when they would leave a live emergency number without a supported callback route. Configure the number to use a browser ring group or inbound-enabled SIP trunk. A number that follows the workspace default can use a supported default instead. If inbound calling is unavailable for the number, contact support.
- Voice leg responses include `sequence_paused`, `sequence_archived`, or `sequence_unpublished` in `rejection_reason` when an inbound sequence cannot accept calls.

## 0.138.0

- Add a method that connects a number your own Embedded Signup onboarded through your multi-partner solution with Bird into one of your workspaces: `Organization.Workspaces.WhatsappNumbers.Create` in Go, `organization.workspaces.whatsappNumbers.create` in TypeScript, `$bird->organization->workspaces->whatsappNumbers->create` in PHP, and `organization.workspaces.whatsapp_numbers.create` in Python. Only organizations with an active multi-partner solution can call it, with an organization credential: a master key, or a signed-in owner or organization admin. A workspace API key gets a 403.

## 0.137.0

- **Breaking:** `Mailbox` gains a response field for `last_message_at`, when the mailbox last sent or received a message, recorded from 26 August 2026, where an unset value on an older mailbox means no activity since that date; replace positional literals with keyed literals such as `Mailbox{LastMessageAt: nil}`.

## 0.136.0

- Add `suspended_at` to workspaces: when Bird suspended the workspace, or `null` while it is active.

## 0.135.1

- The number order `status` description now says that a carrier number's first recurring charge is taken on delivery while the order is `pending`, and that a delivered number that still cannot be charged is released no sooner than 72 hours after the order was placed: its order fails and its setup fee is refunded.
- Creating a number order now documents one exception to the non-refundable setup fee: it is refunded when the carrier delivers the number but it cannot be charged and is released, no sooner than 72 hours after the order was placed.
- An SMS message's `failed` or `undelivered` status is now documented as replaceable: a carrier report of another outcome that occurred later, such as a delivery, changes the status. The `sms.failed` and `sms.undelivered` events stay as sent, and that later outcome arrives as its own event, such as `sms.delivered`; keep the outcome with the latest `timestamp`.
- Creating an SMS sender registration (`POST /v1/sms/senders/{sender_id}/registrations`) now documents that a `409` can mean the contract's billing frequency changed just before the call, which still charges the setup fee without keeping a registration, and to contact support instead of retrying.

## 0.135.0

- **Breaking:** adding a custom label to a mailbox conversation (`client.Email.Threads.Update`) now fails with E17058 when the label is new to the workspace and the workspace already uses 100 distinct labels. Applying a label the workspace already has keeps working, so a caller that reaches the cap can reuse one of the workspace's custom labels: listing a mailbox's labels (`client.Email.Mailboxes.Labels`) returns them beside built-in labels such as `inbox` and `unread`, which label updates refuse, and getting a conversation (`client.Email.Threads.Get`) shows its current labels.
- **Breaking:** Custom mailbox labels now match in any casing. Adding, removing or filtering by “Urgent” acts on the workspace's “urgent” label, and responses return the workspace's spelling. Labels that differed only in casing become one label.
- Add `EmailRejectionReason` constants for the `rejection_reason` of an `email.rejected` event.
- **Breaking:** Label updates on mailbox conversations now refuse the reserved names assigned, open and closed. A conversation that already carries one of them keeps it and can still remove it.
- **Breaking:** Listing a mailbox's labels (`client.Email.Mailboxes.Labels`) now returns every custom label in the workspace, which all its mailboxes share, not only the labels in use in that mailbox. A label stays listed until it is deleted from the workspace, even when no conversation carries it. Don't read this list as the labels in use in the mailbox: to see which labels a conversation carries, read that conversation.
- **Breaking:** A mailbox conversation or message labelled before this release returns no custom labels, and custom label filters and search don't match it, until Bird converts its labels. Changing a custom label on a conversation converts that conversation at once, and Bird converts the rest after the release.
- Updating a mailbox conversation takes `labels.set`, which replaces all of its custom labels at once; an empty array removes them all. Send it without `add` or `remove`.
- WhatsApp number reads return `meta_preverified_id`, WhatsApp's own id for a number Bird pre-verified.
- Add `workspace_suspended` as a failure reason Bird reports when a workspace suspension stops a message or verification: email `rejection_reason`, email broadcast `failure_reason`, the SMS and WhatsApp message `last_error.code` (`error.code` on their events), and Verify attempt `reason`.

## 0.134.0

- Expose `overdial_suffix` on voice-leg responses.

## 0.133.0

- **Breaking:** automatic link previews in an Apple Messages `text` now skip page images over 6 megapixels, or 3 megapixels for a 16-bit PNG. Use smaller preview images on the linked page.
- Add a `layout` of `icon`, `square`, or `large` to Apple Messages rich link images, and `link_previews.layout` to `text` content for the links Bird sends as rich links. Only a `text` sent on its own can set `link_previews`, and a request that sets it beside `rich_link` or `interactive` is refused with `422`.
- When a page linked in an Apple Messages `text` has no `og:image`, its automatic preview now uses the page's largest icon before its other images, so it can show as a small icon instead of a large card. To keep the page's images first, set `link_previews.layout` to `large` on a `text` sent on its own. In the CLI, `bird amb send` takes it through `--body-file`.
- Sentence punctuation right after a link in an Apple Messages `text` is now dropped instead of arriving on its own after the link's card.
- An Apple Messages `text` that starts with a link and has more text after it now puts its subject on that text instead of the link's card, because Apple does not reliably show a subject on a card.
- Apple Messages rich link images now accept PNG, JPEG, GIF, and non-animated WebP files up to 5 MiB.
- An Apple Messages `text` sent beside a `rich_link` now shows the card where its URL first appears in the text, splitting the text around it, and later copies of that URL are dropped.
- Deleting an email template that an active (non-archived) Verify configuration pins as its custom email sender's body now fails with a resource-in-use conflict; switch that configuration or country sender to Bird's built-in email or another template in the dashboard's Verify settings, then delete.

## 0.132.1

- WhatsApp number documentation now distinguishes `available_without_review` from `approved` and explains the sending limit on virtual numbers.
- Display-name activity events now record `metadata.decision: available_without_review` when a deferred rename was accepted without review. Historical `approved` events can also mean acceptance without review.
- Check the current `display_name_status` through the profile endpoint (`GET /v1/whatsapp/numbers/{number_id}/profile`). Use `client.whatsapp.numbers.profile.get` in Node.js/Python, `client.Whatsapp.Numbers.Profile.Get` in Go, or `$client->whatsapp->numbers->profile->get` in PHP. You can also use the CLI command `bird whatsapp numbers profile get <number-id>` or the MCP tool `whatsapp_numbers_profile_get`.

## 0.132.0

- Add `from_name` to mailbox conversation messages and `participant_names` to conversations, carrying the display names senders gave alongside their addresses.
- Verification failure reason documentation now describes destination and session restrictions for `channel_restricted`.

## 0.131.0

- **Breaking:** A member who answers a ring-group call or a browser call to a user or ring group no longer has a leg or `voice_call.answered` webhook of their own. The answered leg names the member in `answered_by`. Read the caller's leg with `bird voice legs get <leg-id>`, the `voice_legs_get` MCP tool, the SDK's voice legs get operation, or `GET /v1/voice/legs/{leg-id}` from an integration such as n8n. Follow the caller's call events.

## 0.130.1

- The voice legs `to` filter documents that a `vsq_` ID matches a browser call to that workspace sequence, as a `usr_` or `vrg_` ID does for a user or ring group.

## 0.130.0

- Apple Messages for Business submissions now have `decided_by`: `automated_review` when the automated review rejected the submission, or `staff` when Bird staff recorded its outcome. It is null while the submission waits for a decision, and for outcomes recorded before automated reviews.
- Creating an Apple Messages for Business submission now queues an automated review of the evidence. The submission stays `submitted` while the review runs. The review can then set it to `rejected` with the changes needed in `status_reason`, which listing the account's submissions returns. Each submission spends one of the organization's daily automated reviews and one of the account's 10 daily reviews, and a submission over either limit is refused.
- When a workspace user answers a call Bird rang them for, `answered_by` on the caller's leg identifies them. Its `type` says who answered: `user`, whose `user_id` names the workspace user and `registration_id` the browser-phone registration they answered on. Other types may be added later. A member can still have a separate leg and its associated webhooks while the rowed ringing path is in use.

## 0.129.0

- Add `assets.uploads.handoff` to return a browser upload page for an existing session when direct transfer is blocked. A signed-in person with asset write access selects the original file and publishes it; read the saved result with `assets.uploads.get` using the original connection.
- WhatsApp sends gain a template `parameters` map to fill a template by name instead of `components`. A template language with parameter bindings can only be sent this way.
- WhatsApp template version reads now return `variables`, the inputs a template `parameters` send fills by name. Template languages now read and write `parameter_bindings`: set them to fill a placeholder from Liquid, omit them to keep the stored bindings, or send `null` to clear them. Message reads now return the `parameters` a template send carried.
- **Breaking:** Workspace rate limit responses add `limit_source`, `automatic_limit`, and `allocation_enabled`. When creating a `WorkspaceRateLimitList` in TypeScript, include these fields in every `data` item. Python applications validating previously saved responses must refresh those responses from the API because validation now rejects missing fields. Go applications using positional `WorkspaceRateLimit` literals must update the field list or use keyed literals. Allocation applies to organizations with several workspaces, or a workspace limit or allocation retained after deletion.

## 0.128.0

- Voice leg `rejection_reason` accepts values added later, so treat a value you don't recognize as a new reason. It gains `emergency_number_inactive`, `emergency_cap_exceeded` and `emergency_carrier_unavailable`.

## 0.127.0

- **Breaking:** Go broadcast template updates now take a nested model. Replace `Template: bird.Value[string](id)` with `Template: bird.Value(bird.BroadcastsParameterTemplate{ID: &id})`, and move language, parameters and parameter overrides into that model. An empty nested value sends `{"template":{}}`; a null template clears it and omission retains it. See the [broadcast template migration](https://github.com/messagebird/bird-sdk-go#broadcast-template-updates).
- **Breaking:** ContactPropertyCreateParams.FallbackValue, ContactPropertyUpdateParams.FallbackValue, RealtimePublishParams.Data, RealtimeBatchEventParams.Data and RealtimeMemberSendParams.Data change from any to Nullable[any]. Use `bird.Value[any](value)`, `bird.Null[any]()` or the zero value for value, null or omission. Null clears a contact fallback or delivers a null event payload.
- **Breaking:** VoiceVerifiedNumbersUpdateParams.Name now rejects unset locally; pass `bird.Null[string]()` or `bird.Value(label)`. VoiceRingGroupsUpdateParams.Name changes from *string to string, and VoiceTrunkMediaUpdate.Encryption from *VoiceTrunkMediaEncryption to VoiceTrunkMediaEncryption. Supply those required fields; the outer trunk media object remains optional.
- **Breaking:** nullable request fields now distinguish omission from explicit null; initialize required nullable fields with Value or Null to avoid a local error before sending or retrying, and follow the README migration table when upgrading pointer fields.
- Add broadcast `waiting_for_funds` and `paused` states, `funding_hold` details, and send-quota fields `can_start` and `on_insufficient_funds` ahead of server support. If `can_start` is absent from the send-quota response, use `allowed` for the current allowance and do not assume the broadcast can wait or resume.
- Go also exports `EmailBroadcastFundingHold`, `EmailBroadcastFundingHoldReason`, and `EmailBroadcastInsufficientFundsBehavior`, with constants for their enum values.
- **Breaking:** Encrypted Realtime publishes and batch events now omit data when the caller leaves it unset, instead of encrypting JSON null. Supply an explicit null payload to keep sending encrypted null: use `bird.Null[any]()` in Go, None in Python, `null` in Node, or `setData(null)` in PHP.
- `bird contact-properties update` and the public SDK contact-property update methods now preserve the stored fallback when `fallback_value` is omitted. Send explicit JSON null to clear the fallback; an empty update no longer erases the stored value.

## 0.126.0

- Add `live_default_language` to email templates and email template list entries: the live version's default language, the one a single send falls back to when the template's language settings allow. It is null until the template is first published, and a built-in template reports its `default_language`.
- Listing an audience's contacts with `q` now matches first and last name as well as email address and phone number.

## 0.125.0

- Testing a webhook now returns `kind`, whether the test sent an event or read a connector's platform, and `field`, the connector field the platform's answer shows is wrong, each when it applies; creating or updating a connector webhook returns `next` with the step to test it when the response includes the connector's `destination`.

## 0.124.0

- Add the `option.WithClientCertificate(certFile, keyFile)` client option to present a client certificate on every request. Without `option.WithBaseURL(url)`, it also sends requests to the region's mTLS endpoint.
- The effective price for a product now reports `included`, which is `true` while your plan includes the next unit of a unit-subscription product, such as a dedicated IP, at no charge.
- Correct the Apple Messages descriptions for `origin`, `last_message` and the invitation `conversation_id`, and the `remediation` of a `not_found_error` on a send, to reflect that accepting an invitation opens the conversation while the business is connected and the customer has not left the thread; an acceptance received while the business is disconnected, or after the customer left, opens none; it links an existing conversation at once, and otherwise `conversation_id` stays absent until their next message.
- The Test a webhook API, `bird webhooks test`, and the `webhooks_test` MCP tool send synthetic events with `test: true`. Only endpoints with a configured filter include `data`, containing the filter’s equality values rather than a full event payload.

## 0.123.0

- Numbers get and list responses now expose `ownership.registration_due_at` (the deadline for completing ownership details) and `ownership.unavailable_at` (when the number became unavailable).
- `WhatsAppNumberErrorCode` gains `billing_close`, for a connection WhatsApp refused while its monthly billing close ran. It previously reported `invalid_request`.
- Add `whatsapp_manager_url` to the WhatsApp template language read (`bird whatsapp templates versions languages get`, the `whatsapp_templates_versions_languages_get` MCP tool), a link that opens the language in Meta's WhatsApp Manager for people with access to the business portfolio. It is null until WhatsApp holds the language, which can take a minute after submitting, null again once WhatsApp has deleted it, and always null for a built-in template's language.

## 0.122.0

- Add optional Cc and Bcc recipients to mailbox replies; copied recipients are added to the derived reply recipients.
- **Breaking:** mailbox message `recipients` omits Bcc outcomes on all reads, including previously sent messages; use aggregate `status`, which still counts Bcc failures, rather than deriving it from the visible list.
- **Breaking:** Required mailbox thread response fields are Go values rather than optional pointers; access required fields directly.
- **Breaking:** Thread responses and updates now use `folder` and `read`; `labels` contains custom labels only. Replace system-label updates with `folder` and `read`, and filter threads with `folder`, `read_state`, and custom `labels`. To move a trashed thread to another folder, restore it first with your SDK’s thread restore method, `bird email threads restore`, or the `email_threads_restore` MCP tool. `name` is the outgoing sender name; `display_name` is the team-facing label and defaults to `name`.

## 0.121.0

- Add media-library upload-session methods to create, inspect, refresh, complete and cancel an upload. Creation returns session metadata and an optional temporary upload instruction. A successful prepare returns a pending session with a required upload instruction. Your application transfers the original file bytes with HTTPS before completing the session; these methods do not transfer the file themselves. Retries recover the same intent and saved result.
- **Breaking:** the WhatsApp statistics category, on breakdown rows and on the `category` filter of summary, daily and hourly statistics, is now `WhatsAppStatsMessageCategory` instead of `WhatsAppTemplateCategory`. Convert an existing value with `bird.WhatsAppStatsMessageCategory(c)`. The new type adds `service`, for free-form messages, which the breakdown now returns as its own row.

## 0.120.0

- **Breaking:** `EmailMessage` and `EmailRecipient` gain response fields; replace positional literals with keyed literals such as `EmailMessage{SubjectRecipientId: nil}` and `EmailRecipient{Subject: nil, CopyOfRecipientId: nil}`.
- Add `Email.Content` and `Email.Recipients` to read stored content and delivery status.
- **Breaking:** published-template sends reject `null` for a required caller parameter. Supply its value in `template.parameters`; an empty string remains valid for a text parameter.

## 0.119.1

- SMS message `text` and reply context `in_reply_to_message.text` documentation describe the retained body and masked authentication codes.
- The voice ring groups resource, and a `ring_group` route on a voice number or the workspace voice settings, no longer require preview access to inbound browser calling, so these calls no longer return `404` for an organization outside the preview.

## 0.119.0

- Add `message_send_ttl_seconds` to a WhatsApp template language, to set how long WhatsApp retries an undelivered message.
- Voice gains a ring groups resource that lists, reads, creates, renames and deletes ring groups, and lists, adds and removes their members. Voice number and workspace settings updates accept a `ring_group` route. Ring groups require preview access to inbound browser calling until it is generally available; without it these calls return `404`.
- Voice number, workspace settings, and inbound call leg reads now include typed `ring_group` routes with `ring_group_id`.
- Apple Messages field descriptions now say that a customer's choice comes back under `interactive_reply` and that picker and bubble images are listed in `interactive.images`, or in `interactive_reply.images` on a reply.

## 0.118.0

- Creating a verification accepts `options.android_app_hash`, the 11-character app hash from Google's SMS Retriever API, so an Android app can read the SMS passcode itself. Each SMS passcode is then a short message ending with the hash, and names no website even when `options.autofill_origin` is set. Email passcodes don't change.

## 0.117.0

- `WorkspaceQuota` gains `type`, a `QuotaType`: integer for a count or amount, or boolean for a feature switch whose limit is 1 (on) or 0 (off).
- **Breaking:** `unit` on `WorkspaceQuota` is now a pointer to `QuotaUnit` reporting what the limit is measured in (count, bytes, days or microunits), and nil for a boolean quota. The display text it used to carry moves to the new `label` field, so read `label` where you showed `unit`.
- When your workspace presents an mTLS client certificate, webhook test results now report whether the endpoint accepted it: `presented`, `not_requested` or `rejected`. The result is absent when no certificate is presented or the test fails before the endpoint answers.

## 0.116.0

- Apple Messages send parameters gain SkipTyping. Set it after you send `typing_start` for the conversation, and Bird sends the first part without its own typing indicator and one-second pause. When Bird splits a message into parts, such as text around a link, later parts keep their indicator.
- Add `Email.Mailboxes.ForwardingAddress.Create` in Go, `email.mailboxes.forwardingAddress.create` in TypeScript, `email.mailboxes.forwarding_address.create` in Python and `email->mailboxes->forwardingAddress->create` in PHP to set up a stable forwarding address for an existing own-domain mailbox. To create an address, the domain must be verified in the current workspace and must not receive mail through another workspace. Configure forwarding at your email provider after creating the address.
- `Sms.Send` and `Sms.SendBatch` now set `messaging_profile_id`, `to_country_code`, `validity_period`, `cost_center`, `reference`, `binary` and the `ignore_suppression` and `callback_url` options, through the SmsSendParams fields MessagingProfileID, ToCountryCode, ValidityPeriod, CostCenter, Reference, Binary, IgnoreSuppression and CallbackURL. Leave CallbackURL unset to use the messaging profile's URL, set it with `bird.Value("https://…")`, or set it with `bird.Null[string]()` to send the message's events to your webhook subscriptions.

## 0.115.0

- Creating a verification accepts `options.autofill_origin`, the website the passcode is entered on, so the SMS ends with an `@host #code` line browsers can autofill and the email carries an OTP-Token header. For a code entered in a cross-origin iframe, also set `options.autofill_top_level_origin` to the embedding page, which must differ from `autofill_origin`; such verifications send no email header.

## 0.114.0

- Read the binding policy, organization or workspace scope, limit and window of a rate-limit refusal from `error.rate_limit` in CLI errors and from the rate-limit details on each SDK's API error in Go, TypeScript, Python and PHP.
- Add `Workspace.RateLimits.List` in Go, `workspace.rateLimits.list` in TypeScript, `workspace.rate_limits.list` in Python and `workspace->rateLimits->list` in PHP to read workspace limits, shared organization limits and observed remaining capacity. Workspace limits matter with several workspaces, or one that kept a limit after a deletion.
- WhatsApp message inputs use shorter field descriptions while retaining sending requirements and field guidance.

## 0.113.0

- **Breaking:** Apple Messages sends, message reads and template languages carry `text`, `rich_link` and `interactive` instead of `content`, and a customer's answer to an interactive message reads as `interactive_reply`; move `content` to the matching key without its `type`, put `body`, `subject` and `attachments` under `text`, and lift an interactive message's interactive_data.data fields directly under `interactive`, with custom app fields under `interactive.imessage_app`.
- SMS statistics gain a breakdown by cost center, and the summary, daily and hourly statistics accept a `cost_center` filter (`--cost-center` on the CLI). Messages sent without a cost center are not counted in the breakdown.

## 0.112.0

- Apple Messages time picker events gain `timezone`, an IANA time zone you set instead of `timezone_offset`. Apple Messages template variables can now be `location`, the same object a WhatsApp location header takes, and the new `timezone` type, which fill a time picker's place and time zone when a template is sent. Template content can carry a time picker `location.coordinates` placeholder that a `location` variable fills.

## 0.111.0

- Apple Messages for Business sends accept `reference`, your own identifier for the message such as an order number. Message reads and webhooks return it, and listing messages filters on it with an exact `reference` match.
- Export the `BillingWallet` model, the type of each wallet in a `BillingWalletList`, so a wallet returned by the billing wallets list can be typed without importing the generated wire layer.
- SMS, email and WhatsApp sends accept `reference`, your own identifier for the message such as an order number, and the SMS, email and WhatsApp message lists filter on it by exact match. Messages and their webhook events return it when the send set one.
- Add organization workspace create, list, get, update, and delete methods, for organizations with several workspaces. They need organization workspace access, which an organization master key or an authorized CLI or MCP access token carries; a workspace API key is refused.
- SMS API: sends accept `to_country_code`, `cost_center`, `validity_period`, `binary`, `options.callback_url` and `options.ignore_suppression`, and `messaging_profile_id` names a messaging profile whose sender and defaults the send takes, for every organization. Message reads report the applied `cost_center`, `validity_period` and `options.callback_url`. The typed SDK send helpers do not set the new fields yet.
- SMS API: `options.ignore_suppression` now lets authentication and transactional sends reach suppressed recipients, including after STOP, once Bird enables it for the workspace; communication preferences the recipient revoked still apply. Marketing and service sends, and sends from workspaces without it, return `422`. Message reads report the effective flag; the typed SDK send helpers do not set it yet.
- The `sms.received` event no longer includes `tags`, `metadata`, `requested_language`, `resolved_language`, `template_id`, `template_version_id`, `template_content_hash` or `cost_center`, which were always null or absent on a received message.
- The `sms.sent`, `sms.delivered`, `sms.undelivered`, `sms.failed`, `sms.rejected` and `sms.expired` events now include `segments`, and the four failure events also include `carrier` and `mcc_mnc` when the carrier reports them.
- The shared template variable `type` open enum gains `location`, and its key and system-slot descriptions now cover WhatsApp templates.
- Voice legs gain an optional `media` object whose `encryption` says whether the audio between Bird and your side of the leg was encrypted: none, sdes for SRTP on a SIP trunk, or dtls for a call placed from a browser. It is absent where Bird did not record it, including on legs recorded before this release.
- SIP trunks gain a `media` object whose `encryption` sets whether audio between your equipment and Bird is encrypted with SDES-SRTP over TLS: `off` turns off Bird's encryption and relays an SRTP offer unchanged (calls from a web browser are encrypted with DTLS-SRTP whatever the setting), `preferred` encrypts calls whose equipment and gateway support it, and `required` refuses unencrypted calls. Set it when you create or update a trunk. New trunks start `preferred`, and trunks created before this release keep `off` until you change it.
- **Breaking:** the webhooks `attempts` method now pages with cursors like the other lists, so it returns an iterable of attempts that follows `next_cursor` instead of one response with a `data` array; iterate the result rather than reading `data`, and paging no longer skips attempts that share a millisecond.
- Getting or listing WhatsApp Business Accounts now returns `next` on each account: a banned account carries a step linking the account restrictions and appeals guide, which names `ban.appeal_url`, and a re-read; an account with no `ban` carries an empty list.
- The `whatsapp.received` event no longer includes `tags` or `metadata`, which were always null on a received message.
- **Breaking:** positional `WorkspaceQuota` struct literals must account for the added allocation fields. Use keyed fields when constructing a workspace quota value.
- A webhook attempt's `failure_reason` now also names TLS failures, for example a receiver certificate that could not be verified.
- Listing WhatsApp numbers by phone number now matches a number given without its leading `+`, or with `00` in its place.

## 0.110.0

- Add `default_ip_pool_id` to sending domains to configure a default sending pool per workspace; set it to null to clear the default.
- Address mailboxes by email address in mailbox commands and thread filters.
- Message reads and webhooks now include `attachment_id` for stored Apple Messages for Business attachments, so you can reference a file by ID.
- Apple Messages for Business sends can reuse a received, sent or uploaded attachment by `attachment_id` instead of `source_url`, from the same business account it belongs to.
- **Breaking:** Apple Messages time slot `start_at` values in the Go SDK now use strings instead of date-time objects. Pass an ISO 8601 date-time string with a UTC offset and zero seconds; template slots may contain one placeholder such as `{{ slot_1 }}`.
- Apple Messages template variables now report `url`, `image` and `timestamp` types, and templates expose `customize_before_use`. When it is `true`, sending that built-in template returns `422`; duplicate it into your workspace in the dashboard and customize the copy before sending.
- Add a `bid_multiplier` on the WhatsApp template send and `optimization_spec` on a WhatsApp template language, to set and scale a marketing template's maximum price.
- Add the preview `in_reply_to_message` field to received SMS messages and the `sms.received` event, naming the outbound message a reply was paired with through its messaging profile's outbound matching.
- Listing SMS messages gains a `country` filter: an ISO 3166-1 alpha-2 code that keeps messages sent to that destination country, or received on a Bird number in it.
- SMS messages and SMS webhook events now include `messaging_profile_id`, the messaging profile the message was sent or received under, when one applied.
- SMS message reads and outbound `sms.*` webhook events now include `country_code`, the recipient's country, on outbound messages when the country is known.
- Received SMS messages and the `sms.received` event now include `country_code` when the country is known: the country of the sender's number, or of your receiving number when the sender is a short code or alphanumeric sender.
- Add nullable `permanent` to SMS failure detail; its value is currently `null`. Preview binary sends use `BINARY` in `segments.encoding`. SMS messages expose preview `cost_center`, `binary` and recorded `options.ignore_delivery_window`, `options.ignore_suppression` and `options.callback_url`; SMS events expose `cost_center` when provided. The suppression and callback options are recorded only: opt-outs still apply and status events still use webhook subscriptions.
- Asset field documentation now clarifies that updating `alt_text` does not change descriptions already copied into saved content.

## 0.109.0

- A WhatsApp number that failed with `credit_currency_mismatch` now carries a `next` step to fix the account's currency in Meta Business Suite, linking the troubleshooting section, and the error code's description says to remove the payment method and change the currency first.

## 0.108.0

- Add `answers_editable` and `resubmission_allowed` to compliance requirements. `answers_editable` is true while you may change any answer on a number, business identity or SMS sender registration that is not yet approved, including answers already accepted, and on a closed submission whose `resubmission_allowed` is true; `resubmission_allowed` is true when Bird closed the submission but accepts corrected details.
- **Breaking:** a WhatsApp carousel whose cards carry different buttons is now refused with the error name `WhatsAppInteractiveCardsButtonsMismatch`; the code stays `E15059`, so code that matched the old name should match the code instead.
- Add the WhatsApp conversation methods under `whatsapp.conversations`: `list`, `get`, `update`, `listEvents`, `listMessages` and `getMessage`. Find the conversations that need an answer, read a thread and its history, then assign, label and resolve it. Reply with `whatsapp.send`. Taking control from the Meta Business Agent stays in the dashboard inbox.
- A pre-verified WhatsApp number awaiting signup can now show `verified_until`, when WhatsApp is expected to release the number if signup is not finished by then. It is absent for a number pre-verified before this was recorded.
- Listing WhatsApp numbers gains an `include_total` flag for a total count, covering both your connected numbers and platform-managed ones.
- Add `Client.Whatsapp.Templates` methods to create, update, duplicate and delete WhatsApp templates, open or discard a draft, write, remove or undo its languages, and submit it for review.
- Add `pause` to a WhatsApp template language, WhatsApp's record of why it paused or disabled the language, with `started_at`, `reason` and `description`. It is present only on the version in service, and only until the language can send again. The new `WhatsAppTemplatePauseReason` open enum lists the known `reason` values.
- The WhatsApp message media docs now say the media expires with its message, 30 days after it arrives, and the download returns `404` from then on. A `410` means only the file expired while the message is still readable.

## 0.107.0

- Add `filename` to a WhatsApp template's `document` header parameter, naming the file the recipient sees.
- The `applies_to` description on SMS suppressions now says responses always use `all`, and that a STOP exemption Bird agrees for your workspace lets authentication messages through.

## 0.106.0

- Add scheduled mailbox compose and replies, with optional cancellation on inbound reply. Their usual message acknowledgement links to the separate scheduled send through `scheduled_message_id`. Mailbox scheduled sends have list, get and cancel operations in all four SDKs. Attachments on scheduled sends are not supported yet.

## 0.105.0

- Read which quota refused a resource change, and whether the organization or workspace limit bound it, from `APIError.Quota` in Go, `BirdAPIError.quota` in TypeScript, `APIStatusError.quota` in Python and `ApiException::$quota` in PHP. CLI and MCP error responses include the same optional `quota` object with `quota_key` and `scope`.
- Add `Workspace.Quotas.List` in Go, `workspace.quotas.list` in TypeScript, `workspace.quotas.list` in Python and `workspace->quotas->list` in PHP to read the resource and value quotas that apply to the current workspace: the shared organization limit, any workspace limit and its own usage. Organization usage and shared remaining capacity are withheld.

## 0.104.1

- Switching Inbox Insights on for a sending domain, by hand or for the main sending domain, now answers `412` with error code `E27009` when the measurement provider declines to measure that domain; retrying returns the same answer, so contact support with the domain name.

## 0.104.0

- Add methods to upload a registration attachment, download an uploaded attachment, and download a blank registration form. A download returns the file's bytes with its content type and filename.
- Go, TypeScript and Python export `ComplianceAttachment` for the uploaded document metadata. Existing `Attachment` exports remain compatible; Python's `Attachment` continues to describe an email-send input. PHP retains the namespaced `MessageBird\Wire\Model\Attachment` response.
- Python and PHP retry HTTP 408 responses within the configured retry budget, preserving the upload body and idempotency key.
- Add methods to read what a country requires before it approves a registration, file a submission and replace its rejected answers, list and delete registration attachments, and list and read compliance identities.
- Complete the existing registration workflow with identity create, rename and delete, identity review results, SMS sender discovery and creation, and country registration prerequisites. Add organization price and wallet reads through delegated user OAuth with `org:billing:read` and an explicit region or base URL; workspace and master API keys retain their existing authorization boundary.
- The Python package exports these resources' models and parameter types from `bird`.
- Listing eSIMs gains a `renewal` filter (`active`, `pending`, `needs_attention` or `none`), and each listed eSIM carries a `renewal` field naming its recurring subscription that has not ended and that subscription's status, or null when it has none.
- Creating a number order accepts the number's ownership paperwork in `compliance`, filed for review alongside the purchase. It uses the order's existing `numbers:write` authorization.
- **Breaking:** the WhatsApp template language status `outcome_unknown` is removed, and a language whose submission Bird is still confirming with WhatsApp now reads `pending` without an `error`; compare against `pending` instead.
- Document that `carrier` and `mcc_mnc` on the `verify.attempt.delivered` event are always null for voice.

## 0.103.0

- Add a `pricing` object to an available number, with `setup_price`, `recurring_price`, `recurring_period` and `intervals_per_charge`, and a nullable `pricing` object to a number (`null` for a shared number or one without a live subscription when the price read succeeds; when it fails, a dedicated number carries `pricing` with `error` set), with `recurring_price`, `recurring_period`, `intervals_per_charge` and `error`, carrying the price for your organization and how many periods one charge bills.
- Reading these prices needs only the `numbers` scope. When a number carries `pricing.error`, retry the number GET with backoff; do not repeat a completed change to refresh its price.
- Sending an Apple Messages for Business typing indicator now fails with a `422` instead of a `503` when Apple refuses it for that customer. `AMBRecipientUnreachable` (`E28063`) means none of the customer's devices can receive it right now, and `AMBConversationClosed`, already returned when the conversation is closed, is now also returned when Apple reports that the customer left it. Neither is retryable; a `503` still means the service is temporarily unavailable.

## 0.102.0

- **Breaking:** updating a webhook takes a connector endpoint's changes under `destination.connector`, as on create: top-level `credentials` and `config` are not accepted; put `credentials` there and use `config` to change nonsecret fields such as a Claude agent's vault ID, with `null` clearing an optional one. A connector destination now returns its `config`.
- The email stats query description is shorter and keeps the same filter, grouping and pagination rules.

## 0.101.0

- Add broadcast `validate`, `preview` and `test` methods and template parameter discovery. Broadcast previews return the resolved `preheader`.
- Add template `parameters` and per-language `parameter_overrides` to the broadcast create and update request types.
- Add public broadcast template parameters with per-language overrides, template parameter discovery, validation, preview, and organization-member test-send methods.

## 0.100.0

- Apple Messages content URL fields (attachment and image `source_url`, `app_icon_source_url`, the rich-link `url`, image and video URLs, and `rich_link_construct.url`) no longer declare a `uri` format, so stored templates can fill them with `{{ }}` placeholders. The URL that is sent must still be HTTPS: an inline value, or the value a template renders, that is not HTTPS is refused with `AMBEndpointNotHTTPS`.

## 0.99.0

- **Breaking:** Apple Messages native rich link content gains a `rich_link_construct` option that asks Apple to build the link preview when the message is sent, instead of a prior construct-payload call; a strict `oneOf` reader of rich link content needs to handle this third shape alongside `rich_link_data` and `rich_link_data_ref`.
- Apple Messages templates: read templates, versions and languages; send a message from a template.
- Go SDK: sending a template with `AmbSendParams.Parameters` set to an empty, non-nil map now includes `"parameters": {}` in the request instead of dropping it.
- Add `assets`, `assets.folders`, and `assets.references` methods to browse and organize media-library files and inspect permitted usage.

## 0.98.0

- Add `reply_message_id` and `replied_at` to Apple Messages for Business messages, naming the latest customer reply to an outbound message once Bird matches it.

## 0.97.0

- Read exact audience membership counts and daily observations, including evaluation times and explicit gaps for missing observations.
- The broadcast send-quota response can now return `resets_at`, `limit_reason`, and `broadcasts`. These fields show when the reported email limit resets, what sets the monthly email limit, and how many broadcasts remain before the broadcast count resets. The three response fields are optional. `resets_at` appears when an email limit restricts the send and its reset time is known. `limit_reason` appears when the monthly email limit restricts the send and you have `org:billing` read access. `broadcasts` appears for a draft when the organization has a broadcast count limit.
- **Breaking:** `Broadcasts.SendQuota` now takes a `BroadcastsSendQuotaParams` argument before the request options. Pass `bird.BroadcastsSendQuotaParams{}` to check a send now. Set `SendAt` to check the email send allowance at a scheduled send time.
- Add `one_time.funding` and `recurrence.quote.funding` to eSIM checkout options with tax, total and wallet coverage. Each includes `shortfall` for callers with organization billing read access, or `null` otherwise.
- Domain responses now include `receiving.state` and `receiving.managed_elsewhere` so callers can show turn-off progress and identify when receiving is managed from another workspace. After disabling receiving, poll the domain until `capabilities.inbound.status` is `not_configured` before retrying domain or workspace deletion. Receiving without a recorded workspace retains its existing recovery behavior.
- Mailbox responses gain `forwarding_address`. Creating a mailbox on a verified domain that is not set up for receiving now succeeds, and mail you forward to its `forwarding_address` arrives in the mailbox.
- Voice destinations now carry `daily_spend_limit`: the daily spend limit set for calls to that country and today's usage toward it. Each destination in an update can set its limit by giving `daily_spend_limit.limit` an amount in the wallet currency, or remove it by setting `daily_spend_limit.limit` to null; `enabled` may be omitted to change only the limit.
- **Breaking:** `DestinationSetting.Enabled` is now a `*bool`, so a voice destination entry can change only its `DailySpendLimit` and leave enablement alone; write `Enabled: bird.Bool(true)` where you wrote `Enabled: true`.
- Add `origin` to WhatsApp messages, typed `WhatsAppMessageOrigin`, set when the Meta Business Agent or the WhatsApp Business app sent the message rather than Bird.
- Add `is_on_business_app` to WhatsApp numbers, true when the number is also in use on the WhatsApp Business app. It is absent until WhatsApp has reported it, and always absent on a number Bird operates for you.
- Clarify `content.body` introductions for inline Apple Messages quick replies, including activation and retry limits and the `interactive_data_ref` exclusion. Document the 512-character bubble limit when omitted picker bubbles inherit `interactive_data.data.event.title`.
- Clarify that Apple Messages list reply sections can include unselected options.
- `EsimSettingsService.Update` now documents opt-in automatic install-link delivery for new eSIM purchases and the required `esim_credentials:write` permission. Automatic delivery defaults to off, uses the linked contact's email, and uses SMS only when no email is present. Setting `credential_delivery_enabled` to `false` now stops only automatic delivery; it no longer blocks authorized manual install-link sends.
- Document receiver ownership for `bird email domains update`, `bird email domains delete` and `bird organization workspaces delete`, and MCP tools `email_domains_update`, `email_domains_delete` and `organization_workspaces_delete`. When receiving has an assigned workspace, a sibling receiving-disable request returns 403; deleting the receiving assignment or workspace returns 409 while its claim remains. Disable receiving from its assigned workspace and poll the domain until `capabilities.inbound.status` is `not_configured` before retrying deletion. The same behavior applies to `PATCH /v1/email/domains/{domain_id}`, `DELETE /v1/email/domains/{domain_id}` and `DELETE /v1/organization/workspaces/{workspace_id}`.
- Competitive Insights and Inbox Insights guidance now uses workspace permissions without requiring organization preview enrollment, including seed-test registration.

## 0.96.0

- Add `awaiting_funds` to eSIM orders so an insufficient wallet balance remains visible when the required amount is unavailable.
- A contact create, update, or batch request with a bad contact property value now lists the property in the error's `details` as `data.<key>`, with a short reason. A failed batch entry's `error` gains the same `param` and `details`.

## 0.95.1

- Contact create, update, and batch requests accept an archived contact property in `data`. The value must match the property's type. Archived properties disappear from pickers, and a new template version that uses one cannot be published. Published templates keep sending. Unarchive the property to restore it with its values.

## 0.95.0

- Add `daily_spend_limit` to the voice settings: read today's limit, what has been used toward it and when it resets, and set or clear the workspace's own limit through `daily_spend_limit.workspace_limit`.

## 0.94.0

- Add Inbox Insights seed configuration, registration and history with existing `inbox_insights` permissions and organization preview access. Registration consumes shared allowance and returns addresses for a separately authorized send; uncertain outcomes require support before starting another test.

## 0.93.1

- Marshaling a `Number` now writes `released_at` as `null` while the number is still allocated, matching what the API returns.

## 0.93.0

- Add methods to browse eSIM zones and offers, create and cancel orders, create installation links, and update, suspend, resume, or release eSIMs.
- Add `display_label` to broadcast reads, with template labels available under `email_management` read access. Broadcast list `q` also matches the executed subject with `email_management` read access and treats percent signs, underscores, and backslashes as literals.
- Add `broadcast_id` filtering to the email message list.
- Add the `recurring_only` filter to eSIM compatible-offer listing to return only plans with recurring service configured.
- Add `numbers.cancel`, which stops a dedicated number renewing and releases it when its paid period ends, and `releases_at` on a number.
- **Breaking:** `numbers.release` in earlier versions now cancels the number at the end of its paid period instead of releasing it at once; upgrade to keep `numbers.release` immediate.
- Add `voice.settings.get` and `voice.settings.update` for the workspace default inbound route, which every voice number without a route of its own follows. A voice number's `inbound_configuration.route` is now null when it follows that default, and setting it to null returns the number to the default.
- **Breaking:** `whatsapp.agents.notifications.create`, `list` and `get` no longer take the WhatsApp number's `wan_` id; pass the business number as `from` in E.164 on `create`, and filter `list` by `from` to read one number's notifications. A notification's `to` is now a plain string rather than an address object, and the new `from` is a string too.
- Clarify eSIM order outcomes, installation, balances, and renewal behavior in API documentation and command help.

## 0.92.1

- The `status_reason` field on Apple Messages business accounts and submissions is now documented as possibly containing basic Markdown.

## 0.92.0

- `Mailbox` and the created webhook endpoint gain `next`: creating a mailbox now suggests subscribing to the mail it receives with a webhook for `email_mailbox.message_received`.

## 0.91.0

- `AvailableNumber` now reports `ownership_address_scope`, where the carrier requires the business address on a number's ownership registration to be.
- Limit webhook deliveries to one mailbox with `filter.mailbox_id`, including retries and replay. Scoped endpoints can subscribe only to `email_mailbox.*` events. Create, inspect, replace or clear the scope through the webhook operations.
- Voice legs gain an optional `sip_call_id`, the SIP Call-ID of the leg's signalling, for matching a leg against a carrier's records or your own PBX logs. It is absent on some legs recorded before this release.
- Recognize bm_ organization master keys when inferring the API region. Generated operations expose tenant context headers consistently for organization-bound integrations. Workspace invitation responses identify a machine inviter by its API key ID.

## 0.90.0

- **Breaking:** available-number search naming a `number_type` now refuses `ending_before` and returns neither `prev_cursor` nor `refresh_cursor` in markets where the suppliers on sale are ranked into more than one priority tier, so page those searches forward with `starting_after` only.

## 0.89.0

- Add `blocked_by_fraud_protection` as an SMS failure reason for messages blocked by fraud protection due to suspected SMS pumping.
- `AmbConversationsUpdateParams` gains `Queue` and `RoutingChange`, a decision naming the pending change's message ID, so `AmbConversationsService.Update` can move a conversation to another queue or adopt the new group and intent its customer's latest message named, and a decision on a change that a newer message replaced fails with `409`. `AMBConversation` gains `RoutingChange` while that newer routing waits to be applied or dismissed.
- Send the messages you receive to an AI agent, starting with Claude Managed Agents and Grok Bot: `webhooks create` takes a connector `destination` (`destination.connector` with its `connector_id`, `config` and write-only `credentials`; in the CLI `--connector` and `--field`, in MCP `connector_id`, `config` and `credentials`) and builds the endpoint's URL for it, so `url` is now optional; in Go, `WebhooksCreateParams` gains `Destination` and an empty `URL` is left out, and in Python `webhooks.create` takes `destination`. `bird webhooks create --help` and the MCP tool list each connector with its fields and setup steps. `webhooks update` rotates connector credentials one key at a time, `webhooks list` filters by `url`, and delivery attempts report a `failure_reason`. A `webhooks.setup` procedure guides an agent from a receiver to a verified delivery.

## 0.88.0

- Add the WhatsApp Business Agent notification methods under `whatsapp.agents.notifications`: tell the agent on one of your numbers that something happened in your systems for one contact, such as an order shipping, and read back what came of it. The agent decides whether and how to tell the contact. A notification answers `accepted` and later settles to `success`, `skipped` with the agent's reason, or `failed` with what went wrong. The agent itself is still onboarded in the dashboard.
- Clarify in `NumbersListParams.Search` documentation that phone formatting is ignored when matching numbers and punctuation is preserved when matching names and references.

## 0.87.0

- Add names and customer references to allocated numbers, with updates and search. Set an optional reference when buying a number, including orders that complete later.

## 0.86.0

- `AmbRoutingRulesUpdateParams` gains `BusinessAccountID`, `MatchKind`, `MatchIntentID` and `MatchGroupID`, so `AmbRoutingRulesService.Update` can move a rule to another business or replace what it matches.
- **Breaking:** a template variable definition now carries `system`, and an email template's `variables` lists the slots Bird fills in for each recipient as well as the parameters a send supplies. Code that sends a value for every entry of an email template's `variables` needs to send only the entries where `system` is false; naming a `system` entry in a send is rejected. SMS and WhatsApp templates omit `system`, which reads as false.
- **Breaking:** `CreateVoiceCallSequenceRequest.Id` and `VoiceCallSequence.Id` are now `*string`, so wrap a saved sequence ID in `bird.Ptr` when creating a call and check the ID for `nil` when reading an accepted one.
- Creating a voice call accepts `sequence.definition` in place of `sequence.id`, running a sequence definition once without saving it, in the SDKs, `bird voice calls create` and the `voice_calls_create` MCP tool. The accepted call's `sequence.id` is `null` for such a call, so code reading it must handle a missing ID.
- Python also exposes the referenced open-map node model while retaining map annotations on definition fields.

## 0.85.1

- `AmbRoutingRulesService.List` documentation now states that routing rules run again when a customer writes to a resolved Apple Messages for Business conversation.

## 0.85.0

- Add `monthly_active_contacts` to Apple Messages statistics summaries.
- Add intent and group filters when listing Apple Messages for Business conversations.
- **Breaking:** contact batch requests use `ContactBatchEntry` for each contact. Replace `ContactCreateRequest` entries with `ContactBatchEntry` entries, and set an entry's email with `bird.Ptr`.
- A watched brand's campaign list now computes `captured` and `promo_rate` from the newest 100 panel rows per tracked domain instead of 300. Cursors issued before this release fail with HTTP 422 and error code `E01012` (`InvalidCursor`); restart the list without `starting_after` or `ending_before` to get fresh ones.
- Detect configured public model identifiers for matched Claude Code and Gemini callers.
- Reject false caller markers and retain attribution provenance.
- Send bounded configured-model identifiers and caller evidence, with a client enrichment opt-out.

## 0.84.0

- Voice verified numbers can now be registered, renamed and deleted: the SDKs gain `verifiedNumbers.create`, `update` and `delete` (`VerifiedNumbers` in Go, `verified_numbers` in Python), the CLI gains `bird voice verified-numbers create`, `update` and `delete`, and the MCP server gains `voice_verified_numbers_create`, `_update` and `_delete`. Registering a number places a verification call to it.

## 0.83.0

- Clarify that broadcast aggregate statistics remain available after message activity details expire, with approximate counts and latency percentiles and reported refresh freshness.
- Broadcast statistics accept `timezone` for customer-local date windows, with UTC as the default.

## 0.82.0

- Email template reads and saved-draft previews expose `editor_url` for opening the browser editor.

## 0.81.0

- **Breaking:** Apple Messages for Business conversations now use nested `recipient`, `routing` and `last_message` objects and expose `unread_count` as their only message counter. Update response readers and replace the boolean `read` flag with a date-time cutoff to acknowledge received inbound messages through their `created_at`. Timestamp ties are included together; later arrivals remain unread. Absent ordinary response fields use explicit nulls. Both Apple and WhatsApp conversations support `inbox_status` to resolve and reopen inbox work while preserving the conversation and its sending rules.
- Apple conversation lists now support `assigned_to=me` and repeated `label` filters (all must match). The Go SDK label option is now a slice. Both channels share assignment, labels validation, and workspace read behavior; WhatsApp provider receipts no longer clear inbox unread counts.
- Email stats field documentation now explains whole-period distinct counts and the measurement scope of email insights.
- Email statistics examples show a complete response page. MCP discovery includes workflow guidance, nested filter descriptions, and improved matching for analytics and combined-filter requests.

## 0.80.0

- **Breaking:** voice caller-ID resources now use `verified_numbers`, `/v1/voice/verified-numbers`, and `vvn_` IDs; update SDK accessors to `VerifiedNumbers` in Go, `verifiedNumbers` in TypeScript and PHP, or `verified_numbers` in Python, CLI commands to `bird voice verified-numbers`, and MCP tools to `voice_verified_numbers_*`.

## 0.79.0

- Add a `replay` method to the webhooks resource that queues redelivery of an endpoint's failed deliveries, optionally bounded by `since` and `until`.

## 0.78.0

- Add the `amb` channel with reply, business-account, suppression, and statistics methods, invitation consent, and webhook types. Business accounts use `name` and `business_account_id`; suppressions use `address` and `address_type`.
- Add `search`, `provider`, and `route` fields to voice-number list methods to filter by number or name, number source, and incoming call routing.
- `client.Amb.Send` documentation and the Apple Messages quickstart now allow configured businesses in any onboarding status.
- DNS record `purpose` documentation now identifies `dmarc` as required for sending.
- Email template create and update methods now accept an empty subject for drafts. Publishing still requires a subject in every language.
- Email template preview guidance now explains that empty unsubscribe links are not live, supplied `bird.unsubscribe_url` values render as given, and marketing sends add unsubscribe content at send time.
- Caller-ID verification methods now accept an omitted `code` to retry activation after ownership proof is saved but organization eligibility holds activation.

## 0.77.2

- Email send requests support `template` with `scheduled_at`. The request pins the published version, language and parameter values, and a template deleted before the due time rejects the message with `generation_failure`.

## 0.77.1

- Creating an eSIM subscriber now requires Contacts read permission and explicitly explains that its link cannot yet be removed. Contact deletion documents the resulting `409` refusal, including after an assigned eSIM ends.

## 0.77.0

- Add flexible email metrics queries with combined filters, grouped summaries, time series, and automatic cursor pagination.
- Add cursor navigation for email statistics breakdowns while preserving existing response envelopes.
- The `voice` resource gains a trunk's inbound gateways and caller-ID verification, so you can list, add, change and remove the gateways a SIP trunk delivers through, and submit the code from a verification call to prove you own a caller ID. Registration and deletion remain in the dashboard. Verification recovery can place another call to the registered number and requires the organization to remain eligible for registration.
- Caller-ID verification documentation now explains how to renew an expired code in the dashboard and use the replacement caller ID.
- Voice leg `forward_as` documentation now describes both caller identity choices and the default used by older forwarding configurations.

## 0.76.0

- Add the WhatsApp group join-request webhook events `whatsapp.group.join_request_created` and `whatsapp.group.join_request_revoked`, fired when someone asks to join a group that requires approval and when they withdraw the request before you decide it. Both carry the group, the business number administering it, the workspace, and a `join_request` object naming the request and who made it. Approving or rejecting a request fires no event: the outcome is on the response to your own call.
- The `voice` resource gains trunks, numbers, caller IDs, destination countries and session credentials, so you can list and configure the SIP trunks calls arrive on, point a number at a trunk or a forward, set which countries the workspace may call, and mint a short-lived SIP credential.

## 0.75.0

- Create outbound voice calls using an active published sequence, with entry data and idempotent retries.

## 0.74.0

- Add batch email lookup for up to 1,000 addresses, with ordered assessments and per-address billing.
- Add error code `E01036` (`client_closed_request_error`), returned with HTTP status 499 when the client closes the connection before Bird answers.
- Help for `bird contact-properties archive`, Go `ContactProperties.Archive`, Node `contactProperties.archive`, PHP `contactProperties->archive`, and Python `contact_properties.archive` now explains that archived keys are rejected in new contact writes and template publications, while stored values remain readable and previously published versions keep sending.
- Inbox Insights responses describe `generated_at` accurately: it is the measurement service's own stamp where that service publishes one, and otherwise the time Bird computed the figures.
- A voice leg's `route` now defines which answers it can carry through its own `type` and the variants published beside it, so the set you can receive is read from the type you switch on rather than from a fixed list in the field's description.
- Webhook endpoint and replay descriptions now match delivery behavior: a replayed delivery takes one attempt rather than following the retry schedule, `since` and `until` bound the time a delivery was attempted rather than when the event occurred, and a replay does not recover events that were never attempted, such as those that arrived while the endpoint was paused.

## 0.73.0

- Select one existing template language for an email broadcast, as `template.language`. On an update the template and its language change independently: send `template.language` on its own to keep the template and the version the broadcast is fixed to, and send `template.id` to move the broadcast to a template and let the next send fix on that template's published version.
- WhatsApp business accounts now carry `meta_health_status`, Meta's own verdict on whether the account and each underlying entity can send, `available`, `limited` or `blocked`, with the reasons Meta gave for a verdict that is not `available`; WhatsApp numbers can report the new connection error `business_verification_required`, which `repair` re-drives once the business is verified.

## 0.72.0

- **Breaking:** SMS sender requirements and registrations now report `program` as `short_code` for every short-code destination, replacing `ctia_short_code`; update any check that matched the old value.
- **Breaking:** voice connection records now use `/v1/voice/legs` and `call_id` replaces their `session_id` field. Use the `voice.legs` resource in SDKs, `bird voice legs` in the CLI, or the list/get voice leg operations in integrations; existing `vcl_` record IDs stay valid.
- Create and administer WhatsApp groups: create a group on a business number, read its invite link and participants, rename it, and delete it. Creating, changing and deleting are asynchronous, so the response is the request accepted and re-reading the group is how you see WhatsApp settle it.
- Rotate a group's invite link to stop every link handed out before it from working.
- Decide up to 50 join requests in one call. The response splits the requests it decided from the ones it could not, each failure carrying WhatsApp's own reason, so read it rather than the status alone.
- Pin and unpin the messages kept at the top of a group's chat, up to 3 at a time for 1 to 30 days each.
- Deleting a group, removing a participant and unpinning a message answer with the group as Bird holds it, rather than nothing. It matters most on the first two: WhatsApp confirms those on a webhook, so what comes back is the request accepted, and its `last_operation` is what you re-read until it settles.
- Remove a participant from a group. This cannot be undone: WhatsApp blocks that person from rejoining by invite link, rotating the link does not lift the block, and no operation adds anyone to a group.
- Add the WhatsApp suppression methods under `whatsapp.suppressions`: read the addresses your workspace will not message, suppress one for a single business account or for the whole workspace, and end a suppression you added. A record is one period of suppression rather than a current state, so the list returns the periods in force while a read by ID also resolves one that has ended, with when and how it ended. Only a suppression you added yourself can be ended; a recipient's own opt-out is theirs to reverse.
- Registering an SMS sender for a country whose short codes Bird files now returns `422` up front instead of creating a pending registration that could never complete; read the country's requirement row for progress.

## 0.71.0

- Add `ownership.submission_id` to number responses to identify the latest ownership filing, including after verification.
- Add `ownership.status` to distinguish ownership corrections, review, pending approval, final approval, withdrawn requirements, and closed rejections on numbers. Activation progress remains in `ownership.blocked_at` and `ownership.next`.
- Add the WhatsApp keyword-rule methods under `whatsapp.keywordRules`: read what a reply of STOP or START does on your numbers, change the reply Bird sends, or add keywords of your own, per sender country, per business account, or worldwide. Your keywords are added to Bird's rather than replacing them, so a keyword Bird ships later starts matching with no change from you, and `effective_keywords` on a rule is the set an inbound message is compared against, except on a rule of yours with no `country`: there it lists Bird's worldwide set while matching uses Bird's set for the sender's country, which can be larger.
- Document `automation` in the actor `type` values returned by the API.

## 0.70.0

- Send a WhatsApp message to a group by passing the group's ID as `to` and leaving `from` unset: the group sends on its own number. WhatsApp delivers neither interactive content nor an authentication template to a group, and a group that is unknown or no longer active is refused before the message is created.
- Read how far a group send got from `recipient_count`, `delivered_count` and `read_count` on the message, and which participant each confirmation came from on the `recipient` of its delivered and read events.
- Filter messages by `group_id` to list one group's conversation, inbound and outbound.

## 0.69.0

- Available-number responses now identify ownership registration prerequisites: `ownership_registration_required` in API JSON, Node.js, and Python; `OwnershipRegistrationRequired` in Go; and `getOwnershipRegistrationRequired()` in PHP. The CLI exposes the API JSON field.
- **Breaking:** Assigned numbers awaiting ownership approval now return `pending_ownership_registration` instead of `pending_compliance`. Upgrade your Bird SDK package or Bird CLI to this release before consuming the new value, then update any status comparisons to handle it. The old status is removed from generated client types.
- Email messages now carry `broadcast_id`, the broadcast that sent the message. The field is absent when the send was not part of a broadcast.
- Clarify `active_count`, `targets`, and each target's `status` in the Inbox Insights blocklists response: zero active listings does not establish lookup coverage, and a target with an unfinished lookup has no finding even when `is_listed` is false.

## 0.68.1

- Broadcast counter descriptions now distinguish measured zeros from unavailable counts.

## 0.68.0

- Add `email.health`, which returns the workspace's sending-health verdict for a window: an overall `healthy`, `watching`, or `throttled` status, plus a signal per rate carrying its current value, its reference deliverability limit, and verdict boundaries where risk thresholds apply.
- Add `suppressions.list`, `suppressions.get`, `suppressions.add` and `suppressions.remove`, so the addresses a workspace may not deliver to can be read and edited without dropping to raw HTTP. The `email` filter on `list` narrows a page by address prefix, so compare the `email` on each record before treating the address you asked about as suppressed.
- MCP tools and Go SDK requests now send explicitly empty arrays and maps, allowing fields such as extra SMS keywords and broadcast headers to be cleared.

## 0.67.0

- Read preceding pages with `EndingBefore` in Go list parameters. Automatic iteration preserves the initial cursor and uses forward cursors for subsequent pages.
- Add Competitive Insights and non-seed Inbox Insights operations to the SDKs, CLI and MCP server. Discover competitors and owned sending domains, manage watchlists and monitoring, and read campaign and deliverability reports. Insights API-key calls require preview access for the organization.
- Mailbox thread messages and `email_mailbox.message_received` expose the receiving provider's `spf_pass` and `dkim_pass` results. Missing or inconclusive results are null. The provider supplies no DMARC result, so `dmarc_pass` remains null and `authentication` is `unknown` for received messages. Sent messages report null for these fields.
- Received email messages expose the receiving provider's `spf_pass` and `dkim_pass` results. Missing or inconclusive results are null. The provider supplies no DMARC result or spam score, so `dmarc_pass` and `spam_score` remain null and `authentication` is `unknown`.
- **Breaking:** SMS template `list` methods now return lazy iterators over shallow summaries instead of a list envelope, and `get` no longer returns message text or variables. Read content and variables through the new version and language methods. Add SMS template version and version-language read methods.
- **Breaking:** list `order` parameters now use the shared `SortOrder` enum. Go callers passing a string variable to a typed `Order` field must convert it to `bird.SortOrder`.

## 0.66.0

- Add `broadcasts.counts`, which reports how many contacts an email broadcast's audience holds, how many of those have an email address, and how many of those addressable contacts are not suppressed for the broadcast's category, so a send can be sized before it goes out.
- Add a `broadcasts` resource that reads an email broadcast's results: the recipients it resolved to, their delivery events, the links they clicked, and the send allowance a send would draw on.
- Add `broadcasts.list`, `broadcasts.get`, `broadcasts.delete` and `broadcasts.cancel`, so an email broadcast can be found, read with its counters, removed while it is still a draft, and stopped once it is sending.
- Add `broadcasts.create`, `broadcasts.update` and `broadcasts.send`, so an email broadcast can be drafted, edited while it is a draft or scheduled, and sent now or scheduled for a later time.
- Add `email.templates` for managing reusable email templates: create, list, read, update, delete and duplicate a template, render a preview, list, read, submit, delete and roll back its versions under `email.templates.versions`, write a version's per-language content under `email.templates.versions.languages`, and list the broadcasts that block deleting a template.
- **Breaking:** optional string and numeric fields in request parameters for contacts, audiences, mailboxes, thread replies, templates, and webhooks now use pointers to preserve explicit empty strings and zero values; wrap supplied values with `bird.Ptr(...)` and use `nil` to omit them. This affects 17 fields on the new template methods and 18 fields on existing methods.

## 0.65.0

- Read the WhatsApp numbers your workspace sends from, and the WhatsApp Business Accounts behind them: list your senders with the status, quality rating, messaging limit and throughput level WhatsApp reports for each, read one sender, read the business profile people see in WhatsApp, follow how a number reached its current state, and list or read a connected business account with its review, verification and Marketing Messages onboarding state.

## 0.64.0

- Add `whatsapp.stats` reads over the workspace's own WhatsApp traffic: the period summary, the daily and hourly series, and breakdowns by template, template category, phone number, error code, tag, and destination country, with received-message counts under `whatsapp.stats.inbound`.

## 0.63.0

- Add the whatsapp.reacted webhook event, raised when a contact places, changes or takes back a reaction on a message.
- Acknowledge and react to WhatsApp messages a contact sent you: mark one read, optionally showing a typing indicator while you compose a reply, place or replace an emoji reaction, take yours back, and read the log of every change to a message's reactions. A message's standing `reactions` are now returned alongside it.
- Email `parameters` help now explains when inline content uses Liquid and how to preserve literal template delimiters.
- Preserve empty email parameters so Liquid expressions work without named values.

## 0.62.0

- Add `client.Whatsapp.Templates` methods to list and get WhatsApp templates, their versions, and each version's languages.
- **Breaking:** a WhatsApp send of a template you authored now picks its language the way that template says to, so a call that already worked can resolve to a different language or stop resolving at all: omitting `language` sends the template's `default_language` rather than the sole approved language, and a language the template does not stock is served by the closest match or refused according to the template's `on_missing_language` setting. Check that each template's `default_language` is one WhatsApp approved, and handle three refusals new to those sends: `E15007` for a language tag WhatsApp does not support, `E15077` when the template cannot send in the language you asked for, and `E15076` when the template sets `language_source_required` and your send names no language. A send served by a language other than the one you asked for is priced at that language's category, because WhatsApp categorizes each language separately, so sends already made under a template WhatsApp recategorized are worth re-checking.

## 0.61.0

- A sending domain's DNS record now sets `error` while its status is still `pending`, reporting that the record published in DNS does not match the expected value.
- **Breaking:** a send that quotes a message Bird does not hold now fails with `404` `WhatsAppReferencedMessageNotFound` instead of `422` `WhatsAppInReplyToNotFound`; one Bird holds but cannot quote answers `422` `WhatsAppMessageNotQuotable`, and a quote Bird cannot look up answers `503` `WhatsAppMessageLookupUnavailable`, which is worth retrying. Update anything matching the old codes.

## 0.60.1

- Clarify that email and SMS template slugs stay fixed after creation, while WhatsApp template slugs can change before the first submission.

## 0.60.0

- Add `broadcast_id` to the per-recipient outbound email events, naming the broadcast a send went out as part of so you can group a broadcast's events without looking each send up. It is null on a send with no broadcast behind it.

## 0.59.0

- Add a read-only list method for the workspace's email templates, so a template can be chosen from the workspace's own list before a send.

## 0.58.1

- Mailbox restore help now states that `404` also applies once permanent erasure has started.
- `retention_tier` descriptions now distinguish retained text and attachments from the 30-day limit on original bodies and inbound raw MIME.

## 0.58.0

- **Breaking:** an alphanumeric SMS sender ID must now be 3 to 11 characters. Claiming a shorter one returns a `422`; a shorter sender your workspace already owns keeps sending.
- Verification channels gain `voice`, which delivers a passcode as an automated call reading the code aloud. A country's channel settings and channel order accept it, and a verification's `last_channel` can report it. Availability is per region and per country, so a country that has not enabled voice keeps the channels it already had.

## 0.57.0

- Verify verifications accept `options.language`, which selects the built-in translation the one-time-passcode message is sent in. SMS is translated; every other channel still sends English.

## 0.56.0

- An email send response now reports `scheduled_at` for a scheduled message, on a single send and on every item of a batch. On both the message and the batch item the field is now typed as a plain timestamp rather than a nullable one, which is what the API has always sent: the key is absent on an immediate send, never null.

## 0.55.0

- **Breaking:** changing a mailbox's `retention_tier` now applies to its stored messages in the background rather than as part of the update call. Lowering the tier a second time before the first change finishes is rejected with `E17050`; retry later. You can still raise the tier to one your plan permits. Large mailboxes can take hours to finish.
- When your plan includes mailbox storage, the allowance is shared by every mailbox in the organization. Sending is rejected with `E17049` once the organization's mailboxes reach it. Soft-deleted mailboxes count while they can still be restored.

## 0.54.0

- SMS and email batch sends now put their items under a `messages` object key on the wire (`POST /v1/sms/batches` and `POST /v1/email/batches`); the `messages` parameter each surface already takes is unchanged, and the API keeps accepting the previous bare-array body from older versions.

## 0.53.0

- Batch email sends now take `scheduled_at` on each item, so one batch can mix scheduled and immediate messages.

## 0.52.0

- Verification attempt failures can now report `channel_restricted`, meaning the channel does not carry passcodes to the recipient's country. The verification moves to the next channel enabled there, or fails when the country has no other.
- A WhatsApp send can carry up to five contact cards, as `--contact-cards` on `bird whatsapp send` and `contact_cards` on the `whatsapp_send` tool and each SDK's send. A card's name needs `formatted_name` plus at least one other part, and a phone number in E.164 earns the card a button that opens a chat with it.
- Add `whatsapp.messages.media`, which downloads a received WhatsApp message's media and returns the bytes with the content type storage declared. It takes the redirect hop for you, without sending your API key to the pre-authorized storage URL.

## 0.51.0

- The `whatsapp.accepted`, `whatsapp.sent`, `whatsapp.delivered`, `whatsapp.read`, `whatsapp.failed`, and `whatsapp.rejected` webhook payloads now type `in_reply_to_message_id`, naming the message an outbound send answers.

## 0.50.0

- The `whatsapp.received` webhook payload now types `in_reply_to_message_id` and `interactive_reply`, naming the message an inbound reply answers and what the contact tapped.
- `rejection_reason` on a voice call record gains `number_ownership_not_verified`, returned when the country that issued a number you bought has not accepted the documents proving your workspace owns it.

## 0.49.0

- A voice call record now carries `route`: what your number did with an incoming call, whether it went to a SIP trunk, was forwarded, or was refused. Absent on outbound calls, and on calls recorded before this release, so treat a missing `route` as unknown rather than as proof the call was outbound.
- A WhatsApp message's `from` now carries the contact's `username` and `display_name` when WhatsApp discloses them. Both are descriptive; a message cannot be addressed by either. What a message is addressed by is unchanged: the contact's `phone_number`, or the `bsuid` that a contact who has not shared a phone number already carried.
- `whatsapp.send` gains `interactive`, which takes reply buttons, a list menu, a link button, media cards, or a request for the recipient's location or contact details, and `in_reply_to_message_id`, which quotes an earlier message from the same conversation. A message read back carries `interactive` and, when the contact tapped something, `interactive_reply`.

## 0.48.0

- Mailboxes now report `size_bytes`: the stored bytes of their retained messages (the metadata and extracted text kept for the retention tier plus attachment bytes). Plans can cap it per mailbox; a send from a mailbox at its cap is rejected with `E17049`.

## 0.47.0

- Mailbox `retention_tier` now accepts `90d` and `1y` on create and update, gated by the organization's plan; a tier the plan does not include is rejected with `E17048`.

## 0.46.0

- **Breaking:** the webhook verifier type is renamed to `WebhooksService`; update code that names the `WebhookService` type to the new name.
- The client is constructible with only the webhook secret — no API key — for receiver-only deployments; an API call on such a client fails with a missing-API-key error before any request is sent.
- `webhooks` now manages endpoints: list, get, create, update, delete, send a test event, inspect delivery attempts, and rotate the signing secret.

## 0.45.1

- SMS segment docs: the UCS2 limit is 70 UTF-16 code units, not 70 characters, so 35 non-BMP emoji fill one segment.

## 0.45.0

- The numbers list's `prefix` filter now matches without `country_code`: the digits are compared from the start of each stored number, ignoring a leading `+`, so short codes and a full number pasted as digits both resolve. With `country_code` it anchors behind the dial code as before.

## 0.44.0

- Add the `workspace` resource: `get()` returns the workspace the credential is scoped to, including its id, name, owning organization's id, and notification and logo settings.

## 0.43.0

- A `404` from checking or advancing a verification now says that no verification matched the recipient: either none exists for the exact recipient given, or the most recent one is already resolved as verified, expired, or out of attempts. It also says when to create another — create one when the recipient has no verification, or the last one expired or ran out of attempts, and not when the recipient already passed. The error code is unchanged, so match it exactly as before; a `404` is not evidence the recipient failed to verify, so treat your own record of an earlier `success: true` as the outcome.

## 0.42.0

- A WhatsApp message carrying contact cards a contact shared now reads them back on `contact_cards`, where it previously reported `unsupported` with type `contacts`.
- `undelivered` now documents as a final status, `validity_period` as bounding the carrier's delivery attempts rather than ours, and `scheduled` and `canceled` as reserved for send-later scheduling. `category` no longer describes per-country compliance rules that are not implemented.

## 0.41.1

- Sending a WhatsApp template: the `parameters` field now documents which button types take no value, so no component is sent for them.

## 0.41.0

- Add the `preferences` resource — list, get, create, and delete stated messaging preferences (consent grants and opt-outs) across email, SMS, and WhatsApp — plus `contacts.preferences.list` for the rows keyed to a contact's own handles, and typed webhook events for `preference.granted`, `preference.revoked`, `preference.deleted`, and `whatsapp_suppression.created`.

## 0.40.3

- `refresh_cursor` fetches the items that sort before a response's first row in the current sort order. Those are the items added since the response only when new items sort first, so a list sorted another way is refreshed by re-fetching it.

## 0.40.2

- `Number.kind` documentation now distinguishes workspace-owned subscriptions from Bird-managed shared numbers.

## 0.40.1

- Backward paging now documents `refresh_cursor` alongside `prev_cursor` as an accepted anchor, so the cursor that re-reads a list from its leading edge is discoverable without cross-referencing the response schema.

## 0.40.0

- Voice call records carry a `tags` array, and the voice call list takes a repeatable `tag` filter (`name` or `name:value`). On the CLI that is `bird voice list --tag campaign:spring --tag queue`.

## 0.39.0

- Add the `info` SMS keyword operation, and the previously undocumented `confirm`, to the SMSKeywordOperation open enum.

## 0.38.0

- Add the `sms_suppression.created` webhook event type.

## 0.37.0

- **Breaking:** the API now rejects a request that carries a query parameter an operation does not declare, with a 422 `E01029`, instead of silently ignoring it. This affects `extra_query`/`default_query` on `bird.Client`/`bird.AsyncClient` (Python), the `query` option on `bird.request` (Node), the `$query` argument on generated resource methods (PHP), and a query string written into the path passed to `Client.Get` and its sibling verb methods (Go): an unrecognized key that previously had no effect now fails the call. Check any code passing one of these against the operation's documented query parameters.
- Listing WhatsApp messages now takes `to` and `from` filters (`from_` in Python, where `from` is reserved), each matching an E.164 phone number or a business-scoped user ID. The `phone_number` filter is deprecated; use the new pair instead.

## 0.36.2

- `EmailSendParams.Category` now documents the real default: a send that leaves it unset is `marketing`, which every suppression reason holds back, so operational mail (password resets, receipts) has to set `transactional` to deliver through complaint and unsubscribe suppressions. Sends written against the previously documented `transactional` default are worth re-checking.

## 0.36.1

- A voice call's `actor` now documents the values its `type` can take: `user`, `oauth_token`, `api_key`, `system`, `sso`, and `service_account`. The enum stays open, so treat an unrecognized value as a newer type rather than an error.

## 0.36.0

- Add the `verify.verification.failed` webhook event, which fires when no planned channel could deliver a verification's passcode, plus the `undeliverable` session reason and the `not_billable` attempt reason that say why it could not.

## 0.35.0

- Email broadcasts report `started_at` and `canceled_at`: when sending began, and when cancellation was requested.

## 0.34.0

- Email click events now carry `link_name`, the name of the clicked link when the message named it.
- Numbers are now available on the public API. Search a country's available numbers, order one, list and read the numbers your workspace holds, and release a dedicated number you no longer want.
- **Breaking:** a voice call's `cost` is its own call-cost type rather than the shared money type, so a caller that names the money type for that field changes it to the call-cost type — reading `cost.amount` and `cost.currency_code` needs no change. The money type is gone from the package, having been reachable only through that field.
- A voice call's `cost` gains `outbound_amount`, `inbound_amount` and `call_handling_amount`, naming the components behind the total so a call charged for more than one thing can report which amount is which. Each reads `null` until that component is priced. Every amount on a voice call's cost now renders at six decimal places, the scale the reference documents.
- A WhatsApp message that failed because WhatsApp could not fetch the media URL, or refused the file it found there, now reports `media_rejected` on `last_error.code` instead of `undeliverable`, with WhatsApp's own reason in `last_error.description`.
- Email events now report the recipient's mailbox provider and provider region (for example `gmail`, `NA`), when the receiving mail system could be classified.
- A sending domain's inbound MX records now report `optional` as `true` until you enable receiving on that domain, so the records you must publish to send are no longer listed alongside ones that would reroute the domain's existing mail.
- The numbers reference and examples describe a number as allocated to a workspace, the same word the API reference and the dashboard use.
- The numbers methods document what each one does to a carrier and to your balance — that a search can go stale before an order lands, that an order may settle after the call returns, and that a release is irreversible.
- A paid property's `status` now documents `inconclusive` as what it is: an answer arrived that does not resolve the property, either because the number is outside the coverage of the data behind it or because the source returned a value the property does not report. It previously read as though such a value was awaiting a fix rather than being a real answer. Only `ok` ever carries a value, and only `ok` is billed.
- The WhatsApp send examples now fill the template body placeholder that bird_otp declares, so the example they show is one the API accepts rather than a 422 WhatsAppTemplateParameterMismatch.
- A voice call's `actor.type` can be `service_account`, meaning the call was placed by an integration acting for the workspace rather than by a user or an API key. Documented on the actor's `id` and `type`, and on the call's own `actor` field, which previously described only users and API keys.
- A voice call's `status` now says what `rejected` and `failed` each mean: `rejected` is a call refused rather than attempted, and `failed` is one that was attempted and did not work, with `sip_response_code` carrying what came back. `busy` and `canceled` are reserved for incoming calls and are not emitted yet, so both arrive as `failed`.
- Sending a WhatsApp message from a number whose setup has not finished now returns a `422` `WhatsAppSenderNotConnected`, rather than an unknown-number error or an accepted send that later fails.

## 0.33.0

- Add bird.Sms.Stats and bird.SmsSuppressions: SMS statistics (outbound, inbound breakdowns) and the suppression list, plus Sms.ListEvents for a message's timeline.
- Add bird.SmsKeywordRules: read Bird's SMS keyword catalogue and manage a workspace's own overrides of it.
- Add end-to-end encrypted channels: `Realtime.Publish` and `Realtime.PublishBatch` seal `private-encrypted-` payloads under `option.WithRealtimeEncryptionMasterKey`, and the new `Realtime.AuthorizeChannel` signs channel subscriptions, adding the channel's `shared_secret` on encrypted channels.
- A sending domain read now says what to do next. `next` carries the steps that get the domain verified, in the order to take them: an `external` step for a DNS record only you can publish, then the operation that re-checks it. An empty list means nothing is asked of you on that axis, and `capabilities` still reports what each capability needs before the domain can send or receive.
- Email defaults now cover `IpPoolID`, applied to every send that does not name a pool.
- `Email.Mailboxes.Messages.Create` now honors the client's email defaults for the fields a compose accepts: `ReplyTo`, `Category`, `Tags`, and `Metadata`.
- `EmailMailboxesMessagesCreateParams` gains `Tags`.
- Optional fields on a WhatsApp message's content — a media caption, a location's name and address — are omitted when unset rather than returned as null.
- Getting or listing a WhatsApp message now returns the free-form `text`, `image`, `video`, `audio`, `sticker`, `document` or `location` content it carried.
- The `whatsapp.received` webhook event is now available, delivering an inbound WhatsApp message's content as it arrives.
- `Whatsapp.Send` now accepts free-form `Text`, `Image`, `Video`, `Audio`, `Sticker`, `Document` and `Location` content, `From` for the business number every send but a Bird-managed template requires, and per-message `Tags` and `Metadata`.
- Method, parameter and field documentation now states what each call does and what each value accepts, including its default, its units, and the fields it depends on.

## 0.32.0

- Add the `EmailStatusScheduled` and `EmailStatusCanceled` constants, so a scheduled or canceled email status compares against a named value rather than a string literal.
- **Breaking:** an SMS template is referenced by its `slug`, not its `name`. On a send, `template.name` becomes `template.slug` (unchanged if you pass an id). On a template read, `slug` is the handle you send by and `name` is now the display label the old `description` carried, so `description` reads null for Bird's built-in templates.
- An SMS template read now reports what a send will do with languages, the way email and WhatsApp already did: `default_language`, `languages`, `on_missing_language` and `language_source_required`. Its `published_version_id` is now `live_version_id`, and its status vocabulary drops `approved`, which was never returned, for `inactive`.
- **Breaking:** the contacts list `phone_number` filter now takes a list of numbers rather than one, matching any of up to 50 in a single request; pass an existing single number as a one-element list, and set `limit` to at least the number of values you pass.
- **Breaking:** the recovery steps on an error are `NextAction` rather than `ErrorNextAction`, and each one states a `kind` of `operation`, `external`, `wait` or `terminal`. Rename the type at your call site, and read `kind` before `operation`: only an `operation` step carries one. Treat a `kind` you do not recognise as display-only.
- Listing WhatsApp message events now rejects an empty type filter instead of ignoring it, matching the email events filter; an unset `Type` is still omitted from the request, so it keeps returning the full timeline.
- Schedule an email from the SDK instead of dropping to raw HTTP for that one call: `EmailSendParams.ScheduledAt` holds a send until a future instant.
- Telegram is a known verification channel, so a verification can be created with `telegram` in `options.channels` and a passcode can be delivered over it.
- **Breaking:** the `type` on a WhatsApp message event, and the `type` filter when listing them, are now a defined `WhatsAppEventType` carrying its known values rather than a plain string; assigning a string variable to either now needs an explicit conversion.
- SMS sends normalize the recipient to canonical E.164 and echo that form back; an unroutable recipient returns the new SMSInvalidRecipient error.
- Voice call filters now read a number given without a leading `+` as an international one, so `from` and `to` select the same calls whichever way the number is spelled.

## 0.31.0

- Adds the lookup channel: client.Lookup.Email and client.Lookup.PhoneNumber.
- The contacts documentation now names `phone_number`, the identifier the API accepts, where it previously named `phone` — including the batch `match_on` value, which is rejected as `phone`.

## 0.30.0

- **Breaking:** a contact's phone identifier is now named `phone_number`, matching the rest of the API. It replaces `phone` in create, update, batch-upsert and read bodies; the `GET /v1/contacts` filter becomes `?phone_number=`; the `identifier` filter value and the batch `match_on` / `matched_on` values become `phone_number` — they name the field, so they move with it. On the TCR brand surface, a brand's own `phone` becomes `phone_number` as well. The CLI's `bird contacts create|update` take `--phone-number`, and `bird contacts list` filters on `--phone-number`. Qualified compounds are unchanged: `mobile_phone`, `primary_phone` and `business_contact_phone` keep their names.
- Add `options.smart_encoding` to an SMS send (`--smart-encoding` on the CLI): it replaces characters outside the GSM-7 alphabet (curly quotes, dashes, ellipses, fullwidth forms, non-breaking spaces) with their closest equivalent, which lowers the segment count and the cost on a body that would otherwise send as `UCS2`. Off unless you ask for it, and all-or-nothing: a body still holding an emoji or a non-Latin script afterwards is sent exactly as you supplied it. The message reports the settings that were applied, and its `text` reflects the body as sent.
- **Breaking:** a verification's email recipient is now named `email`, replacing `email_address` — rename it at the call site on a verification's `to`, and in any handler reading the `to` of a `verify.*` webhook payload. Phone recipients are unchanged: `phone_number` keeps its name. The old spelling is not accepted: a request sending `email_address` is rejected as an unknown property.

## 0.29.0

- **Breaking:** `carrier` and `mcc_mnc` are omitted from `sms.sent`, `sms.delivered` and `sms.received` webhook payloads when the carrier reports none, instead of arriving as `null`; `subject` on `sms.received` behaves the same way. They are now optional rather than required, so a typed field changes to a pointer or an optional — check for absence where you checked for `null`. This matches how the message resource has always reported the same fields.
- `sms.accepted` now carries `segments`, the segment breakdown the send is billed on, so a webhook-only integration can explain the `cost` on the same event instead of fetching the message to reconcile a charge.
- Subscribe to `sms.received` to be pushed inbound SMS instead of polling for it. The payload carries the message body, its segment breakdown, both numbers, and the sending operator where the carrier reports one; a `STOP` arrives as an ordinary received message and is yours to act on.

## 0.28.1

- A verification attempt can now report `delivery_timeout` as its failure reason, meaning no delivery confirmation arrived before the channel's timeout and the verification failed over to the next channel.

## 0.28.0

- The SMS error reasons known at this version are now exported as `SMSErrorCode*` constants, and the value is an open enum: a reason added by a newer server deserializes unchanged, so compare against them with a `default` branch rather than treating the set as closed.
- The `sms.expired` webhook payload now carries `error`, the same failure detail the other terminal SMS events carry: a Bird-stable `code`, a `description`, and the provider's `carrier_error_code` when it sent one.
- **Breaking:** An email template reads the recipient's contact record through `bird.contact.<attribute>` and the unsubscribe link through `bird.unsubscribe_url`. Rewrite a template that uses any other spelling for those values and republish it.
- **Breaking:** A send by template must supply a value for every parameter its template uses, and a parameter name must be a single word. A send that omits one is rejected rather than delivered with a blank in place of the value.
- **Breaking:** A `marketing` template has to place `bird.unsubscribe_url` in its body to publish, in every language it carries. The token stands on its own: no filters, not inside an `{% if %}` or `{% for %}` block, and not in the subject. Where a language has both an HTML and a text body, the HTML one has to carry it.
- `bird` is now the only name you cannot use for a parameter, so `contact`, `unsubscribe_url` and `first_name` are all available.
- Listing calls now accepts in-flight and final statuses together in one `status` filter and returns them as a single page, where mixing them used to be rejected.
- **Breaking:** a WhatsApp template parameter's `text` is now optional and should be read as nullable. It carries a value only on a `text` parameter, and a parameter of any other kind carries its value in the field named for that kind.
- Template parameters can now describe more than text. `type` accepts `image`, `video`, `gif`, `document` and `location` alongside `text`: `image`, `video`, `gif` and `document` carry a media header's file in `url`, and `location` carries a location header's point in `location`. A parameter's kind names only the field its value travels in — a coupon button's code is a plain string, so it is still a `text` parameter (`{"type":"text","text":"LUCAS25"}`), the same shape the code was authored under. A `carousel` component carries its values per card, in `cards[]`, one entry per card in the order the template was approved with.
- Three WhatsApp field descriptions now match what the API does. Omitting a template send's `language` sends the template's default language rather than returning a `422`; `received` is documented as an inbound message's status rather than as reserved; and a WhatsApp message's `cost` explains that an inbound message is never priced.

## 0.27.0

- Listing contacts gains an `identifier` filter (`email` or `phone`), and each contact now includes its `audiences`.
- **Breaking:** an SMS message's `text` is now optional — a message you sent always carries one, but a received message may not. Handle its absence rather than assuming every message has a body.
- Every `sms.*` webhook payload now carries `cost`, split into `transaction_amount` and `passthrough_amount` over one currency. The figure is as of that event, and the components are named so a subscriber merges them per component rather than replacing the object, since webhook delivery is not ordered.
- Verify gains a next-channel action: when a recipient reports the passcode never arrived, send a fresh one on the next channel in the verification's plan without waiting out the resend cooldown. Identify the verification by the same recipient you started it with, as with a check — there is still no id to store. Every passcode already sent stays valid, so a late arrival can still be checked. Available as `verify.verifications.nextChannel` / `NextChannel` / `next_channel` / `nextChannel` on the TypeScript, Go, Python, and PHP SDKs, `bird verify verifications next-channel` on the CLI, and the `verify_verifications_next_channel` MCP tool. A verification whose channel plan is exhausted answers `422 NoNextChannel`.
- Add a `voice` resource for reading the call log: list the workspace's calls with the dashboard's filters, and fetch one call at any point in its lifecycle.
- A voice call now reports `actor`, the API key or user that placed it. It is absent on calls that ended before Bird began recording it, and on any call your trunk admitted by source IP address, since that path carries no credential to identify a caller.
- A WhatsApp message's `cost` now names its components, matching SMS: `transaction_amount` is what Bird charged to send the message, and `passthrough_amount` is reserved for third-party fees. `amount` remains the total.
- The create-verification docs no longer name SMS as the phone channel: a phone recipient is verified over the phone channels enabled for its destination country, in that country's configured order.

## 0.26.0

- An SMS message's `cost` now names its components: `transaction_amount` is what Bird charged to carry the message, and `passthrough_amount` is reserved for third-party fees such as US 10DLC carrier surcharges. `amount` remains the total.

## 0.25.0

- Listing WhatsApp messages gains a `category` filter, matching the equivalent filter on SMS and email messages.

## 0.24.1

- The Realtime app list's `sort` filter is now a named type, `RealtimeAppSortField` (`created_at` | `name`), instead of a bare string, and the Realtime app `name` field carries a description. No method or signature changes.

## 0.24.0

- Batch contact upserts now match each entry automatically on every identifier it carries (email, phone, or external_id), refusing entries whose identifiers belong to more than one contact; `match_on` (`email`, `phone`, or `external_id`) forces a single key. Result items echo what each entry supplied under a nested `entry` object (`email`, `phone`, `external_id`, null where absent, never the contact's current state), plus a top-level `matched_on` naming which identifier matched, null for created rows.
- Failed rows in a batch contact upsert carry the specific error `code` (for example `E04058`, ambiguous match, versus `E04055`, phone taken) alongside `type` and `message`, so a sync can branch on which conflict it hit.
- **Breaking (0.x):** `Contact.Channels` is removed: the field restated which identifiers are set under a reachability claim the platform cannot back. Read `Email`/`Phone` presence directly.
- **Breaking (0.x):** `Contact.Email` becomes a pointer: a contact may be identified by an E.164 phone number instead of, or as well as, an email address. Contacts gain `Phone` and the contact list gains an exact `phone` filter.
- Filter WhatsApp messages by `direction`. The unfiltered list returns the whole conversation, so `direction` narrows it to what you sent or what the contact sent you.

## 0.23.0

- Voice call webhook payloads name the two parties from and to, replacing src_number and dst_number. A handler reading those fields on voice_call.initiated, voice_call.answered or voice_call.ended must rename them; every other field is unchanged.
- WhatsApp and SMS template `language` fields now take a BCP-47 tag (for example `pt-BR`); Meta's underscore form (`pt_BR`) is still accepted as an input alias but is no longer echoed back. WhatsApp template sends can now also address a template by `id`, as an alternative to `slug`: the existing `Template` field takes either, resolving a `wat_`-prefixed value as the id — the same convention it already uses for SMS's `smt_`.
- WhatsApp send: the `to` field now accepts a business-scoped user ID as well as an E.164 phone number, so you can message a WhatsApp user whose phone number you do not have. One-time-passcode templates still require a phone number and return `422 WhatsAppRecipientNotSupportedForTemplate` when sent to a business-scoped user ID.

## 0.22.0

- Add `bird.Email(...)`, the pointer shorthand for a `format: email` field, so an email recipient such as `VerificationTo.EmailAddress` can be set inline alongside `bird.String` and `bird.Bool`.

## 0.21.1

- The five bespoke delete-blocked error codes (IPPoolContainsIPs, DomainHasMailboxes, AudienceInUse, TCRBrandHasCampaigns, ConfigurationInUse) are retired in favor of the single E01028 ResourceInUse. domains.delete may now return a 409 (Conflict), decoded as DeleteDomainResponse.JSON409, when the domain still has mailboxes bound to it.

## 0.21.0

- Add a `datetime` contact property type: an RFC 3339 timestamp with an explicit offset.
- Add realtime.members.send: deliver an event to every connection one member holds, addressing the person rather than a channel.
- Listing contacts gains an `include_total` flag for a total count, and `q` now matches first and last name as well as email.
- WhatsApp `rejected` now covers every refusal before transmit, not only a suppressed recipient: a charge decline (insufficient wallet balance, unpriced destination) and an undeliverable recipient report `status: rejected` with a `whatsapp.rejected` timeline event instead of `failed`. `whatsapp.rejected` is also now published on the message-events enum.
- **Breaking:** a WhatsApp send against a template that declares named parameters must now name every parameter, matched as a set, so order no longer matters; an unnamed, misnamed, duplicated, or missing name returns `422 WhatsAppTemplateParameterMismatch`. `bird_otp` stays positional: its values go in `{{n}}` order and must carry no name. Unnamed values were previously matched by position and could render the wrong content while reporting success, so sends made against these templates before this release are worth re-checking.
- A parameter that arrived with no description now carries the one its field documents.
- Clarify the email broadcast and template descriptions, including the errors each operation can return.
- Correct the `parameters` field description for an inline send.
- Document that an authentication-category message returns a redacted body.
- Template variables now report a `sensitive` flag showing whether the value is redacted before storage.

## 0.20.0

- BREAKING: open-enum fields are now defined types (EmailEventType, VerificationChannel, WhatsAppErrorCode and six others) instead of aliases for string, so they carry their known values and a Valid() method. Assigning a string variable to one of these fields now needs an explicit conversion; an untyped string literal and any unrecognized value both still work.

## 0.19.0

- Add a per-send `language` override for templated email: `EmailSendParams.Language` on the Go SDK, a `language` keyword argument on `client.email.send`/`send_batch` in the Python SDK, and `--language` on `bird email send`. Omitting it keeps today's behavior, sending the template's default language.
- Export the known values of every open enum (EmailEventType, VerificationChannel, WhatsAppErrorCode and the rest) as constants, so an open enum is no longer a bare string with its values buried in prose.
- Email message reads and send responses now report `requested_language` and `resolved_language`.
- Email message reads and send responses now report `template_id` and `template_version_id`. A template's live version changes each time you submit it, so the version is what identifies the wording a message was actually delivered with, and the two together fetch that content back.
- Passcode attempts can report `channel_disabled`, meaning Bird has temporarily stopped sending over that channel and the verification moved on to the next one.

## 0.18.0

- **Breaking:** a WhatsApp send addresses its template by `slug` (previously `name`), and a WhatsApp message read echoes `template.slug` (previously `template.name`). Templates carry the slug as their permanent handle; the display name is cosmetic and never affects sending.

## 0.17.0

- Email message reads now report the message as delivered. For a send that used a template, `subject` and the bodies from the message-content endpoint previously returned the template source, tokens and all, which is content no recipient received; they now return that source with the send's substitution values applied. The values themselves are exposed as a new `parameters` field so the inputs stay visible beside the result. Sends that supplied their content inline are unaffected.
- Nest mailboxes and threads under email, matching the URL and the CLI/MCP names. Client.Mailbox becomes Client.Email.Mailboxes, Client.MailboxThread becomes Client.Email.Threads, Client.MailboxThreadMessage becomes Client.Email.Threads.Messages, Client.MailboxReceiveRule becomes Client.Email.Mailboxes.ReceiveRules, and Mailbox.Compose becomes Email.Mailboxes.Messages.Create. Params and service types are renamed to match.

## 0.16.0

- Add an optional `language` to the email template send block, selecting which of the template's languages to send. The template's `on_missing_language` decides whether an unstocked language falls back or is rejected.
- Add `contacts.batch`; its `Contacts` field is typed `[]ContactCreateRequest`.
- `mailbox_thread_message.reply` now accepts the full message body, including structured `tags` (`{name, value}`) and `attachments`. In Go, `ReplyAll` is now `*bool` so an explicit `false` reaches the wire.
- `mailbox_thread.update`: `AddLabels`/`RemoveLabels` collapse to a single `Labels` field, and `ContactID` becomes `Nullable[string]` so a contact link can be cleared.
- `mailbox.update`: `ReceivePolicy` and `RetentionTier` are now the typed `*MailboxUpdateReceivePolicy` / `*MailboxUpdateRetentionTier` instead of `*string`.
- Add the `mailbox` resource: `list`, `create`, `get`, `stats`, `labels`, `restore`, `resume`, and `delete`.
- **Go:** the create body's `ReceivePolicy` and `RetentionTier` are now the typed `MailboxCreateReceivePolicy` / `MailboxCreateRetentionTier` enums instead of plain strings.
- **TypeScript:** a write whose body has no required field now defaults its params to `{}`, so `bird.mailbox.create()`, `bird.audiences.update(id)`, and `bird.domains.update(id)` are callable without a body; the unused `MailboxList` envelope export is removed.
- Add the `mailbox_thread_message` reads: `list`, `get`, `body`, and `attachments`.
- **Python:** the `client.mailbox_thread.messages` nested accessor is replaced by the top-level `client.mailbox_thread_message` (matching Go and TypeScript).
- **TypeScript:** the unused `EmailThreadMessageList` export is removed.
- Add the `mailbox_thread` reads (`list`, `get`) and `delete`.
- **Go (breaking, 0.x):** `MailboxThreadService.Delete` takes `MailboxThreadDeleteParams{Permanent bool}` instead of a positional `permanent bool`.
- **TypeScript:** `mailboxThread.delete` accepts an optional `MailboxThreadDeleteQuery`; the unused `EmailThreadList` export is removed.
- **Python:** `mailbox_thread.delete` accepts a `permanent` keyword.
- Add the `mailbox_receive_rule` resource: `list`, `create`, and `delete`.
- **Go:** the create body's `Action` is now the typed `ReceiveRuleCreateAction` enum instead of a plain string.
- **Python:** the `client.mailbox.receive_rules` nested accessor is replaced by the top-level `client.mailbox_receive_rule` (matching Go and TypeScript).
- **TypeScript:** the unused `ReceiveRuleList` export is removed.
- Add the SMS reads `get` and `list`. The Go service type is now `SmsService` (was `SMSService`), matching the client field. `SmsListParams` exposes `Status` and `ErrorCode` as `[]string` and adds the previously-missing `Tag` filter; `Category` keeps its enum type.
- Add the `SmsTemplates` and `WhatsappTemplates` resources. The list filters are now plain strings (`SMSTemplateScope` / `SMSTemplateCategory` and their constants are removed). Service types are `SmsTemplatesService` / `WhatsappTemplatesService`, matching the client fields.
- Add the WhatsApp reads `get`, `list`, and `list_events`. The Go service type is now `WhatsappService` (was `WhatsAppService`). `WhatsappListParams.Status` is now `[]string` (was `Statuses []WhatsAppMessageStatus`) and adds the previously-missing `Tag` filter.
- **Breaking (0.x):** `VerificationsService` is now `VerifyVerificationsService`; its params take the nested shape: `To VerificationTo` replaces flat `Email`/`Phone`, and `Options *VerificationOptions` replaces `CodeLength`/`Channels`.
- WhatsApp messages now return `cost`, the amount charged for the message.
- Go read filters that reference a named enum are now typed with it instead of a plain string: `SMSTemplateListParams.Scope` / `Category` are `TemplateScope` / `SMSMessageCategory`, and the email-stats breakdowns take their `EmailStatsSortMetric` / `EmailEngagementSortMetric` / `EmailMailboxProviderSortMetric` sort metric.
- The email template send block addresses a stored template by `slug` (previously `name`). Templates carry the slug as their permanent handle plus a separate free-text display `name`.
- The realtime.* webhook event type constants are no longer exported. Realtime webhooks are created and managed in the Bird dashboard.
- **Breaking:** remove the WhatsApp templates-list surface — `bird whatsapp templates list`, the `whatsapp_templates_list` MCP tool, and `whatsappTemplates.list` / `WhatsappTemplates.List` / `whatsapp_templates.list` in the TypeScript, Go, and Python SDKs. WhatsApp is still in preview and the templates contract is being reshaped for localisation; templates return to the public and command audiences at GA in the new shape.
- Add the `soft_bounce` verification attempt failure reason (open enum) for transient email bounces.
- Clarified the VoiceCallStatus documentation: ringing and in_progress describe a call that is still up, rather than values held back for a future feature.
- SMS alphanumeric sender IDs now allow dashes and underscores alongside letters, digits, and spaces, and must contain at least one letter with no separator at either end. A digits-only value is a long code or short code, and is no longer accepted as a sender ID.
- `contact-properties` `create` and `update`: the fallback value is typed as any JSON value, and the property type is the named `ContactPropertyType`.
- `contacts.update`: the `Email` field is now a plain string rather than a pointer.
- Add the email read methods: `get`, `list`, and `cancel`.
- `EmailThreadMessageReplyRequest` gains an optional `attachments` field, matching the compose and direct-send surfaces.
- The stats trend-grain, message direction, and email status read filters are now typed rather than plain strings, so each carries the values it accepts.

## 0.15.0

- Add Realtime data-plane methods: publish, batch publish, channel list/get/members, and member disconnect.
- Add the domains resource: create, read, update, delete, and verify. List supports `sort`/`order`/`include_total`; update clears the tracking domain via `bird.Null(...)` instead of a `ClearTracking` flag.
- Add `verify.*` webhook event types and payloads.
- Internal improvements.

## 0.14.0

- Audiences params now match the API's declared field types: `AudienceCreateParams.Type` is the typed enum (was `string`), and `AudienceUpdateParams.Name` is a plain `string` (the name cannot be cleared).
- `ContactUpdateParams` first name, last name, and external id can now be cleared: they are `bird.Nullable[string]` (was `*string`) — `bird.Value(v)` sets, `bird.Null[string]()` clears (explicit JSON null), zero omits. Email stays a pointer (it cannot be cleared).
- Nullable request fields can now send an explicit JSON `null` to clear a value. Clearable request params use `bird.Nullable[T]`, built with `bird.Value(v)` (set), `bird.Null[T]()` (clear), or left zero (omit); response fields stay plain pointers for ergonomic reads. `AudienceUpdateParams.Description` is now `bird.Nullable[string]` (was `*string`), and `DomainUpdateParams.ClearTracking` now sends a real null.
- The verification terminal reason is now the named type `VerificationTerminalReason`, carrying its known values, rather than a bare string.
- Stats `period.grain` is now typed as a shared `StatsGrain` (`day` | `hour`) instead of a plain string. No wire or behavioural change.

## 0.13.0

- **Breaking:** `Email.Stats.BySendingIp` is renamed `BySendingIP`, with its `EmailStatsBySendingIpParams`/`EmailStatsBySendingIpResponse` types renamed to `...IP...` — idiomatic Go initialism (golint ST1003), matching the `SendingIP` field the SDK already uses.
- Resource and package docstrings now describe behavior only.
- Internal improvements.

## 0.12.0

- Agent mailboxes (inbox.ai): create and manage durable inboxes; receive, read, label, compose, and reply over the API
- Internal improvements.

## 0.11.0

- Add the `rejected` WhatsApp message delivery status, returned when the recipient is on the workspace's suppression list.
- Add the `whatsapp.rejected` webhook event, delivered when Bird rejects a WhatsApp message before sending because the recipient is on the workspace's suppression list.
- Rename voice call webhook event types from voice.call.* to voice_call.* (single-dot resource convention; events were never emitted, so no delivered payload changes)

## 0.10.1

- Message list filters: created_after is an inclusive lower bound and created_before is now an exclusive upper bound.

## 0.10.0

- Add sms.tfn_verification webhook event types
- Email message status enum constants are now type-prefixed (Accepted -> ListEmailMessagesParamsStatusAccepted, ...) so their names are stable across releases
- Add email statistics reads under `email.stats`: the period summary, the daily and hourly time series, and the dimension breakdowns (by tag, category, sending IP, sending domain, recipient domain, mailbox provider, mailbox-provider region, template, location, client, bounce code, complaint type, and broadcast).
- **Breaking:** the Realtime webhook event type `realtime.subscription_count` is now `realtime.connection_count`, matching Bird's Realtime vocabulary (per channel it counts connections — one connection cannot subscribe twice). Realtime is in early access; the old event type had no GA consumers.
- Operations and fields now document their units, defaults, omission behavior, and per-value status meanings. Several descriptions were corrected to match actual behavior, including engagement-rate denominators, suppression prefix matching, and stored-content retention.
- Internal improvements.
- WhatsApp templates: create and list/get a workspace's own message templates. Reads now include a template id and an optional description; create takes a name, category, components, a WhatsApp language code, and an optional description; sending gained a named parameter name for named-parameter templates. Additive; no breaking change.

## 0.9.4

- `make test` no longer enables the race detector by default; the monorepo's CI still runs the suite with `-race`. Run `go test -race ./...` to opt in. No library code changed.

## 0.9.3

- Suppressions: `reason`, `origin`, and `applies_to` are now documented as growing vocabularies (open enums on the wire) — `origin` gained `unsubscribe_link`, a suppression created by the recipient through Bird's hosted unsubscribe page or its one-click link. Treat unknown values as informational rather than rejecting the record. Additive; no breaking change.

## 0.9.2

- Add voice call-event webhook types: `voice.call.initiated`, `voice.call.answered`, and `voice.call.ended` are now recognized event types with typed payloads. Additive; no breaking change.

## 0.9.1

- Documentation search results now carry a `Slug`, and a new `DocsPage` type describes a documentation page's full Markdown. Additive wire types for the public docs read/search operations; no new SDK method.

## 0.9.0

- **Breaking:** WhatsApp message reads now return `from` and `to` (each a phone number and/or business-scoped user ID) in place of `business` and `contact`, matching the SMS/email convention.

## 0.8.4

- **Breaking:** the contact list free-text filter is now `ContactListParams.Q` (was `Search`), matching the API's renamed `q` query parameter. Rename `Search:` to `Q:` at call sites.

## 0.8.3

- Documentation clarifications.

## 0.8.2

- Received messages and the `email.received` event now carry `Authentication` (`pass`/`fail`/`unknown`), a single summary of sender authentication; treat `unknown` as not verified. The `SpfPass`/`DkimPass`/`DmarcPass` fields remain. Additive; no breaking change.

## 0.8.1

- Add the WhatsApp webhook event types: `EventTypeWhatsappAccepted`, `EventTypeWhatsappSent`, `EventTypeWhatsappDelivered`, `EventTypeWhatsappRead`, and `EventTypeWhatsappFailed`. Additive; no breaking change.

## 0.8.0

- Add the sending domains collection: `Domains.Create`, `.Get`, `.List`, `.Update`, `.Delete`, and `.Verify`. Register a sending domain, publish the DNS records it returns, then verify until it is usable as a sender. Requires an API key with the `domains` scope.

## 0.7.6

- Clarify that `DocsSearchResult.Url` and `.DocUrl` are absolute URLs, matching `.MarkdownUrl` and the API's actual output. Documentation only; no API or behavior change.

## 0.7.5

- Add the Realtime webhook event types: `EventTypeRealtimeCacheChannels`, `EventTypeRealtimeChannelExistence`, `EventTypeRealtimeClientEvents`, `EventTypeRealtimePresence`, and `EventTypeRealtimeSubscriptionCount`. Additive; no breaking change.

## 0.7.4

- Contacts now carry `channels` (the channels a contact can be reached on) and audience members carry the `audiences` they belong to. Listing an audience's contacts gains an optional `search` filter (email substring). Additive response fields and an optional parameter; no breaking change.

## 0.7.3

- Correct the `Verify.Verifications.Check` documentation: an already-resolved verification is no longer checkable and returns a 404, not a result with `Success` false. Documentation only; no API or behavior change.

## 0.7.2

- WhatsApp failure detail now carries `MetaErrorCode`, the raw error code from the WhatsApp Cloud API, and a fuller `Description` sourced from Meta's error details. Additive response fields; no breaking change.

## 0.7.1

- Correct the error-code names shown in preview-feature field descriptions (regenerated from the API spec). Documentation only; no API or behavior change.

## 0.7.0

- Add the Verify product: `Verify.Verifications.Create` sends a one-time passcode to a recipient and `Verify.Verifications.Check` validates the code they submit.

## 0.6.0

- Add the WhatsApp channel: `Whatsapp.Send`, `.Get`, `.List`, `.ListEvents`. Add WhatsApp templates (read-only): `WhatsappTemplates.List`.

## 0.5.0

- Remove the email templates collection (`EmailTemplates.Create`, `.Get`, `.Update`, `.Delete`, `.Publish`, `.List`, `.ListVersions`, `.GetVersion`), added in 0.3.0. Template management is no longer part of the public API. Sending a published template with `Email.Send` (set `Template` to an `emt_…` ID or name handle) is unchanged.

## 0.4.1

- Add `Email.Cancel`: cancel a scheduled message before it sends. A message that already started sending, or was already canceled, returns a conflict error.
- Attribute the calling tool on every request via the `Bird-Caller` header, detected from the environment (no configuration).

## 0.4.0

- Add the contacts collection: `Contacts.Create`, `.Get`, `.List`, `.Update`, `.Delete`, and `.Batch` (bulk upsert by email). Requires an API key with the `email_marketing` scope.
- Add the audiences collection: `Audiences.Create`, `.Get`, `.List`, `.Update`, `.Delete`, plus membership `.ListContacts`, `.AddContacts`, `.RemoveContacts`, `.RemoveContact`.
- Add contact properties: `ContactProperties.Create`, `.Get`, `.List`, `.Update`, `.Archive`, `.Unarchive`.

## 0.3.0

- Add the SMS channel: `Sms.Send`, `Sms.SendBatch`, `Sms.Get`, `Sms.List`.
- Add SMS templates (read-only): `SmsTemplates.List`, `SmsTemplates.Get`.
- Add email templates: `EmailTemplates.Create`, `.Get`, `.Update`, `.Delete`, `.Publish`, `.List`, plus versions `.ListVersions` and `.GetVersion`.
- `Email.Send` can send a published template: set `Template` (an `emt_…` ID or name handle) with `Parameters` in place of inline `Subject`/`HTML`/`Text`.

## 0.2.2

- Rename the anonymous client-identity headers from `X-Bird-*` to `Bird-*` (the `X-` prefix is deprecated, RFC 6648). Same telemetry, new header names; no other behavior or API-surface change.

## 0.2.1

- Send anonymous `X-Bird-*` client-identity headers (surface, version, language, os, arch) on every request, so Bird can attribute API usage by surface. No personal data, credentials, or request content: just which Bird client and platform. Telemetry only; no behavior or API-surface change.

## 0.2.0

- Add batch email send: `Email.SendBatch`.

## 0.1.0

- Initial release: email send, webhook verification, pagination, typed errors.

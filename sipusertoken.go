package bird

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SIPUserTokenParams names the trunk signing key and the SIP user a token
// credential is signed for.
type SIPUserTokenParams struct {
	// Secret is the signing key's secret, as shown when the key was created:
	// bsk_<key number>_<key>. Keep it on your backend.
	Secret string
	// TrunkDomain is the trunk's SIP domain, such as
	// 01kxp5bb9qf878642atrf0xy5r.trunk.eu1.sip.bird.com.
	TrunkDomain string
	// ExternalID is the SIP user's external ID. Bird creates the SIP user on
	// its first registration. It is signed in lowercase, so IDs that differ
	// only by case are one SIP user: name it in lowercase everywhere else,
	// such as in routing data.
	ExternalID string
	// Lifetime is from 5 minutes to 7 days, in whole seconds. Zero means one hour.
	Lifetime time.Duration
}

// SIPUserCredential is what a browser or app connects to the WebRTC edge with.
// Its JSON form is what the client expects: return it as the response body.
type SIPUserCredential struct {
	WSURL     string    `json:"wsUrl"`
	SIPURI    string    `json:"sipUri"`
	AuthID    string    `json:"authId"`
	Password  string    `json:"password"`
	ExpiresAt time.Time `json:"expiresAt"`
}

var (
	sipUserExternalIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	sipTrunkDomainPattern    = regexp.MustCompile(`^[a-z0-9-]+\.trunk\.([a-z0-9-]+(?:\.[a-z0-9-]+)+)$`)
	sipSigningKeyPattern     = regexp.MustCompile(`^bsk_([0-9]{1,5})_([A-Za-z0-9_-]{43})$`)
)

// SignSIPUserToken signs a SIP user token credential for a browser or app. It
// is pure crypto: no request is sent, so sign as many as you like. Sign only
// for an end user your backend has authenticated, with the external ID taken
// from your own session, because anyone holding the secret can sign for any
// external ID.
func SignSIPUserToken(params SIPUserTokenParams) (SIPUserCredential, error) {
	return signSIPUserToken(params, time.Now())
}

func signSIPUserToken(params SIPUserTokenParams, now time.Time) (SIPUserCredential, error) {
	lifetime := params.Lifetime
	if lifetime == 0 {
		lifetime = time.Hour
	}
	if lifetime < 5*time.Minute || lifetime > 7*24*time.Hour || lifetime%time.Second != 0 {
		return SIPUserCredential{}, errors.New("bird: SIPUserTokenParams.Lifetime must be whole seconds from 5m to 168h")
	}
	// Bird lowercases the SIP username before checking the password, so sign the lowercase form.
	externalID := strings.ToLower(params.ExternalID)
	if !sipUserExternalIDPattern.MatchString(externalID) {
		return SIPUserCredential{}, errors.New("bird: SIPUserTokenParams.ExternalID must be 1 to 64 letters, digits, '.', '_' or '-', starting with a letter or digit")
	}
	domain := strings.ToLower(params.TrunkDomain)
	match := sipTrunkDomainPattern.FindStringSubmatch(domain)
	if match == nil {
		return SIPUserCredential{}, errors.New("bird: SIPUserTokenParams.TrunkDomain must be a trunk's SIP domain, like <id>.trunk.eu1.sip.bird.com")
	}
	datacenter := match[1]
	keyNumber, secret, ok := parseSIPSigningKey(params.Secret)
	if !ok {
		return SIPUserCredential{}, errors.New("bird: SIPUserTokenParams.Secret must be the signing key's secret as shown when it was created: bsk_<key number>_<key>")
	}

	issuedAt := now.Unix()
	expiresAt := issuedAt + int64(lifetime/time.Second)
	claims := make([]byte, 11)
	claims[0] = 2
	binary.BigEndian.PutUint16(claims[1:3], keyNumber)
	binary.BigEndian.PutUint32(claims[3:7], uint32(issuedAt))
	binary.BigEndian.PutUint32(claims[7:11], uint32(expiresAt))
	authID := strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(claims))

	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(domain + ":" + externalID + ":" + authID))
	return SIPUserCredential{
		// The trunk's datacenter is the label after ".trunk."; its edge is webrtc.<datacenter>.
		WSURL:     "wss://webrtc." + datacenter + "/u",
		SIPURI:    "sip:" + externalID + "@" + domain,
		AuthID:    authID,
		Password:  base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:15]),
		ExpiresAt: time.Unix(expiresAt, 0).UTC(),
	}, nil
}

func parseSIPSigningKey(raw string) (uint16, []byte, bool) {
	match := sipSigningKeyPattern.FindStringSubmatch(raw)
	if match == nil {
		return 0, nil, false
	}
	number, err := strconv.ParseUint(match[1], 10, 16)
	if err != nil {
		return 0, nil, false
	}
	secret, err := base64.RawURLEncoding.DecodeString(match[2])
	if err != nil || len(secret) != 32 {
		return 0, nil, false
	}
	return uint16(number), secret, true
}

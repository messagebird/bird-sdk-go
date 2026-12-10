package bird

import (
	"strings"
	"testing"
	"time"
)

const sipUserTokenVectorKey = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8"

// The test vector the SIP users guide published, which backend/internal/app/voice/sipusers/digest.go verifies.
var sipUserTokenVector = SIPUserTokenParams{
	Secret:      "bsk_1_" + sipUserTokenVectorKey,
	TrunkDomain: "01kxp5bb9qf878642atrf0xy5r.trunk.eu1.sip.bird.com",
	ExternalID:  "agent-1042",
	Lifetime:    time.Hour,
}

func TestSignSIPUserTokenMatchesThePublishedVector(t *testing.T) {
	params := sipUserTokenVector
	params.TrunkDomain = strings.ToUpper(params.TrunkDomain)
	params.ExternalID = strings.ToUpper(params.ExternalID)
	got, err := signSIPUserToken(params, time.Unix(1796115600, 0))
	if err != nil {
		t.Fatal(err)
	}
	want := SIPUserCredential{
		WSURL:     "wss://webrtc.eu1.sip.bird.com/u",
		SIPURI:    "sip:agent-1042@01kxp5bb9qf878642atrf0xy5r.trunk.eu1.sip.bird.com",
		AuthID:    "aiaac2yorsigwdu2ua",
		Password:  "jEINv6Zx7rrz87_SW4mv",
		ExpiresAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSignSIPUserTokenRefusesInvalidParams(t *testing.T) {
	for name, edit := range map[string]func(*SIPUserTokenParams){
		"short secret":    func(p *SIPUserTokenParams) { p.Secret = "too-short" },
		"bare secret":     func(p *SIPUserTokenParams) { p.Secret = sipUserTokenVectorKey },
		"key number":      func(p *SIPUserTokenParams) { p.Secret = "bsk_65536_" + sipUserTokenVectorKey },
		"no key number":   func(p *SIPUserTokenParams) { p.Secret = "bsk__" + sipUserTokenVectorKey },
		"short lifetime":  func(p *SIPUserTokenParams) { p.Lifetime = 299 * time.Second },
		"long lifetime":   func(p *SIPUserTokenParams) { p.Lifetime = 7*24*time.Hour + time.Second },
		"not a trunk":     func(p *SIPUserTokenParams) { p.TrunkDomain = "sip.example.com" },
		"no external ID":  func(p *SIPUserTokenParams) { p.ExternalID = "" },
		"bad external ID": func(p *SIPUserTokenParams) { p.ExternalID = "agent 1042" },
		"port":            func(p *SIPUserTokenParams) { p.TrunkDomain += ":5061" },
		"no region":       func(p *SIPUserTokenParams) { p.TrunkDomain = "abc.trunk." },
		"partial seconds": func(p *SIPUserTokenParams) { p.Lifetime = time.Hour + time.Millisecond },
	} {
		t.Run(name, func(t *testing.T) {
			params := sipUserTokenVector
			edit(&params)
			if _, err := SignSIPUserToken(params); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

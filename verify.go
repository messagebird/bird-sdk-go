package bird

// VerifyService is the Verify product namespace. Reach it via Client.Verify.
type VerifyService struct {
	// Verifications starts verifications and checks the passcodes recipients submit.
	Verifications *VerifyVerificationsService
	FlashCalls    *VerifyFlashCallsService
}

// VerifyVerificationsService starts a verification, sending a one-time passcode,
// and checks the passcode a recipient submits.
type VerifyVerificationsService struct{ resource }

// VerifyFlashCallsService creates Flash Calls and checks incoming caller numbers.
type VerifyFlashCallsService struct {
	resource
	Settings *VerifyFlashCallsSettingsService
}

// VerifyFlashCallsSettingsService manages workspace Flash destinations and spending.
type VerifyFlashCallsSettingsService struct{ resource }

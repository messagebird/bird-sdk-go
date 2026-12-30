package bird

// WhatsappNumbersService connects, reads, updates and disconnects the WhatsApp
// numbers this workspace can send from. Reach it via
// Client.Whatsapp.Numbers.
type WhatsappNumbersService struct {
	resource

	// Profile reads the business profile WhatsApp shows to people a number messages.
	Profile *WhatsappNumbersProfileService

	// Calling reads and changes whether people can call a number, and when.
	Calling *WhatsappNumbersCallingService
}

// WhatsappNumbersProfileService reads one number's business profile. Reach it
// via Client.Whatsapp.Numbers.Profile.
type WhatsappNumbersProfileService struct{ resource }

// WhatsappNumbersCallingService reads and changes one number's calling
// settings. Reach it via Client.Whatsapp.Numbers.Calling.
type WhatsappNumbersCallingService struct{ resource }

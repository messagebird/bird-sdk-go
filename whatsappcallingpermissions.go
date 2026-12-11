package bird

// WhatsappCallingPermissionsService reads the live permissions contacts have
// given your WhatsApp numbers to call them. Contacts grant and withdraw them,
// so the service only reads. Reach it via Client.Whatsapp.CallingPermissions.
type WhatsappCallingPermissionsService struct{ resource }

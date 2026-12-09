package application

import "context"

type AdultPINDelivery string

const (
	AdultPINDeliveryAccepted AdultPINDelivery = "DELIVERY_ACCEPTED"
	AdultPINDeliveryDevOnly  AdultPINDelivery = "DEV_ONLY_NOT_SENT"
)

// AdultPinNotifier is an outbound boundary. Accepted means a provider accepted
// the request, not that WhatsApp confirmed delivery to the recipient.
type AdultPinNotifier interface {
	NotifyAdultPIN(context.Context, string, string) (AdultPINDelivery, error)
}

type AdultPINGeneration struct {
	Delivery   AdultPINDelivery `json:"delivery"`
	DevOnlyPIN string           `json:"dev_only_pin,omitempty"`
}

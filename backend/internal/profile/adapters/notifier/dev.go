package notifier

import (
	"context"
	"errors"
	"strings"

	"tecnocable-go/backend/internal/profile/application"
)

// DevNotifier deliberately does not claim delivery. It only accepts the
// configured Dev/Staging recipient; a real WhatsApp provider replaces it in
// production.
type DevNotifier struct{ recipient string }

func NewDevNotifier(recipient string) DevNotifier {
	return DevNotifier{recipient: strings.TrimSpace(recipient)}
}

func (notifier DevNotifier) NotifyAdultPIN(_ context.Context, recipient, pin string) (application.AdultPINDelivery, error) {
	if notifier.recipient == "" || strings.TrimSpace(recipient) != notifier.recipient || len(pin) != 6 || !decimal(pin) {
		return "", errors.New("DEV_ONLY WhatsApp delivery unavailable")
	}
	return application.AdultPINDeliveryDevOnly, nil
}

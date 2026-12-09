package notifier

import (
	"context"
	"testing"

	"tecnocable-go/backend/internal/profile/application"
)

func TestDevNotifierAcceptsOnlyConfiguredRecipientAndSixDigitPIN(t *testing.T) {
	notifier := NewDevNotifier("test-recipient")
	delivery, err := notifier.NotifyAdultPIN(context.Background(), "test-recipient", "001234")
	if err != nil || delivery != application.AdultPINDeliveryDevOnly {
		t.Fatalf("six digit delivery = %q, %v", delivery, err)
	}
	for _, test := range []struct{ recipient, pin string }{
		{"other-recipient", "001234"},
		{"test-recipient", "1234"},
		{"test-recipient", "1234567"},
		{"test-recipient", "12345x"},
	} {
		if _, err := notifier.NotifyAdultPIN(context.Background(), test.recipient, test.pin); err == nil {
			t.Fatalf("accepted recipient %q and pin length %d", test.recipient, len(test.pin))
		}
	}
}

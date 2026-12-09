package notifier

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"tecnocable-go/backend/internal/profile/application"
)

func TestWhatsAppSignsExactBodyAndCustomerIdentity(t *testing.T) {
	const secret = "test-secret-not-for-production"
	const pin = "482913"
	const customerRef = "10916"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api_wt_new_tc_v2/enviar_pin_whatsapp.php" {
			t.Errorf("method/path: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		var payload map[string]string
		if err := json.Unmarshal(body, &payload); err != nil || len(payload) != 2 || payload["pin"] != pin || payload["id_user"] != customerRef {
			t.Errorf("incorrect request body")
			w.WriteHeader(400)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Content-Type") != "application/json" {
			t.Error("authorization or content type missing")
			w.WriteHeader(400)
			return
		}
		ts := r.Header.Get("X-TC-Timestamp")
		if _, err := strconv.ParseInt(ts, 10, 64); err != nil {
			t.Error("invalid timestamp")
			w.WriteHeader(400)
			return
		}
		nonce := r.Header.Get("X-TC-Nonce")
		if len(nonce) != 32 {
			t.Error("invalid nonce")
			w.WriteHeader(400)
			return
		}
		sum := sha256.Sum256(body)
		message := strings.Join([]string{ts, nonce, "POST", "api_wt_new_tc_v2/enviar_pin_whatsapp.php", hex.EncodeToString(sum[:])}, "\n")
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(message))
		if !hmac.Equal([]byte(r.Header.Get("X-TC-Signature")), []byte(hex.EncodeToString(mac.Sum(nil)))) {
			t.Error("incorrect signature")
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"estado":"1","id_user":"10916","telefono":"masked","wamid":"accepted"}`)
	}))
	defer server.Close()
	notifier, err := NewWhatsAppNotifier(server.URL+"/api_wt_new_tc_v2/enviar_pin_whatsapp.php", "test-token", secret, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	notifier.now = func() time.Time { return time.Unix(1763500000, 0) }
	notifier.random = strings.NewReader("abcdefghijklmnop")
	delivery, err := notifier.NotifyAdultPIN(context.Background(), customerRef, pin)
	if err != nil || delivery != application.AdultPINDeliveryAccepted {
		t.Fatalf("delivery=%s error=%v", delivery, err)
	}
}

func TestWhatsAppRejectsUnsafeInputAndProviderFailure(t *testing.T) {
	if _, err := NewWhatsAppNotifier("http://example.com/api_wt_new_tc_v2/enviar_pin_whatsapp.php", "token", "secret", nil); err == nil {
		t.Fatal("HTTP endpoint accepted")
	}
	if _, err := NewWhatsAppNotifier("https://example.com/api_wt_new_tc_v2/enviar_pin_whatsapp.php", "", "secret", nil); err == nil {
		t.Fatal("missing token accepted")
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"estado":"0","id_user":"10916"}`)
	}))
	defer server.Close()
	notifier, err := NewWhatsAppNotifier(server.URL+"/api_wt_new_tc_v2/enviar_pin_whatsapp.php", "token", "secret", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := notifier.NotifyAdultPIN(context.Background(), "service-a", "482913"); err == nil {
		t.Fatal("non-numeric customer identity accepted")
	}
	if _, err := notifier.NotifyAdultPIN(context.Background(), "10916", "123x"); err == nil {
		t.Fatal("invalid PIN accepted")
	}
	if _, err := notifier.NotifyAdultPIN(context.Background(), "10916", "482913"); err == nil {
		t.Fatal("provider failure accepted")
	}
}

func TestWhatsAppRejectsWrongPINLengthBeforeCallingProvider(t *testing.T) {
	requests := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	notifier, err := NewWhatsAppNotifier(server.URL+"/api_wt_new_tc_v2/enviar_pin_whatsapp.php", "test-token", "test-secret", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	for _, pin := range []string{"1234", "1234567"} {
		if _, err := notifier.NotifyAdultPIN(context.Background(), "10916", pin); err == nil {
			t.Fatalf("provider was called for %d-digit PIN", len(pin))
		}
	}
	if requests != 0 {
		t.Fatal("provider was called for a wrong-length PIN")
	}
}

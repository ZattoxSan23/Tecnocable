package notifier

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tecnocable-go/backend/internal/profile/application"
)

const whatsAppRoute = "api_wt_new_tc_v2/enviar_pin_whatsapp.php"

// WhatsAppNotifier sends a PIN only from the Go backend; never expose its key to TV clients.
type WhatsAppNotifier struct {
	endpoint string
	key      string
	secret   string
	client   *http.Client
	now      func() time.Time
	random   io.Reader
}

func NewWhatsAppNotifier(endpoint, key, secret string, client *http.Client) (WhatsAppNotifier, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "/"+whatsAppRoute || strings.TrimSpace(key) == "" || strings.TrimSpace(secret) == "" {
		return WhatsAppNotifier{}, errors.New("invalid WhatsApp provider configuration")
	}
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	safeClient := *client
	safeClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if safeClient.Timeout == 0 {
		safeClient.Timeout = 8 * time.Second
	}
	return WhatsAppNotifier{endpoint: endpoint, key: key, secret: secret, client: &safeClient, now: time.Now, random: rand.Reader}, nil
}

func (n WhatsAppNotifier) NotifyAdultPIN(ctx context.Context, customerRef, pin string) (application.AdultPINDelivery, error) {
	if len(customerRef) == 0 || len(customerRef) > 128 || !decimal(customerRef) || len(pin) != 6 || !decimal(pin) {
		return "", errors.New("invalid WhatsApp destination or PIN")
	}
	body, err := json.Marshal(struct {
		PIN    string `json:"pin"`
		UserID string `json:"id_user"`
	}{pin, customerRef})
	if err != nil {
		return "", err
	}
	nonce := make([]byte, 16)
	if _, err = io.ReadFull(n.random, nonce); err != nil {
		return "", errors.New("WhatsApp nonce unavailable")
	}
	timestamp := strconv.FormatInt(n.now().Unix(), 10)
	digest := sha256.Sum256(body)
	message := strings.Join([]string{timestamp, hex.EncodeToString(nonce), "POST", whatsAppRoute, hex.EncodeToString(digest[:])}, "\n")
	mac := hmac.New(sha256.New, []byte(n.secret))
	_, _ = mac.Write([]byte(message))
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, n.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", errors.New("WhatsApp request unavailable")
	}
	request.Header.Set("Authorization", "Bearer "+n.key)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-TC-Timestamp", timestamp)
	request.Header.Set("X-TC-Nonce", hex.EncodeToString(nonce))
	request.Header.Set("X-TC-Signature", hex.EncodeToString(mac.Sum(nil)))
	response, err := n.client.Do(request)
	if err != nil {
		return "", errors.New("WhatsApp provider unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", errors.New("WhatsApp provider rejected delivery")
	}
	var result struct {
		Status    string `json:"estado"`
		UserID    string `json:"id_user"`
		MessageID string `json:"wamid"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 4<<10))
	if err := decoder.Decode(&result); err != nil || result.Status != "1" || result.UserID != customerRef || result.MessageID == "" {
		return "", errors.New("WhatsApp provider did not confirm acceptance")
	}
	return application.AdultPINDeliveryAccepted, nil
}

func decimal(value string) bool {
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

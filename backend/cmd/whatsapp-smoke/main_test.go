package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSmokeRequiresExplicitSendAndDoesNotRevealPIN(t *testing.T) {
	requests := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	vars := map[string]string{
		"TC_API_BASE": server.URL + "/api_wt_new_tc_v2", "TC_API_SIGN_HOSTS": "127.0.0.1",
		"TC_API_TOKEN": "test-token", "TC_API_SECRET": "test-secret",
	}
	getenv := func(key string) string { return vars[key] }
	var output bytes.Buffer
	if err := run([]string{"--id-user", "10916"}, getenv, server.Client(), &output); err == nil || requests != 0 {
		t.Fatalf("request without --send: error=%v requests=%d", err, requests)
	}
	if err := run([]string{"--send", "--id-user", "not-a-number"}, getenv, server.Client(), &output); err == nil || requests != 0 {
		t.Fatalf("invalid destination: error=%v requests=%d", err, requests)
	}
	vars["TC_API_TOKEN"] = ""
	if err := run([]string{"--send", "--id-user", "10916"}, getenv, server.Client(), &output); err == nil || requests != 0 {
		t.Fatalf("missing credentials: error=%v requests=%d", err, requests)
	}
	vars["TC_API_TOKEN"] = "test-token"
	vars["TC_API_SIGN_HOSTS"] = "wrong-host.example"
	if err := run([]string{"--send", "--id-user", "10916"}, getenv, server.Client(), &output); err == nil || requests != 0 {
		t.Fatalf("wrong signing host: error=%v requests=%d", err, requests)
	}
}

func TestSmokeSendsOneSignedSixDigitPINWithProviderID(t *testing.T) {
	requests := 0
	var sentPIN string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodPost || r.URL.Path != "/api_wt_new_tc_v2/enviar_pin_whatsapp.php" {
			t.Errorf("method/path: %s %s", r.Method, r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		var payload map[string]string
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Error(err)
		}
		if len(payload) != 2 || payload["id_user"] != "10916" || len(payload["pin"]) != 6 || r.Header.Get("X-TC-Signature") == "" {
			t.Errorf("invalid payload or signature")
		}
		sentPIN = payload["pin"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"estado":"1","id_user":"10916","wamid":"accepted"}`)
	}))
	defer server.Close()
	vars := map[string]string{
		"TC_API_BASE": server.URL + "/api_wt_new_tc_v2", "TC_API_SIGN_HOSTS": "127.0.0.1",
		"TC_API_TOKEN": "test-token", "TC_API_SECRET": "test-secret",
	}
	var output bytes.Buffer
	if err := run([]string{"--send", "--id-user", "10916"}, func(key string) string { return vars[key] }, server.Client(), &output); err != nil {
		t.Fatal(err)
	}
	if requests != 1 || sentPIN == "" || strings.Contains(output.String(), sentPIN) || strings.Contains(output.String(), "test-token") || strings.Contains(output.String(), "10916") {
		t.Fatalf("unexpected requests or sensitive output: requests=%d output-redacted=%t", requests, output.Len() == 0)
	}
}

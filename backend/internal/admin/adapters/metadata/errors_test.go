package metadata

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestProviderErrorsDoNotLeakAPIKeys(t *testing.T) {
	err := safeProviderError(&url.Error{Op: "Get", URL: "https://provider.test/?apikey=secret-value", Err: errors.New("timeout")})
	if strings.Contains(err.Error(), "secret-value") || strings.Contains(err.Error(), "apikey") {
		t.Fatalf("credential leaked: %v", err)
	}
	if !strings.Contains(err.Error(), "timeout") {
		t.Fatal("missing actionable cause")
	}
}

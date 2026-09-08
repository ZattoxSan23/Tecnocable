package token

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"tecnocable-go/backend/internal/auth/application"
)

type refreshRepositorySpy struct {
	saved application.RefreshTokenRecord
}

func (spy *refreshRepositorySpy) Save(_ context.Context, token application.RefreshTokenRecord) error {
	spy.saved = token
	return nil
}

func TestServiceIssuesSignedAccessAndOpaqueRefreshToken(t *testing.T) {
	now := time.Date(2026, time.August, 25, 20, 0, 0, 0, time.UTC)
	randomBytes := bytes.Repeat([]byte{0x2a}, 32)
	repository := &refreshRepositorySpy{}
	service := NewService(
		[]byte("a-signing-secret-with-at-least-32-bytes"),
		15*time.Minute,
		720*time.Hour,
		repository,
		func() time.Time { return now },
		bytes.NewReader(randomBytes),
	)

	issued, err := service.Issue(context.Background(), "customer-123")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	parsed, err := jwt.Parse(issued.AccessToken, func(token *jwt.Token) (any, error) {
		return []byte("a-signing-secret-with-at-least-32-bytes"), nil
	}, jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil || !parsed.Valid {
		t.Fatalf("access token is invalid: token=%v error=%v", parsed, err)
	}
	subject, err := parsed.Claims.GetSubject()
	if err != nil || subject != "customer-123" {
		t.Fatalf("subject = %q, error = %v", subject, err)
	}
	if issued.ExpiresAt != now.Add(15*time.Minute) {
		t.Fatalf("access expiry = %v", issued.ExpiresAt)
	}
	if issued.RefreshToken == "" {
		t.Fatal("refresh token must not be empty")
	}
	expectedHash := sha256.Sum256([]byte(issued.RefreshToken))
	if !bytes.Equal(repository.saved.TokenHash, expectedHash[:]) {
		t.Fatalf("stored hash does not match issued refresh token")
	}
	if repository.saved.ExpiresAt != now.Add(720*time.Hour) {
		t.Fatalf("refresh expiry = %v", repository.saved.ExpiresAt)
	}
}

func TestVerifyReturnsCustomerReferenceFromSignedAccessToken(t *testing.T) {
	repository := &refreshRepositorySpy{}
	clock := time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC)
	service := NewService([]byte("test-secret-with-enough-entropy"), 15*time.Minute, 30*24*time.Hour, repository, func() time.Time { return clock }, bytes.NewReader(make([]byte, 64)))
	tokens, err := service.Issue(context.Background(), "customer-123")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	customerRef, err := service.Verify(tokens.AccessToken)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if customerRef != "customer-123" {
		t.Fatalf("Verify() = %q, want customer-123", customerRef)
	}
}

func TestVerifyRejectsExpiredOrDifferentlySignedTokens(t *testing.T) {
	repository := &refreshRepositorySpy{}
	issueTime := time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC)
	service := NewService([]byte("correct-secret"), time.Minute, time.Hour, repository, func() time.Time { return issueTime }, bytes.NewReader(make([]byte, 64)))
	tokens, err := service.Issue(context.Background(), "customer-123")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	service.now = func() time.Time { return issueTime.Add(2 * time.Minute) }
	if _, err := service.Verify(tokens.AccessToken); err == nil {
		t.Fatal("Verify() accepted expired token")
	}
	other := NewService([]byte("other-secret"), time.Minute, time.Hour, repository, func() time.Time { return issueTime }, bytes.NewReader(make([]byte, 64)))
	if _, err := other.Verify(tokens.AccessToken); err == nil {
		t.Fatal("Verify() accepted token signed with another secret")
	}
}

func TestServiceIssuesAdminAccessTokenThatCannotBeUsedAsCustomerToken(t *testing.T) {
	repository := &refreshRepositorySpy{}
	service := NewService([]byte("test-secret"), time.Minute, time.Hour, repository, time.Now, bytes.NewReader(make([]byte, 32)))

	accessToken, err := service.IssueAdmin("admin-1", "CONTENT_MANAGER")
	if err != nil {
		t.Fatalf("IssueAdmin() error = %v", err)
	}
	identity, err := service.VerifyAdmin(accessToken)
	if err != nil || identity.ID != "admin-1" || identity.Role != "CONTENT_MANAGER" {
		t.Fatalf("VerifyAdmin() = %#v, %v", identity, err)
	}
	if _, err := service.Verify(accessToken); err == nil {
		t.Fatal("customer Verify accepted an admin token")
	}
}

package token

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

type refreshRepositorySpy struct {
	saved application.RefreshTokenRecord
	used  bool
}

func (spy *refreshRepositorySpy) Save(_ context.Context, token application.RefreshTokenRecord) error {
	spy.saved = token
	spy.used = false
	return nil
}

func (spy *refreshRepositorySpy) Consume(_ context.Context, hash []byte, now time.Time) (string, error) {
	if spy.used || !bytes.Equal(hash, spy.saved.TokenHash) || !spy.saved.ExpiresAt.After(now) {
		return "", application.ErrInvalidRefreshToken
	}
	spy.used = true
	return spy.saved.CustomerRef, nil
}

type customerLookupStub struct {
	status domain.CustomerStatus
	err    error
}

func (stub customerLookupStub) FindByRef(_ context.Context, ref string) (domain.CustomerSnapshot, error) {
	return domain.CustomerSnapshot{CustomerRef: ref, Status: stub.status}, stub.err
}

func refreshTestService(t *testing.T) (Service, application.IssuedTokens, *refreshRepositorySpy) {
	t.Helper()
	repository := &refreshRepositorySpy{}
	now := time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)
	random := append(bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 64)...)
	service := NewService([]byte("refresh-test-secret"), time.Minute, time.Hour, repository,
		func() time.Time { return now }, bytes.NewReader(random), customerLookupStub{status: domain.CustomerActive})
	issued, err := service.Issue(context.Background(), "customer-1")
	if err != nil {
		t.Fatal(err)
	}
	return service, issued, repository
}

func TestRefreshRotatesTokensAndRejectsReuse(t *testing.T) {
	service, old, repository := refreshTestService(t)
	rotated, err := service.Refresh(context.Background(), old.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.AccessToken == old.AccessToken || rotated.RefreshToken == old.RefreshToken {
		t.Fatal("refresh must rotate both credentials")
	}
	if ref, err := service.Verify(rotated.AccessToken); err != nil || ref != "customer-1" {
		t.Fatalf("rotated access identity=%q error=%v", ref, err)
	}
	hash := sha256.Sum256([]byte(rotated.RefreshToken))
	if !bytes.Equal(repository.saved.TokenHash, hash[:]) {
		t.Fatal("only SHA-256 refresh hash must be stored")
	}
	if _, err := service.Refresh(context.Background(), old.RefreshToken); !errors.Is(err, application.ErrInvalidRefreshToken) {
		t.Fatalf("replay error=%v", err)
	}
}

func TestRefreshRejectsExpiredUnknownAndEmptyTokens(t *testing.T) {
	for _, scenario := range []string{"expired", "unknown", "empty"} {
		t.Run(scenario, func(t *testing.T) {
			service, issued, repository := refreshTestService(t)
			raw := issued.RefreshToken
			switch scenario {
			case "expired":
				service.now = func() time.Time { return repository.saved.ExpiresAt }
			case "unknown":
				raw = "unknown"
			case "empty":
				raw = ""
			}
			if _, err := service.Refresh(context.Background(), raw); !errors.Is(err, application.ErrInvalidRefreshToken) {
				t.Fatalf("Refresh() error=%v", err)
			}
		})
	}
}

func TestRefreshRejectsInactiveAndMissingCustomers(t *testing.T) {
	for _, scenario := range []struct {
		name     string
		customer customerLookupStub
		want     error
	}{
		{"suspended", customerLookupStub{status: domain.CustomerSuspended}, application.ErrCustomerInactive},
		{"cancelled", customerLookupStub{status: domain.CustomerCancelled}, application.ErrCustomerInactive},
		{"missing", customerLookupStub{err: domain.ErrCustomerNotFound}, application.ErrInvalidRefreshToken},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			service, issued, repository := refreshTestService(t)
			service.customers = scenario.customer
			if _, err := service.Refresh(context.Background(), issued.RefreshToken); !errors.Is(err, scenario.want) {
				t.Fatalf("Refresh() error=%v, want %v", err, scenario.want)
			}
			if !repository.used {
				t.Fatal("rejected account must not retain the consumed token")
			}
		})
	}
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
		customerLookupStub{status: domain.CustomerActive},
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
	service := NewService([]byte("test-secret-with-enough-entropy"), 15*time.Minute, 30*24*time.Hour, repository, func() time.Time { return clock }, bytes.NewReader(make([]byte, 64)), customerLookupStub{status: domain.CustomerActive})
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
	service := NewService([]byte("correct-secret"), time.Minute, time.Hour, repository, func() time.Time { return issueTime }, bytes.NewReader(make([]byte, 64)), customerLookupStub{status: domain.CustomerActive})
	tokens, err := service.Issue(context.Background(), "customer-123")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	service.now = func() time.Time { return issueTime.Add(2 * time.Minute) }
	if _, err := service.Verify(tokens.AccessToken); err == nil {
		t.Fatal("Verify() accepted expired token")
	}
	other := NewService([]byte("other-secret"), time.Minute, time.Hour, repository, func() time.Time { return issueTime }, bytes.NewReader(make([]byte, 64)), customerLookupStub{status: domain.CustomerActive})
	if _, err := other.Verify(tokens.AccessToken); err == nil {
		t.Fatal("Verify() accepted token signed with another secret")
	}
}

func TestServiceIssuesAdminAccessTokenThatCannotBeUsedAsCustomerToken(t *testing.T) {
	repository := &refreshRepositorySpy{}
	service := NewService([]byte("test-secret"), time.Minute, time.Hour, repository, time.Now, bytes.NewReader(make([]byte, 32)), customerLookupStub{status: domain.CustomerActive})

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

func TestServiceIssuesDedicatedAdminRefreshToken(t *testing.T) {
	now := time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)
	service := NewService([]byte("test-secret"), time.Minute, 30*24*time.Hour, &refreshRepositorySpy{}, func() time.Time { return now }, bytes.NewReader(make([]byte, 32)), customerLookupStub{status: domain.CustomerActive})

	refreshToken, expiresAt, err := service.IssueAdminRefresh("admin-1")
	if err != nil || !expiresAt.Equal(now.Add(30*24*time.Hour)) {
		t.Fatalf("IssueAdminRefresh() expires=%v error=%v", expiresAt, err)
	}
	adminID, err := service.VerifyAdminRefresh(refreshToken)
	if err != nil || adminID != "admin-1" {
		t.Fatalf("VerifyAdminRefresh() = %q, %v", adminID, err)
	}
	if _, err := service.VerifyAdmin(refreshToken); err == nil {
		t.Fatal("admin access verifier accepted an admin refresh token")
	}
}

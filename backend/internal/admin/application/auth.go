package application

import (
	"context"
	"errors"
	"time"

	"tecnocable-go/backend/internal/admin/domain"
)

var ErrInvalidAdminCredentials = errors.New("invalid administrator credentials")
var ErrInvalidAdminSession = errors.New("invalid administrator session")

type AdminSession struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type AdminStore interface {
	FindAdminByUsername(ctx context.Context, username string) (domain.Admin, string, error)
	FindAdminByID(ctx context.Context, id string) (domain.Admin, error)
}
type PasswordVerifier interface {
	VerifyPassword(encoded, raw string) bool
}
type AdminTokenIssuer interface {
	IssueAdmin(adminID, role string) (string, error)
	IssueAdminRefresh(adminID string) (string, time.Time, error)
	VerifyAdminRefresh(token string) (string, error)
}

type AuthService struct {
	store    AdminStore
	verifier PasswordVerifier
	tokens   AdminTokenIssuer
}

func NewAuthService(store AdminStore, verifier PasswordVerifier, tokens AdminTokenIssuer) AuthService {
	return AuthService{store: store, verifier: verifier, tokens: tokens}
}
func (service AuthService) Login(ctx context.Context, username, password string) (AdminSession, domain.Admin, error) {
	admin, hash, err := service.store.FindAdminByUsername(ctx, username)
	if err != nil || !admin.Active || !admin.Role.Valid() || !service.verifier.VerifyPassword(hash, password) {
		return AdminSession{}, domain.Admin{}, ErrInvalidAdminCredentials
	}
	session, err := service.issue(admin)
	return session, admin, err
}

func (service AuthService) Refresh(ctx context.Context, refreshToken string) (AdminSession, domain.Admin, error) {
	adminID, err := service.tokens.VerifyAdminRefresh(refreshToken)
	if err != nil {
		return AdminSession{}, domain.Admin{}, ErrInvalidAdminSession
	}
	admin, err := service.store.FindAdminByID(ctx, adminID)
	if err != nil || !admin.Active || !admin.Role.Valid() {
		return AdminSession{}, domain.Admin{}, ErrInvalidAdminSession
	}
	session, err := service.issue(admin)
	return session, admin, err
}

func (service AuthService) issue(admin domain.Admin) (AdminSession, error) {
	accessToken, err := service.tokens.IssueAdmin(admin.ID, string(admin.Role))
	if err != nil {
		return AdminSession{}, err
	}
	refreshToken, refreshExpiresAt, err := service.tokens.IssueAdminRefresh(admin.ID)
	if err != nil {
		return AdminSession{}, err
	}
	return AdminSession{AccessToken: accessToken, RefreshToken: refreshToken, RefreshExpiresAt: refreshExpiresAt}, nil
}

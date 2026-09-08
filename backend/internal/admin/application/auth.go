package application

import (
	"context"
	"errors"

	"tecnocable-go/backend/internal/admin/domain"
)

var ErrInvalidAdminCredentials = errors.New("invalid administrator credentials")

type AdminStore interface {
	FindAdminByUsername(ctx context.Context, username string) (domain.Admin, string, error)
}
type PasswordVerifier interface {
	VerifyPassword(encoded, raw string) bool
}
type AdminTokenIssuer interface {
	IssueAdmin(adminID, role string) (string, error)
}

type AuthService struct {
	store    AdminStore
	verifier PasswordVerifier
	tokens   AdminTokenIssuer
}

func NewAuthService(store AdminStore, verifier PasswordVerifier, tokens AdminTokenIssuer) AuthService {
	return AuthService{store: store, verifier: verifier, tokens: tokens}
}
func (service AuthService) Login(ctx context.Context, username, password string) (string, domain.Admin, error) {
	admin, hash, err := service.store.FindAdminByUsername(ctx, username)
	if err != nil || !admin.Active || !admin.Role.Valid() || !service.verifier.VerifyPassword(hash, password) {
		return "", domain.Admin{}, ErrInvalidAdminCredentials
	}
	accessToken, err := service.tokens.IssueAdmin(admin.ID, string(admin.Role))
	if err != nil {
		return "", domain.Admin{}, err
	}
	return accessToken, admin, nil
}

package application

import (
	"context"
	"tecnocable-go/backend/internal/auth/domain"
)

type Repository interface { ListOwned(context.Context, string) ([]domain.Profile, error) }
type Service struct{ profiles Repository }
func NewService(profiles Repository) Service { return Service{profiles: profiles} }
func (service Service) List(ctx context.Context, customerRef string) ([]domain.Profile, error) { return service.profiles.ListOwned(ctx, customerRef) }

package application

import (
	"context"

	"tecnocable-go/backend/internal/catalog/domain"
)

type ChannelRepository interface {
	ListAuthorized(ctx context.Context, customerRef, profileID string) ([]domain.Channel, error)
	GetAuthorized(ctx context.Context, customerRef, profileID, channelID string) (domain.Channel, error)
	ListCategories(ctx context.Context, customerRef, profileID string) ([]domain.Category, error)
}

func (service Service) ListCategories(ctx context.Context, customerRef, profileID string) ([]domain.Category, error) {
	return service.channels.ListCategories(ctx, customerRef, profileID)
}

type Service struct{ channels ChannelRepository }

func NewService(channels ChannelRepository) Service { return Service{channels: channels} }

func (service Service) ListChannels(ctx context.Context, customerRef, profileID string) ([]domain.Channel, error) {
	return service.channels.ListAuthorized(ctx, customerRef, profileID)
}

func (service Service) GetChannel(ctx context.Context, customerRef, profileID, channelID string) (domain.Channel, error) {
	return service.channels.GetAuthorized(ctx, customerRef, profileID, channelID)
}

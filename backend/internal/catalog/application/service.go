package application

import (
	"context"

	"tecnocable-go/backend/internal/catalog/domain"
)

type ChannelRepository interface {
	ListAuthorized(ctx context.Context, query Query) ([]domain.Channel, error)
	GetAuthorized(ctx context.Context, query Query, channelID string) (domain.Channel, error)
	ListCategories(ctx context.Context, query Query) ([]domain.Category, error)
}

func (service Service) ListCategories(ctx context.Context, query Query) ([]domain.Category, error) {
	return service.channels.ListCategories(ctx, query)
}

type Service struct{ channels ChannelRepository }

func NewService(channels ChannelRepository) Service { return Service{channels: channels} }

func (service Service) ListChannels(ctx context.Context, query Query) ([]domain.Channel, error) {
	return service.channels.ListAuthorized(ctx, query)
}

func (service Service) GetChannel(ctx context.Context, query Query, channelID string) (domain.Channel, error) {
	return service.channels.GetAuthorized(ctx, query, channelID)
}

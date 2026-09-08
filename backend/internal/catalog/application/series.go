package application

import (
	"context"
	"tecnocable-go/backend/internal/catalog/domain"
)

type SeriesRepository interface {
	ListSeries(context.Context, string, string) ([]domain.Series, error)
	GetSeriesDetail(context.Context, string, string, string) (domain.SeriesDetail, error)
	GetEpisode(context.Context, string, string, string) (domain.Episode, error)
	GetNextEpisode(context.Context, string, string, string) (domain.Episode, error)
}
type SeriesService struct{ repository SeriesRepository }

func NewSeriesService(repository SeriesRepository) SeriesService { return SeriesService{repository} }
func (service SeriesService) ListSeries(ctx context.Context, customerRef, profileID string) ([]domain.Series, error) {
	return service.repository.ListSeries(ctx, customerRef, profileID)
}
func (service SeriesService) GetSeriesDetail(ctx context.Context, customerRef, profileID, id string) (domain.SeriesDetail, error) {
	return service.repository.GetSeriesDetail(ctx, customerRef, profileID, id)
}
func (service SeriesService) GetSimilarSeries(ctx context.Context, customerRef, profileID, id string) ([]domain.Series, error) {
	items, err := service.repository.ListSeries(ctx, customerRef, profileID)
	if err != nil {
		return nil, err
	}
	similar := make([]domain.Series, 0, 6)
	for _, item := range items {
		if item.ID == id {
			continue
		}
		similar = append(similar, item)
		if len(similar) == 6 {
			break
		}
	}
	return similar, nil
}
func (service SeriesService) GetEpisode(ctx context.Context, customerRef, profileID, id string) (domain.Episode, error) {
	return service.repository.GetEpisode(ctx, customerRef, profileID, id)
}
func (service SeriesService) GetNextEpisode(ctx context.Context, customerRef, profileID, id string) (domain.Episode, error) {
	return service.repository.GetNextEpisode(ctx, customerRef, profileID, id)
}

package application

import (
	"context"
	"tecnocable-go/backend/internal/catalog/domain"
)

type SeriesRepository interface {
	ListSeries(context.Context, Query) ([]domain.Series, error)
	GetSeriesDetail(context.Context, Query, string) (domain.SeriesDetail, error)
	GetEpisode(context.Context, Query, string) (domain.Episode, error)
	GetNextEpisode(context.Context, Query, string) (domain.Episode, error)
}
type SeriesService struct{ repository SeriesRepository }

func NewSeriesService(repository SeriesRepository) SeriesService { return SeriesService{repository} }
func (service SeriesService) ListSeries(ctx context.Context, query Query) ([]domain.Series, error) {
	return service.repository.ListSeries(ctx, query)
}
func (service SeriesService) GetSeriesDetail(ctx context.Context, query Query, id string) (domain.SeriesDetail, error) {
	return service.repository.GetSeriesDetail(ctx, query, id)
}
func (service SeriesService) GetSimilarSeries(ctx context.Context, query Query, id string) ([]domain.Series, error) {
	items, err := service.repository.ListSeries(ctx, query)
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
func (service SeriesService) GetEpisode(ctx context.Context, query Query, id string) (domain.Episode, error) {
	return service.repository.GetEpisode(ctx, query, id)
}
func (service SeriesService) GetNextEpisode(ctx context.Context, query Query, id string) (domain.Episode, error) {
	return service.repository.GetNextEpisode(ctx, query, id)
}

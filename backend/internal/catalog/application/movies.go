package application

import (
	"context"

	"tecnocable-go/backend/internal/catalog/domain"
)

type MovieRepository interface {
	ListMovies(ctx context.Context, query Query) ([]domain.Movie, error)
	GetMovie(ctx context.Context, query Query, movieID string) (domain.Movie, error)
	ListTopMovies(ctx context.Context, query Query, limit int) ([]domain.RankedMovie, error)
}

type MovieService struct{ movies MovieRepository }

func NewMovieService(movies MovieRepository) MovieService { return MovieService{movies: movies} }

func (service MovieService) ListMovies(ctx context.Context, query Query) ([]domain.Movie, error) {
	return service.movies.ListMovies(ctx, query)
}

func (service MovieService) GetMovie(ctx context.Context, query Query, movieID string) (domain.Movie, error) {
	return service.movies.GetMovie(ctx, query, movieID)
}

func (service MovieService) ListTopMovies(ctx context.Context, query Query, limit int) ([]domain.RankedMovie, error) {
	if limit < 1 {
		limit = 1
	} else if limit > 10 {
		limit = 10
	}
	items, err := service.movies.ListTopMovies(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	for index := range items {
		items[index].Rank = index + 1
	}
	return items, nil
}

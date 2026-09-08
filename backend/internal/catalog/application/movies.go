package application

import (
	"context"

	"tecnocable-go/backend/internal/catalog/domain"
)

type MovieRepository interface {
	ListMovies(ctx context.Context, customerRef, profileID string) ([]domain.Movie, error)
	GetMovie(ctx context.Context, customerRef, profileID, movieID string) (domain.Movie, error)
}

type MovieService struct{ movies MovieRepository }

func NewMovieService(movies MovieRepository) MovieService { return MovieService{movies: movies} }

func (service MovieService) ListMovies(ctx context.Context, customerRef, profileID string) ([]domain.Movie, error) {
	return service.movies.ListMovies(ctx, customerRef, profileID)
}

func (service MovieService) GetMovie(ctx context.Context, customerRef, profileID, movieID string) (domain.Movie, error) {
	return service.movies.GetMovie(ctx, customerRef, profileID, movieID)
}

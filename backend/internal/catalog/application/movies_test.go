package application

import (
	"context"
	"testing"

	"tecnocable-go/backend/internal/catalog/domain"
)

type movieRepositoryStub struct {
	topCalls int
	topLimit int
	top      []domain.RankedMovie
}

func (stub *movieRepositoryStub) ListMovies(context.Context, Query) ([]domain.Movie, error) {
	return nil, nil
}

func (stub *movieRepositoryStub) GetMovie(context.Context, Query, string) (domain.Movie, error) {
	return domain.Movie{}, nil
}

func (stub *movieRepositoryStub) ListTopMovies(_ context.Context, _ Query, limit int) ([]domain.RankedMovie, error) {
	stub.topCalls++
	stub.topLimit = limit
	return stub.top, nil
}

func TestListTopMoviesClampsLimitAndAssignsRanks(t *testing.T) {
	repo := &movieRepositoryStub{top: []domain.RankedMovie{
		{Movie: domain.Movie{ID: "movie-b"}, ViewCount: 9},
		{Movie: domain.Movie{ID: "movie-a"}, ViewCount: 8},
	}}
	service := NewMovieService(repo)

	items, err := service.ListTopMovies(context.Background(), Query{CustomerRef: "customer", ProfileID: "profile"}, 99)
	if err != nil {
		t.Fatal(err)
	}
	if repo.topLimit != 10 || repo.topCalls != 1 {
		t.Fatalf("repository call limit=%d calls=%d", repo.topLimit, repo.topCalls)
	}
	if items[0].Rank != 1 || items[1].Rank != 2 {
		t.Fatalf("ranks = %#v", items)
	}
}

func TestListTopMoviesClampsNonPositiveLimit(t *testing.T) {
	repo := &movieRepositoryStub{}
	service := NewMovieService(repo)

	if _, err := service.ListTopMovies(context.Background(), Query{CustomerRef: "customer", ProfileID: "profile"}, 0); err != nil {
		t.Fatal(err)
	}
	if repo.topLimit != 1 {
		t.Fatalf("limit = %d, want 1", repo.topLimit)
	}
}

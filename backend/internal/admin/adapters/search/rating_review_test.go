package search

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestRatingReviewFilterValidatesAndRunsBeforePagination(t *testing.T) {
	for _, kind := range []string{"movies", "series"} {
		q, err := parseQuery(kind, url.Values{"rating_review": {"pending"}})
		if err != nil {
			t.Fatal(err)
		}
		where, _ := buildWhere(q, specs[kind])
		if !strings.Contains(where, "age_rating_source") || !strings.Contains(where, "UNRATED") {
			t.Fatalf("missing unresolved rating predicate: %s", where)
		}
	}
	if _, err := parseQuery("movies", url.Values{"rating_review": {"auto-publish"}}); err == nil {
		t.Fatal("invalid filter accepted")
	}
}

func TestPostgresRatingReviewQueue(t *testing.T) {
	store := disposableStore(t)
	_, err := store.db.Exec(context.Background(), `INSERT INTO movies(title,slug,age_rating,age_rating_source) VALUES ('Same title','pending','UNRATED','UNVERIFIED'),('Same title','confirmed','18+','EDITORIAL_VERIFIED'),('Imported','imported','13+','UNVERIFIED')`)
	if err != nil {
		t.Fatal(err)
	}
	q, err := parseQuery("movies", url.Values{"rating_review": {"pending"}, "limit": {"1"}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := store.Search(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	if page.TotalMatching != 2 || len(page.Items) != 1 {
		t.Fatalf("page=%+v", page)
	}
}

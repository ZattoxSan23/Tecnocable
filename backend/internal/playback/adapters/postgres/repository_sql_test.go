package postgres

import (
	"os"
	"strings"
	"testing"
)

func TestPlaybackQueriesLoadCanonicalMaturityForEveryPlayableType(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	query := string(source)
	for _, fragment := range []string{
		"profile_type, maturity_level FROM profiles",
		"JOIN categories category ON category.id = c.category_id",
		"content_maturity_level(c.age_rating, c.is_adult OR category.is_adult)",
		"content_maturity_level(m.age_rating, m.is_adult)",
		"content_maturity_level(s.age_rating, e.is_adult OR s.is_adult)",
	} {
		if !strings.Contains(query, fragment) {
			t.Fatalf("missing maturity enforcement SQL: %q", fragment)
		}
	}
}

func TestPlaybackRejectsUnknownRatingBeforeAuthorization(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, rating := range []string{"c.age_rating", "m.age_rating", "s.age_rating"} {
		if !strings.Contains(string(source), "UPPER(BTRIM("+rating+")) IN ('ATP'") {
			t.Errorf("missing recognized-rating guard for %s", rating)
		}
	}
}

func TestQualifiedMovieViewUsesOneTransactionAndAFirstViewCTE(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	start := strings.Index(text, "func (repository Repository) UpsertProgressAndQualifyMovieView")
	if start < 0 {
		t.Fatal("missing qualified movie view transaction")
	}
	query := text[start:]
	for _, fragment := range []string{
		"repository.database.Begin(ctx)",
		"transaction.Exec(ctx, upsertProgressSQL",
		"INSERT INTO movie_profile_views",
		"ON CONFLICT (profile_id, movie_id) DO NOTHING",
		"INSERT INTO movie_view_stats",
		"SELECT movie_id, 1, $3 FROM first_view",
		"qualified_view_count = movie_view_stats.qualified_view_count + 1",
		"transaction.Commit(ctx)",
	} {
		if !strings.Contains(query, fragment) {
			t.Errorf("qualified movie view transaction missing %q", fragment)
		}
	}
	if strings.Contains(query, "SELECT * FROM movie_profile_views") || strings.Contains(query, "SELECT movie_id FROM movie_profile_views") {
		t.Fatal("qualification must not use a select-then-insert race")
	}
}

func TestMovieDurationLookupRequiresAuthorizedAvailableContent(t *testing.T) {
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	start := strings.Index(text, "func (repository Repository) GetAuthorizedMovieDuration")
	if start < 0 {
		t.Fatal("missing server-authoritative movie duration lookup")
	}
	query := text[start:]
	for _, fragment := range []string{
		"JOIN profiles p ON p.id = $1 AND p.customer_ref = $2",
		"m.published = TRUE AND m.archived_at IS NULL",
		"ps.active = TRUE AND ps.validation_status = 'VALID'",
		"content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level",
	} {
		if !strings.Contains(query, fragment) {
			t.Errorf("movie duration lookup missing authorization contract %q", fragment)
		}
	}
}

package postgres

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCatalogQueriesFilterByProfileMaturity(t *testing.T) {
	t.Parallel()

	for _, contract := range []struct {
		name     string
		file     string
		function string
		required []string
		counts   map[string]int
	}{
		{
			name: "movie list and get share the guarded query",
			file: "movie_repository.go",
			required: []string{
				"content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level",
				"JOIN profiles p ON p.id = $1 AND p.customer_ref = $2",
			},
		},
		{
			name:     "channel list",
			file:     "repository.go",
			function: "ListAuthorized",
			required: []string{
				"content_maturity_level(c.age_rating, c.is_adult)",
				"CASE WHEN cat.is_adult THEN 18 ELSE 0 END",
				"JOIN profiles p ON p.id = $1 AND p.customer_ref = $2",
			},
		},
		{
			name:     "channel get",
			file:     "repository.go",
			function: "GetAuthorized",
			required: []string{
				"content_maturity_level(c.age_rating, c.is_adult)",
				"CASE WHEN cat.is_adult THEN 18 ELSE 0 END",
				"JOIN profiles p ON p.id = $1 AND p.customer_ref = $2",
			},
		},
		{
			name:     "category list",
			file:     "repository.go",
			function: "ListCategories",
			required: []string{
				"(CASE WHEN c.is_adult THEN 18 ELSE 0 END) <= p.maturity_level",
				"JOIN profiles p ON p.id = $1 AND p.customer_ref = $2",
			},
		},
		{
			name:     "series list",
			file:     "series_repository.go",
			function: "ListSeries",
			required: []string{
				"content_maturity_level(s.age_rating, s.is_adult) <= p.maturity_level",
				"content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level",
				"JOIN profiles p ON p.id=$1 AND p.customer_ref=$2",
			},
		},
		{
			name:     "series detail and its episode rows",
			file:     "series_repository.go",
			function: "GetSeriesDetail",
			required: []string{
				"content_maturity_level(s.age_rating, s.is_adult) <= p.maturity_level",
				"content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level",
				"JOIN profiles p ON p.id=$1 AND p.customer_ref=$2",
			},
			counts: map[string]int{
				"content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level": 2,
			},
		},
		{
			name:     "episode get",
			file:     "series_repository.go",
			function: "GetEpisode",
			required: []string{
				"content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level",
				"JOIN profiles p ON p.id=$1 AND p.customer_ref=$2",
			},
		},
		{
			name:     "next episode",
			file:     "series_repository.go",
			function: "GetNextEpisode",
			required: []string{
				"content_maturity_level(s.age_rating, s.is_adult OR e.is_adult) <= p.maturity_level",
				"JOIN profiles p ON p.id=$1 AND p.customer_ref=$2",
			},
		},
	} {
		t.Run(contract.name, func(t *testing.T) {
			source := readCatalogSQLSource(t, contract.file)
			if contract.function != "" {
				source = catalogFunctionSource(t, source, contract.function)
			}
			for _, expected := range contract.required {
				if !strings.Contains(source, expected) {
					t.Errorf("%s must contain %q", contract.name, expected)
				}
			}
			for expected, count := range contract.counts {
				if actual := strings.Count(source, expected); actual != count {
					t.Errorf("%s must contain %q exactly %d times, got %d", contract.name, expected, count, actual)
				}
			}
			if strings.Contains(source, "profile_type <> 'KIDS'") || strings.Contains(source, "profile_type<>'KIDS'") {
				t.Errorf("%s still uses the KIDS-only visibility heuristic", contract.name)
			}
		})
	}
}

func TestUnknownRatingCannotBecomeOrdinaryVerified18(t *testing.T) {
	for _, tc := range []struct{ file, rating string }{
		{"movie_repository.go", "m.age_rating"},
		{"series_repository.go", "s.age_rating"},
	} {
		source := readCatalogSQLSource(t, tc.file)
		if !strings.Contains(source, "UPPER(BTRIM("+tc.rating+")) IN ('ATP'") {
			t.Errorf("%s does not require a recognized age rating", tc.file)
		}
	}
}

func TestAgeRatingMigrationRecognizesPrefixAgeLabels(t *testing.T) {
	source := readCatalogSQLSource(t, "../../../../migrations/000033_rating_provenance.sql")
	for _, label := range []string{"+7", "+13", "+16", "+18", "UNRATED"} {
		if !strings.Contains(source, label) {
			t.Fatalf("rating migration does not account for %s", label)
		}
	}
}

func TestLegacyImportedATPIsUnpublishedUntilReviewed(t *testing.T) {
	source := readCatalogSQLSource(t, "../../../../migrations/000033_rating_provenance.sql")
	for _, expected := range []string{
		"UPDATE movies SET age_rating_legacy_published = published, published = FALSE",
		"UPDATE series SET age_rating_legacy_published = published, published = FALSE",
		"metadata_provider, '')) IN ('TMDB', 'OMDB')",
	} {
		if !strings.Contains(source, expected) {
			t.Fatalf("migration missing legacy safety rule: %s", expected)
		}
	}
}

func TestMaturityMigrationRecognizesAPTAsAllAges(t *testing.T) {
	t.Parallel()

	source := readCatalogSQLSource(t, filepath.Join("..", "..", "..", "..", "migrations", "000021_profile_maturity_parental_and_movie_views.sql"))
	if !strings.Contains(source, "('ATP', 'APT', 'G', 'TP')") {
		t.Fatal("maturity migration must map APT to the all-ages level")
	}
}

func TestTopMoviesQueryUsesAuthorizedStableRanking(t *testing.T) {
	source := readCatalogSQLSource(t, "movie_repository.go")
	query := catalogFunctionSource(t, source, "ListTopMovies") + source
	for _, expected := range []string{
		"JOIN profiles p ON p.id = $1 AND p.customer_ref = $2",
		"content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level",
		"stats.qualified_view_count > 0",
		"ORDER BY stats.qualified_view_count DESC, stats.last_qualified_view_at DESC, m.id ASC",
		"LIMIT $4",
	} {
		if !strings.Contains(query, expected) {
			t.Errorf("top movie query missing %q", expected)
		}
	}
}

func TestCatalogQueriesRequireAdultAccess(t *testing.T) {
	for _, tc := range []struct {
		file, function, predicate string
		count                     int
	}{
		{"movie_repository.go", "", "NOT m.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"repository.go", "ListAuthorized", "NOT (c.is_adult OR cat.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"repository.go", "GetAuthorized", "NOT (c.is_adult OR cat.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"repository.go", "ListCategories", "NOT c.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"series_repository.go", "ListSeries", "NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"series_repository.go", "ListSeries", "NOT s.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"series_repository.go", "GetSeriesDetail", "NOT s.is_adult OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"series_repository.go", "GetSeriesDetail", "NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 2},
		{"series_repository.go", "GetEpisode", "NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
		{"series_repository.go", "GetNextEpisode", "NOT (s.is_adult OR e.is_adult) OR ($3::boolean AND p.profile_type = 'ADULT' AND p.maturity_level = 18)", 1},
	} {
		t.Run(tc.file+tc.function+tc.predicate, func(t *testing.T) {
			source := readCatalogSQLSource(t, tc.file)
			if tc.function != "" {
				source = catalogFunctionSource(t, source, tc.function)
			}
			if strings.Count(source, tc.predicate) != tc.count {
				t.Fatalf("missing adult predicate %q", tc.predicate)
			}
			bound := "query.AdultAccess.Allowed"
			if tc.file == "repository.go" {
				bound = "query.AdultVisible"
			}
			if !strings.Contains(source, bound) {
				t.Fatal("adult flag is not bound")
			}
		})
	}
}

func TestSearchQueriesKeepProfileGuardAndBindFilters(t *testing.T) {
	for _, tc := range []struct {
		file, profile, title, genre string
		eligibility                 []string
	}{
		{"movie_repository.go", "JOIN profiles p ON p.id = $1 AND p.customer_ref = $2", "m.original_title", "m.genres", []string{"movieQuery + ` AND", "m.published = TRUE", "m.archived_at IS NULL", "ps.validation_status = 'VALID'", "content_maturity_level(m.age_rating, m.is_adult) <= p.maturity_level", "NOT m.is_adult OR ($3::boolean"}},
		{"series_repository.go", "JOIN profiles p ON p.id=$1 AND p.customer_ref=$2", "s.title", "s.genres", []string{"s.published=TRUE", "s.archived_at IS NULL", "first_episode.id IS NOT NULL", "ps.validation_status='VALID'", "content_maturity_level(s.age_rating, s.is_adult) <= p.maturity_level", "NOT s.is_adult OR ($3::boolean"}},
	} {
		source := readCatalogSQLSource(t, tc.file)
		for _, required := range append([]string{tc.profile, "query.AdultAccess.Allowed", "query.Search", "query.Genre", "LIMIT $6 OFFSET $7", "unnest(" + tc.genre + ")", tc.title}, tc.eligibility...) {
			if !strings.Contains(source, required) {
				t.Errorf("%s missing %q", tc.file, required)
			}
		}
	}
}

func TestNextEpisodeAuthorizesCurrentEpisodeBeforeFollowingItsID(t *testing.T) {
	source := catalogFunctionSource(t, readCatalogSQLSource(t, "series_repository.go"), "GetNextEpisode")
	guard := strings.Index(source, "repository.GetEpisode(ctx, query, id)")
	lookup := strings.Index(source, "repository.database.QueryRow")
	if guard < 0 || guard > lookup {
		t.Fatal("next episode uses an unguarded current episode ID")
	}
}

func readCatalogSQLSource(t *testing.T, filename string) string {
	t.Helper()
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate catalog SQL test")
	}
	path := filepath.Join(filepath.Dir(currentFile), filename)
	if strings.HasPrefix(filename, "..") {
		path = filepath.Clean(filepath.Join(filepath.Dir(currentFile), filename))
	}
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(source)
}

func catalogFunctionSource(t *testing.T, source, name string) string {
	t.Helper()
	start := strings.Index(source, "func (repository Repository) "+name)
	if start < 0 {
		t.Fatalf("find catalog function %s", name)
	}
	remainder := source[start:]
	if next := strings.Index(remainder[1:], "\nfunc "); next >= 0 {
		return remainder[:next+1]
	}
	return remainder
}

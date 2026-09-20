package postgres

import (
	"os"
	"strings"
	"testing"
)

func adminRepositoryMethod(t *testing.T, name string) string {
	t.Helper()
	source, err := os.ReadFile("repository.go")
	if err != nil {
		t.Fatal(err)
	}
	_, body, found := strings.Cut(string(source), "func (repository Repository) "+name+"(")
	if !found {
		t.Fatalf("missing repository method %s", name)
	}
	body, _, _ = strings.Cut(body, "\nfunc ")
	return body
}

func TestAdminMovieAndSeriesPersistenceIncludesAdultColumnAndValue(t *testing.T) {
	for _, test := range []struct{ name, model string }{
		{"SaveMovie", "movie"}, {"ListMovies", "movie"}, {"UpdateMovie", "item"},
		{"SaveSeries", "item"}, {"ListSeries", "item"}, {"UpdateSeries", "item"},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := adminRepositoryMethod(t, test.name)
			if !strings.Contains(body, "is_adult") || !strings.Contains(body, test.model+".Adult") {
				t.Fatalf("%s does not persist/return adult classification", test.name)
			}
			if strings.HasPrefix(test.name, "Update") {
				if !strings.Contains(body, "is_adult=COALESCE($15,is_adult)") || !strings.Contains(body, "command.Adult") || !strings.Contains(body, "&item.Adult") {
					t.Fatalf("%s must accept explicit false, preserve omission, and scan result", test.name)
				}
			}
		})
	}
}

func TestAdminAdultLookupIncludesInheritedCategoryAndSeriesRestrictions(t *testing.T) {
	body := adminRepositoryMethod(t, "ContentAdult")
	for _, fragment := range []string{
		`case "CATEGORY":`, `case "MOVIE":`, `case "SERIES":`, `case "CHANNEL":`, `case "SEASON":`, `case "EPISODE":`,
		"c.is_adult OR cat.is_adult", "JOIN categories cat ON cat.id=c.category_id",
		"e.is_adult OR s.is_adult", "JOIN seasons se ON se.id=e.season_id", "JOIN series s ON s.id=se.series_id",
		"WHERE c.id=$1", "WHERE e.id=$1", "WHERE se.id=$1", "Scan(&adult)", "ErrUnsupportedContentType",
	} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("adult lookup missing %q", fragment)
		}
	}
}

func TestIntroDetectionAdultLookupCoversAllEpisodesAffectedByBothEntrances(t *testing.T) {
	body := adminRepositoryMethod(t, "IntroDetectionAdult")
	for _, fragment := range []string{
		`case "SEASON":`, `case "EPISODE":`,
		"s.is_adult OR EXISTS", "FROM episodes e WHERE e.season_id=se.id AND e.is_adult",
		"FROM seasons se JOIN series s ON s.id=se.series_id",
		"WHERE se.id=$1", "WHERE se.id=(SELECT season_id FROM episodes WHERE id=$1)",
		"Scan(&adult)", "ErrUnsupportedContentType",
	} {
		if !strings.Contains(body, fragment) {
			t.Errorf("intro detection classification missing %q", fragment)
		}
	}
	// QueueIntroDetection updates every episode of the season, including archived,
	// unpublished, and currently unplayable entries, so the guard must cover them.
	for _, filter := range []string{"archived_at", "published", "validation_status"} {
		if strings.Contains(body, filter) {
			t.Errorf("classification excludes affected episodes via %q", filter)
		}
	}
}

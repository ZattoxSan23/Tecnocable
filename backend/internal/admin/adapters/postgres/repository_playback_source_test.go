package postgres

import (
	"strings"
	"testing"
)

func TestPlaybackSourceContentUpdateSQLDoesNotSetMissingEpisodeTimestamp(t *testing.T) {
	attach := playbackSourceContentUpdateSQL("episodes", true)
	replace := playbackSourceContentUpdateSQL("episodes", false)

	if strings.Contains(attach, "updated_at") || strings.Contains(replace, "updated_at") {
		t.Fatalf("episode statements must not reference updated_at: attach=%q replace=%q", attach, replace)
	}
	if !strings.Contains(attach, "playback_source_id=$2") || !strings.Contains(replace, "published=FALSE") {
		t.Fatalf("unexpected episode statements: attach=%q replace=%q", attach, replace)
	}
}

func TestPlaybackSourceContentUpdateSQLPreservesTimestampForMovie(t *testing.T) {
	if statement := playbackSourceContentUpdateSQL("movies", true); !strings.Contains(statement, "updated_at=now()") {
		t.Fatalf("movie statement must preserve updated_at: %q", statement)
	}
}

package postgres

import (
	"strings"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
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

func TestCreditsDetectionStateConfirmsOnlyAnExplicitTimestamp(t *testing.T) {
	method, status := creditsDetectionState(601)
	if method != "MANUAL" || status != "CONFIRMED" {
		t.Fatalf("positive timestamp state=%q,%q", method, status)
	}
	method, status = creditsDetectionState(0)
	if method != "NONE" || status != "NOT_ANALYZED" {
		t.Fatalf("empty timestamp state=%q,%q", method, status)
	}
}

func TestIntroDetectionStateRequiresAnActualRange(t *testing.T) {
	method, status := introDetectionState(0, 0)
	if method != "NONE" || status != "NOT_ANALYZED" {
		t.Fatalf("empty range state=%q,%q", method, status)
	}
	method, status = introDetectionState(0, 61)
	if method != "MANUAL" || status != "CONFIRMED" {
		t.Fatalf("manual range state=%q,%q", method, status)
	}
}

func TestPlaybackSourceContentUpdateSQLPreservesTimestampForMovie(t *testing.T) {
	if statement := playbackSourceContentUpdateSQL("movies", true); !strings.Contains(statement, "updated_at=now()") {
		t.Fatalf("movie statement must preserve updated_at: %q", statement)
	}
}

func TestPublishedMarkerBoundsOnlyDelaysCreditsBoundary(t *testing.T) {
	introStart, introEnd := publishedMarkerBounds(domain.MarkerCertificationEvidence{Kind: domain.DetectionIntro, StartMillis: 1_000, EndMillis: 1_300}, domain.ConfirmMarkerForPlayback())
	if introStart != 1_000 || introEnd != 1_300 {
		t.Fatalf("intro bounds=%d,%d", introStart, introEnd)
	}
	creditsStart, creditsEnd := publishedMarkerBounds(domain.MarkerCertificationEvidence{Kind: domain.DetectionCredits, StartMillis: 1_000}, domain.ConfirmMarkerForPlayback())
	if creditsStart != 1_600 || creditsEnd != 0 {
		t.Fatalf("credits bounds=%d,%d", creditsStart, creditsEnd)
	}
}

func TestCorrectMarkerCertificationSQLUsesBigintMillis(t *testing.T) {
	statement := markerCertificationCorrectSQL("episode_id")
	for _, fragment := range []string{
		"predicted_start_millis=$3::bigint",
		"predicted_end_millis=$4::bigint",
		"THEN $3::bigint ELSE $3::bigint+600::bigint END",
	} {
		if !strings.Contains(statement, fragment) {
			t.Fatalf("correct marker statement must contain %q: %s", fragment, statement)
		}
	}
}

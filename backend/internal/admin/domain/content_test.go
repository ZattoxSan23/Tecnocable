package domain

import "testing"

func TestMovieCannotPublishWithoutTitleAndValidatedPlaybackSource(t *testing.T) {
	movie := Movie{Title: "Interstellar", PlaybackSourceID: "source-id", SourceValid: true}
	if err := movie.Publish(); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if !movie.Published {
		t.Fatal("movie should be published")
	}

	for _, invalid := range []Movie{
		{PlaybackSourceID: "source-id", SourceValid: true},
		{Title: "Interstellar", PlaybackSourceID: "source-id", SourceValid: false},
	} {
		if err := invalid.Publish(); err == nil {
			t.Fatal("Publish() error = nil, want validation error")
		}
	}
}

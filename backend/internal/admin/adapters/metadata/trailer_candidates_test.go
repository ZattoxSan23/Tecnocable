package metadata

import "testing"

func TestTrailerCandidatesPrioritizeOfficialSpanishTrailers(t *testing.T) {
	videos := []tmdbVideo{
		{Site: "YouTube", Type: "Teaser", Key: "aaaaaaaaaaa", Name: "Teaser", Language: "es", Official: true},
		{Site: "YouTube", Type: "Trailer", Key: "bbbbbbbbbbb", Name: "English", Language: "en", Official: true},
		{Site: "YouTube", Type: "Trailer", Key: "ccccccccccc", Name: "Español", Language: "es", Official: true},
		{Site: "YouTube", Type: "Trailer", Key: "ddddddddddd", Name: "Fan", Language: "es", Official: false},
	}
	got := trailerCandidates(videos)
	if len(got) != 3 || got[0].VideoID != "ccccccccccc" || got[1].VideoID != "bbbbbbbbbbb" || got[2].VideoID != "ddddddddddd" {
		t.Fatalf("%+v", got)
	}
}

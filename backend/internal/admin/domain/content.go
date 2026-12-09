package domain

import "errors"

var ErrMovieNotPublishable = errors.New("movie requires title and a valid playback source")

type Movie struct {
	ID               string
	Title            string
	PlaybackSourceID string
	SourceValid      bool
	Published        bool
}

func (movie *Movie) Publish() error {
	if movie.Title == "" || movie.PlaybackSourceID == "" || !movie.SourceValid {
		return ErrMovieNotPublishable
	}
	movie.Published = true
	return nil
}

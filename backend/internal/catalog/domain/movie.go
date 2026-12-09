package domain

type Movie struct {
	ID                string
	IMDbID            string
	Title             string
	OriginalTitle     string
	Description       string
	Year              int
	RuntimeMinutes    int
	AgeRating         string
	Adult             bool
	Genres            []string
	Cast              []string
	Director          string
	PosterURL         *string
	BackdropURL       *string
	ArtworkURL        *string
	TrailerURL        *string
	TrailerPreviewURL *string
	IMDbRating        *float64
	IMDbVoteCount     *int64
	Featured          bool
	Published         bool
	ContentAdvisories []string
	VideoPresentation VideoPresentation
}

type VideoPresentation struct {
	Resolution   string
	DynamicRange string
}

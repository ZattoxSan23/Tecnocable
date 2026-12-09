package domain

type Series struct {
	ID                string
	Title             string
	Description       string
	Year              int
	AgeRating         string
	Adult             bool
	Genres            []string
	Cast              []string
	PosterURL         *string
	BackdropURL       *string
	TrailerURL        *string
	TrailerPreviewURL *string
	Featured          bool
	FirstEpisodeID    string
	ContentAdvisories []string
	VideoPresentation VideoPresentation
}

type Season struct {
	ID       string
	SeriesID string
	Number   int
	Title    string
	Episodes []Episode
}

type SeriesDetail struct {
	Series
	Seasons []Season
}

type Episode struct {
	ID                     string
	Adult                  bool
	AgeRating              string
	SeriesID               string
	SeriesTitle            string
	SeasonNumber           int
	EpisodeNumber          int
	Title                  string
	Description            string
	RuntimeMinutes         int
	ThumbnailURL           *string
	ArtworkURL             *string
	IntroStartSeconds      int64
	IntroEndSeconds        int64
	IntroDetectionMethod   string
	IntroDetectionStatus   string
	CreditsStartSeconds    int64
	CreditsDetectionMethod string
	CreditsDetectionStatus string
	SeasonID               string
	Playable               bool
	ContentAdvisories      []string
	VideoPresentation      VideoPresentation
}

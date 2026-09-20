package domain

// RankedMovie is a movie qualified for the profile-visible Top 10, plus its
// global qualified-view count. It intentionally contains no profile identity.
type RankedMovie struct {
	Movie     Movie
	Rank      int
	ViewCount int64
}

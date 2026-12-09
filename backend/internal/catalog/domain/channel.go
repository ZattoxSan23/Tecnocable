package domain

type Category struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Adult bool   `json:"adult"`
}

type Channel struct {
	ID         string
	Name       string
	Slug       string
	Category   Category
	LogoURL    *string
	ArtworkURL *string
	LockedArtworkURL *string
	AgeRating  string
	Adult      bool
	Featured   bool
}

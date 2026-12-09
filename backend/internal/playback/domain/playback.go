package domain

import (
	"time"

	profiledomain "tecnocable-go/backend/internal/profile/domain"
)

type ContentType string

const (
	ContentChannel ContentType = "CHANNEL"
	ContentMovie   ContentType = "MOVIE"
	ContentEpisode ContentType = "EPISODE"
)

type ProfileType string

const (
	ProfileAdult ProfileType = "ADULT"
	ProfileKids  ProfileType = "KIDS"
)

type Profile struct {
	ID            string
	CustomerRef   string
	Type          ProfileType
	MaturityLevel profiledomain.MaturityLevel
}

type Content struct {
	ID                string
	Type              ContentType
	SourceID          string
	Adult             bool
	MaturityLevel     profiledomain.MaturityLevel
	Preview           *PreviewThumbnails
	VideoPresentation VideoPresentation
	Subtitles         []SubtitleTrack
}

type VideoPresentation struct {
	Resolution   string
	DynamicRange string
}

type PreviewThumbnails struct {
	VTTURL          string
	IntervalSeconds int
	TileWidth       int
	TileHeight      int
}

type SubtitleTrack struct {
	ID       string
	Label    string
	Language string
	URL      string
	MIMEType string
	Default  bool
	Forced   bool
}

type ResolvedURL struct {
	PreparedKey string
	URL         string
	Protocol    string
	ExpiresAt   time.Time
}

type Info struct {
	ID                string
	URL               string
	Protocol          string
	ExpiresAt         time.Time
	HeartbeatInterval time.Duration
	Preview           *PreviewThumbnails
	VideoPresentation VideoPresentation
	Subtitles         []SubtitleTrack
}

type Progress struct {
	ProfileID   string
	ContentType ContentType
	ContentID   string
	PositionSec int64
	DurationSec int64
	UpdatedAt   time.Time
	Completed   bool
}

func (p Progress) ProgressPct() float64 {
	if p.DurationSec <= 0 {
		return 0
	}
	return float64(p.PositionSec) / float64(p.DurationSec)
}

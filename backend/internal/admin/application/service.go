package application

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/domain"
)

var (
	ErrForbidden                = errors.New("admin permission denied")
	ErrInvalidPlayback          = errors.New("playback source must use HTTPS MP4, HLS, MKV, WebM, AVI or DASH")
	ErrSourceNotValid           = errors.New("playback source must be VALID before publishing")
	ErrAgeRatingUnverified      = errors.New("age rating must be reviewed before publishing")
	ErrValidatorUnavailable     = errors.New("playback source validator is unavailable")
	ErrThumbnailUnavailable     = errors.New("thumbnail capture is unavailable")
	ErrMetadataUnavailable      = errors.New("metadata provider is unavailable")
	ErrUnsupportedContentType   = errors.New("unsupported content type")
	ErrContentInUse             = errors.New("content is still in use")
	ErrSeriesNotPlayable        = errors.New("series requires a published episode with a valid playback source")
	ErrInvalidThumbnailInterval = errors.New("thumbnail interval must be between 5 and 1440 minutes")
)

type Actor struct {
	ID        string
	Username  string
	Role      domain.Role
	RequestID string
}

type Movie struct {
	Adult               bool            `json:"adult"`
	ID                  string          `json:"id"`
	MetadataProvider    string          `json:"metadata_provider,omitempty"`
	MetadataProviderID  string          `json:"metadata_provider_id,omitempty"`
	IMDbID              string          `json:"imdb_id"`
	Title               string          `json:"title"`
	OriginalTitle       string          `json:"original_title"`
	Description         string          `json:"description"`
	Year                int             `json:"year"`
	RuntimeMinutes      int             `json:"runtime_minutes"`
	AgeRating           string          `json:"age_rating"`
	AgeRatingSource     string          `json:"age_rating_source"`
	AgeRatingCountry    string          `json:"age_rating_country,omitempty"`
	AgeRatingVerifiedAt *time.Time      `json:"age_rating_verified_at,omitempty"`
	RatingReview        *RatingDecision `json:"rating_review,omitempty"`
	Genres              []string        `json:"genres"`
	Cast                []string        `json:"cast"`
	Director            string          `json:"director"`
	PosterURL           string          `json:"poster_url"`
	BackdropURL         string          `json:"backdrop_url"`
	ArtworkURL          string          `json:"artwork_url"`
	TrailerURL          string          `json:"trailer_url"`
	TrailerPreviewURL   string          `json:"trailer_preview_url"`
	IMDbRating          *float64        `json:"imdb_rating"`
	IMDbVoteCount       *int64          `json:"imdb_vote_count"`
	ProviderRating      *float64        `json:"provider_rating"`
	ProviderVoteCount   *int64          `json:"provider_vote_count"`
	IMDbLastSyncedAt    *time.Time      `json:"imdb_last_synced_at"`
	PlaybackSourceID    string          `json:"-"`
	SourceStatus        string          `json:"source_status"`
	Published           bool            `json:"published"`
	Featured            bool            `json:"featured"`
	Priority            int             `json:"priority"`
	PublishFrom         *time.Time      `json:"publish_from"`
	PublishUntil        *time.Time      `json:"publish_until"`
}

type PlaybackSource struct {
	Revision         int64
	PreparationState string
	ID               string
	URL              string
	Type             string
	Enabled          bool
	Priority         int
}

type SourceValidation struct {
	SourceRevision    int64                       `json:"source_revision,omitempty"`
	PreparationStatus string                      `json:"preparation_status,omitempty"`
	Status            string                      `json:"status"`
	HTTPStatus        int                         `json:"http_status,omitempty"`
	LatencyMS         int64                       `json:"latency_ms,omitempty"`
	Code              string                      `json:"code,omitempty"`
	Preparation       *MediaProcessingQueueResult `json:"preparation,omitempty"`
}

type SourceValidator interface {
	Validate(context.Context, PlaybackSource) SourceValidation
}

type ThumbnailCapture interface {
	Capture(context.Context, string, string, PlaybackSource) (string, error)
}

type PreviewThumbnails struct {
	VTTURL          string `json:"vtt_url"`
	IntervalSeconds int    `json:"interval_seconds"`
	TileWidth       int    `json:"tile_width"`
	TileHeight      int    `json:"tile_height"`
}

type PreviewThumbnailCapture interface {
	CapturePreview(context.Context, string, string, PlaybackSource) (PreviewThumbnails, error)
}

type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Published bool   `json:"published"`
	Adult     bool   `json:"adult"`
	Order     int    `json:"order"`
}
type Channel struct {
	ID                       string `json:"id"`
	CategoryID               string `json:"category_id"`
	Name                     string `json:"name"`
	AgeRating                string `json:"age_rating"`
	Adult                    bool   `json:"adult"`
	Published                bool   `json:"published"`
	Active                   bool   `json:"active"`
	Featured                 bool   `json:"featured"`
	Priority                 int    `json:"priority"`
	ArtworkURL               string `json:"artwork_url"`
	LogoURL                  string `json:"logo_url"`
	SourceStatus             string `json:"source_status"`
	ThumbnailIntervalMinutes int    `json:"thumbnail_interval_minutes"`
}
type Series struct {
	Adult               bool            `json:"adult"`
	ID                  string          `json:"id"`
	MetadataProvider    string          `json:"metadata_provider,omitempty"`
	MetadataProviderID  string          `json:"metadata_provider_id,omitempty"`
	IMDbID              string          `json:"imdb_id,omitempty"`
	Title               string          `json:"title"`
	OriginalTitle       string          `json:"original_title,omitempty"`
	Description         string          `json:"description"`
	Year                int             `json:"year"`
	AgeRating           string          `json:"age_rating"`
	AgeRatingSource     string          `json:"age_rating_source"`
	AgeRatingCountry    string          `json:"age_rating_country,omitempty"`
	AgeRatingVerifiedAt *time.Time      `json:"age_rating_verified_at,omitempty"`
	RatingReview        *RatingDecision `json:"rating_review,omitempty"`
	Genres              []string        `json:"genres"`
	Cast                []string        `json:"cast"`
	Director            string          `json:"director,omitempty"`
	PosterURL           string          `json:"poster_url"`
	BackdropURL         string          `json:"backdrop_url"`
	TrailerURL          string          `json:"trailer_url,omitempty"`
	TrailerPreviewURL   string          `json:"trailer_preview_url,omitempty"`
	ProviderRating      *float64        `json:"provider_rating,omitempty"`
	ProviderVoteCount   *int64          `json:"provider_vote_count,omitempty"`
	Published           bool            `json:"published"`
	Featured            bool            `json:"featured"`
	Priority            int             `json:"priority"`
}
type Season struct {
	ID       string `json:"id"`
	SeriesID string `json:"series_id"`
	Number   int    `json:"season_number"`
	Title    string `json:"title"`
	Order    int    `json:"order"`
}
type Episode struct {
	ID                         string                     `json:"id"`
	SeasonID                   string                     `json:"season_id"`
	Number                     int                        `json:"episode_number"`
	Title                      string                     `json:"title"`
	Description                string                     `json:"description"`
	RuntimeMinutes             int                        `json:"runtime_minutes"`
	ThumbnailURL               string                     `json:"thumbnail_url"`
	IntroStartSeconds          int64                      `json:"intro_start_seconds"`
	IntroEndSeconds            int64                      `json:"intro_end_seconds"`
	CreditsStartSeconds        int64                      `json:"credits_start_seconds"`
	Published                  bool                       `json:"published"`
	Order                      int                        `json:"order"`
	ArtworkURL                 string                     `json:"artwork_url"`
	SourceStatus               string                     `json:"source_status"`
	IntroDetectionMethod       string                     `json:"intro_detection_method"`
	IntroDetectionStatus       string                     `json:"intro_detection_status"`
	IntroDetectionConfidence   *float64                   `json:"intro_detection_confidence,omitempty"`
	IntroSuggestedStart        *int64                     `json:"intro_suggested_start_seconds,omitempty"`
	IntroSuggestedEnd          *int64                     `json:"intro_suggested_end_seconds,omitempty"`
	CreditsDetectionMethod     string                     `json:"credits_detection_method"`
	CreditsDetectionStatus     string                     `json:"credits_detection_status"`
	CreditsDetectionConfidence *float64                   `json:"credits_detection_confidence,omitempty"`
	CreditsSuggestedStart      *int64                     `json:"credits_suggested_start_seconds,omitempty"`
	DetectionEvidence          []EpisodeDetectionEvidence `json:"detection_evidence,omitempty"`
}

// EpisodeDetectionEvidence is review data for Admin only. Catalog payloads do
// not expose it, so unconfirmed candidates can never alter the player.
type EpisodeDetectionEvidence struct {
	Kind            string  `json:"kind"`
	Scope           string  `json:"scope"`
	StartSeconds    int64   `json:"start_seconds"`
	EndSeconds      int64   `json:"end_seconds"`
	RawStartSeconds int64   `json:"raw_start_seconds"`
	RawEndSeconds   int64   `json:"raw_end_seconds"`
	Confidence      float64 `json:"confidence"`
	AudioScore      float64 `json:"audio_score"`
	VisualScore     float64 `json:"visual_score"`
	SupportCount    int     `json:"support_count"`
	ComparedCount   int     `json:"compared_count"`
	Class           string  `json:"class"`
}

type TrailerCandidate struct {
	Provider string `json:"provider"`
	VideoID  string `json:"video_id"`
	URL      string `json:"url"`
	Name     string `json:"name"`
	Channel  string `json:"channel,omitempty"`
	Language string `json:"language"`
	Official bool   `json:"official"`
}

type MetadataMovie struct {
	RatingWarning     string             `json:"rating_warning,omitempty"`
	TrailerCandidates []TrailerCandidate `json:"trailer_candidates,omitempty"`
	RatingCandidates  []RatingCandidate  `json:"rating_candidates,omitempty"`
	Provider          string             `json:"provider"`
	ProviderID        string             `json:"provider_id"`
	IMDbID            string             `json:"imdb_id"`
	Title             string             `json:"title"`
	OriginalTitle     string             `json:"original_title"`
	Description       string             `json:"description"`
	Year              int                `json:"year"`
	RuntimeMinutes    int                `json:"runtime_minutes"`
	AgeRating         string             `json:"age_rating"`
	Genres            []string           `json:"genres"`
	Cast              []string           `json:"cast"`
	Director          string             `json:"director"`
	PosterURL         string             `json:"poster_url"`
	BackdropURL       string             `json:"backdrop_url"`
	IMDbRating        *float64           `json:"imdb_rating"`
	IMDbVoteCount     *int64             `json:"imdb_vote_count"`
	ProviderRating    *float64           `json:"provider_rating"`
	ProviderVoteCount *int64             `json:"provider_vote_count"`
}

type MetadataSeries struct {
	RatingWarning     string             `json:"rating_warning,omitempty"`
	TrailerCandidates []TrailerCandidate `json:"trailer_candidates,omitempty"`
	RatingCandidates  []RatingCandidate  `json:"rating_candidates,omitempty"`
	Provider          string             `json:"provider"`
	ProviderID        string             `json:"provider_id"`
	IMDbID            string             `json:"imdb_id,omitempty"`
	Title             string             `json:"title"`
	OriginalTitle     string             `json:"original_title,omitempty"`
	Description       string             `json:"description"`
	Year              int                `json:"year"`
	AgeRating         string             `json:"age_rating"`
	Genres            []string           `json:"genres"`
	Cast              []string           `json:"cast"`
	Director          string             `json:"director,omitempty"`
	PosterURL         string             `json:"poster_url,omitempty"`
	BackdropURL       string             `json:"backdrop_url,omitempty"`
	ProviderRating    *float64           `json:"provider_rating,omitempty"`
	ProviderVoteCount *int64             `json:"provider_vote_count,omitempty"`
	Seasons           []MetadataSeason   `json:"seasons,omitempty"`
}

type MetadataSeason struct {
	Number   int               `json:"season_number"`
	Title    string            `json:"title"`
	Episodes []MetadataEpisode `json:"episodes"`
}

type MetadataEpisode struct {
	Number         int    `json:"episode_number"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	ThumbnailURL   string `json:"thumbnail_url,omitempty"`
	RuntimeMinutes int    `json:"runtime_minutes,omitempty"`
}

type SeriesMetadataProvider interface {
	SearchSeries(context.Context, string) ([]MetadataSeries, error)
	GetSeries(context.Context, string) (MetadataSeries, error)
}

type MetadataProvider interface {
	SearchMovie(ctx context.Context, query string) ([]MetadataMovie, error)
	GetMovie(ctx context.Context, id string) (MetadataMovie, error)
}

type SourcePolicy struct {
	AllowPrivatePlayback bool
	AllowedPrivateHosts  []string
}

type Repository interface {
	ContentAdult(ctx context.Context, entityType, entityID string) (bool, error)
	IntroDetectionAdult(ctx context.Context, entityType, entityID string) (bool, error)
	SaveMovie(ctx context.Context, movie Movie, source PlaybackSource) (Movie, error)
	ListMovies(ctx context.Context) ([]Movie, error)
	UpdateMovie(ctx context.Context, id string, command UpdateMovieCommand) (Movie, error)
	SaveCategory(ctx context.Context, category Category) (Category, error)
	ListCategories(ctx context.Context) ([]Category, error)
	UpdateCategory(ctx context.Context, id string, command UpdateCategoryCommand) (Category, error)
	SaveChannel(ctx context.Context, channel Channel, source PlaybackSource) (Channel, error)
	ListChannels(ctx context.Context) ([]Channel, error)
	UpdateChannel(ctx context.Context, id string, command UpdateChannelCommand) (Channel, error)
	SaveSeries(ctx context.Context, item Series) (Series, error)
	ListSeries(ctx context.Context) ([]Series, error)
	UpdateSeries(ctx context.Context, id string, command UpdateSeriesCommand) (Series, error)
	SeriesHasPlayableEpisode(ctx context.Context, seriesID string) (bool, error)
	SaveSeason(ctx context.Context, item Season) (Season, error)
	ListSeasons(ctx context.Context, seriesID string) ([]Season, error)
	UpdateSeason(ctx context.Context, id string, command UpdateSeasonCommand) (Season, error)
	SaveEpisode(ctx context.Context, item Episode, source PlaybackSource) (Episode, error)
	ListEpisodes(ctx context.Context, seasonID string) ([]Episode, error)
	UpdateEpisode(ctx context.Context, id string, command UpdateEpisodeCommand) (Episode, error)
	QueueIntroDetection(ctx context.Context, seasonID string) error
	QueueIntroDetectionForEpisode(ctx context.Context, episodeID string) error
	QueueMarkerAnalysis(ctx context.Context, entityType, entityID string) error
	GetMarkerAnalysisProgress(ctx context.Context, entityType, entityID string) (MarkerAnalysisProgress, error)
	ListMarkerCertifications(ctx context.Context, entityType, entityID string) ([]MarkerCertificationAudit, error)
	ReviewMarkerCertification(ctx context.Context, entityType, entityID string, review MarkerCertificationReview) error
	GetIntroDetectionProgress(ctx context.Context, seasonID string) (IntroDetectionProgress, error)
	GetPlaybackSource(ctx context.Context, entityType, entityID string) (PlaybackSource, error)
	PlaybackSourceStatus(ctx context.Context, entityType, entityID string) (string, error)
	UpdatePlaybackSourceValidation(ctx context.Context, sourceID string, result SourceValidation) error
	ReplacePlaybackSource(ctx context.Context, entityType, entityID string, source PlaybackSource) error
	ArtworkPresence(ctx context.Context, entityType, entityID string) (bool, error)
	UpdateArtworkURL(ctx context.Context, entityType, entityID, artworkURL string) error
	SavePreviewThumbnails(ctx context.Context, entityType, entityID string, preview PreviewThumbnails) error
	QueueMediaProcessing(ctx context.Context, entityType, entityID string, jobTypes ...string) error
	ListMediaProcessing(ctx context.Context, entityType, entityID string) ([]MediaProcessingJob, error)
	ArchiveContent(ctx context.Context, entityType, entityID string) error
	DeleteMovie(ctx context.Context, id string) error
	DeleteContent(ctx context.Context, entityType, id string) error
	WriteAudit(ctx context.Context, audit AuditEntry) error
}

func (service Service) QueueSeasonIntroDetection(ctx context.Context, actor Actor, seasonID string) error {
	if err := service.authorizeCatalogMutation(ctx, actor, "SEASON", seasonID, false); err != nil {
		return err
	}
	if strings.TrimSpace(seasonID) == "" {
		return errors.New("season id is required")
	}
	if err := service.authorizeIntroDetection(ctx, actor, "SEASON", seasonID); err != nil {
		return err
	}
	if err := service.repository.QueueIntroDetection(ctx, seasonID); err != nil {
		return err
	}
	return service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "INTRO_DETECTION_QUEUED", EntityType: "SEASON", EntityID: seasonID, Metadata: map[string]any{"mode": "automatic"}, RequestID: actor.RequestID})
}

func (service Service) GetIntroDetectionProgress(ctx context.Context, actor Actor, seasonID string) (IntroDetectionProgress, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return IntroDetectionProgress{}, ErrForbidden
	}
	return service.repository.GetIntroDetectionProgress(ctx, seasonID)
}

func (service Service) GetMarkerAnalysisProgress(ctx context.Context, actor Actor, entityType, entityID string) (MarkerAnalysisProgress, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return MarkerAnalysisProgress{}, ErrForbidden
	}
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	if entityType != "MOVIE" && entityType != "EPISODE" {
		return MarkerAnalysisProgress{}, ErrUnsupportedContentType
	}
	return service.repository.GetMarkerAnalysisProgress(ctx, entityType, entityID)
}

func (service Service) ListMarkerCertifications(ctx context.Context, actor Actor, entityType, entityID string) ([]MarkerCertificationAudit, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	if entityType != "MOVIE" && entityType != "EPISODE" {
		return nil, ErrUnsupportedContentType
	}
	return service.repository.ListMarkerCertifications(ctx, entityType, entityID)
}

func (service Service) ReviewMarkerCertification(ctx context.Context, actor Actor, entityType, entityID string, command MarkerCertificationReviewCommand) error {
	if err := service.authorizeCatalogMutation(ctx, actor, entityType, entityID, false); err != nil {
		return err
	}
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	if entityType != "MOVIE" && entityType != "EPISODE" {
		return ErrUnsupportedContentType
	}
	if !validMarkerReviewKind(command.Kind) || !validMarkerReviewAction(command.Action) {
		return errors.New("invalid marker review")
	}
	if command.Action == MarkerReviewCorrect {
		if command.StartMillis <= 0 || (command.Kind == domain.DetectionIntro && command.EndMillis <= command.StartMillis) {
			return errors.New("corrected marker range is invalid")
		}
	}
	if err := service.repository.ReviewMarkerCertification(ctx, entityType, entityID, MarkerCertificationReview{ActorID: actor.ID, Command: command}); err != nil {
		return err
	}
	return service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "MARKER_CERTIFICATION_" + string(command.Action), EntityType: entityType, EntityID: entityID, Metadata: map[string]any{"kind": command.Kind, "start_millis": command.StartMillis, "end_millis": command.EndMillis}, RequestID: actor.RequestID})
}

func validMarkerReviewKind(kind domain.DetectionKind) bool {
	return kind == domain.DetectionIntro || kind == domain.DetectionCredits || kind == domain.DetectionPostCredits
}

func validMarkerReviewAction(action MarkerReviewAction) bool {
	return action == MarkerReviewConfirm || action == MarkerReviewCorrect || action == MarkerReviewReject
}

type AuditEntry struct {
	AdminID    string
	Action     string
	EntityType string
	EntityID   string
	Metadata   map[string]any
	RequestID  string
}

type CreateMovieCommand struct {
	RatingCandidate    *RatingCandidate `json:"rating_candidate,omitempty"`
	RatingReviewReason string           `json:"rating_review_reason,omitempty"`
	Adult              bool             `json:"adult"`
	MetadataID         string           `json:"metadata_id"`
	Title              string           `json:"title"`
	OriginalTitle      string           `json:"original_title"`
	Description        string           `json:"description"`
	Year               int              `json:"year"`
	RuntimeMinutes     int              `json:"runtime_minutes"`
	AgeRating          string           `json:"age_rating"`
	Genres             []string         `json:"genres"`
	Cast               []string         `json:"cast"`
	Director           string           `json:"director"`
	PosterURL          string           `json:"poster_url"`
	BackdropURL        string           `json:"backdrop_url"`
	TrailerURL         string           `json:"trailer_url"`
	TrailerPreviewURL  string           `json:"trailer_preview_url"`
	PlaybackURL        string           `json:"playback_url"`
	SourceType         string           `json:"source_type"`
	Publish            bool             `json:"publish"`
	Featured           bool             `json:"featured"`
	Priority           int              `json:"priority"`
}
type CreateCategoryCommand struct {
	Name    string `json:"name"`
	Publish bool   `json:"publish"`
	Adult   bool   `json:"adult"`
	Order   int    `json:"order"`
}
type CreateChannelCommand struct {
	CategoryID               string `json:"category_id"`
	Name                     string `json:"name"`
	AgeRating                string `json:"age_rating"`
	PlaybackURL              string `json:"playback_url"`
	Publish                  bool   `json:"publish"`
	Adult                    bool   `json:"adult"`
	Featured                 bool   `json:"featured"`
	Priority                 int    `json:"priority"`
	LogoURL                  string `json:"logo_url"`
	ThumbnailIntervalMinutes int    `json:"thumbnail_interval_minutes"`
}
type UpdateMovieCommand struct {
	RatingCandidate    *RatingCandidate `json:"rating_candidate,omitempty"`
	RatingReviewReason string           `json:"rating_review_reason,omitempty"`
	RatingDecision     *RatingDecision  `json:"-"`
	Adult              *bool            `json:"adult"`
	Title              *string          `json:"title"`
	Description        *string          `json:"description"`
	Year               *int             `json:"year"`
	RuntimeMinutes     *int             `json:"runtime_minutes"`
	AgeRating          *string          `json:"age_rating"`
	Genres             *[]string        `json:"genres"`
	Director           *string          `json:"director"`
	PosterURL          *string          `json:"poster_url"`
	BackdropURL        *string          `json:"backdrop_url"`
	TrailerURL         *string          `json:"trailer_url"`
	TrailerPreviewURL  *string          `json:"trailer_preview_url"`
	PlaybackURL        *string          `json:"playback_url"`
	SourceType         *string          `json:"source_type"`
	Published          *bool            `json:"published"`
	Featured           *bool            `json:"featured"`
	Priority           *int             `json:"priority"`
}
type UpdateCategoryCommand struct {
	Name      *string `json:"name"`
	Published *bool   `json:"published"`
	Adult     *bool   `json:"adult"`
	Order     *int    `json:"order"`
}
type UpdateChannelCommand struct {
	CategoryID               *string `json:"category_id"`
	Name                     *string `json:"name"`
	AgeRating                *string `json:"age_rating"`
	Published                *bool   `json:"published"`
	Active                   *bool   `json:"active"`
	Featured                 *bool   `json:"featured"`
	Priority                 *int    `json:"priority"`
	PlaybackURL              *string `json:"playback_url"`
	Adult                    *bool   `json:"adult"`
	LogoURL                  *string `json:"logo_url"`
	ThumbnailIntervalMinutes *int    `json:"thumbnail_interval_minutes"`
}
type CreateSeriesCommand struct {
	RatingCandidate    *RatingCandidate `json:"rating_candidate,omitempty"`
	RatingReviewReason string           `json:"rating_review_reason,omitempty"`
	Adult              bool             `json:"adult"`
	MetadataID         string           `json:"metadata_id"`
	Title              string           `json:"title"`
	OriginalTitle      string           `json:"original_title"`
	Description        string           `json:"description"`
	Year               int              `json:"year"`
	AgeRating          string           `json:"age_rating"`
	Genres             []string         `json:"genres"`
	Cast               []string         `json:"cast"`
	Director           string           `json:"director"`
	PosterURL          string           `json:"poster_url"`
	BackdropURL        string           `json:"backdrop_url"`
	TrailerURL         string           `json:"trailer_url"`
	TrailerPreviewURL  string           `json:"trailer_preview_url"`
	Publish            bool             `json:"publish"`
	Featured           bool             `json:"featured"`
	Priority           int              `json:"priority"`
}
type UpdateSeriesCommand struct {
	RatingCandidate    *RatingCandidate `json:"rating_candidate,omitempty"`
	RatingReviewReason string           `json:"rating_review_reason,omitempty"`
	RatingDecision     *RatingDecision  `json:"-"`
	Adult              *bool            `json:"adult"`
	Title              *string          `json:"title"`
	Description        *string          `json:"description"`
	Published          *bool            `json:"published"`
	Featured           *bool            `json:"featured"`
	Priority           *int             `json:"priority"`
	Year               *int             `json:"year"`
	AgeRating          *string          `json:"age_rating"`
	PosterURL          *string          `json:"poster_url"`
	BackdropURL        *string          `json:"backdrop_url"`
	Genres             *[]string        `json:"genres"`
	Cast               *[]string        `json:"cast"`
	Director           *string          `json:"director"`
	TrailerURL         *string          `json:"trailer_url"`
	TrailerPreviewURL  *string          `json:"trailer_preview_url"`
}
type CreateSeasonCommand struct {
	Number int    `json:"season_number"`
	Title  string `json:"title"`
	Order  int    `json:"order"`
}
type UpdateSeasonCommand struct {
	Number *int    `json:"season_number"`
	Title  *string `json:"title"`
	Order  *int    `json:"order"`
}
type CreateEpisodeCommand struct {
	Number              int    `json:"episode_number"`
	Title               string `json:"title"`
	Description         string `json:"description"`
	RuntimeMinutes      int    `json:"runtime_minutes"`
	ThumbnailURL        string `json:"thumbnail_url"`
	PlaybackURL         string `json:"playback_url"`
	SourceType          string `json:"source_type"`
	IntroStartSeconds   int64  `json:"intro_start_seconds"`
	IntroEndSeconds     int64  `json:"intro_end_seconds"`
	CreditsStartSeconds int64  `json:"credits_start_seconds"`
	Publish             bool   `json:"publish"`
	Order               int    `json:"order"`
}
type UpdateEpisodeCommand struct {
	Title               *string `json:"title"`
	Description         *string `json:"description"`
	ThumbnailURL        *string `json:"thumbnail_url"`
	Published           *bool   `json:"published"`
	IntroStartSeconds   *int64  `json:"intro_start_seconds"`
	IntroEndSeconds     *int64  `json:"intro_end_seconds"`
	CreditsStartSeconds *int64  `json:"credits_start_seconds"`
	Order               *int    `json:"order"`
	Number              *int    `json:"episode_number"`
	PlaybackURL         *string `json:"playback_url"`
	SourceType          *string `json:"source_type"`
}

type Service struct {
	repository       Repository
	templates        ProfileTemplateRepository
	metadata         MetadataProvider
	policy           SourcePolicy
	validator        SourceValidator
	vodEnabled       bool
	thumbnail        ThumbnailCapture
	previewThumbnail PreviewThumbnailCapture
}

func (service Service) WithThumbnailCapture(capture ThumbnailCapture) Service {
	service.thumbnail = capture
	return service
}

func (service Service) WithPreviewThumbnailCapture(capture PreviewThumbnailCapture) Service {
	service.previewThumbnail = capture
	return service
}

func (service Service) RecaptureThumbnail(ctx context.Context, actor Actor, entityType, entityID string) (string, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, entityType, entityID, false); err != nil {
		return "", err
	}
	if service.thumbnail == nil {
		return "", ErrThumbnailUnavailable
	}
	entityType = strings.ToUpper(entityType)
	status, err := service.repository.PlaybackSourceStatus(ctx, entityType, entityID)
	if err != nil {
		return "", err
	}
	if status != "VALID" {
		return "", ErrSourceNotValid
	}
	source, err := service.repository.GetPlaybackSource(ctx, entityType, entityID)
	if err != nil {
		return "", err
	}
	artworkURL, err := service.thumbnail.Capture(ctx, entityType, entityID, source)
	if err != nil {
		return "", err
	}
	if err := service.repository.UpdateArtworkURL(ctx, entityType, entityID, artworkURL); err != nil {
		return "", err
	}
	if service.previewThumbnail != nil && (entityType == "MOVIE" || entityType == "EPISODE") {
		if err := service.repository.QueueMediaProcessing(ctx, entityType, entityID, ProcessingJobScrubPreview); err != nil {
			return "", err
		}
	}
	_ = service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "THUMBNAIL_CAPTURED", EntityType: entityType, EntityID: entityID, Metadata: map[string]any{"artwork_url": artworkURL}, RequestID: actor.RequestID})
	return artworkURL, nil
}

func (service Service) PreviewSource(ctx context.Context, actor Actor, entityType, entityID string) (PlaybackSource, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return PlaybackSource{}, ErrForbidden
	}
	entityType = strings.ToUpper(entityType)
	status, err := service.repository.PlaybackSourceStatus(ctx, entityType, entityID)
	if err != nil {
		return PlaybackSource{}, err
	}
	if status != "VALID" {
		return PlaybackSource{}, ErrSourceNotValid
	}
	return service.repository.GetPlaybackSource(ctx, entityType, entityID)
}

func (service Service) ArchiveContent(ctx context.Context, actor Actor, entityType, entityID string) error {
	if err := service.authorizeCatalogMutation(ctx, actor, entityType, entityID, false); err != nil {
		return err
	}
	entityType = strings.ToUpper(entityType)
	if err := service.repository.ArchiveContent(ctx, entityType, entityID); err != nil {
		return err
	}
	return service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "CONTENT_ARCHIVED", EntityType: entityType, EntityID: entityID, Metadata: map[string]any{}, RequestID: actor.RequestID})
}

func (service Service) DeleteMovie(ctx context.Context, actor Actor, id string) error {
	if actor.Role != domain.RoleSuperAdmin {
		return ErrForbidden
	}
	if err := service.repository.DeleteMovie(ctx, id); err != nil {
		return err
	}
	return service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "MOVIE_DELETED", EntityType: "MOVIE", EntityID: id, Metadata: map[string]any{}, RequestID: actor.RequestID})
}

func (service Service) DeleteContent(ctx context.Context, actor Actor, entityType, id string) error {
	if actor.Role != domain.RoleSuperAdmin {
		return ErrForbidden
	}
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	if entityType != "CHANNEL" && entityType != "CATEGORY" && entityType != "SERIES" && entityType != "SEASON" && entityType != "EPISODE" {
		return ErrUnsupportedContentType
	}
	if err := service.repository.DeleteContent(ctx, entityType, id); err != nil {
		return err
	}
	return service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: entityType + "_DELETED", EntityType: entityType, EntityID: id, Metadata: map[string]any{}, RequestID: actor.RequestID})
}

func (service Service) WithSourceValidator(validator SourceValidator) Service {
	service.validator = validator
	return service
}

func (service Service) ValidateSource(ctx context.Context, actor Actor, entityType, entityID string) (SourceValidation, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, entityType, entityID, false); err != nil {
		return SourceValidation{}, err
	}
	if queue, ok := service.repository.(VODQueue); ok && (strings.EqualFold(entityType, "MOVIE") || strings.EqualFold(entityType, "EPISODE")) {
		if !service.vodEnabled {
			source, err := service.repository.GetPlaybackSource(ctx, strings.ToUpper(entityType), entityID)
			if err != nil {
				return SourceValidation{}, err
			}
			status, err := service.repository.PlaybackSourceStatus(ctx, strings.ToUpper(entityType), entityID)
			if err != nil {
				return SourceValidation{}, err
			}
			if status == "VALID" && source.PreparationState == "READY" {
				return SourceValidation{Status: "VALID", PreparationStatus: "READY", SourceRevision: source.Revision, Code: "EXISTING_SOURCE_UNCHANGED"}, nil
			}
			return SourceValidation{Status: "INVALID", PreparationStatus: "FAILED", Code: "VOD_PREPARATION_DISABLED"}, nil
		}
		revision, err := queue.QueueVODPreparation(ctx, strings.ToUpper(entityType), entityID)
		if err != nil {
			return SourceValidation{}, err
		}
		if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "VOD_PREPARATION_QUEUED", EntityType: strings.ToUpper(entityType), EntityID: entityID, Metadata: map[string]any{"source_revision": revision}, RequestID: actor.RequestID}); err != nil {
			return SourceValidation{}, err
		}
		return SourceValidation{Status: "PENDING", PreparationStatus: "QUEUED", SourceRevision: revision, Code: "VOD_PREPARATION_QUEUED"}, nil
	}
	if service.validator == nil {
		return SourceValidation{}, ErrValidatorUnavailable
	}
	source, err := service.repository.GetPlaybackSource(ctx, strings.ToUpper(entityType), entityID)
	if err != nil {
		return SourceValidation{}, err
	}
	result := service.validator.Validate(ctx, source)
	if result.Status != "VALID" {
		result.Status = "INVALID"
	}
	if err := service.repository.UpdatePlaybackSourceValidation(ctx, source.ID, result); err != nil {
		return SourceValidation{}, err
	}
	if result.Status == "VALID" && (strings.EqualFold(entityType, "MOVIE") || strings.EqualFold(entityType, "EPISODE")) {
		preparation, err := service.queuePreparation(ctx, strings.ToUpper(entityType), entityID)
		if err != nil {
			return SourceValidation{}, err
		}
		if err := service.repository.QueueMarkerAnalysis(ctx, strings.ToUpper(entityType), entityID); err != nil {
			return SourceValidation{}, err
		}
		result.Preparation = &preparation
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "PLAYBACK_SOURCE_VALIDATED", EntityType: strings.ToUpper(entityType), EntityID: entityID, Metadata: map[string]any{"status": result.Status, "http_status": result.HTTPStatus, "latency_ms": result.LatencyMS}, RequestID: actor.RequestID}); err != nil {
		return SourceValidation{}, err
	}
	return result, nil
}

func (service Service) ListMediaProcessing(ctx context.Context, actor Actor, entityType, entityID string) ([]MediaProcessingJob, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	if entityType != "MOVIE" && entityType != "EPISODE" {
		return nil, ErrUnsupportedContentType
	}
	return service.repository.ListMediaProcessing(ctx, entityType, entityID)
}

func (service Service) RetryMediaProcessing(ctx context.Context, actor Actor, entityType, entityID string) (MediaProcessingQueueResult, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, entityType, entityID, false); err != nil {
		return MediaProcessingQueueResult{}, err
	}
	entityType = strings.ToUpper(strings.TrimSpace(entityType))
	if entityType != "MOVIE" && entityType != "EPISODE" {
		return MediaProcessingQueueResult{}, ErrUnsupportedContentType
	}
	if queue, ok := service.repository.(VODQueue); ok && service.vodEnabled {
		source, err := service.repository.GetPlaybackSource(ctx, entityType, entityID)
		if err != nil {
			return MediaProcessingQueueResult{}, err
		}
		if source.PreparationState != "READY" {
			if _, err = queue.QueueVODPreparation(ctx, entityType, entityID); err != nil {
				return MediaProcessingQueueResult{}, err
			}
			return MediaProcessingQueueResult{QueuedJobTypes: []string{"VOD_PREPARE"}}, nil
		}
	}
	if entityType == "EPISODE" {
		if err := service.authorizeIntroDetection(ctx, actor, entityType, entityID); err != nil {
			return MediaProcessingQueueResult{}, err
		}
	}
	status, err := service.repository.PlaybackSourceStatus(ctx, entityType, entityID)
	if err != nil {
		return MediaProcessingQueueResult{}, err
	}
	if status != "VALID" {
		return MediaProcessingQueueResult{}, ErrSourceNotValid
	}
	preparation, err := service.queuePreparation(ctx, entityType, entityID)
	if err != nil {
		return MediaProcessingQueueResult{}, err
	}
	if err := service.repository.QueueMarkerAnalysis(ctx, entityType, entityID); err != nil {
		return MediaProcessingQueueResult{}, err
	}
	if entityType == "EPISODE" {
		_ = service.repository.QueueIntroDetectionForEpisode(ctx, entityID)
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "MEDIA_PROCESSING_QUEUED", EntityType: entityType, EntityID: entityID, Metadata: map[string]any{}, RequestID: actor.RequestID}); err != nil {
		return MediaProcessingQueueResult{}, err
	}
	return preparation, nil
}

func preparationJobs(hasArtwork bool) []string {
	if hasArtwork {
		return []string{ProcessingJobScrubPreview}
	}
	return []string{ProcessingJobArtwork, ProcessingJobScrubPreview}
}

func (service Service) queuePreparation(ctx context.Context, entityType, entityID string) (MediaProcessingQueueResult, error) {
	hasArtwork, err := service.repository.ArtworkPresence(ctx, entityType, entityID)
	if err != nil {
		return MediaProcessingQueueResult{}, err
	}
	jobTypes := preparationJobs(hasArtwork)
	if err := service.repository.QueueMediaProcessing(ctx, entityType, entityID, jobTypes...); err != nil {
		return MediaProcessingQueueResult{}, err
	}
	return MediaProcessingQueueResult{QueuedJobTypes: jobTypes, ArtworkPreserved: hasArtwork}, nil
}

func NewService(repository Repository, metadata MetadataProvider, policies ...SourcePolicy) Service {
	if store, ok := repository.(RatingPolicyStore); ok {
		metadata = policyMetadataProvider{provider: metadata, store: store}
	}
	service := Service{repository: repository, metadata: metadata}
	if len(policies) > 0 {
		service.policy = policies[0]
	}
	return service
}

func (service Service) SearchMovies(ctx context.Context, actor Actor, query string) ([]MetadataMovie, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.metadata.SearchMovie(ctx, strings.TrimSpace(query))
}

func (service Service) GetMovieMetadata(ctx context.Context, actor Actor, providerID string) (MetadataMovie, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return MetadataMovie{}, ErrForbidden
	}
	return service.metadata.GetMovie(ctx, strings.TrimSpace(providerID))
}

func (service Service) SearchSeriesMetadata(ctx context.Context, actor Actor, query string) ([]MetadataSeries, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	provider, ok := service.metadata.(SeriesMetadataProvider)
	if !ok {
		return nil, errors.New("series metadata provider is unavailable")
	}
	return provider.SearchSeries(ctx, strings.TrimSpace(query))
}

func (service Service) GetSeriesMetadata(ctx context.Context, actor Actor, providerID string) (MetadataSeries, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return MetadataSeries{}, ErrForbidden
	}
	provider, ok := service.metadata.(SeriesMetadataProvider)
	if !ok {
		return MetadataSeries{}, errors.New("series metadata provider is unavailable")
	}
	return provider.GetSeries(ctx, strings.TrimSpace(providerID))
}

func (service Service) ListMovies(ctx context.Context, actor Actor) ([]Movie, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.repository.ListMovies(ctx)
}
func (service Service) UpdateMovie(ctx context.Context, actor Actor, id string, command UpdateMovieCommand) (Movie, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "MOVIE", id, command.Adult != nil && *command.Adult); err != nil {
		return Movie{}, err
	}
	if command.TrailerURL != nil {
		canonical, err := normalizeTrailerURL(*command.TrailerURL)
		if err != nil {
			return Movie{}, err
		}
		command.TrailerURL = &canonical
	}
	if command.TrailerPreviewURL != nil {
		canonical, err := normalizeTrailerPreviewURL(*command.TrailerPreviewURL)
		if err != nil {
			return Movie{}, err
		}
		command.TrailerPreviewURL = &canonical
	}
	if command.RatingCandidate != nil {
		if command.AgeRating == nil {
			return Movie{}, ErrAgeRatingUnverified
		}
		movies, err := service.repository.ListMovies(ctx)
		if err != nil {
			return Movie{}, err
		}
		var metadataID string
		for _, movie := range movies {
			if movie.ID == id {
				metadataID = movie.MetadataProviderID
				break
			}
		}
		if metadataID == "" {
			return Movie{}, errors.New("rating review requires provider metadata")
		}
		metadata, err := service.metadata.GetMovie(ctx, metadataID)
		if err != nil {
			return Movie{}, err
		}
		decision, err := ConfirmRatingCandidate(metadata.RatingCandidates, *command.RatingCandidate, *command.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Movie{}, err
		}
		command.RatingDecision = &decision
	} else if command.AgeRating != nil && validAgeRating(*command.AgeRating) {
		decision, err := ConfirmManualRating(*command.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Movie{}, err
		}
		command.RatingDecision = &decision
	}
	service.captureManualRatingEvidence(ctx, "movie", id, command.RatingDecision)
	if command.Published != nil && *command.Published {
		if err := service.requireNoRatingConflict(ctx, "movie", id, command.RatingDecision); err != nil {
			return Movie{}, err
		}
		status, err := service.repository.PlaybackSourceStatus(ctx, "MOVIE", id)
		if err != nil {
			return Movie{}, err
		}
		if status != "VALID" {
			return Movie{}, ErrSourceNotValid
		}
		movies, err := service.repository.ListMovies(ctx)
		if err != nil {
			return Movie{}, err
		}
		rating := ""
		unverifiedImport := false
		for _, movie := range movies {
			if movie.ID == id {
				rating = movie.AgeRating
				unverifiedImport = movie.AgeRatingSource == "UNVERIFIED"
				break
			}
		}
		if command.AgeRating != nil {
			rating = *command.AgeRating
		}
		if !validAgeRating(rating) || (unverifiedImport && command.AgeRating == nil) {
			return Movie{}, ErrAgeRatingUnverified
		}
	}
	changed, err := service.replaceSourceIfRequested(ctx, "MOVIE", id, command.PlaybackURL, command.SourceType)
	if err != nil {
		return Movie{}, err
	}
	if _, safeVOD := service.repository.(VODQueue); changed && !safeVOD {
		published := false
		command.Published = &published
	}
	item, err := service.repository.UpdateMovie(ctx, id, command)
	if err != nil {
		return Movie{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "MOVIE_UPDATED", EntityType: "MOVIE", EntityID: item.ID, Metadata: map[string]any{"published": item.Published, "adult": item.Adult}, RequestID: actor.RequestID}); err != nil {
		return Movie{}, err
	}
	return item, nil
}
func (service Service) ListCategories(ctx context.Context, actor Actor) ([]Category, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.repository.ListCategories(ctx)
}
func (service Service) UpdateCategory(ctx context.Context, actor Actor, id string, command UpdateCategoryCommand) (Category, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "CATEGORY", id, command.Adult != nil && *command.Adult); err != nil {
		return Category{}, err
	}
	item, err := service.repository.UpdateCategory(ctx, id, command)
	if err != nil {
		return Category{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "CATEGORY_UPDATED", EntityType: "CATEGORY", EntityID: item.ID, Metadata: map[string]any{"published": item.Published, "adult": item.Adult}, RequestID: actor.RequestID}); err != nil {
		return Category{}, err
	}
	return item, nil
}
func (service Service) CreateCategory(ctx context.Context, actor Actor, command CreateCategoryCommand) (Category, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "CATEGORY", "", command.Adult); err != nil {
		return Category{}, err
	}
	if strings.TrimSpace(command.Name) == "" {
		return Category{}, errors.New("category name is required")
	}
	category, err := service.repository.SaveCategory(ctx, Category{Name: strings.TrimSpace(command.Name), Published: command.Publish, Adult: command.Adult, Order: command.Order})
	if err != nil {
		return Category{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "CATEGORY_CREATED", EntityType: "CATEGORY", EntityID: category.ID, Metadata: map[string]any{"adult": category.Adult}, RequestID: actor.RequestID}); err != nil {
		return Category{}, err
	}
	return category, nil
}
func (service Service) ListChannels(ctx context.Context, actor Actor) ([]Channel, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.repository.ListChannels(ctx)
}
func (service Service) UpdateChannel(ctx context.Context, actor Actor, id string, command UpdateChannelCommand) (Channel, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "CHANNEL", id, command.Adult != nil && *command.Adult); err != nil {
		return Channel{}, err
	}
	if command.CategoryID != nil {
		if err := service.authorizeCatalogMutation(ctx, actor, "CATEGORY", *command.CategoryID, false); err != nil {
			return Channel{}, err
		}
	}
	if command.ThumbnailIntervalMinutes != nil && (*command.ThumbnailIntervalMinutes < 5 || *command.ThumbnailIntervalMinutes > 1440) {
		return Channel{}, ErrInvalidThumbnailInterval
	}
	if command.Published != nil && *command.Published {
		status, err := service.repository.PlaybackSourceStatus(ctx, "CHANNEL", id)
		if err != nil {
			return Channel{}, err
		}
		if status != "VALID" {
			return Channel{}, ErrSourceNotValid
		}
	}
	changed, err := service.replaceSourceIfRequested(ctx, "CHANNEL", id, command.PlaybackURL, stringPointer("HLS", command.PlaybackURL != nil))
	if err != nil {
		return Channel{}, err
	}
	if _, safeVOD := service.repository.(VODQueue); changed && !safeVOD {
		published := false
		command.Published = &published
	}
	item, err := service.repository.UpdateChannel(ctx, id, command)
	if err != nil {
		return Channel{}, err
	}
	categoryAdult, err := service.repository.ContentAdult(ctx, "CATEGORY", item.CategoryID)
	if err != nil {
		return Channel{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "CHANNEL_UPDATED", EntityType: "CHANNEL", EntityID: item.ID, Metadata: map[string]any{"published": item.Published, "active": item.Active, "adult": item.Adult || categoryAdult}, RequestID: actor.RequestID}); err != nil {
		return Channel{}, err
	}
	return item, nil
}
func (service Service) CreateChannel(ctx context.Context, actor Actor, command CreateChannelCommand) (Channel, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return Channel{}, ErrForbidden
	}
	if strings.TrimSpace(command.CategoryID) == "" || strings.TrimSpace(command.Name) == "" {
		return Channel{}, errors.New("channel name and category are required")
	}
	categoryAdult, err := service.repository.ContentAdult(ctx, "CATEGORY", command.CategoryID)
	if err != nil {
		return Channel{}, err
	}
	effectiveAdult := command.Adult || categoryAdult
	if err := service.authorizeCatalogMutation(ctx, actor, "CHANNEL", "", effectiveAdult); err != nil {
		return Channel{}, err
	}
	interval := command.ThumbnailIntervalMinutes
	if interval == 0 {
		interval = 30
	}
	if interval < 5 || interval > 1440 {
		return Channel{}, ErrInvalidThumbnailInterval
	}
	if err := service.validatePlayback(command.PlaybackURL, "HLS"); err != nil {
		return Channel{}, err
	}
	ageRating := strings.TrimSpace(command.AgeRating)
	if ageRating == "" {
		ageRating = "ATP"
	}
	channel, err := service.repository.SaveChannel(ctx, Channel{CategoryID: command.CategoryID, Name: strings.TrimSpace(command.Name), AgeRating: ageRating, Adult: command.Adult, Published: false, Active: true, Featured: command.Featured, Priority: command.Priority, LogoURL: strings.TrimSpace(command.LogoURL), ThumbnailIntervalMinutes: interval}, PlaybackSource{URL: command.PlaybackURL, Type: "HLS", Enabled: true, Priority: command.Priority})
	if err != nil {
		return Channel{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "CHANNEL_CREATED", EntityType: "CHANNEL", EntityID: channel.ID, Metadata: map[string]any{"adult": effectiveAdult}, RequestID: actor.RequestID}); err != nil {
		return Channel{}, err
	}
	return channel, nil
}

func (service Service) CreateMovie(ctx context.Context, actor Actor, command CreateMovieCommand) (Movie, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "MOVIE", "", command.Adult); err != nil {
		return Movie{}, err
	}
	if err := service.validatePlayback(command.PlaybackURL, command.SourceType); err != nil {
		return Movie{}, err
	}
	movie := Movie{Title: strings.TrimSpace(command.Title)}
	var candidates []RatingCandidate
	if strings.TrimSpace(command.MetadataID) != "" {
		metadata, err := service.metadata.GetMovie(ctx, command.MetadataID)
		if err != nil {
			return Movie{}, err
		}
		movie = movieFromMetadata(metadata)
		candidates = metadata.RatingCandidates
	}
	applyMovieOverrides(&movie, command)
	canonicalTrailer, err := normalizeTrailerURL(movie.TrailerURL)
	if err != nil {
		return Movie{}, err
	}
	movie.TrailerURL = canonicalTrailer
	canonicalPreview, err := normalizeTrailerPreviewURL(movie.TrailerPreviewURL)
	if err != nil {
		return Movie{}, err
	}
	movie.TrailerPreviewURL = canonicalPreview
	movie.AgeRating = defaultAgeRating(movie.AgeRating)
	movie.AgeRatingSource, movie.AgeRatingCountry, movie.AgeRatingVerifiedAt = ratingProvenance(command.AgeRating, movie.MetadataProvider, movie.AgeRating, candidates)
	if command.RatingCandidate != nil {
		decision, err := ConfirmRatingCandidate(candidates, *command.RatingCandidate, movie.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Movie{}, err
		}
		decision.EvidenceFingerprint = RatingEvidenceFingerprint(candidates)
		movie.AgeRatingSource, movie.AgeRatingCountry, movie.AgeRatingVerifiedAt, movie.RatingReview = decision.Source, decision.Country, decision.VerifiedAt, &decision
	} else if strings.TrimSpace(command.AgeRating) != "" && validAgeRating(movie.AgeRating) {
		decision, err := ConfirmManualRating(movie.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Movie{}, err
		}
		decision.EvidenceFingerprint = RatingEvidenceFingerprint(candidates)
		movie.AgeRatingSource, movie.AgeRatingCountry, movie.AgeRatingVerifiedAt, movie.RatingReview = decision.Source, decision.Country, decision.VerifiedAt, &decision
	} else if movie.AgeRatingSource == "TMDB_PE" || movie.AgeRatingSource == "TMDB_FOREIGN" {
		candidate, ok := selectMappedRating(candidates)
		if ok {
			movie.RatingReview = &RatingDecision{EvidenceFingerprint: RatingEvidenceFingerprint(candidates), Source: movie.AgeRatingSource, Country: candidate.Country, RawRating: candidate.RawRating, System: candidate.System, MappingVersion: candidate.MappingVersion, Reference: candidate.Reference, Edition: candidate.Edition, QueriedAt: candidate.QueriedAt, VerifiedAt: movie.AgeRatingVerifiedAt}
		}
	}
	if movie.Title == "" {
		return Movie{}, errors.New("movie title is required")
	}
	movie.Published, movie.Featured, movie.Priority = false, command.Featured, command.Priority
	movie.Adult = command.Adult
	source := PlaybackSource{URL: command.PlaybackURL, Type: command.SourceType, Enabled: true}
	saved, err := service.repository.SaveMovie(ctx, movie, source)
	if err != nil {
		return Movie{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{
		AdminID: actor.ID, Action: actionForMovie(saved.Published), EntityType: "MOVIE", EntityID: saved.ID,
		Metadata: map[string]any{"adult": saved.Adult}, RequestID: actor.RequestID,
	}); err != nil {
		return Movie{}, err
	}
	return saved, nil
}

func applyMovieOverrides(movie *Movie, command CreateMovieCommand) {
	if value := strings.TrimSpace(command.Title); value != "" {
		movie.Title = value
	}
	if value := strings.TrimSpace(command.OriginalTitle); value != "" {
		movie.OriginalTitle = value
	}
	if value := strings.TrimSpace(command.Description); value != "" {
		movie.Description = value
	}
	if command.Year > 0 {
		movie.Year = command.Year
	}
	if command.RuntimeMinutes > 0 {
		movie.RuntimeMinutes = command.RuntimeMinutes
	}
	if value := strings.TrimSpace(command.AgeRating); value != "" {
		movie.AgeRating = value
	}
	if command.Genres != nil {
		movie.Genres = command.Genres
	}
	if command.Cast != nil {
		movie.Cast = command.Cast
	}
	if value := strings.TrimSpace(command.Director); value != "" {
		movie.Director = value
	}
	if value := strings.TrimSpace(command.PosterURL); value != "" {
		movie.PosterURL = value
	}
	if value := strings.TrimSpace(command.BackdropURL); value != "" {
		movie.BackdropURL = value
	}
	if value := strings.TrimSpace(command.TrailerURL); value != "" {
		movie.TrailerURL = value
	}
	movie.TrailerPreviewURL = strings.TrimSpace(command.TrailerPreviewURL)
}

func (service Service) ListSeries(ctx context.Context, actor Actor) ([]Series, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.repository.ListSeries(ctx)
}
func (service Service) CreateSeries(ctx context.Context, actor Actor, command CreateSeriesCommand) (Series, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "SERIES", "", command.Adult); err != nil {
		return Series{}, err
	}
	canonicalTrailer, err := normalizeTrailerURL(command.TrailerURL)
	if err != nil {
		return Series{}, err
	}
	command.TrailerURL = canonicalTrailer
	canonicalPreview, err := normalizeTrailerPreviewURL(command.TrailerPreviewURL)
	if err != nil {
		return Series{}, err
	}
	command.TrailerPreviewURL = canonicalPreview
	item := Series{Title: strings.TrimSpace(command.Title), OriginalTitle: strings.TrimSpace(command.OriginalTitle), Description: strings.TrimSpace(command.Description), Year: command.Year, AgeRating: defaultAgeRating(command.AgeRating), Genres: command.Genres, Cast: command.Cast, Director: strings.TrimSpace(command.Director), PosterURL: strings.TrimSpace(command.PosterURL), BackdropURL: strings.TrimSpace(command.BackdropURL), TrailerURL: strings.TrimSpace(command.TrailerURL), TrailerPreviewURL: canonicalPreview, Published: false, Featured: command.Featured, Priority: command.Priority}
	var candidates []RatingCandidate
	if command.MetadataID != "" {
		provider, ok := service.metadata.(SeriesMetadataProvider)
		if !ok {
			return Series{}, errors.New("series metadata provider is unavailable")
		}
		metadata, err := provider.GetSeries(ctx, command.MetadataID)
		if err != nil {
			return Series{}, err
		}
		item.MetadataProvider, item.MetadataProviderID, item.IMDbID = metadata.Provider, metadata.ProviderID, metadata.IMDbID
		candidates = metadata.RatingCandidates
		item.ProviderRating, item.ProviderVoteCount = metadata.ProviderRating, metadata.ProviderVoteCount
		if strings.TrimSpace(command.AgeRating) == "" {
			item.AgeRating = defaultAgeRating(metadata.AgeRating)
		}
		if item.Title == "" {
			item.Title = metadata.Title
		}
		if item.OriginalTitle == "" {
			item.OriginalTitle = metadata.OriginalTitle
		}
		if item.Description == "" {
			item.Description = metadata.Description
		}
		if item.Year == 0 {
			item.Year = metadata.Year
		}
		if len(item.Genres) == 0 {
			item.Genres = metadata.Genres
		}
		if len(item.Cast) == 0 {
			item.Cast = metadata.Cast
		}
		if item.Director == "" {
			item.Director = metadata.Director
		}
		if item.PosterURL == "" {
			item.PosterURL = metadata.PosterURL
		}
		if item.BackdropURL == "" {
			item.BackdropURL = metadata.BackdropURL
		}
	}
	item.AgeRatingSource, item.AgeRatingCountry, item.AgeRatingVerifiedAt = ratingProvenance(command.AgeRating, item.MetadataProvider, item.AgeRating, candidates)
	if command.RatingCandidate != nil {
		decision, err := ConfirmRatingCandidate(candidates, *command.RatingCandidate, item.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Series{}, err
		}
		decision.EvidenceFingerprint = RatingEvidenceFingerprint(candidates)
		item.AgeRatingSource, item.AgeRatingCountry, item.AgeRatingVerifiedAt, item.RatingReview = decision.Source, decision.Country, decision.VerifiedAt, &decision
	} else if strings.TrimSpace(command.AgeRating) != "" && validAgeRating(item.AgeRating) {
		decision, err := ConfirmManualRating(item.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Series{}, err
		}
		decision.EvidenceFingerprint = RatingEvidenceFingerprint(candidates)
		item.AgeRatingSource, item.AgeRatingCountry, item.AgeRatingVerifiedAt, item.RatingReview = decision.Source, decision.Country, decision.VerifiedAt, &decision
	} else if item.AgeRatingSource == "TMDB_PE" || item.AgeRatingSource == "TMDB_FOREIGN" {
		candidate, ok := selectMappedRating(candidates)
		if ok {
			item.RatingReview = &RatingDecision{EvidenceFingerprint: RatingEvidenceFingerprint(candidates), Source: item.AgeRatingSource, Country: candidate.Country, RawRating: candidate.RawRating, System: candidate.System, MappingVersion: candidate.MappingVersion, Reference: candidate.Reference, Edition: candidate.Edition, QueriedAt: candidate.QueriedAt, VerifiedAt: item.AgeRatingVerifiedAt}
		}
	}
	if item.Title == "" {
		return Series{}, errors.New("series title is required")
	}
	item.Adult = command.Adult
	item, err = service.repository.SaveSeries(ctx, item)
	if err != nil {
		return Series{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "SERIES_CREATED", EntityType: "SERIES", EntityID: item.ID, Metadata: map[string]any{"adult": item.Adult}, RequestID: actor.RequestID}); err != nil {
		return Series{}, err
	}
	return item, nil
}
func (service Service) UpdateSeries(ctx context.Context, actor Actor, id string, command UpdateSeriesCommand) (Series, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "SERIES", id, command.Adult != nil && *command.Adult); err != nil {
		return Series{}, err
	}
	if command.TrailerURL != nil {
		canonical, err := normalizeTrailerURL(*command.TrailerURL)
		if err != nil {
			return Series{}, err
		}
		command.TrailerURL = &canonical
	}
	if command.TrailerPreviewURL != nil {
		canonical, err := normalizeTrailerPreviewURL(*command.TrailerPreviewURL)
		if err != nil {
			return Series{}, err
		}
		command.TrailerPreviewURL = &canonical
	}
	if command.RatingCandidate != nil {
		if command.AgeRating == nil {
			return Series{}, ErrAgeRatingUnverified
		}
		series, err := service.repository.ListSeries(ctx)
		if err != nil {
			return Series{}, err
		}
		var metadataID string
		for _, item := range series {
			if item.ID == id {
				metadataID = item.MetadataProviderID
				break
			}
		}
		if metadataID == "" {
			return Series{}, errors.New("rating review requires provider metadata")
		}
		provider, ok := service.metadata.(SeriesMetadataProvider)
		if !ok {
			return Series{}, errors.New("series metadata provider is unavailable")
		}
		metadata, err := provider.GetSeries(ctx, metadataID)
		if err != nil {
			return Series{}, err
		}
		decision, err := ConfirmRatingCandidate(metadata.RatingCandidates, *command.RatingCandidate, *command.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Series{}, err
		}
		command.RatingDecision = &decision
	} else if command.AgeRating != nil && validAgeRating(*command.AgeRating) {
		decision, err := ConfirmManualRating(*command.AgeRating, command.RatingReviewReason, actor.ID)
		if err != nil {
			return Series{}, err
		}
		command.RatingDecision = &decision
	}
	service.captureManualRatingEvidence(ctx, "series", id, command.RatingDecision)
	if command.Published != nil && *command.Published {
		if err := service.requireNoRatingConflict(ctx, "series", id, command.RatingDecision); err != nil {
			return Series{}, err
		}
		playable, err := service.repository.SeriesHasPlayableEpisode(ctx, id)
		if err != nil {
			return Series{}, err
		}
		if !playable {
			return Series{}, ErrSeriesNotPlayable
		}
		series, err := service.repository.ListSeries(ctx)
		if err != nil {
			return Series{}, err
		}
		rating := ""
		unverifiedImport := false
		for _, item := range series {
			if item.ID == id {
				rating = item.AgeRating
				unverifiedImport = item.AgeRatingSource == "UNVERIFIED"
				break
			}
		}
		if command.AgeRating != nil {
			rating = *command.AgeRating
		}
		if !validAgeRating(rating) || (unverifiedImport && command.AgeRating == nil) {
			return Series{}, ErrAgeRatingUnverified
		}
	}
	item, err := service.repository.UpdateSeries(ctx, id, command)
	if err != nil {
		return Series{}, err
	}
	if err := service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "SERIES_UPDATED", EntityType: "SERIES", EntityID: item.ID, Metadata: map[string]any{"published": item.Published, "adult": item.Adult}, RequestID: actor.RequestID}); err != nil {
		return Series{}, err
	}
	return item, nil
}
func (service Service) ListSeasons(ctx context.Context, actor Actor, seriesID string) ([]Season, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.repository.ListSeasons(ctx, seriesID)
}
func (service Service) CreateSeason(ctx context.Context, actor Actor, seriesID string, command CreateSeasonCommand) (Season, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "SERIES", seriesID, false); err != nil {
		return Season{}, err
	}
	if command.Number < 0 {
		return Season{}, errors.New("season number is invalid")
	}
	item, err := service.repository.SaveSeason(ctx, Season{SeriesID: seriesID, Number: command.Number, Title: strings.TrimSpace(command.Title), Order: command.Order})
	if err != nil {
		return Season{}, err
	}
	_ = service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "SEASON_CREATED", EntityType: "SEASON", EntityID: item.ID, Metadata: map[string]any{"series_id": seriesID}, RequestID: actor.RequestID})
	return item, nil
}
func (service Service) UpdateSeason(ctx context.Context, actor Actor, id string, command UpdateSeasonCommand) (Season, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "SEASON", id, false); err != nil {
		return Season{}, err
	}
	if command.Number != nil && *command.Number < 0 {
		return Season{}, errors.New("season number is invalid")
	}
	item, err := service.repository.UpdateSeason(ctx, id, command)
	if err != nil {
		return Season{}, err
	}
	_ = service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "SEASON_UPDATED", EntityType: "SEASON", EntityID: item.ID, Metadata: map[string]any{"series_id": item.SeriesID}, RequestID: actor.RequestID})
	return item, nil
}
func (service Service) ListEpisodes(ctx context.Context, actor Actor, seasonID string) ([]Episode, error) {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return nil, ErrForbidden
	}
	return service.repository.ListEpisodes(ctx, seasonID)
}
func (service Service) CreateEpisode(ctx context.Context, actor Actor, seasonID string, command CreateEpisodeCommand) (Episode, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "SEASON", seasonID, false); err != nil {
		return Episode{}, err
	}
	if command.Number < 0 || strings.TrimSpace(command.Title) == "" || command.IntroStartSeconds < 0 || command.IntroEndSeconds < command.IntroStartSeconds {
		return Episode{}, errors.New("episode data is invalid")
	}
	playback := PlaybackSource{URL: strings.TrimSpace(command.PlaybackURL), Type: strings.ToUpper(strings.TrimSpace(command.SourceType)), Enabled: true}
	if playback.URL != "" {
		if err := service.validatePlayback(playback.URL, playback.Type); err != nil {
			return Episode{}, err
		}
	}
	item := Episode{SeasonID: seasonID, Number: command.Number, Title: strings.TrimSpace(command.Title), Description: strings.TrimSpace(command.Description), RuntimeMinutes: command.RuntimeMinutes, ThumbnailURL: strings.TrimSpace(command.ThumbnailURL), IntroStartSeconds: command.IntroStartSeconds, IntroEndSeconds: command.IntroEndSeconds, CreditsStartSeconds: command.CreditsStartSeconds, Published: false, Order: command.Order}
	saved, err := service.repository.SaveEpisode(ctx, item, playback)
	if err != nil {
		return Episode{}, err
	}
	_ = service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "EPISODE_CREATED", EntityType: "EPISODE", EntityID: saved.ID, Metadata: map[string]any{"title": saved.Title}, RequestID: actor.RequestID})
	return saved, nil
}
func (service Service) UpdateEpisode(ctx context.Context, actor Actor, id string, command UpdateEpisodeCommand) (Episode, error) {
	if err := service.authorizeCatalogMutation(ctx, actor, "EPISODE", id, false); err != nil {
		return Episode{}, err
	}
	if command.Published != nil && *command.Published {
		status, err := service.repository.PlaybackSourceStatus(ctx, "EPISODE", id)
		if err != nil {
			return Episode{}, err
		}
		if status != "VALID" {
			return Episode{}, ErrSourceNotValid
		}
	}
	if command.IntroStartSeconds != nil && *command.IntroStartSeconds < 0 {
		return Episode{}, errors.New("intro start is invalid")
	}
	changed, err := service.replaceSourceIfRequested(ctx, "EPISODE", id, command.PlaybackURL, command.SourceType)
	if err != nil {
		return Episode{}, err
	}
	if _, safeVOD := service.repository.(VODQueue); changed && !safeVOD {
		published := false
		command.Published = &published
	}
	item, err := service.repository.UpdateEpisode(ctx, id, command)
	if err != nil {
		return Episode{}, err
	}
	_ = service.repository.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "EPISODE_UPDATED", EntityType: "EPISODE", EntityID: item.ID, Metadata: map[string]any{"published": item.Published}, RequestID: actor.RequestID})
	return item, nil
}

// Intro detection queues work for the entire season, even when requested from
// one episode. Authorize its full scope before any processing or state writes.
func (service Service) authorizeIntroDetection(ctx context.Context, actor Actor, entityType, entityID string) error {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return ErrForbidden
	}
	if actor.Role.Allows(domain.PermissionClassifyAdultContent) {
		return nil
	}
	adult, err := service.repository.IntroDetectionAdult(ctx, entityType, entityID)
	if err != nil {
		return err
	}
	if adult {
		return ErrForbidden
	}
	return nil
}

func (service Service) authorizeCatalogMutation(ctx context.Context, actor Actor, entityType, entityID string, adult bool) error {
	if !actor.Role.Allows(domain.PermissionManageCatalog) {
		return ErrForbidden
	}
	if actor.Role.Allows(domain.PermissionClassifyAdultContent) {
		return nil
	}
	if adult {
		return ErrForbidden
	}
	if entityID != "" {
		restricted, err := service.repository.ContentAdult(ctx, strings.ToUpper(strings.TrimSpace(entityType)), entityID)
		if err != nil {
			return err
		}
		if restricted {
			return ErrForbidden
		}
	}
	return nil
}

func (service Service) replaceSourceIfRequested(ctx context.Context, entityType, entityID string, rawURL, sourceType *string) (bool, error) {
	if rawURL == nil && sourceType == nil {
		return false, nil
	}
	existing, err := service.repository.GetPlaybackSource(ctx, entityType, entityID)
	if err != nil {
		return false, err
	}
	if rawURL != nil {
		existing.URL = strings.TrimSpace(*rawURL)
	}
	if sourceType != nil {
		existing.Type = strings.ToUpper(strings.TrimSpace(*sourceType))
	}
	if existing.Type == "" {
		if strings.HasSuffix(strings.ToLower(existing.URL), ".m3u8") {
			existing.Type = "HLS"
		} else {
			existing.Type = "MP4"
		}
	}
	if err := service.validatePlayback(existing.URL, existing.Type); err != nil {
		return false, err
	}
	if err := service.repository.ReplacePlaybackSource(ctx, entityType, entityID, existing); err != nil {
		return false, err
	}
	return true, nil
}

func stringPointer(value string, enabled bool) *string {
	if !enabled {
		return nil
	}
	return &value
}

func defaultAgeRating(value string) string {
	if strings.TrimSpace(value) == "" {
		return "UNRATED"
	}
	return strings.TrimSpace(value)
}

func ratingProvenance(entered, provider, rating string, candidates []RatingCandidate) (string, string, *time.Time) {
	if !validAgeRating(rating) {
		return "UNVERIFIED", "", nil
	}
	now := time.Now().UTC()
	if strings.TrimSpace(entered) != "" {
		return "EDITORIAL", "", &now
	}
	if strings.EqualFold(provider, "TMDB") {
		candidate, ok := selectMappedRating(candidates)
		if ok && candidate.SuggestedLevel == rating {
			if candidate.Country == "PE" {
				return "TMDB_PE", "PE", &now
			}
			return "TMDB_FOREIGN", candidate.Country, &now
		}
	}
	return "UNVERIFIED", "", nil
}

func validAgeRating(value string) bool {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "ATP", "APT", "TP", "7+", "+7", "13+", "+13", "16+", "+16", "18+", "+18":
		return true
	default:
		return false
	}
}

func movieFromMetadata(metadata MetadataMovie) Movie {
	return Movie{
		IMDbID: metadata.IMDbID, Title: metadata.Title, OriginalTitle: metadata.OriginalTitle,
		Description: metadata.Description, Year: metadata.Year, RuntimeMinutes: metadata.RuntimeMinutes,
		AgeRating: metadata.AgeRating, Genres: metadata.Genres, Cast: metadata.Cast, Director: metadata.Director,
		PosterURL: metadata.PosterURL, BackdropURL: metadata.BackdropURL,
		MetadataProvider: metadata.Provider, MetadataProviderID: metadata.ProviderID,
		IMDbRating: metadata.IMDbRating, IMDbVoteCount: metadata.IMDbVoteCount,
		ProviderRating: metadata.ProviderRating, ProviderVoteCount: metadata.ProviderVoteCount,
	}
}

func (service Service) validatePlayback(rawURL, sourceType string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Host == "" || !supportedVODInput(sourceType) {
		return ErrInvalidPlayback
	}
	host := parsed.Hostname()
	if strings.EqualFold(host, "localhost") || strings.EqualFold(host, "0.0.0.0") {
		return ErrInvalidPlayback
	}
	address := net.ParseIP(host)
	privateIP := address != nil && address.IsPrivate() && !address.IsLoopback() && !address.IsUnspecified()
	allowPrivate := service.policy.AllowPrivatePlayback && (hostAllowed(host, service.policy.AllowedPrivateHosts) || privateIP)
	if parsed.Scheme != "https" && !(allowPrivate && parsed.Scheme == "http") {
		return ErrInvalidPlayback
	}
	if address != nil && (address.IsLoopback() || address.IsLinkLocalUnicast() || address.IsUnspecified() || (address.IsPrivate() && !allowPrivate)) {
		return ErrInvalidPlayback
	}
	path := strings.ToLower(parsed.Path)
	if (sourceType == "HLS" && strings.HasSuffix(path, ".mp4")) || (sourceType == "MP4" && strings.HasSuffix(path, ".m3u8")) {
		return ErrInvalidPlayback
	}
	return nil
}

func hostAllowed(host string, allowed []string) bool {
	for _, value := range allowed {
		if strings.EqualFold(strings.TrimSpace(value), host) {
			return true
		}
	}
	return false
}

func actionForMovie(published bool) string {
	if published {
		return "MOVIE_PUBLISHED"
	}
	return "MOVIE_CREATED"
}

func supportedVODInput(kind string) bool {
	switch kind {
	case "MP4", "HLS", "MKV", "WEBM", "AVI", "DASH":
		return true
	}
	return false
}

func (s Service) WithVODPreparation(enabled bool) Service { s.vodEnabled = enabled; return s }

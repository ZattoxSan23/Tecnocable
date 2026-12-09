package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestCreateChannelCommandJSONContract(t *testing.T) {
	decoder := json.NewDecoder(bytes.NewBufferString(`{"category_id":"category-1","name":"Canal local","age_rating":"ATP","playback_url":"https://tv.example/live.m3u8","publish":false,"thumbnail_interval_minutes":15}`))
	decoder.DisallowUnknownFields()
	var command CreateChannelCommand
	if err := decoder.Decode(&command); err != nil {
		t.Fatalf("decode CreateChannelCommand: %v", err)
	}
	if command.CategoryID != "category-1" || command.PlaybackURL == "" || command.AgeRating != "ATP" || command.ThumbnailIntervalMinutes != 15 {
		t.Fatalf("decoded command=%#v", command)
	}
}

func TestCreateChannelValidatesThumbnailInterval(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	command := CreateChannelCommand{CategoryID: "category-1", Name: "Noticias", PlaybackURL: "https://tv.example/live.m3u8", ThumbnailIntervalMinutes: 15}
	channel, err := service.CreateChannel(context.Background(), Actor{Role: domain.RoleContentManager}, command)
	if err != nil || channel.ThumbnailIntervalMinutes != 15 {
		t.Fatalf("CreateChannel()=%#v,%v", channel, err)
	}
	command.ThumbnailIntervalMinutes = 4
	if _, err := service.CreateChannel(context.Background(), Actor{Role: domain.RoleContentManager}, command); err != ErrInvalidThumbnailInterval {
		t.Fatalf("CreateChannel(interval=4)=%v", err)
	}
}

func TestCreateMovieUsesMetadataAndAuditsContentManagerAction(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{movie: MetadataMovie{
		IMDbID: "tt0816692", Title: "Interstellar", Year: 2014, RuntimeMinutes: 169,
	}})

	movie, err := service.CreateMovie(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, CreateMovieCommand{
		MetadataID: "tt0816692", PlaybackURL: "https://vod.example/interstellar/master.m3u8", SourceType: "HLS",
	})
	if err != nil {
		t.Fatalf("CreateMovie() error = %v", err)
	}
	if movie.Title != "Interstellar" || movie.IMDbID != "tt0816692" {
		t.Fatalf("movie = %#v", movie)
	}
	if len(repository.movies) != 1 || len(repository.audits) != 1 {
		t.Fatalf("movies=%d audits=%d, want one each", len(repository.movies), len(repository.audits))
	}
}

func TestGetMovieMetadataReturnsFullProviderRecord(t *testing.T) {
	want := MetadataMovie{ProviderID: "123", Title: "Interstellar", RuntimeMinutes: 169, Cast: []string{"Actor"}}
	service := NewService(&repositorySpy{}, metadataStub{movie: want})
	got, err := service.GetMovieMetadata(context.Background(), Actor{Role: domain.RoleContentManager}, "123")
	if err != nil || got.RuntimeMinutes != 169 || len(got.Cast) != 1 {
		t.Fatalf("GetMovieMetadata()=%#v,%v", got, err)
	}
}

func TestSearchAndGetSeriesMetadata(t *testing.T) {
	metadata := metadataStub{series: MetadataSeries{ProviderID: "456", Title: "Dark", Genres: []string{"Drama"}, Cast: []string{"Actor"}}}
	service := NewService(&repositorySpy{}, metadata)
	items, err := service.SearchSeriesMetadata(context.Background(), Actor{Role: domain.RoleContentManager}, "Dark")
	if err != nil || len(items) != 1 || items[0].Title != "Dark" {
		t.Fatalf("SearchSeriesMetadata()=%#v,%v", items, err)
	}
	detail, err := service.GetSeriesMetadata(context.Background(), Actor{Role: domain.RoleContentManager}, "456")
	if err != nil || len(detail.Cast) != 1 {
		t.Fatalf("GetSeriesMetadata()=%#v,%v", detail, err)
	}
}

func TestSupportCannotCreateMovie(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{})
	_, err := service.CreateMovie(context.Background(), Actor{ID: "support-1", Role: domain.RoleSupport}, CreateMovieCommand{Title: "Manual", PlaybackURL: "https://vod.example/movie.mp4", SourceType: "MP4"})
	if err != ErrForbidden {
		t.Fatalf("CreateMovie() error = %v, want ErrForbidden", err)
	}
}

func TestCreateMovieWithPublishRequestedStaysDraftUntilSourceValidation(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	movie, err := service.CreateMovie(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, CreateMovieCommand{
		Title: "Pending movie", PlaybackURL: "https://vod.example/movie.mp4", SourceType: "MP4", Publish: true,
	})
	if err != nil {
		t.Fatalf("CreateMovie() error = %v", err)
	}
	if movie.Published || len(repository.movies) != 1 || repository.movies[0].Published {
		t.Fatalf("movie published before validation: %#v", movie)
	}
}

func TestCreateManualMoviePersistsEditorialFields(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	movie, err := service.CreateMovie(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, CreateMovieCommand{Title: "Reflexión", Description: "Un joven renuncia a su trabajo", Year: 2026, RuntimeMinutes: 12, AgeRating: "+13", RatingReviewReason: "Revisión editorial", PosterURL: "https://img.example/poster.jpg", BackdropURL: "https://img.example/backdrop.jpg", TrailerURL: "https://video.example/trailer.mp4", PlaybackURL: "https://vod.example/reflexion.mp4", SourceType: "MP4"})
	if err != nil || movie.Description == "" || movie.Year != 2026 || movie.PosterURL == "" || movie.TrailerURL == "" {
		t.Fatalf("CreateMovie() = %#v, %v", movie, err)
	}
}

func TestValidateMovieSourceRecordsValidResult(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true}}
	service := NewService(repository, metadataStub{}).WithSourceValidator(sourceValidatorStub{result: SourceValidation{Status: "VALID", HTTPStatus: 206, LatencyMS: 25}})
	result, err := service.ValidateSource(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1")
	if err != nil || result.Status != "VALID" || repository.validation.Status != "VALID" {
		t.Fatalf("ValidateSource() = %#v, %v, persisted=%#v", result, err, repository.validation)
	}
	if len(repository.queuedProcessing) != 2 || repository.queuedProcessing[0] != ProcessingJobArtwork || repository.queuedProcessing[1] != ProcessingJobScrubPreview {
		t.Fatalf("queued processing=%v, want artwork and scrub preview", repository.queuedProcessing)
	}
}

func TestValidateMovieSourceQueuesAutomaticMarkerAnalysis(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true}}
	service := NewService(repository, metadataStub{}).WithSourceValidator(sourceValidatorStub{result: SourceValidation{Status: "VALID"}})

	if _, err := service.ValidateSource(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1"); err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedMarkerAnalyses) != 1 {
		t.Fatalf("queued marker analyses=%v, want exactly one", repository.queuedMarkerAnalyses)
	}
	if got := repository.queuedMarkerAnalyses[0]; got.entityType != "MOVIE" || got.entityID != "movie-1" {
		t.Fatalf("queued marker analysis=%#v, want MOVIE/movie-1", got)
	}
}

func TestValidateEpisodeSourceWithMetadataImageQueuesOnlyScrubPreview(t *testing.T) {
	repository := &repositorySpy{
		source:         PlaybackSource{ID: "source-1", URL: "https://vod.example/episode.mp4", Type: "MP4", Enabled: true},
		artworkPresent: true,
	}
	service := NewService(repository, metadataStub{}).WithSourceValidator(sourceValidatorStub{result: SourceValidation{Status: "VALID"}})

	result, err := service.ValidateSource(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "EPISODE", "episode-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedProcessing) != 1 || repository.queuedProcessing[0] != ProcessingJobScrubPreview {
		t.Fatalf("queued processing=%v, want scrub preview only", repository.queuedProcessing)
	}
	if result.Preparation == nil || !result.Preparation.ArtworkPreserved {
		t.Fatalf("validation result=%#v err=%v", result, err)
	}
}

func TestInvalidSourceDoesNotQueueMediaProcessing(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true}}
	service := NewService(repository, metadataStub{}).WithSourceValidator(sourceValidatorStub{result: SourceValidation{Status: "INVALID", HTTPStatus: 404}})
	if _, err := service.ValidateSource(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1"); err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedProcessing) != 0 {
		t.Fatalf("invalid source queued processing=%v", repository.queuedProcessing)
	}
}

func TestGetMarkerAnalysisProgressReturnsLiveSafeState(t *testing.T) {
	repository := &repositorySpy{markerProgress: MarkerAnalysisProgress{
		Status:          "RUNNING",
		Stage:           "EXTRACTING_FEATURES",
		ProgressPercent: 32,
		Message:         "Extrayendo señales de audio e imagen.",
	}}
	service := NewService(repository, metadataStub{})

	progress, err := service.GetMarkerAnalysisProgress(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1")
	if err != nil || !progress.Active() || progress.ProgressPercent != 32 || progress.Stage != "EXTRACTING_FEATURES" {
		t.Fatalf("GetMarkerAnalysisProgress()=%#v,%v", progress, err)
	}
	if _, err := service.GetMarkerAnalysisProgress(context.Background(), Actor{Role: domain.RoleSupport}, "MOVIE", "movie-1"); err != ErrForbidden {
		t.Fatalf("support progress error=%v, want forbidden", err)
	}
}

func TestListMarkerCertificationsReturnsAuditEvidence(t *testing.T) {
	repository := &repositorySpy{markerCertifications: []MarkerCertificationAudit{{
		Kind: domain.DetectionCredits, Status: domain.CertificationAutoReview,
		PredictedStartMillis: 2_843_438, ExistenceConfidence: .9996, BoundaryConfidence: .994,
		Reason: "BOUNDARY_CONFIDENCE",
	}}}
	service := NewService(repository, metadataStub{})

	items, err := service.ListMarkerCertifications(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1")
	if err != nil || len(items) != 1 || items[0].Kind != domain.DetectionCredits || items[0].Status != domain.CertificationAutoReview {
		t.Fatalf("ListMarkerCertifications()=%#v,%v", items, err)
	}
	if _, err := service.ListMarkerCertifications(context.Background(), Actor{Role: domain.RoleSupport}, "MOVIE", "movie-1"); err != ErrForbidden {
		t.Fatalf("support certifications error=%v, want forbidden", err)
	}
}

func TestReviewMarkerCertificationConfirmsAndLocksIt(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})

	err := service.ReviewMarkerCertification(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "EPISODE", "episode-1", MarkerCertificationReviewCommand{Kind: domain.DetectionCredits, Action: MarkerReviewConfirm})
	if err != nil || repository.markerReview.ActorID != "admin-1" || repository.markerReview.Command.Action != MarkerReviewConfirm {
		t.Fatalf("ReviewMarkerCertification() review=%#v err=%v", repository.markerReview, err)
	}
}

func TestListAndRetryMediaProcessingRequireCatalogPermission(t *testing.T) {
	jobs := []MediaProcessingJob{{ID: "job-1", EntityType: "MOVIE", EntityID: "movie-1", JobType: ProcessingJobArtwork, Status: ProcessingStatusRunning, ProgressPercent: 42}}
	repository := &repositorySpy{sourceStatus: "VALID", processingJobs: jobs}
	service := NewService(repository, metadataStub{})
	actor := Actor{ID: "admin-1", Role: domain.RoleContentManager}
	result, err := service.ListMediaProcessing(context.Background(), actor, "MOVIE", "movie-1")
	if err != nil || len(result) != 1 || result[0].ProgressPercent != 42 {
		t.Fatalf("ListMediaProcessing()=%#v,%v", result, err)
	}
	if _, err := service.RetryMediaProcessing(context.Background(), actor, "MOVIE", "movie-1"); err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedProcessing) != 2 {
		t.Fatalf("retry queued=%v", repository.queuedProcessing)
	}
	if _, err := service.ListMediaProcessing(context.Background(), Actor{Role: domain.RoleSupport}, "MOVIE", "movie-1"); err != ErrForbidden {
		t.Fatalf("support list error=%v", err)
	}
}

func TestRetryMediaProcessingPreservesExistingMovieArtwork(t *testing.T) {
	repository := &repositorySpy{sourceStatus: "VALID", artworkPresent: true}
	service := NewService(repository, metadataStub{})

	result, err := service.RetryMediaProcessing(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedProcessing) != 1 || repository.queuedProcessing[0] != ProcessingJobScrubPreview {
		t.Fatalf("queued processing=%v, want scrub preview only", repository.queuedProcessing)
	}
	if !result.ArtworkPreserved || len(result.QueuedJobTypes) != 1 || result.QueuedJobTypes[0] != ProcessingJobScrubPreview {
		t.Fatalf("retry result=%#v", result)
	}
}

func TestRetryMediaProcessingQueuesMarkerReanalysis(t *testing.T) {
	repository := &repositorySpy{sourceStatus: "VALID"}
	service := NewService(repository, metadataStub{})

	if _, err := service.RetryMediaProcessing(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1"); err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedMarkerAnalyses) != 1 {
		t.Fatalf("queued marker analyses=%v, want exactly one", repository.queuedMarkerAnalyses)
	}
}

func TestRecaptureThumbnailRequiresValidSourceAndStoresArtwork(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true}, sourceStatus: "VALID"}
	service := NewService(repository, metadataStub{}).WithThumbnailCapture(thumbnailCaptureStub{url: "/assets/thumbnails/movies/movie-1.jpg"})
	result, err := service.RecaptureThumbnail(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1")
	if err != nil || result == "" || repository.artworkURL != result {
		t.Fatalf("RecaptureThumbnail()=%q,%v stored=%q", result, err, repository.artworkURL)
	}
}

func TestRecaptureMovieQueuesTrackedScrubbingManifest(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{ID: "source-1", URL: "https://vod.example/movie.mp4", Type: "MP4", Enabled: true}, sourceStatus: "VALID"}
	service := NewService(repository, metadataStub{}).
		WithThumbnailCapture(thumbnailCaptureStub{url: "/assets/thumbnails/movies/movie-1.jpg"}).
		WithPreviewThumbnailCapture(previewThumbnailCaptureStub{})
	if _, err := service.RecaptureThumbnail(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1"); err != nil {
		t.Fatal(err)
	}
	if len(repository.queuedProcessing) != 1 || repository.queuedProcessing[0] != ProcessingJobScrubPreview {
		t.Fatalf("queued processing=%v", repository.queuedProcessing)
	}
}

func TestPreviewAndArchiveContentAreAuthorizedAndAudited(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{URL: "https://vod.example/movie.mp4", Type: "MP4"}, sourceStatus: "VALID"}
	service := NewService(repository, metadataStub{})
	source, err := service.PreviewSource(context.Background(), Actor{Role: domain.RoleContentManager}, "MOVIE", "movie-1")
	if err != nil || source.URL == "" {
		t.Fatalf("PreviewSource()=%#v,%v", source, err)
	}
	if err := service.ArchiveContent(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "MOVIE", "movie-1"); err != nil || repository.archivedID != "movie-1" {
		t.Fatalf("ArchiveContent() err=%v id=%q", err, repository.archivedID)
	}
}

func TestOnlySuperAdminCanPermanentlyDeleteMovie(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	if err := service.DeleteMovie(context.Background(), Actor{Role: domain.RoleContentManager}, "movie-1"); err != ErrForbidden {
		t.Fatalf("DeleteMovie(content manager)=%v, want forbidden", err)
	}
	if err := service.DeleteMovie(context.Background(), Actor{ID: "admin-1", Role: domain.RoleSuperAdmin}, "movie-1"); err != nil || repository.deletedID != "movie-1" {
		t.Fatalf("DeleteMovie(super admin)=%v deleted=%q", err, repository.deletedID)
	}
}

func TestOnlySuperAdminCanPermanentlyDeleteAnyCatalogContent(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	if err := service.DeleteContent(context.Background(), Actor{Role: domain.RoleContentManager}, "CHANNEL", "channel-1"); err != ErrForbidden {
		t.Fatalf("DeleteContent(content manager)=%v, want forbidden", err)
	}
	if err := service.DeleteContent(context.Background(), Actor{Role: domain.RoleSuperAdmin}, "UNKNOWN", "content-1"); err != ErrUnsupportedContentType {
		t.Fatalf("DeleteContent(unknown)=%v, want unsupported content type", err)
	}
	for _, entityType := range []string{"CHANNEL", "CATEGORY", "SERIES", "SEASON", "EPISODE"} {
		if err := service.DeleteContent(context.Background(), Actor{ID: "admin-1", Role: domain.RoleSuperAdmin}, entityType, "content-1"); err != nil {
			t.Fatalf("DeleteContent(%s)=%v", entityType, err)
		}
		if repository.deletedType != entityType || repository.deletedID != "content-1" {
			t.Fatalf("deleted=(%q,%q), want (%q,content-1)", repository.deletedType, repository.deletedID, entityType)
		}
	}
}

func TestUpdateSeasonValidatesAndAudits(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{}, SourcePolicy{})
	number := 2
	title := "Temporada dos"
	item, err := service.UpdateSeason(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "season-1", UpdateSeasonCommand{Number: &number, Title: &title})
	if err != nil || item.Number != 2 || item.Title != title || len(repository.audits) != 1 {
		t.Fatalf("UpdateSeason()=%#v,%v audits=%d", item, err, len(repository.audits))
	}
}

func TestPublishingSeriesRequiresPlayableEpisode(t *testing.T) {
	publish := true
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	if _, err := service.UpdateSeries(context.Background(), Actor{Role: domain.RoleContentManager}, "series-1", UpdateSeriesCommand{Published: &publish}); err != ErrSeriesNotPlayable {
		t.Fatalf("UpdateSeries(no playable episode)=%v, want series not playable", err)
	}
	repository.seriesPlayable = true
	repository.series = []Series{{ID: "series-1", AgeRating: "ATP"}}
	if _, err := service.UpdateSeries(context.Background(), Actor{Role: domain.RoleContentManager}, "series-1", UpdateSeriesCommand{Published: &publish}); err != nil {
		t.Fatalf("UpdateSeries(playable episode)=%v", err)
	}
}

func TestPublishingMovieRequiresValidatedSource(t *testing.T) {
	publish := true
	repository := &repositorySpy{sourceStatus: "PENDING"}
	service := NewService(repository, metadataStub{})
	if _, err := service.UpdateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, "movie-1", UpdateMovieCommand{Published: &publish}); !errors.Is(err, ErrSourceNotValid) {
		t.Fatalf("UpdateMovie() error = %v", err)
	}
}

func TestChangingMovieSourceReturnsItToPendingDraft(t *testing.T) {
	repository := &repositorySpy{source: PlaybackSource{ID: "source-1", URL: "https://vod.example/old.mp4", Type: "MP4", Enabled: true}}
	service := NewService(repository, metadataStub{})
	url := "https://vod.example/new.mp4"
	movie, err := service.UpdateMovie(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "movie-1", UpdateMovieCommand{PlaybackURL: &url})
	if err != nil || movie.Published || repository.replacedSource.URL != url {
		t.Fatalf("UpdateMovie() = %#v, %v, source=%#v", movie, err, repository.replacedSource)
	}
}

func TestCreateMovieRejectsPrivatePlaybackHost(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{})
	_, err := service.CreateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, CreateMovieCommand{
		Title: "Internal", PlaybackURL: "https://127.0.0.1/internal.m3u8", SourceType: "HLS",
	})
	if !errors.Is(err, ErrInvalidPlayback) {
		t.Fatalf("expected invalid playback URL, got %v", err)
	}
}

func TestCreateMovieRejectsMismatchedPlaybackFormat(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{})
	_, err := service.CreateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, CreateMovieCommand{
		Title: "Invalid", PlaybackURL: "https://vod.example/video.mp4", SourceType: "HLS",
	})
	if !errors.Is(err, ErrInvalidPlayback) {
		t.Fatalf("expected invalid playback URL, got %v", err)
	}
}

func TestDevelopmentPolicyAllowsEmulatorMP4Only(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{}, SourcePolicy{AllowPrivatePlayback: true, AllowedPrivateHosts: []string{"10.0.2.2"}})
	_, err := service.CreateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, CreateMovieCommand{
		Title: "Local test", PlaybackURL: "http://10.0.2.2:8081/cortometraje.mp4", SourceType: "MP4",
	})
	if err != nil {
		t.Fatalf("CreateMovie() error = %v", err)
	}
	_, err = service.CreateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, CreateMovieCommand{
		Title: "LAN test", PlaybackURL: "http://192.168.1.108:8081/Felix.mp4", SourceType: "MP4",
	})
	if err != nil {
		t.Fatalf("CreateMovie() LAN error = %v", err)
	}
	secure := NewService(&repositorySpy{}, metadataStub{})
	_, err = secure.CreateMovie(context.Background(), Actor{Role: domain.RoleContentManager}, CreateMovieCommand{
		Title: "Local test", PlaybackURL: "http://10.0.2.2:8081/cortometraje.mp4", SourceType: "MP4",
	})
	if !errors.Is(err, ErrInvalidPlayback) {
		t.Fatalf("production policy should reject local source, got %v", err)
	}
}

func TestContentManagerCreatesPendingChannelWithCategory(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	category, err := service.CreateCategory(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, CreateCategoryCommand{Name: "Nacionales", Publish: true})
	if err != nil {
		t.Fatalf("CreateCategory() error = %v", err)
	}
	channel, err := service.CreateChannel(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, CreateChannelCommand{
		CategoryID: category.ID, Name: "Señal abierta", PlaybackURL: "https://cdn.example/live.m3u8", Publish: true,
	})
	if err != nil || channel.Published || len(repository.channels) != 1 || len(repository.categories) != 1 {
		t.Fatalf("CreateChannel() = %#v, %v", channel, err)
	}
}

func TestSearchMovieDelegatesToConfiguredMetadataProvider(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{movie: MetadataMovie{IMDbID: "tt0816692", Title: "Interstellar"}})
	results, err := service.SearchMovies(context.Background(), Actor{Role: domain.RoleContentManager}, "Interstellar")
	if err != nil || len(results) != 1 || results[0].IMDbID != "tt0816692" {
		t.Fatalf("SearchMovies() = %#v, %v", results, err)
	}
}

func TestContentManagerCanUnpublishChannelAndActionIsAudited(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	published := false
	active := false
	channel, err := service.UpdateChannel(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "channel-1", UpdateChannelCommand{Published: &published, Active: &active})
	if err != nil || channel.Published || channel.Active {
		t.Fatalf("UpdateChannel() = %#v, %v", channel, err)
	}
	if len(repository.audits) != 1 || repository.audits[0].Action != "CHANNEL_UPDATED" {
		t.Fatalf("audits = %#v", repository.audits)
	}
}

func TestSupportCannotUpdateCatalog(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{})
	published := false
	if _, err := service.UpdateMovie(context.Background(), Actor{Role: domain.RoleSupport}, "movie-1", UpdateMovieCommand{Published: &published}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("UpdateMovie() error = %v", err)
	}
}

func TestContentManagerCreatesSeriesSeasonAndEpisodeWithIntro(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	series, err := service.CreateSeries(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, CreateSeriesCommand{Title: "Serie", Publish: true})
	if err != nil {
		t.Fatal(err)
	}
	if series.Published {
		t.Fatal("CreateSeries() published a series without playable episodes")
	}
	season, err := service.CreateSeason(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, series.ID, CreateSeasonCommand{Number: 1, Title: "Temporada 1"})
	if err != nil {
		t.Fatal(err)
	}
	episode, err := service.CreateEpisode(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, season.ID, CreateEpisodeCommand{Number: 1, Title: "Piloto", PlaybackURL: "https://vod.example/pilot.mp4", SourceType: "MP4", IntroStartSeconds: 10, IntroEndSeconds: 80, Publish: true})
	if err != nil || episode.IntroEndSeconds != 80 || len(repository.episodes) != 1 {
		t.Fatalf("CreateEpisode() = %#v, %v", episode, err)
	}
}

func TestContentManagerQueuesSeasonIntroDetection(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	if err := service.QueueSeasonIntroDetection(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "season-1"); err != nil {
		t.Fatal(err)
	}
	if repository.queuedIntroSeason != "season-1" {
		t.Fatalf("queued season=%q", repository.queuedIntroSeason)
	}
	if len(repository.audits) != 1 || repository.audits[0].Metadata == nil {
		t.Fatalf("audit=%#v, want non-null metadata", repository.audits)
	}
	if err := service.QueueSeasonIntroDetection(context.Background(), Actor{Role: domain.RoleSupport}, "season-1"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("support error=%v, want forbidden", err)
	}
}

type repositorySpy struct {
	movieUpdate          *UpdateMovieCommand
	seriesUpdate         *UpdateSeriesCommand
	movies               []Movie
	categories           []Category
	channels             []Channel
	audits               []AuditEntry
	series               []Series
	seasons              []Season
	episodes             []Episode
	source               PlaybackSource
	sourceStatus         string
	validation           SourceValidation
	replacedSource       PlaybackSource
	artworkURL           string
	archivedID           string
	deletedID            string
	deletedType          string
	seriesPlayable       bool
	preview              PreviewThumbnails
	previewSaved         chan PreviewThumbnails
	queuedIntroSeason    string
	queuedMarkerAnalyses []markerAnalysisQueue
	markerProgress       MarkerAnalysisProgress
	markerCertifications []MarkerCertificationAudit
	markerReview         MarkerCertificationReview
	queuedProcessing     []string
	processingJobs       []MediaProcessingJob
	artworkPresent       bool
}

func (spy *repositorySpy) QueueIntroDetection(_ context.Context, seasonID string) error {
	spy.queuedIntroSeason = seasonID
	return nil
}
func (spy *repositorySpy) QueueIntroDetectionForEpisode(_ context.Context, episodeID string) error {
	spy.queuedIntroSeason = episodeID
	return nil
}

type markerAnalysisQueue struct {
	entityType string
	entityID   string
}

func (spy *repositorySpy) QueueMarkerAnalysis(_ context.Context, entityType, entityID string) error {
	spy.queuedMarkerAnalyses = append(spy.queuedMarkerAnalyses, markerAnalysisQueue{entityType: entityType, entityID: entityID})
	return nil
}

func (spy *repositorySpy) GetMarkerAnalysisProgress(context.Context, string, string) (MarkerAnalysisProgress, error) {
	return spy.markerProgress, nil
}
func (spy *repositorySpy) ListMarkerCertifications(context.Context, string, string) ([]MarkerCertificationAudit, error) {
	return spy.markerCertifications, nil
}
func (spy *repositorySpy) ReviewMarkerCertification(_ context.Context, _ string, _ string, review MarkerCertificationReview) error {
	spy.markerReview = review
	return nil
}
func (spy *repositorySpy) GetIntroDetectionProgress(context.Context, string) (IntroDetectionProgress, error) {
	return IntroDetectionProgress{Status: "IDLE", Stage: "IDLE"}, nil
}

func (spy *repositorySpy) QueueMediaProcessing(_ context.Context, _, _ string, jobTypes ...string) error {
	spy.queuedProcessing = append(spy.queuedProcessing, jobTypes...)
	return nil
}

func (spy *repositorySpy) ListMediaProcessing(context.Context, string, string) ([]MediaProcessingJob, error) {
	return spy.processingJobs, nil
}

func (spy *repositorySpy) GetPlaybackSource(context.Context, string, string) (PlaybackSource, error) {
	return spy.source, nil
}
func (spy *repositorySpy) ArtworkPresence(context.Context, string, string) (bool, error) {
	return spy.artworkPresent, nil
}
func (spy *repositorySpy) PlaybackSourceStatus(context.Context, string, string) (string, error) {
	return spy.sourceStatus, nil
}
func (spy *repositorySpy) UpdatePlaybackSourceValidation(_ context.Context, _ string, result SourceValidation) error {
	spy.validation = result
	return nil
}
func (spy *repositorySpy) ReplacePlaybackSource(_ context.Context, _, _ string, source PlaybackSource) error {
	spy.replacedSource = source
	return nil
}
func (spy *repositorySpy) UpdateArtworkURL(_ context.Context, _, _ string, url string) error {
	spy.artworkURL = url
	return nil
}
func (spy *repositorySpy) SavePreviewThumbnails(_ context.Context, _, _ string, preview PreviewThumbnails) error {
	spy.preview = preview
	if spy.previewSaved != nil {
		spy.previewSaved <- preview
	}
	return nil
}
func (spy *repositorySpy) ArchiveContent(_ context.Context, _ string, id string) error {
	spy.archivedID = id
	return nil
}
func (spy *repositorySpy) DeleteMovie(_ context.Context, id string) error {
	spy.deletedID = id
	return nil
}
func (spy *repositorySpy) DeleteContent(_ context.Context, entityType, id string) error {
	spy.deletedType = entityType
	spy.deletedID = id
	return nil
}
func (spy *repositorySpy) SeriesHasPlayableEpisode(context.Context, string) (bool, error) {
	return spy.seriesPlayable, nil
}

type sourceValidatorStub struct{ result SourceValidation }

func (stub sourceValidatorStub) Validate(context.Context, PlaybackSource) SourceValidation {
	return stub.result
}

type thumbnailCaptureStub struct{ url string }

func (stub thumbnailCaptureStub) Capture(context.Context, string, string, PlaybackSource) (string, error) {
	return stub.url, nil
}

type previewThumbnailCaptureStub struct{ preview PreviewThumbnails }

func (stub previewThumbnailCaptureStub) CapturePreview(context.Context, string, string, PlaybackSource) (PreviewThumbnails, error) {
	return stub.preview, nil
}

type blockingPreviewThumbnailCapture struct {
	preview PreviewThumbnails
	release <-chan struct{}
}

func (stub blockingPreviewThumbnailCapture) CapturePreview(context.Context, string, string, PlaybackSource) (PreviewThumbnails, error) {
	<-stub.release
	return stub.preview, nil
}

func (spy *repositorySpy) ContentAdult(context.Context, string, string) (bool, error) {
	return false, nil
}

func (spy *repositorySpy) IntroDetectionAdult(context.Context, string, string) (bool, error) {
	return false, nil
}

func (spy *repositorySpy) SaveMovie(_ context.Context, movie Movie, _ PlaybackSource) (Movie, error) {
	movie.ID = "movie-1"
	spy.movies = append(spy.movies, movie)
	return movie, nil
}
func (spy *repositorySpy) ListMovies(context.Context) ([]Movie, error) { return spy.movies, nil }
func (spy *repositorySpy) UpdateMovie(_ context.Context, id string, command UpdateMovieCommand) (Movie, error) {
	spy.movieUpdate = &command
	item := Movie{ID: id, Title: "Movie", Published: true}
	if command.Published != nil {
		item.Published = *command.Published
	}
	return item, nil
}
func (spy *repositorySpy) SaveCategory(_ context.Context, category Category) (Category, error) {
	category.ID = "category-1"
	spy.categories = append(spy.categories, category)
	return category, nil
}
func (spy *repositorySpy) ListCategories(context.Context) ([]Category, error) {
	return spy.categories, nil
}
func (spy *repositorySpy) UpdateCategory(_ context.Context, id string, command UpdateCategoryCommand) (Category, error) {
	return Category{ID: id, Name: "Category"}, nil
}
func (spy *repositorySpy) SaveChannel(_ context.Context, channel Channel, _ PlaybackSource) (Channel, error) {
	channel.ID = "channel-1"
	spy.channels = append(spy.channels, channel)
	return channel, nil
}
func (spy *repositorySpy) ListChannels(context.Context) ([]Channel, error) { return spy.channels, nil }
func (spy *repositorySpy) UpdateChannel(_ context.Context, id string, command UpdateChannelCommand) (Channel, error) {
	item := Channel{ID: id, Name: "Channel", Published: true, Active: true}
	if command.Published != nil {
		item.Published = *command.Published
	}
	if command.Active != nil {
		item.Active = *command.Active
	}
	return item, nil
}
func (spy *repositorySpy) SaveSeries(_ context.Context, item Series) (Series, error) {
	item.ID = "series-1"
	spy.series = append(spy.series, item)
	return item, nil
}
func (spy *repositorySpy) ListSeries(context.Context) ([]Series, error) { return spy.series, nil }
func (spy *repositorySpy) UpdateSeries(_ context.Context, id string, command UpdateSeriesCommand) (Series, error) {
	spy.seriesUpdate = &command
	return Series{ID: id, Title: "Series"}, nil
}
func (spy *repositorySpy) SaveSeason(_ context.Context, item Season) (Season, error) {
	item.ID = "season-1"
	spy.seasons = append(spy.seasons, item)
	return item, nil
}
func (spy *repositorySpy) ListSeasons(context.Context, string) ([]Season, error) {
	return spy.seasons, nil
}
func (spy *repositorySpy) UpdateSeason(_ context.Context, id string, command UpdateSeasonCommand) (Season, error) {
	item := Season{ID: id, SeriesID: "series-1"}
	if command.Number != nil {
		item.Number = *command.Number
	}
	if command.Title != nil {
		item.Title = *command.Title
	}
	if command.Order != nil {
		item.Order = *command.Order
	}
	return item, nil
}
func (spy *repositorySpy) SaveEpisode(_ context.Context, item Episode, _ PlaybackSource) (Episode, error) {
	item.ID = "episode-1"
	spy.episodes = append(spy.episodes, item)
	return item, nil
}
func (spy *repositorySpy) ListEpisodes(context.Context, string) ([]Episode, error) {
	return spy.episodes, nil
}
func (spy *repositorySpy) UpdateEpisode(_ context.Context, id string, _ UpdateEpisodeCommand) (Episode, error) {
	return Episode{ID: id, Title: "Episode"}, nil
}
func (spy *repositorySpy) WriteAudit(_ context.Context, audit AuditEntry) error {
	spy.audits = append(spy.audits, audit)
	return nil
}

type metadataStub struct {
	movie  MetadataMovie
	series MetadataSeries
}

func TestCreateSeriesUsesVerifiedMetadataAgeWhenNotOverridden(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{series: MetadataSeries{Provider: "TMDB", ProviderID: "42", Title: "Serie", AgeRating: "13+"}})
	series, err := service.CreateSeries(context.Background(), Actor{Role: domain.RoleSuperAdmin}, CreateSeriesCommand{MetadataID: "42"})
	if err != nil || series.AgeRating != "13+" {
		t.Fatalf("series age = %q, err = %v", series.AgeRating, err)
	}
}

func TestCreateMoviePersistsForeignRatingReviewWithoutClaimingPeru(t *testing.T) {
	candidate := MapRatingCandidate(RatingCandidate{Provider: "TMDB", Country: "MX", System: "FILM-MX", RawRating: "12", MediaType: "movie", Reference: "https://www.themoviedb.org/movie/42/releases"})
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{movie: MetadataMovie{Provider: "TMDB", ProviderID: "42", Title: "Film", AgeRating: "UNRATED", RatingCandidates: []RatingCandidate{candidate}}})
	movie, err := service.CreateMovie(context.Background(), Actor{ID: "editor-1", Role: domain.RoleSuperAdmin}, CreateMovieCommand{MetadataID: "42", AgeRating: "13+", RatingCandidate: &candidate, RatingReviewReason: "Estreno MX confirmado", PlaybackURL: "https://vod.example/film.mp4", SourceType: "MP4"})
	if err != nil || movie.AgeRatingSource != "EDITORIAL_VERIFIED" || movie.AgeRatingCountry != "MX" || movie.RatingReview == nil || movie.RatingReview.RawRating != "12" || movie.RatingReview.ReviewedBy != "editor-1" {
		t.Fatalf("movie=%#v err=%v", movie, err)
	}
}

func TestCreateSeriesRejectsStaleRatingCandidate(t *testing.T) {
	candidate := MapRatingCandidate(RatingCandidate{Provider: "TMDB", Country: "US", RawRating: "TV-MA", MediaType: "series", Reference: "https://www.themoviedb.org/tv/42/content-ratings"})
	service := NewService(&repositorySpy{}, metadataStub{series: MetadataSeries{Provider: "TMDB", ProviderID: "42", Title: "Series", AgeRating: "UNRATED"}})
	_, err := service.CreateSeries(context.Background(), Actor{ID: "editor-1", Role: domain.RoleSuperAdmin}, CreateSeriesCommand{MetadataID: "42", AgeRating: "18+", RatingCandidate: &candidate, RatingReviewReason: "Reviewed"})
	if !errors.Is(err, ErrRatingCandidateStale) {
		t.Fatalf("stale candidate error=%v", err)
	}
}

func TestPublishingConfirmedForeignRatingPreservesDecision(t *testing.T) {
	repository := &repositorySpy{movies: []Movie{{ID: "movie-1", MetadataProvider: "TMDB", AgeRating: "13+", AgeRatingSource: "EDITORIAL_VERIFIED", AgeRatingCountry: "MX", RatingReview: &RatingDecision{Country: "MX", RawRating: "12"}}}, sourceStatus: "VALID"}
	service := NewService(repository, metadataStub{})
	publish := true
	if _, err := service.UpdateMovie(context.Background(), Actor{Role: domain.RoleSuperAdmin}, "movie-1", UpdateMovieCommand{Published: &publish}); err != nil {
		t.Fatalf("publish confirmed foreign rating: %v", err)
	}
}

func TestDirectManualRatingUpdateCannotPublishWithoutReviewReason(t *testing.T) {
	repository := &repositorySpy{movies: []Movie{{ID: "movie-1", MetadataProvider: "TMDB", AgeRating: "UNRATED", AgeRatingSource: "UNVERIFIED"}}, series: []Series{{ID: "series-1", MetadataProvider: "TMDB", AgeRating: "UNRATED", AgeRatingSource: "UNVERIFIED"}}, sourceStatus: "VALID", seriesPlayable: true}
	service := NewService(repository, metadataStub{})
	publish, age := true, "13+"
	actor := Actor{ID: "editor-1", Role: domain.RoleSuperAdmin}
	if _, err := service.UpdateMovie(context.Background(), actor, "movie-1", UpdateMovieCommand{Published: &publish, AgeRating: &age}); err == nil {
		t.Fatal("movie published without manual review reason")
	}
	if _, err := service.UpdateSeries(context.Background(), actor, "series-1", UpdateSeriesCommand{Published: &publish, AgeRating: &age}); err == nil {
		t.Fatal("series published without manual review reason")
	}
}

func TestDirectManualRatingUpdateRecordsReviewerBeforePublishing(t *testing.T) {
	repository := &repositorySpy{movies: []Movie{{ID: "movie-1", MetadataProvider: "TMDB", AgeRating: "UNRATED", AgeRatingSource: "UNVERIFIED"}}, series: []Series{{ID: "series-1", MetadataProvider: "TMDB", AgeRating: "UNRATED", AgeRatingSource: "UNVERIFIED"}}, sourceStatus: "VALID", seriesPlayable: true}
	service := NewService(repository, metadataStub{})
	publish, age := true, "13+"
	actor := Actor{ID: "editor-1", Role: domain.RoleSuperAdmin}
	if _, err := service.UpdateMovie(context.Background(), actor, "movie-1", UpdateMovieCommand{Published: &publish, AgeRating: &age, RatingReviewReason: "Revisión manual de la edición"}); err != nil {
		t.Fatalf("movie review: %v", err)
	}
	if repository.movieUpdate == nil || repository.movieUpdate.RatingDecision == nil || repository.movieUpdate.RatingDecision.ReviewedBy != "editor-1" {
		t.Fatalf("movie decision=%#v", repository.movieUpdate)
	}
	if _, err := service.UpdateSeries(context.Background(), actor, "series-1", UpdateSeriesCommand{Published: &publish, AgeRating: &age, RatingReviewReason: "Revisión manual de la edición"}); err != nil {
		t.Fatalf("series review: %v", err)
	}
	if repository.seriesUpdate == nil || repository.seriesUpdate.RatingDecision == nil || repository.seriesUpdate.RatingDecision.ReviewedBy != "editor-1" {
		t.Fatalf("series decision=%#v", repository.seriesUpdate)
	}
}

func TestCreateManualRatingRequiresReviewReason(t *testing.T) {
	service := NewService(&repositorySpy{}, metadataStub{})
	actor := Actor{ID: "editor-1", Role: domain.RoleSuperAdmin}
	if _, err := service.CreateMovie(context.Background(), actor, CreateMovieCommand{Title: "Movie", AgeRating: "13+", PlaybackURL: "https://vod.example/film.mp4", SourceType: "MP4"}); err == nil {
		t.Fatal("manual movie age without reason accepted")
	}
	if _, err := service.CreateSeries(context.Background(), actor, CreateSeriesCommand{Title: "Series", AgeRating: "13+"}); err == nil {
		t.Fatal("manual series age without reason accepted")
	}
}

func TestCreationWithoutAgeStartsUnrated(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	actor := Actor{Role: domain.RoleSuperAdmin}
	movie, err := service.CreateMovie(context.Background(), actor, CreateMovieCommand{Title: "Manual", PlaybackURL: "https://cdn.test/movie.mp4", SourceType: "MP4"})
	if err != nil || movie.AgeRating != "UNRATED" {
		t.Fatalf("movie age = %q, err = %v", movie.AgeRating, err)
	}
	series, err := service.CreateSeries(context.Background(), actor, CreateSeriesCommand{Title: "Manual"})
	if err != nil || series.AgeRating != "UNRATED" {
		t.Fatalf("series age = %q, err = %v", series.AgeRating, err)
	}
}

func TestAgeRatingProvenanceDistinguishesPeruCertificationFromEditorialReview(t *testing.T) {
	peru := []RatingCandidate{{Provider: "TMDB", Country: "PE", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "13+", SuggestedLevel: "13+"}}
	providerSource, country, verifiedAt := ratingProvenance("", "TMDB", "13+", peru)
	if providerSource != "TMDB_PE" || country != "PE" || verifiedAt == nil {
		t.Fatalf("TMDB PE provenance = %q, %q, %v", providerSource, country, verifiedAt)
	}
	foreign := []RatingCandidate{{Provider: "TMDB", Country: "US", System: "TMDB_RELEASE_DATES", MediaType: "movie", RawRating: "R", SuggestedLevel: "18+"}}
	foreignSource, foreignCountry, foreignVerifiedAt := ratingProvenance("", "TMDB", "18+", foreign)
	if foreignSource != "TMDB_FOREIGN" || foreignCountry != "US" || foreignVerifiedAt == nil {
		t.Fatalf("TMDB foreign provenance = %q, %q, %v", foreignSource, foreignCountry, foreignVerifiedAt)
	}
	manualSource, country, verifiedAt := ratingProvenance("18+", "TMDB", "18+", foreign)
	if manualSource != "EDITORIAL" || country != "" || verifiedAt == nil {
		t.Fatalf("editorial provenance = %q, %q, %v", manualSource, country, verifiedAt)
	}
	unknownSource, country, verifiedAt := ratingProvenance("", "TMDB", "UNRATED", nil)
	if unknownSource != "UNVERIFIED" || country != "" || verifiedAt != nil {
		t.Fatalf("unverified provenance = %q, %q, %v", unknownSource, country, verifiedAt)
	}
}

func TestPublishingLegacyImportedATPRequiresEditorialReview(t *testing.T) {
	repository := &repositorySpy{
		movies:       []Movie{{ID: "movie-1", MetadataProvider: "TMDB", AgeRating: "ATP", AgeRatingSource: "UNVERIFIED"}},
		series:       []Series{{ID: "series-1", MetadataProvider: "TMDB", AgeRating: "ATP", AgeRatingSource: "UNVERIFIED"}},
		sourceStatus: "VALID", seriesPlayable: true,
	}
	service := NewService(repository, metadataStub{})
	actor := Actor{Role: domain.RoleSuperAdmin}
	publish := true
	if _, err := service.UpdateMovie(context.Background(), actor, "movie-1", UpdateMovieCommand{Published: &publish}); err != ErrAgeRatingUnverified {
		t.Fatalf("movie publish err = %v", err)
	}
	if _, err := service.UpdateSeries(context.Background(), actor, "series-1", UpdateSeriesCommand{Published: &publish}); err != ErrAgeRatingUnverified {
		t.Fatalf("series publish err = %v", err)
	}
}

func TestPublishingRejectsUnratedImportedTitles(t *testing.T) {
	repository := &repositorySpy{
		movies:         []Movie{{ID: "movie-1", AgeRating: "UNRATED"}},
		series:         []Series{{ID: "series-1", AgeRating: "UNRATED"}},
		sourceStatus:   "VALID",
		seriesPlayable: true,
	}
	service := NewService(repository, metadataStub{})
	actor := Actor{Role: domain.RoleSuperAdmin}
	publish := true
	if _, err := service.UpdateMovie(context.Background(), actor, "movie-1", UpdateMovieCommand{Published: &publish}); err == nil || !strings.Contains(err.Error(), "age rating") {
		t.Fatalf("movie publish err = %v", err)
	}
	if _, err := service.UpdateSeries(context.Background(), actor, "series-1", UpdateSeriesCommand{Published: &publish}); err == nil || !strings.Contains(err.Error(), "age rating") {
		t.Fatalf("series publish err = %v", err)
	}
}

func (stub metadataStub) SearchMovie(context.Context, string) ([]MetadataMovie, error) {
	return []MetadataMovie{stub.movie}, nil
}
func (stub metadataStub) GetMovie(_ context.Context, _ string) (MetadataMovie, error) {
	return stub.movie, nil
}
func (stub metadataStub) SearchSeries(context.Context, string) ([]MetadataSeries, error) {
	return []MetadataSeries{stub.series}, nil
}
func (stub metadataStub) GetSeries(context.Context, string) (MetadataSeries, error) {
	return stub.series, nil
}

func TestReviewMarkerCertificationKeepsExactMillis(t *testing.T) {
	repository := &repositorySpy{}
	service := NewService(repository, metadataStub{})
	cases := []struct {
		kind       domain.DetectionKind
		start, end int64
	}{
		{domain.DetectionCredits, 2_843_438, 0},
		{domain.DetectionIntro, 312_438, 324_763},
	}
	for _, tc := range cases {
		err := service.ReviewMarkerCertification(context.Background(), Actor{ID: "admin-1", Role: domain.RoleContentManager}, "EPISODE", "episode-1", MarkerCertificationReviewCommand{
			Kind: tc.kind, Action: MarkerReviewCorrect, StartMillis: tc.start, EndMillis: tc.end,
		})
		got := repository.markerReview.Command
		if err != nil || got.StartMillis != tc.start || got.EndMillis != tc.end {
			t.Fatalf("review=%+v err=%v", got, err)
		}
	}
}

func TestManualLegacyUnverifiedRatingCannotPublish(t *testing.T) {
	repository := &repositorySpy{movies: []Movie{{ID: "movie-1", AgeRating: "ATP", AgeRatingSource: "UNVERIFIED"}}, series: []Series{{ID: "series-1", AgeRating: "ATP", AgeRatingSource: "UNVERIFIED"}}, sourceStatus: "VALID", seriesPlayable: true}
	service := NewService(repository, metadataStub{})
	publish := true
	actor := Actor{ID: "editor-1", Role: domain.RoleSuperAdmin}
	if _, err := service.UpdateMovie(context.Background(), actor, "movie-1", UpdateMovieCommand{Published: &publish}); err != ErrAgeRatingUnverified {
		t.Fatalf("movie err=%v", err)
	}
	if _, err := service.UpdateSeries(context.Background(), actor, "series-1", UpdateSeriesCommand{Published: &publish}); err != ErrAgeRatingUnverified {
		t.Fatalf("series err=%v", err)
	}
}

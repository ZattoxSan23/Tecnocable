package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/trailer"
)

var ErrNotConfigured = fmt.Errorf("%w: provider is not configured", application.ErrMetadataUnavailable)
var ErrLicensedContractRequired = errors.New("IMDb provider requires its licensed API contract")

type UnavailableProvider struct{}

func (UnavailableProvider) SearchMovie(context.Context, string) ([]application.MetadataMovie, error) {
	return nil, ErrNotConfigured
}
func (UnavailableProvider) GetMovie(context.Context, string) (application.MetadataMovie, error) {
	return application.MetadataMovie{}, ErrNotConfigured
}

// IMDbProvider is isolated behind MetadataProvider. Its licensed API contract
// is supplied by Tecnocable; no web scraping or undocumented endpoint is used.
type IMDbProvider struct {
	Endpoint        string
	APIKey          string
	ReadAccessToken string
	HTTPClient      *http.Client
	SearchStore     SearchStore
}

func (provider IMDbProvider) SearchMovie(ctx context.Context, query string) ([]application.MetadataMovie, error) {
	if !provider.configured() {
		return nil, ErrNotConfigured
	}
	if provider.SearchStore != nil {
		items, err := provider.SearchStore.SearchMovies(ctx, query)
		if err != nil { return nil, err }
		if len(items) > 0 { return items, nil }
	}
	var payload struct {
		Results []tmdbMovie `json:"results"`
	}
	if err := provider.get(ctx, "/search/movie", url.Values{"query": {strings.TrimSpace(query)}, "language": {"es-PE"}, "include_adult": {"false"}}, &payload); err != nil {
		return nil, err
	}
	items := make([]application.MetadataMovie, 0, len(payload.Results))
	for _, item := range payload.Results {
		mapped := item.metadata()
		items = append(items, mapped)
	}
	if provider.SearchStore != nil { if err := provider.SearchStore.SaveMovies(ctx, items); err != nil { return nil, err } }
	return items, nil
}

func (provider IMDbProvider) GetMovie(ctx context.Context, id string) (application.MetadataMovie, error) {
	if !provider.configured() {
		return application.MetadataMovie{}, ErrNotConfigured
	}
	if _, err := strconv.ParseInt(strings.TrimSpace(id), 10, 64); err != nil {
		return application.MetadataMovie{}, errors.New("invalid TMDB movie id")
	}
	var item tmdbMovie
	var freshness responseFreshness
	if err := provider.get(ctx, "/movie/"+strings.TrimSpace(id), url.Values{"language": {"es-PE"}, "append_to_response": {"credits,release_dates,videos"}}, &item, &freshness); err != nil {
		return application.MetadataMovie{}, err
	}
	if strconv.FormatInt(item.ID, 10) != strings.TrimSpace(id) {
		return application.MetadataMovie{}, errors.New("metadata identity mismatch")
	}
	metadata := item.metadata()
	metadata.TrailerCandidates = trailerCandidates(item.Videos.Results)
	for _, country := range item.ReleaseDates.Results {
		for _, date := range country.Dates {
			if strings.TrimSpace(date.Certification) == "" {
				continue
			}
			metadata.RatingCandidates = append(metadata.RatingCandidates, application.MapRatingCandidate(application.RatingCandidate{Provider: "TMDB", Country: country.Country, System: ratingSystem(country.Country, "movie"), RawRating: date.Certification, MediaType: "movie", Reference: "https://www.themoviedb.org/movie/" + strings.TrimSpace(id) + "/releases", Edition: date.ReleaseDate}))
		}
	}
	stampCandidates(metadata.RatingCandidates, freshness)
	sortRatingCandidates(metadata.RatingCandidates)
	metadata.AgeRating = application.ResolveRatingCandidates(metadata.RatingCandidates)
	return metadata, nil
}

func (provider IMDbProvider) SearchSeries(ctx context.Context, query string) ([]application.MetadataSeries, error) {
	if !provider.configured() {
		return nil, ErrNotConfigured
	}
	if provider.SearchStore != nil {
		items, err := provider.SearchStore.SearchSeries(ctx, query)
		if err != nil { return nil, err }
		if len(items) > 0 { return items, nil }
	}
	var payload struct {
		Results []tmdbSeries `json:"results"`
	}
	if err := provider.get(ctx, "/search/tv", url.Values{"query": {strings.TrimSpace(query)}, "language": {"es-PE"}, "include_adult": {"false"}}, &payload); err != nil {
		return nil, err
	}
	items := make([]application.MetadataSeries, 0, len(payload.Results))
	for _, item := range payload.Results {
		items = append(items, item.metadata())
	}
	if provider.SearchStore != nil { if err := provider.SearchStore.SaveSeries(ctx, items); err != nil { return nil, err } }
	return items, nil
}

func (provider IMDbProvider) GetSeries(ctx context.Context, id string) (application.MetadataSeries, error) {
	if !provider.configured() {
		return application.MetadataSeries{}, ErrNotConfigured
	}
	if _, err := strconv.ParseInt(strings.TrimSpace(id), 10, 64); err != nil {
		return application.MetadataSeries{}, errors.New("invalid TMDB series id")
	}
	var item tmdbSeries
	var freshness responseFreshness
	if err := provider.get(ctx, "/tv/"+strings.TrimSpace(id), url.Values{"language": {"es-PE"}, "append_to_response": {"credits,content_ratings,videos,external_ids"}}, &item, &freshness); err != nil {
		return application.MetadataSeries{}, err
	}
	if strconv.FormatInt(item.ID, 10) != strings.TrimSpace(id) {
		return application.MetadataSeries{}, errors.New("metadata identity mismatch")
	}
	detail := item.metadata()
	detail.TrailerCandidates = trailerCandidates(item.Videos.Results)
	for _, country := range item.ContentRatings.Results {
		if strings.TrimSpace(country.Rating) == "" {
			continue
		}
		detail.RatingCandidates = append(detail.RatingCandidates, application.MapRatingCandidate(application.RatingCandidate{Provider: "TMDB", Country: country.Country, System: ratingSystem(country.Country, "series"), RawRating: country.Rating, MediaType: "series", Reference: "https://www.themoviedb.org/tv/" + strings.TrimSpace(id) + "/content-ratings"}))
	}
	stampCandidates(detail.RatingCandidates, freshness)
	sortRatingCandidates(detail.RatingCandidates)
	detail.AgeRating = application.ResolveRatingCandidates(detail.RatingCandidates)
	detail.Seasons = provider.seriesSeasons(ctx, strings.TrimSpace(id), item.Seasons)
	return detail, nil
}

type tmdbVideo struct {
	Site        string `json:"site"`
	Type        string `json:"type"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Language    string `json:"iso_639_1"`
	Country     string `json:"iso_3166_1"`
	Official    bool   `json:"official"`
	PublishedAt string `json:"published_at"`
}

func trailerCandidates(videos []tmdbVideo) []application.TrailerCandidate {
	result := make([]application.TrailerCandidate, 0, len(videos))
	for _, video := range videos {
		if video.Site != "YouTube" || video.Type != "Trailer" {
			continue
		}
		parsed, err := trailer.Parse("https://www.youtube.com/watch?v=" + video.Key)
		if err != nil {
			continue
		}
		result = append(result, application.TrailerCandidate{Provider: "TMDB", VideoID: parsed.VideoID, URL: parsed.URL, Name: video.Name, Language: video.Language, Official: video.Official})
	}
	sort.SliceStable(result, func(i, j int) bool {
		score := func(v application.TrailerCandidate) int {
			n := 0
			if v.Official {
				n += 2
			}
			if v.Language == "es" {
				n++
			}
			return n
		}
		return score(result[i]) > score(result[j])
	})
	return result
}

type tmdbMovie struct {
	Videos struct {
		Results []tmdbVideo `json:"results"`
	} `json:"videos"`
	ID            int64   `json:"id"`
	IMDbID        string  `json:"imdb_id"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	Overview      string  `json:"overview"`
	ReleaseDate   string  `json:"release_date"`
	Runtime       int     `json:"runtime"`
	PosterPath    string  `json:"poster_path"`
	BackdropPath  string  `json:"backdrop_path"`
	VoteAverage   float64 `json:"vote_average"`
	VoteCount     int64   `json:"vote_count"`
	Genres        []struct {
		Name string `json:"name"`
	} `json:"genres"`
	ReleaseDates struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Dates   []struct {
				Certification string `json:"certification"`
				ReleaseDate   string `json:"release_date"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
	Credits struct {
		Cast []struct {
			Name string `json:"name"`
		} `json:"cast"`
		Crew []struct {
			Job  string `json:"job"`
			Name string `json:"name"`
		} `json:"crew"`
	} `json:"credits"`
}

type tmdbSeries struct {
	ExternalIDs struct {
		IMDbID string `json:"imdb_id"`
	} `json:"external_ids"`
	Videos struct {
		Results []tmdbVideo `json:"results"`
	} `json:"videos"`
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	OriginalName string  `json:"original_name"`
	Overview     string  `json:"overview"`
	FirstAirDate string  `json:"first_air_date"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int64   `json:"vote_count"`
	Genres       []struct {
		Name string `json:"name"`
	} `json:"genres"`
	ContentRatings struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Rating  string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
	CreatedBy []struct {
		Name string `json:"name"`
	} `json:"created_by"`
	Credits struct {
		Cast []struct {
			Name string `json:"name"`
		} `json:"cast"`
	} `json:"credits"`
	Seasons []tmdbSeasonRef `json:"seasons"`
}

type tmdbSeasonRef struct {
	SeasonNumber int    `json:"season_number"`
	Name         string `json:"name"`
	EpisodeCount int    `json:"episode_count"`
}

type tmdbSeasonDetail struct {
	SeasonNumber int    `json:"season_number"`
	Name         string `json:"name"`
	Episodes     []struct {
		EpisodeNumber int    `json:"episode_number"`
		Name          string `json:"name"`
		Overview      string `json:"overview"`
		StillPath     string `json:"still_path"`
		Runtime       int    `json:"runtime"`
	} `json:"episodes"`
}

func (item tmdbSeries) metadata() application.MetadataSeries {
	year := 0
	if len(item.FirstAirDate) >= 4 {
		year, _ = strconv.Atoi(item.FirstAirDate[:4])
	}
	genres := make([]string, 0, len(item.Genres))
	for _, genre := range item.Genres {
		genres = append(genres, genre.Name)
	}
	cast := make([]string, 0, min(5, len(item.Credits.Cast)))
	for index, person := range item.Credits.Cast {
		if index == 5 {
			break
		}
		cast = append(cast, person.Name)
	}
	director := ""
	if len(item.CreatedBy) > 0 {
		director = item.CreatedBy[0].Name
	}
	var rating *float64
	var votes *int64
	if item.VoteCount > 0 {
		value, count := item.VoteAverage, item.VoteCount
		rating, votes = &value, &count
	}
	return application.MetadataSeries{Provider: "TMDB", ProviderID: strconv.FormatInt(item.ID, 10), IMDbID: item.ExternalIDs.IMDbID, Title: item.Name, OriginalTitle: item.OriginalName, Description: item.Overview, Year: year, AgeRating: "UNRATED", Genres: genres, Cast: cast, Director: director, PosterURL: tmdbImage("w500", item.PosterPath), BackdropURL: tmdbImage("w1280", item.BackdropPath), ProviderRating: rating, ProviderVoteCount: votes}
}

func (item tmdbMovie) metadata() application.MetadataMovie {
	year := 0
	if len(item.ReleaseDate) >= 4 {
		year, _ = strconv.Atoi(item.ReleaseDate[:4])
	}
	genres := make([]string, 0, len(item.Genres))
	for _, genre := range item.Genres {
		genres = append(genres, genre.Name)
	}
	cast := make([]string, 0, min(5, len(item.Credits.Cast)))
	for index, person := range item.Credits.Cast {
		if index == 5 {
			break
		}
		cast = append(cast, person.Name)
	}
	director := ""
	for _, person := range item.Credits.Crew {
		if person.Job == "Director" {
			director = person.Name
			break
		}
	}
	var rating *float64
	var votes *int64
	if item.VoteCount > 0 {
		value, count := item.VoteAverage, item.VoteCount
		rating, votes = &value, &count
	}
	return application.MetadataMovie{Provider: "TMDB", ProviderID: strconv.FormatInt(item.ID, 10), IMDbID: item.IMDbID, Title: item.Title, OriginalTitle: item.OriginalTitle, Description: item.Overview, Year: year, RuntimeMinutes: item.Runtime, AgeRating: "UNRATED", Genres: genres, Cast: cast, Director: director, PosterURL: tmdbImage("w500", item.PosterPath), BackdropURL: tmdbImage("w1280", item.BackdropPath), ProviderRating: rating, ProviderVoteCount: votes}
}

// TC_RATING_COUNTRY_ORDER changes display priority only. It never changes the
// automatic PE-only decision or certifies a foreign rating.
func sortRatingCandidates(candidates []application.RatingCandidate) {
	order := strings.Split(os.Getenv("TC_RATING_COUNTRY_ORDER"), ",")
	if len(order) == 1 && strings.TrimSpace(order[0]) == "" {
		order = []string{"PE", "MX", "AR", "ES", "US", "GB"}
	}
	priority := func(country string) int {
		for i, value := range order {
			if strings.EqualFold(strings.TrimSpace(value), country) {
				return i
			}
		}
		return len(order)
	}
	sort.SliceStable(candidates, func(i, j int) bool { return priority(candidates[i].Country) < priority(candidates[j].Country) })
}

func ratingSystem(_ string, media string) string {
	if media == "series" {
		return "TMDB_CONTENT_RATINGS"
	}
	return "TMDB_RELEASE_DATES"
}

func normalizePeruAgeRating(value string) (string, int) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "ATP", "APT", "TP":
		return "ATP", 0
	case "7+", "+7":
		return "7+", 7
	case "13+", "+13":
		return "13+", 13
	case "16+", "+16":
		return "16+", 16
	case "18+", "+18":
		return "18+", 18
	default:
		return "UNRATED", -1
	}
}

func peruMovieAgeRating(results []struct {
	Country string `json:"iso_3166_1"`
	Dates   []struct {
		Certification string `json:"certification"`
	} `json:"release_dates"`
}) string {
	selected, level := "UNRATED", -1
	for _, country := range results {
		if country.Country != "PE" {
			continue
		}
		for _, date := range country.Dates {
			if rating, current := normalizePeruAgeRating(date.Certification); current > level {
				selected, level = rating, current
			}
		}
	}
	return selected
}

func peruSeriesAgeRating(results []struct {
	Country string `json:"iso_3166_1"`
	Rating  string `json:"rating"`
}) string {
	selected, level := "UNRATED", -1
	for _, country := range results {
		if country.Country != "PE" {
			continue
		}
		if rating, current := normalizePeruAgeRating(country.Rating); current > level {
			selected, level = rating, current
		}
	}
	return selected
}

func (provider IMDbProvider) seriesSeasons(ctx context.Context, id string, catalog []tmdbSeasonRef) []application.MetadataSeason {
	seasons := make([]application.MetadataSeason, 0, len(catalog))
	for _, ref := range catalog {
		if ref.SeasonNumber < 1 || len(seasons) >= 12 {
			continue
		}
		var detail tmdbSeasonDetail
		if err := provider.get(ctx, "/tv/"+id+"/season/"+strconv.Itoa(ref.SeasonNumber), url.Values{"language": {"es-PE"}}, &detail); err != nil {
			continue
		}
		season := application.MetadataSeason{Number: detail.SeasonNumber, Title: strings.TrimSpace(detail.Name)}
		if season.Title == "" {
			season.Title = fmt.Sprintf("Temporada %d", detail.SeasonNumber)
		}
		for _, episode := range detail.Episodes {
			if episode.EpisodeNumber < 1 {
				continue
			}
			title := strings.TrimSpace(episode.Name)
			if title == "" {
				title = fmt.Sprintf("Episodio %d", episode.EpisodeNumber)
			}
			season.Episodes = append(season.Episodes, application.MetadataEpisode{
				Number:         episode.EpisodeNumber,
				Title:          title,
				Description:    strings.TrimSpace(episode.Overview),
				ThumbnailURL:   tmdbImage("w300", episode.StillPath),
				RuntimeMinutes: episode.Runtime,
			})
		}
		if len(season.Episodes) == 0 {
			continue
		}
		seasons = append(seasons, season)
	}
	return seasons
}

func (provider IMDbProvider) configured() bool {
	return strings.TrimSpace(provider.Endpoint) != "" && (strings.TrimSpace(provider.ReadAccessToken) != "" || strings.TrimSpace(provider.APIKey) != "")
}

func (provider IMDbProvider) get(ctx context.Context, path string, values url.Values, target any, freshness ...*responseFreshness) error {
	endpoint := strings.TrimRight(provider.Endpoint, "/") + path
	if provider.APIKey != "" && provider.ReadAccessToken == "" {
		values.Set("api_key", provider.APIKey)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+values.Encode(), nil)
	if err != nil {
		return err
	}
	if provider.ReadAccessToken != "" {
		request.Header.Set("Authorization", "Bearer "+provider.ReadAccessToken)
	}
	client := provider.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return safeProviderError(err)
	}
	defer response.Body.Close()
	setFreshness(response, freshness)
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return fmt.Errorf("%w: provider status %d", application.ErrMetadataUnavailable, response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(target); err != nil {
		return fmt.Errorf("invalid metadata response: %w", err)
	}
	return nil
}

func tmdbImage(size, path string) string {
	if path == "" {
		return ""
	}
	return "https://image.tmdb.org/t/p/" + size + "/" + strings.TrimLeft(path, "/")
}

// MockProvider keeps development usable without treating IMDb web pages as an API.
type MockProvider struct{}

func (MockProvider) SearchMovie(_ context.Context, query string) ([]application.MetadataMovie, error) {
	if !strings.Contains(strings.ToLower(query), "interstellar") {
		return []application.MetadataMovie{}, nil
	}
	return []application.MetadataMovie{interstellar()}, nil
}
func (MockProvider) GetMovie(_ context.Context, id string) (application.MetadataMovie, error) {
	if id != "tt0816692" {
		return application.MetadataMovie{}, errors.New("metadata not found")
	}
	return interstellar(), nil
}
func (MockProvider) SearchSeries(context.Context, string) ([]application.MetadataSeries, error) {
	return []application.MetadataSeries{}, nil
}
func (MockProvider) GetSeries(context.Context, string) (application.MetadataSeries, error) {
	return application.MetadataSeries{}, errors.New("metadata not found")
}

func interstellar() application.MetadataMovie {
	rating := 8.7
	votes := int64(2200000)
	return application.MetadataMovie{
		Provider: "MANUAL", ProviderID: "tt0816692", IMDbID: "tt0816692", Title: "Interstellar", OriginalTitle: "Interstellar", Year: 2014, RuntimeMinutes: 169,
		Description: "Un grupo de exploradores viaja a través de un agujero de gusano en busca de un nuevo hogar para la humanidad.",
		AgeRating:   "+13", Genres: []string{"Ciencia ficción", "Drama"},
		Cast: []string{"Matthew McConaughey", "Anne Hathaway", "Jessica Chastain"}, Director: "Christopher Nolan",
		IMDbRating: &rating, IMDbVoteCount: &votes, ProviderRating: &rating, ProviderVoteCount: &votes,
	}
}

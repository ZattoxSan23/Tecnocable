package metadata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/application"
)

var ErrNotConfigured = errors.New("metadata provider is not configured")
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
}

func (provider IMDbProvider) SearchMovie(ctx context.Context, query string) ([]application.MetadataMovie, error) {
	if !provider.configured() {
		return nil, ErrNotConfigured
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
	if err := provider.get(ctx, "/movie/"+strings.TrimSpace(id), url.Values{"language": {"es-PE"}, "append_to_response": {"credits"}}, &item); err != nil {
		return application.MetadataMovie{}, err
	}
	return item.metadata(), nil
}

func (provider IMDbProvider) SearchSeries(ctx context.Context, query string) ([]application.MetadataSeries, error) {
	if !provider.configured() {
		return nil, ErrNotConfigured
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
	if err := provider.get(ctx, "/tv/"+strings.TrimSpace(id), url.Values{"language": {"es-PE"}, "append_to_response": {"credits"}}, &item); err != nil {
		return application.MetadataSeries{}, err
	}
	detail := item.metadata()
	detail.Seasons = provider.seriesSeasons(ctx, strings.TrimSpace(id), item.Seasons)
	return detail, nil
}

type tmdbMovie struct {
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
	return application.MetadataSeries{Provider: "TMDB", ProviderID: strconv.FormatInt(item.ID, 10), Title: item.Name, OriginalTitle: item.OriginalName, Description: item.Overview, Year: year, AgeRating: "ATP", Genres: genres, Cast: cast, Director: director, PosterURL: tmdbImage("w500", item.PosterPath), BackdropURL: tmdbImage("w1280", item.BackdropPath), ProviderRating: rating, ProviderVoteCount: votes}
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
	return application.MetadataMovie{Provider: "TMDB", ProviderID: strconv.FormatInt(item.ID, 10), IMDbID: item.IMDbID, Title: item.Title, OriginalTitle: item.OriginalTitle, Description: item.Overview, Year: year, RuntimeMinutes: item.Runtime, AgeRating: "ATP", Genres: genres, Cast: cast, Director: director, PosterURL: tmdbImage("w500", item.PosterPath), BackdropURL: tmdbImage("w1280", item.BackdropPath), ProviderRating: rating, ProviderVoteCount: votes}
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

func (provider IMDbProvider) get(ctx context.Context, path string, values url.Values, target any) error {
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
		return fmt.Errorf("metadata provider unavailable: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return fmt.Errorf("metadata provider status %d", response.StatusCode)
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

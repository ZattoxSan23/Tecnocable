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

type OMDbProvider struct {
	Endpoint, APIKey string
	HTTPClient       *http.Client
}
type omdbMovie struct {
	Title    string `json:"Title"`
	Year     string `json:"Year"`
	IMDbID   string `json:"imdbID"`
	Plot     string `json:"Plot"`
	Runtime  string `json:"Runtime"`
	Genre    string `json:"Genre"`
	Director string `json:"Director"`
	Actors   string `json:"Actors"`
	Rating   string `json:"imdbRating"`
	Rated    string `json:"Rated"`
	Type     string `json:"Type"`
	Votes    string `json:"imdbVotes"`
	Poster   string `json:"Poster"`
	Response string `json:"Response"`
	Error    string `json:"Error"`
}

func (p OMDbProvider) SearchMovie(ctx context.Context, query string) ([]application.MetadataMovie, error) {
	var payload struct {
		Search   []omdbMovie `json:"Search"`
		Response string      `json:"Response"`
		Error    string      `json:"Error"`
	}
	if err := p.get(ctx, url.Values{"s": {strings.TrimSpace(query)}, "type": {"movie"}}, &payload); err != nil {
		return nil, err
	}
	if payload.Response == "False" {
		return []application.MetadataMovie{}, nil
	}
	items := make([]application.MetadataMovie, 0, len(payload.Search))
	for _, x := range payload.Search {
		items = append(items, x.metadata())
	}
	return items, nil
}
func (p OMDbProvider) GetMovie(ctx context.Context, id string) (application.MetadataMovie, error) {
	if !strings.HasPrefix(id, "tt") {
		return application.MetadataMovie{}, errors.New("invalid IMDb id")
	}
	var item omdbMovie
	var freshness responseFreshness
	if err := p.get(ctx, url.Values{"i": {id}, "plot": {"full"}}, &item, &freshness); err != nil {
		return application.MetadataMovie{}, err
	}
	if item.Response == "False" || item.IMDbID != id || item.Type != "movie" {
		return application.MetadataMovie{}, errors.New("metadata not found")
	}
	detail := item.metadata()
	stampCandidates(detail.RatingCandidates, freshness)
	return detail, nil
}

// Series details are looked up by IMDb ID only; title similarity is insufficient.
func (p OMDbProvider) GetSeries(ctx context.Context, id string) (application.MetadataSeries, error) {
	if !strings.HasPrefix(id, "tt") {
		return application.MetadataSeries{}, errors.New("invalid IMDb id")
	}
	var item omdbMovie
	var freshness responseFreshness
	if err := p.get(ctx, url.Values{"i": {id}, "plot": {"full"}}, &item, &freshness); err != nil {
		return application.MetadataSeries{}, err
	}
	if item.Response == "False" || item.IMDbID != id || item.Type != "series" {
		return application.MetadataSeries{}, errors.New("series metadata not found")
	}
	movie := item.metadata()
	stampCandidates(movie.RatingCandidates, freshness)
	return application.MetadataSeries{Provider: movie.Provider, ProviderID: movie.ProviderID, IMDbID: movie.IMDbID, Title: movie.Title, Description: movie.Description, Year: movie.Year, AgeRating: movie.AgeRating, RatingCandidates: movie.RatingCandidates, Genres: movie.Genres, Cast: movie.Cast, Director: movie.Director, PosterURL: movie.PosterURL, ProviderRating: movie.ProviderRating, ProviderVoteCount: movie.ProviderVoteCount}, nil
}
func (p OMDbProvider) get(ctx context.Context, values url.Values, target any, freshness ...*responseFreshness) error {
	if strings.TrimSpace(p.Endpoint) == "" || strings.TrimSpace(p.APIKey) == "" {
		return ErrNotConfigured
	}
	values.Set("apikey", p.APIKey)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(p.Endpoint, "/")+"/?"+values.Encode(), nil)
	if err != nil {
		return err
	}
	client := p.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		return safeProviderError(err)
	}
	defer response.Body.Close()
	setFreshness(response, freshness)
	if response.StatusCode != 200 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return fmt.Errorf("%w: provider status %d", application.ErrMetadataUnavailable, response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 2<<20)).Decode(target)
}
func (x omdbMovie) metadata() application.MetadataMovie {
	year, _ := strconv.Atoi(firstFour(x.Year))
	runtime, _ := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(x.Runtime, "min")))
	rating, rateErr := strconv.ParseFloat(x.Rating, 64)
	votes, voteErr := strconv.ParseInt(strings.ReplaceAll(x.Votes, ",", ""), 10, 64)
	var rp *float64
	var vp *int64
	if rateErr == nil {
		rp = &rating
	}
	if voteErr == nil {
		vp = &votes
	}
	poster := x.Poster
	if poster == "N/A" {
		poster = ""
	}
	item := application.MetadataMovie{Provider: "OMDB", ProviderID: x.IMDbID, IMDbID: x.IMDbID, Title: x.Title, Description: notAvailable(x.Plot), Year: year, RuntimeMinutes: runtime, AgeRating: "UNRATED", Genres: splitCSV(x.Genre), Cast: splitCSV(x.Actors), Director: notAvailable(x.Director), PosterURL: poster, IMDbRating: rp, IMDbVoteCount: vp, ProviderRating: rp, ProviderVoteCount: vp}
	if raw := strings.TrimSpace(x.Rated); raw != "" && !strings.EqualFold(raw, "N/A") {
		media := x.Type
		if media == "" {
			media = "movie"
		}
		item.RatingCandidates = []application.RatingCandidate{application.MapRatingCandidate(application.RatingCandidate{Provider: "OMDB", Country: "US", System: "OMDB_RATED", RawRating: raw, MediaType: media, Reference: "https://www.imdb.com/title/" + x.IMDbID + "/parentalguide"})}
	}
	return item
}
func firstFour(value string) string {
	if len(value) >= 4 {
		return value[:4]
	}
	return value
}
func splitCSV(value string) []string {
	if value == "" || value == "N/A" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
func notAvailable(value string) string {
	if value == "N/A" {
		return ""
	}
	return value
}

type FallbackProvider struct{ Primary, Secondary application.MetadataProvider }

func (p FallbackProvider) SearchMovie(ctx context.Context, q string) ([]application.MetadataMovie, error) {
	items, err := p.Primary.SearchMovie(ctx, q)
	if err == nil && len(items) > 0 {
		return items, nil
	}
	return p.Secondary.SearchMovie(ctx, q)
}
func (p FallbackProvider) GetMovie(ctx context.Context, id string) (application.MetadataMovie, error) {
	if strings.HasPrefix(id, "tt") {
		return p.Secondary.GetMovie(ctx, id)
	}
	item, err := p.Primary.GetMovie(ctx, id)
	if err != nil {
		return item, err
	}
	if item.AgeRating == "UNRATED" && strings.HasPrefix(item.IMDbID, "tt") {
		extra, secondaryErr := p.Secondary.GetMovie(ctx, item.IMDbID)
		if secondaryErr != nil {
			item.RatingWarning = "OMDb temporalmente no disponible; se conserva la evidencia confirmada."
		}
		if secondaryErr == nil && extra.IMDbID == item.IMDbID {
			item.RatingCandidates = append(item.RatingCandidates, extra.RatingCandidates...)
		}
	}
	return item, nil
}

func (p FallbackProvider) SearchSeries(ctx context.Context, query string) ([]application.MetadataSeries, error) {
	provider, ok := p.Primary.(application.SeriesMetadataProvider)
	if !ok {
		return nil, ErrNotConfigured
	}
	return provider.SearchSeries(ctx, query)
}

func (p FallbackProvider) GetSeries(ctx context.Context, id string) (application.MetadataSeries, error) {
	if strings.HasPrefix(id, "tt") {
		if secondary, ok := p.Secondary.(application.SeriesMetadataProvider); ok {
			return secondary.GetSeries(ctx, id)
		}
	}
	provider, ok := p.Primary.(application.SeriesMetadataProvider)
	if !ok {
		return application.MetadataSeries{}, ErrNotConfigured
	}
	item, err := provider.GetSeries(ctx, id)
	if err != nil {
		return item, err
	}
	if item.AgeRating == "UNRATED" && strings.HasPrefix(item.IMDbID, "tt") {
		if secondary, ok := p.Secondary.(application.SeriesMetadataProvider); ok {
			extra, secondaryErr := secondary.GetSeries(ctx, item.IMDbID)
			if secondaryErr != nil {
				item.RatingWarning = "OMDb temporalmente no disponible; se conserva la evidencia confirmada."
			}
			if secondaryErr == nil && extra.IMDbID == item.IMDbID {
				item.RatingCandidates = append(item.RatingCandidates, extra.RatingCandidates...)
			}
		}
	}
	return item, nil
}

func (p OMDbProvider) SearchSeries(ctx context.Context, query string) ([]application.MetadataSeries, error) {
	var payload struct {
		Search   []omdbMovie `json:"Search"`
		Response string      `json:"Response"`
	}
	if err := p.get(ctx, url.Values{"s": {strings.TrimSpace(query)}, "type": {"series"}}, &payload); err != nil {
		return nil, err
	}
	items := make([]application.MetadataSeries, 0, len(payload.Search))
	for _, raw := range payload.Search {
		if raw.Type != "series" {
			continue
		}
		movie := raw.metadata()
		items = append(items, application.MetadataSeries{Provider: movie.Provider, ProviderID: movie.ProviderID, IMDbID: movie.IMDbID, Title: movie.Title, Year: movie.Year, AgeRating: "UNRATED", PosterURL: movie.PosterURL})
	}
	return items, nil
}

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
	if err := p.get(ctx, url.Values{"i": {id}, "plot": {"full"}}, &item); err != nil {
		return application.MetadataMovie{}, err
	}
	if item.Response == "False" {
		return application.MetadataMovie{}, errors.New("metadata not found")
	}
	return item.metadata(), nil
}
func (p OMDbProvider) get(ctx context.Context, values url.Values, target any) error {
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
		return fmt.Errorf("metadata provider unavailable: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return fmt.Errorf("metadata provider status %d", response.StatusCode)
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
	return application.MetadataMovie{Provider: "OMDB", ProviderID: x.IMDbID, IMDbID: x.IMDbID, Title: x.Title, Description: notAvailable(x.Plot), Year: year, RuntimeMinutes: runtime, AgeRating: "ATP", Genres: splitCSV(x.Genre), Cast: splitCSV(x.Actors), Director: notAvailable(x.Director), PosterURL: poster, IMDbRating: rp, IMDbVoteCount: vp, ProviderRating: rp, ProviderVoteCount: vp}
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
	if err == nil {
		return item, nil
	}
	return p.Secondary.GetMovie(ctx, id)
}

func (p FallbackProvider) SearchSeries(ctx context.Context, query string) ([]application.MetadataSeries, error) {
	provider, ok := p.Primary.(application.SeriesMetadataProvider)
	if !ok {
		return nil, ErrNotConfigured
	}
	return provider.SearchSeries(ctx, query)
}

func (p FallbackProvider) GetSeries(ctx context.Context, id string) (application.MetadataSeries, error) {
	provider, ok := p.Primary.(application.SeriesMetadataProvider)
	if !ok {
		return application.MetadataSeries{}, ErrNotConfigured
	}
	return provider.GetSeries(ctx, id)
}

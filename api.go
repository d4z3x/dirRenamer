package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

// OmdbResponse represents the API response from OMDB
type OmdbResponse struct {
	Actors     string `json:"Actors"`
	Awards     string `json:"Awards"`
	BoxOffice  string `json:"BoxOffice"`
	Country    string `json:"Country"`
	DVD        string `json:"DVD"`
	Director   string `json:"Director"`
	Genre      string `json:"Genre"`
	Language   string `json:"Language"`
	Metascore  string `json:"Metascore"`
	Plot       string `json:"Plot"`
	Poster     string `json:"Poster"`
	Production string `json:"Production"`
	Rated      string `json:"Rated"`
	Ratings    []struct {
		Source string `json:"Source"`
		Value  string `json:"Value"`
	} `json:"Ratings"`
	Released   string `json:"Released"`
	Error      string `json:"Error"`
	Response   string `json:"Response"`
	Runtime    string `json:"Runtime"`
	Title      string `json:"Title"`
	Type       string `json:"Type"`
	Website    string `json:"Website"`
	Writer     string `json:"Writer"`
	Year       string `json:"Year"`
	ImdbID     string `json:"imdbID"`
	ImdbRating string `json:"imdbRating"`
	ImdbVotes  string `json:"imdbVotes"`
}

// OmdbClient handles API requests to OMDB
type OmdbClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	cache      *apiCache
}

// apiCache provides thread-safe caching of API responses
type apiCache struct {
	mu    sync.RWMutex
	items map[string]*cacheItem
}

type cacheItem struct {
	response  *OmdbResponse
	timestamp time.Time
}

const (
	cacheExpiration = 24 * time.Hour
	apiTimeout      = 10 * time.Second
)

// NewOmdbClient creates a new OMDB API client
func NewOmdbClient() (*OmdbClient, error) {
	apiKey := os.Getenv("OMNIAPIKEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OMNIAPIKEY environment variable not set")
	}

	return &OmdbClient{
		apiKey:  apiKey,
		baseURL: "http://www.omdbapi.com",
		httpClient: &http.Client{
			Timeout: apiTimeout,
		},
		cache: &apiCache{
			items: make(map[string]*cacheItem),
		},
	}, nil
}

// SearchMovie searches for a movie by title
func (c *OmdbClient) SearchMovie(title string) (*OmdbResponse, error) {
	if title == "" {
		return nil, fmt.Errorf("movie title cannot be empty")
	}

	// Check cache first
	if cached := c.cache.get(title); cached != nil {
		return cached, nil
	}

	// Build API URL
	apiURL, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}

	params := url.Values{}
	params.Add("apikey", c.apiKey)
	params.Add("t", title)
	params.Add("type", "movie")
	apiURL.RawQuery = params.Encode()

	// Make HTTP request
	resp, err := c.httpClient.Get(apiURL.String())
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	// Read and parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result OmdbResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Cache the result even if it's an error response
	c.cache.set(title, &result)

	if result.Response == "False" {
		return &result, fmt.Errorf("movie not found: %s", result.Error)
	}

	return &result, nil
}

// SearchMovieWithYear searches for a movie by title and year
func (c *OmdbClient) SearchMovieWithYear(title, year string) (*OmdbResponse, error) {
	if title == "" {
		return nil, fmt.Errorf("movie title cannot be empty")
	}

	cacheKey := fmt.Sprintf("%s_%s", title, year)

	// Check cache first
	if cached := c.cache.get(cacheKey); cached != nil {
		return cached, nil
	}

	// Build API URL
	apiURL, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}

	params := url.Values{}
	params.Add("apikey", c.apiKey)
	params.Add("t", title)
	params.Add("type", "movie")
	if year != "" {
		params.Add("y", year)
	}
	apiURL.RawQuery = params.Encode()

	// Make HTTP request
	resp, err := c.httpClient.Get(apiURL.String())
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	// Read and parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result OmdbResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Cache the result
	c.cache.set(cacheKey, &result)

	if result.Response == "False" {
		return &result, fmt.Errorf("movie not found: %s", result.Error)
	}

	return &result, nil
}

// Cache methods
func (c *apiCache) get(key string) *OmdbResponse {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil
	}

	// Check if cache item has expired
	if time.Since(item.timestamp) > cacheExpiration {
		return nil
	}

	return item.response
}

func (c *apiCache) set(key string, response *OmdbResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &cacheItem{
		response:  response,
		timestamp: time.Now(),
	}
}

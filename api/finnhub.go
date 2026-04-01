package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const finnhubBaseURL = "https://finnhub.io/api/v1"

// FinnhubClient implements FinanceClient for Finnhub API
type FinnhubClient struct {
	apiKey     string
	httpClient *http.Client
}

// finnhubNewsResponse matches the Finnhub API response structure
type finnhubNewsResponse struct {
	Category string `json:"category"`
	DateTime int64  `json:"datetime"`
	Headline string `json:"headline"`
	ID       int    `json:"id"`
	Image    string `json:"image"`
	Related  string `json:"related"`
	Source   string `json:"source"`
	Summary  string `json:"summary"`
	URL      string `json:"url"`
}

// NewFinnhubClient creates a new Finnhub API client
func NewFinnhubClient(apiKey string) *FinnhubClient {
	return &FinnhubClient{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetCompanyNews fetches news for a given ticker symbol
func (c *FinnhubClient) GetCompanyNews(ticker string, from, to time.Time) ([]NewsArticle, error) {
	endpoint := fmt.Sprintf("%s/company-news", finnhubBaseURL)

	// Build URL with query parameters
	params := url.Values{}
	params.Add("symbol", ticker)
	params.Add("from", from.Format("2006-01-02"))
	params.Add("to", to.Format("2006-01-02"))
	params.Add("token", c.apiKey)

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())

	// Make request
	resp, err := c.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var rawNews []finnhubNewsResponse
	if err := json.NewDecoder(resp.Body).Decode(&rawNews); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to domain model
	news := make([]NewsArticle, 0, len(rawNews))
	for _, raw := range rawNews {
		news = append(news, NewsArticle{
			Category: raw.Category,
			DateTime: time.Unix(raw.DateTime, 0),
			Headline: raw.Headline,
			ID:       fmt.Sprintf("%d", raw.ID),
			Image:    raw.Image,
			Related:  raw.Related,
			Source:   raw.Source,
			Summary:  raw.Summary,
			URL:      raw.URL,
		})
	}

	return news, nil
}

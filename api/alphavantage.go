package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const alphaVantageBaseURL = "https://www.alphavantage.co/query"

// AlphaVantageClient implements FinanceClient for Alpha Vantage API
type AlphaVantageClient struct {
	apiKey     string
	httpClient *http.Client
}

// alphaVantageNewsResponse matches Alpha Vantage NEWS_SENTIMENT API response
type alphaVantageNewsResponse struct {
	Feed []struct {
		Title                string   `json:"title"`
		URL                  string   `json:"url"`
		TimePublished        string   `json:"time_published"`
		Authors              []string `json:"authors"`
		Summary              string   `json:"summary"`
		BannerImage          string   `json:"banner_image"`
		Source               string   `json:"source"`
		CategoryWithinSource string   `json:"category_within_source"`
		SourceDomain         string   `json:"source_domain"`
		Topics               []struct {
			Topic          string `json:"topic"`
			RelevanceScore string `json:"relevance_score"`
		} `json:"topics"`
		OverallSentimentScore float64 `json:"overall_sentiment_score"`
		OverallSentimentLabel string  `json:"overall_sentiment_label"`
		TickerSentiment       []struct {
			Ticker               string `json:"ticker"`
			RelevanceScore       string `json:"relevance_score"`
			TickerSentimentScore string `json:"ticker_sentiment_score"`
			TickerSentimentLabel string `json:"ticker_sentiment_label"`
		} `json:"ticker_sentiment"`
	} `json:"feed"`
}

// NewAlphaVantageClient creates a new Alpha Vantage API client
func NewAlphaVantageClient(apiKey string) *AlphaVantageClient {
	return &AlphaVantageClient{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetCompanyNews fetches news for a given ticker symbol
func (c *AlphaVantageClient) GetCompanyNews(ticker string, from, to time.Time) ([]NewsArticle, error) {
	// Build URL with query parameters
	params := url.Values{}
	params.Add("function", "NEWS_SENTIMENT")
	params.Add("tickers", ticker)
	params.Add("apikey", c.apiKey)

	// Alpha Vantage uses time_from/time_to in YYYYMMDDTHHMM format
	params.Add("time_from", from.Format("20060102T0000"))
	params.Add("time_to", to.Format("20060102T2359"))
	params.Add("limit", "50") // Max 50 results

	fullURL := fmt.Sprintf("%s?%s", alphaVantageBaseURL, params.Encode())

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
	var rawNews alphaVantageNewsResponse
	if err := json.NewDecoder(resp.Body).Decode(&rawNews); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to domain model
	news := make([]NewsArticle, 0, len(rawNews.Feed))
	for i, article := range rawNews.Feed {
		// Parse time_published (format: YYYYMMDDTHHMMSS)
		publishedTime, err := time.Parse("20060102T150405", article.TimePublished)
		if err != nil {
			// If parsing fails, use current time
			publishedTime = time.Now()
		}

		// Filter by date range
		if publishedTime.Before(from) || publishedTime.After(to) {
			continue
		}

		// Get category from topics if available
		category := ""
		if len(article.Topics) > 0 {
			category = article.Topics[0].Topic
		}

		news = append(news, NewsArticle{
			Category: category,
			DateTime: publishedTime,
			Headline: article.Title,
			ID:       strconv.Itoa(i),
			Image:    article.BannerImage,
			Related:  ticker,
			Source:   article.Source,
			Summary:  article.Summary,
			URL:      article.URL,
		})
	}

	return news, nil
}

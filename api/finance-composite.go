package api

import (
	"strings"
	"time"
)

// CompositeFinanceClient intelligently routes requests to the appropriate API
type CompositeFinanceClient struct {
	finnhub      *FinnhubClient
	alphaVantage *AlphaVantageClient
}

// NewCompositeFinanceClient creates a client that falls back between APIs
func NewCompositeFinanceClient(finnhubKey, alphaVantageKey string) *CompositeFinanceClient {
	return &CompositeFinanceClient{
		finnhub:      NewFinnhubClient(finnhubKey),
		alphaVantage: NewAlphaVantageClient(alphaVantageKey),
	}
}

// GetCompanyNews intelligently routes the request based on ticker
func (c *CompositeFinanceClient) GetCompanyNews(ticker string, from, to time.Time) ([]NewsArticle, error) {
	// Determine which API to use based on ticker
	isCanadian := strings.HasSuffix(strings.ToUpper(ticker), ".TO") ||
		strings.HasSuffix(strings.ToUpper(ticker), ".V")

	if isCanadian {
		// Use Alpha Vantage for Canadian stocks
		return c.alphaVantage.GetCompanyNews(ticker, from, to)
	}

	// Try Finnhub first for US stocks
	news, err := c.finnhub.GetCompanyNews(ticker, from, to)
	if err != nil {
		// If Finnhub fails (e.g., 403), fall back to Alpha Vantage
		if strings.Contains(err.Error(), "403") {
			return c.alphaVantage.GetCompanyNews(ticker, from, to)
		}
		return nil, err
	}

	return news, nil
}

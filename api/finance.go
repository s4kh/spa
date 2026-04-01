package api

import "time"

// NewsArticle represents a financial news article
type NewsArticle struct {
	Category string
	DateTime time.Time
	Headline string
	ID       string
	Image    string
	Related  string
	Source   string
	Summary  string
	URL      string
}

// FinanceClient is the interface for fetching financial data
type FinanceClient interface {
	// GetCompanyNews fetches news for a ticker within a date range
	GetCompanyNews(ticker string, from, to time.Time) ([]NewsArticle, error)
}

package agent

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/s4kh/spa/api"
	"github.com/s4kh/spa/portfolio"
)

type PortfolioAnalyzer struct {
	holdings      *portfolio.Portfolio
	financeClient api.FinanceClient
	gemini        *GeminiAgent
}

type TickerData struct {
	Ticker    string
	NewsCount int
	News      []api.NewsArticle
	Error     error
}

func NewPortfolioAnalyzer(holdings *portfolio.Portfolio, financeClient api.FinanceClient, gemini *GeminiAgent) *PortfolioAnalyzer {
	return &PortfolioAnalyzer{
		holdings:      holdings,
		financeClient: financeClient,
		gemini:        gemini,
	}
}

// AnalyzePortfolio fetches data for all holdings and generates analysis
func (pa *PortfolioAnalyzer) AnalyzePortfolio() (string, error) {
	tickers := pa.holdings.GetTickers()

	// Fetch news for all tickers in parallel
	dataMap := pa.fetchNewsParallel(tickers)

	// Build prompt for Gemini
	prompt := pa.buildAnalysisPrompt(dataMap)

	// Get AI analysis
	analysis, err := pa.gemini.Analyze(prompt)
	if err != nil {
		return "", fmt.Errorf("failed to analyze: %w", err)
	}

	// Format output
	return pa.formatOutput(dataMap, analysis), nil
}

// fetchNewsParallel fetches news for multiple tickers concurrently
func (pa *PortfolioAnalyzer) fetchNewsParallel(tickers []string) map[string]*TickerData {
	var wg sync.WaitGroup
	dataMap := make(map[string]*TickerData)
	dataChan := make(chan *TickerData, len(tickers))

	to := time.Now()
	from := to.AddDate(0, 0, -7)

	for _, ticker := range tickers {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()

			news, err := pa.financeClient.GetCompanyNews(t, from, to)
			dataChan <- &TickerData{
				Ticker:    t,
				NewsCount: len(news),
				News:      news,
				Error:     err,
			}
		}(ticker)
	}

	go func() {
		wg.Wait()
		close(dataChan)
	}()

	for data := range dataChan {
		dataMap[data.Ticker] = data
	}

	return dataMap
}

// buildAnalysisPrompt creates a prompt for Gemini with all portfolio data
func (pa *PortfolioAnalyzer) buildAnalysisPrompt(dataMap map[string]*TickerData) string {
	var sb strings.Builder

	sb.WriteString("You are a financial advisor analyzing a portfolio. Here's the data:\n\n")
	sb.WriteString("PORTFOLIO:\n")

	for _, holding := range pa.holdings.Holdings {
		sb.WriteString(fmt.Sprintf("- %s: %.0f shares\n", holding.Ticker, holding.Shares))
	}

	sb.WriteString("\nRECENT NEWS (Last 7 days):\n\n")

	for _, holding := range pa.holdings.Holdings {
		data := dataMap[holding.Ticker]
		if data.Error != nil {
			sb.WriteString(fmt.Sprintf("%s: Error fetching news (%v)\n\n", holding.Ticker, data.Error))
			continue
		}

		sb.WriteString(fmt.Sprintf("%s (%d articles):\n", holding.Ticker, data.NewsCount))

		// Include top 3 news headlines
		for i, article := range data.News {
			if i >= 3 {
				break
			}
			sb.WriteString(fmt.Sprintf("  • %s (%s)\n", article.Headline, article.DateTime.Format("Jan 02")))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\nProvide a brief analysis (3-4 sentences) covering:\n")
	sb.WriteString("1. Overall portfolio sentiment based on recent news\n")
	sb.WriteString("2. Any notable trends or concerns\n")
	sb.WriteString("3. One actionable insight or recommendation\n")
	sb.WriteString("\nBe concise and specific to THIS portfolio.")

	return sb.String()
}

// formatOutput creates the final formatted output
func (pa *PortfolioAnalyzer) formatOutput(dataMap map[string]*TickerData, aiAnalysis string) string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString("📊 Portfolio Summary\n")
	sb.WriteString(strings.Repeat("━", 60) + "\n\n")

	for _, holding := range pa.holdings.Holdings {
		data := dataMap[holding.Ticker]

		sb.WriteString(fmt.Sprintf("%s (%.0f shares)\n", holding.Ticker, holding.Shares))

		if data.Error != nil {
			sb.WriteString(fmt.Sprintf("  └─ Error: %v\n\n", data.Error))
			continue
		}

		sb.WriteString(fmt.Sprintf("  ├─ News: %d articles in last 7 days\n", data.NewsCount))

		if len(data.News) > 0 {
			sb.WriteString(fmt.Sprintf("  └─ Latest: %s\n", data.News[0].Headline))
		} else {
			sb.WriteString("  └─ No recent news\n")
		}
		sb.WriteString("\n")
	}

	sb.WriteString(strings.Repeat("━", 60) + "\n")
	sb.WriteString("💡 AI Analysis:\n")
	sb.WriteString(aiAnalysis + "\n")
	sb.WriteString(strings.Repeat("━", 60) + "\n\n")

	return sb.String()
}

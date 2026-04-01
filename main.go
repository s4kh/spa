package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/s4kh/spa/agent"
	"github.com/s4kh/spa/api"
	"github.com/s4kh/spa/portfolio"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}

	// Get API keys
	finnhubKey := os.Getenv("FINNHUB_API_KEY")
	alphaVantageKey := os.Getenv("ALPHAVANTAGE_API_KEY")
	geminiKey := os.Getenv("GEMINI_API_KEY")

	if geminiKey == "" {
		return fmt.Errorf("GEMINI_API_KEY not set in .env file")
	}

	// Create finance client
	var financeClient api.FinanceClient
	if finnhubKey != "" && alphaVantageKey != "" {
		financeClient = api.NewCompositeFinanceClient(finnhubKey, alphaVantageKey)
	} else if alphaVantageKey != "" {
		financeClient = api.NewAlphaVantageClient(alphaVantageKey)
	} else {
		return fmt.Errorf("at least ALPHAVANTAGE_API_KEY must be set")
	}

	// Create Gemini agent
	gemini, err := agent.NewGeminiAgent(geminiKey)
	if err != nil {
		return fmt.Errorf("failed to create Gemini agent: %w", err)
	}
	defer func() {
		if closeErr := gemini.Close(); closeErr != nil {
			log.Printf("Warning: failed to close Gemini client: %v", closeErr)
		}
	}()

	// Load holdings
	holdings, err := portfolio.LoadHoldings("holdings.json")
	if err != nil {
		return fmt.Errorf("failed to load holdings: %w", err)
	}

	// Create analyzer
	analyzer := agent.NewPortfolioAnalyzer(holdings, financeClient, gemini)

	// Run auto-pilot loop
	return runAutoPilot(analyzer, financeClient)
}

func runAutoPilot(analyzer *agent.PortfolioAnalyzer, client api.FinanceClient) error {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== User's Personal Assistant ===")
	fmt.Println("Loading your portfolio...")

	// Auto-analyze on startup
	if err := performAnalysis(analyzer); err != nil {
		fmt.Printf("Analysis failed: %v\n", err)
	}

	fmt.Println("Commands: 'refresh' to update, 'news <TICKER>' for details, 'exit' to quit")
	fmt.Print("> ")

	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())

		switch strings.ToLower(input) {
		case "exit", "quit":
			fmt.Println("Goodbye!")
			return nil

		case "refresh":
			fmt.Println("Refreshing portfolio...")
			if err := performAnalysis(analyzer); err != nil {
				fmt.Printf("Analysis failed: %v\n", err)
			}

		case "":
			// Do nothing

		default:
			// Check if it's a news command
			if strings.HasPrefix(strings.ToLower(input), "news ") {
				ticker := strings.TrimSpace(input[5:])
				if err := showTickerNews(client, ticker); err != nil {
					fmt.Printf("Error: %v\n", err)
				}
			} else {
				fmt.Println("Unknown command. Try 'refresh', 'news <TICKER>', or 'exit'")
			}
		}

		fmt.Print("\n> ")
	}

	return scanner.Err()
}

func performAnalysis(analyzer *agent.PortfolioAnalyzer) error {
	result, err := analyzer.AnalyzePortfolio()
	if err != nil {
		return err
	}

	fmt.Println(result)
	return nil
}

func showTickerNews(client api.FinanceClient, ticker string) error {
	to := time.Now()
	from := to.AddDate(0, 0, -7)

	fmt.Printf("\nFetching news for %s...\n\n", ticker)

	news, err := client.GetCompanyNews(ticker, from, to)
	if err != nil {
		return err
	}

	if len(news) == 0 {
		fmt.Printf("No news found for %s\n", ticker)
		return nil
	}

	for i, article := range news {
		if i >= 5 {
			break
		}
		fmt.Printf("[%d] %s\n", i+1, article.Headline)
		fmt.Printf("    %s | %s\n", article.Source, article.DateTime.Format("Jan 02, 2006"))
		fmt.Printf("    %s\n\n", article.URL)
	}

	return nil
}

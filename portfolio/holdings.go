package portfolio

import (
	"encoding/json"
	"fmt"
	"os"
)

type Holding struct {
	Ticker string  `json:"ticker"`
	Shares float64 `json:"shares"`
}

type Portfolio struct {
	Holdings []Holding `json:"holdings"`
}

// LoadHoldings loads portfolio from holdings.json
func LoadHoldings(filename string) (*Portfolio, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read holdings file: %w", err)
	}

	var portfolio Portfolio
	if err := json.Unmarshal(data, &portfolio); err != nil {
		return nil, fmt.Errorf("failed to parse holdings: %w", err)
	}

	return &portfolio, nil
}

// GetTickers returns list of all tickers in portfolio
func (p *Portfolio) GetTickers() []string {
	tickers := make([]string, len(p.Holdings))
	for i, h := range p.Holdings {
		tickers[i] = h.Ticker
	}
	return tickers
}

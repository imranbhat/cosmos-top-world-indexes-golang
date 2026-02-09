package domain

import "time"

// Index represents a global stock market index
type Index struct {
	Symbol        string    `json:"symbol"`
	Name          string    `json:"name"`
	Country       string    `json:"country"`
	Price         float64   `json:"price"`
	PreviousClose float64   `json:"previous_close"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"change_percent"`
	DayHigh       float64   `json:"day_high"`
	DayLow        float64   `json:"day_low"`
	Volume        int64     `json:"volume"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TopMovers holds the top gainers and losers
type TopMovers struct {
	Leaders  []Index   `json:"leaders"`
	Laggards []Index   `json:"laggards"`
	AsOf     time.Time `json:"as_of"`
}

// PriceUpdate represents a real-time price update for WebSocket broadcast
type PriceUpdate struct {
	Type      string    `json:"type"`
	Indexes   []Index   `json:"indexes"`
	TopMovers TopMovers `json:"top_movers"`
	Timestamp time.Time `json:"timestamp"`
}

// FetchJob represents a job for the worker pool
type FetchJob struct {
	Symbol  string
	Timeout time.Duration
}

// FetchResult represents the result of a fetch operation
type FetchResult struct {
	Index *Index
	Error error
}

// Global top 20 indexes to monitor
var GlobalIndexes = []struct {
	Symbol  string
	Name    string
	Country string
}{
	{"SPX", "S&P 500", "USA"},
	{"DJI", "Dow Jones Industrial", "USA"},
	{"IXIC", "NASDAQ Composite", "USA"},
	{"FTSE", "FTSE 100", "UK"},
	{"DAX", "DAX 40", "Germany"},
	{"CAC", "CAC 40", "France"},
	{"N225", "Nikkei 225", "Japan"},
	{"HSI", "Hang Seng", "Hong Kong"},
	{"SSEC", "Shanghai Composite", "China"},
	{"TASI", "Tadawul All Share", "Saudi Arabia"},
	{"SENSEX", "BSE Sensex", "India"},
	{"NIFTY", "Nifty 50", "India"},
	{"ASX", "ASX 200", "Australia"},
	{"TSX", "S&P/TSX Composite", "Canada"},
	{"IBOV", "Bovespa", "Brazil"},
	{"KOSPI", "KOSPI", "South Korea"},
	{"TWII", "Taiwan Weighted", "Taiwan"},
	{"STI", "Straits Times", "Singapore"},
	{"AEX", "AEX", "Netherlands"},
	{"SMI", "Swiss Market Index", "Switzerland"},
}

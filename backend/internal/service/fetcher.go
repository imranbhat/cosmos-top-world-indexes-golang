package service

import (
	"context"
	"math/rand"
	"time"

	"github.com/imranbhat/gim/internal/domain"
	"github.com/imranbhat/gim/pkg/logger"
)

// IndexFetcher fetches index data from external API or generates mock data
type IndexFetcher struct {
	logger  *logger.Logger
	useMock bool
}

// NewIndexFetcher creates a new IndexFetcher
func NewIndexFetcher(logger *logger.Logger, useMock bool) *IndexFetcher {
	return &IndexFetcher{
		logger:  logger,
		useMock: useMock,
	}
}

// Fetch retrieves index data for a given symbol
func (f *IndexFetcher) Fetch(ctx context.Context, symbol string) (*domain.Index, error) {
	// Check context before proceeding
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if f.useMock {
		return f.generateMockData(symbol)
	}

	// TODO: Implement real API call to Twelve Data or similar
	// For now, return mock data
	return f.generateMockData(symbol)
}

// generateMockData creates realistic mock index data
func (f *IndexFetcher) generateMockData(symbol string) (*domain.Index, error) {
	// Find index info from domain
	var name, country string
	for _, idx := range domain.GlobalIndexes {
		if idx.Symbol == symbol {
			name = idx.Name
			country = idx.Country
			break
		}
	}

	if name == "" {
		name = symbol
		country = "Unknown"
	}

	// Generate base prices based on index
	basePrices := map[string]float64{
		"SPX":    5500.00,
		"DJI":    42000.00,
		"IXIC":   17000.00,
		"FTSE":   7800.00,
		"DAX":    18500.00,
		"CAC":    7400.00,
		"N225":   38000.00,
		"HSI":    17000.00,
		"SSEC":   3100.00,
		"TASI":   12000.00,
		"SENSEX": 72000.00,
		"NIFTY":  22000.00,
		"ASX":    7800.00,
		"TSX":    22000.00,
		"IBOV":   130000.00,
		"KOSPI":  2700.00,
		"TWII":   22000.00,
		"STI":    3400.00,
		"AEX":    900.00,
		"SMI":    12000.00,
	}

	basePrice := basePrices[symbol]
	if basePrice == 0 {
		basePrice = 10000.00
	}

	// Add random variation (-3% to +3%)
	variation := (rand.Float64() - 0.5) * 0.06
	price := basePrice * (1 + variation)

	// Previous close with smaller variation
	prevVariation := (rand.Float64() - 0.5) * 0.02
	previousClose := basePrice * (1 + prevVariation)

	change := price - previousClose
	changePercent := (change / previousClose) * 100

	// Day high/low
	dayHigh := price * (1 + rand.Float64()*0.01)
	dayLow := price * (1 - rand.Float64()*0.01)

	// Volume
	volume := int64(rand.Intn(1000000000) + 100000000)

	return &domain.Index{
		Symbol:        symbol,
		Name:          name,
		Country:       country,
		Price:         round2(price),
		PreviousClose: round2(previousClose),
		Change:        round2(change),
		ChangePercent: round2(changePercent),
		DayHigh:       round2(dayHigh),
		DayLow:        round2(dayLow),
		Volume:        volume,
		UpdatedAt:     time.Now(),
	}, nil
}

func round2(val float64) float64 {
	return float64(int(val*100)) / 100
}

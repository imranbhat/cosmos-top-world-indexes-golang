package service

import (
	"sort"

	"github.com/imranbhat/gim/internal/domain"
)

// AnalyticsService handles P&L calculations and top movers identification
type AnalyticsService struct{}

// NewAnalyticsService creates a new AnalyticsService
func NewAnalyticsService() *AnalyticsService {
	return &AnalyticsService{}
}

// CalculateTopMovers identifies the top 5 gainers and losers
func (s *AnalyticsService) CalculateTopMovers(indexes []domain.Index) domain.TopMovers {
	if len(indexes) == 0 {
		return domain.TopMovers{}
	}

	// Sort by change percent descending for leaders
	sorted := make([]domain.Index, len(indexes))
	copy(sorted, indexes)
	
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ChangePercent > sorted[j].ChangePercent
	})

	numLeaders := min(5, len(sorted))
	numLaggards := min(5, len(sorted))

	leaders := make([]domain.Index, numLeaders)
	laggards := make([]domain.Index, numLaggards)

	// Top 5 are leaders
	copy(leaders, sorted[:numLeaders])

	// Bottom 5 are laggards
	copy(laggards, sorted[len(sorted)-numLaggards:])
	
	// Reverse laggards to show worst first
	for i, j := 0, len(laggards)-1; i < j; i, j = i+1, j-1 {
		laggards[i], laggards[j] = laggards[j], laggards[i]
	}

	return domain.TopMovers{
		Leaders:  leaders,
		Laggards: laggards,
	}
}

// CalculateDailyPnL calculates the daily P&L summary
type DailyPnL struct {
	TotalGain       float64 `json:"total_gain"`
	TotalLoss       float64 `json:"total_loss"`
	NetChange       float64 `json:"net_change"`
	AvgChangePercent float64 `json:"avg_change_percent"`
	GainersCount    int     `json:"gainers_count"`
	LosersCount     int     `json:"losers_count"`
	UnchangedCount  int     `json:"unchanged_count"`
}

// CalculateDailyPnL calculates aggregate P&L metrics
func (s *AnalyticsService) CalculateDailyPnL(indexes []domain.Index) DailyPnL {
	if len(indexes) == 0 {
		return DailyPnL{}
	}

	var pnl DailyPnL
	var totalChangePercent float64

	for _, idx := range indexes {
		totalChangePercent += idx.ChangePercent
		
		if idx.ChangePercent > 0.01 {
			pnl.TotalGain += idx.Change
			pnl.GainersCount++
		} else if idx.ChangePercent < -0.01 {
			pnl.TotalLoss += idx.Change
			pnl.LosersCount++
		} else {
			pnl.UnchangedCount++
		}
	}

	pnl.NetChange = pnl.TotalGain + pnl.TotalLoss
	pnl.AvgChangePercent = totalChangePercent / float64(len(indexes))

	return pnl
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

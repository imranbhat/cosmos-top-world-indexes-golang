package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/imranbhat/gim/internal/domain"
	"github.com/imranbhat/gim/pkg/logger"
	"github.com/imranbhat/gim/pkg/redis"
)

const (
	indexKeyPrefix     = "gim:index:"
	topMoversKey       = "gim:top_movers"
	allIndexesKey      = "gim:all_indexes"
	lastUpdateKey      = "gim:last_update"
	defaultTTL         = 5 * time.Minute
)

// IndexRepository handles Redis operations for index data
type IndexRepository struct {
	redis  *redis.Client
	logger *logger.Logger
}

// NewIndexRepository creates a new IndexRepository
func NewIndexRepository(redis *redis.Client, logger *logger.Logger) *IndexRepository {
	return &IndexRepository{
		redis:  redis,
		logger: logger,
	}
}

// SaveIndex stores a single index in Redis
func (r *IndexRepository) SaveIndex(ctx context.Context, index *domain.Index) error {
	data, err := json.Marshal(index)
	if err != nil {
		return fmt.Errorf("failed to marshal index: %w", err)
	}

	key := indexKeyPrefix + index.Symbol
	if err := r.redis.Set(ctx, key, data, defaultTTL); err != nil {
		return fmt.Errorf("failed to save index: %w", err)
	}

	return nil
}

// GetIndex retrieves a single index from Redis
func (r *IndexRepository) GetIndex(ctx context.Context, symbol string) (*domain.Index, error) {
	key := indexKeyPrefix + symbol
	data, err := r.redis.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("failed to get index: %w", err)
	}

	var index domain.Index
	if err := json.Unmarshal([]byte(data), &index); err != nil {
		return nil, fmt.Errorf("failed to unmarshal index: %w", err)
	}

	return &index, nil
}

// SaveAllIndexes stores all indexes as a JSON array
func (r *IndexRepository) SaveAllIndexes(ctx context.Context, indexes []domain.Index) error {
	data, err := json.Marshal(indexes)
	if err != nil {
		return fmt.Errorf("failed to marshal indexes: %w", err)
	}

	if err := r.redis.Set(ctx, allIndexesKey, data, defaultTTL); err != nil {
		return fmt.Errorf("failed to save all indexes: %w", err)
	}

	// Update last update timestamp
	r.redis.Set(ctx, lastUpdateKey, time.Now().Unix(), defaultTTL)

	return nil
}

// GetAllIndexes retrieves all indexes from Redis
func (r *IndexRepository) GetAllIndexes(ctx context.Context) ([]domain.Index, error) {
	data, err := r.redis.Get(ctx, allIndexesKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get all indexes: %w", err)
	}

	var indexes []domain.Index
	if err := json.Unmarshal([]byte(data), &indexes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal indexes: %w", err)
	}

	return indexes, nil
}

// SaveTopMovers stores the top movers in Redis
func (r *IndexRepository) SaveTopMovers(ctx context.Context, movers domain.TopMovers) error {
	movers.AsOf = time.Now()
	data, err := json.Marshal(movers)
	if err != nil {
		return fmt.Errorf("failed to marshal top movers: %w", err)
	}

	if err := r.redis.Set(ctx, topMoversKey, data, defaultTTL); err != nil {
		return fmt.Errorf("failed to save top movers: %w", err)
	}

	return nil
}

// GetTopMovers retrieves the top movers from Redis
func (r *IndexRepository) GetTopMovers(ctx context.Context) (*domain.TopMovers, error) {
	data, err := r.redis.Get(ctx, topMoversKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get top movers: %w", err)
	}

	var movers domain.TopMovers
	if err := json.Unmarshal([]byte(data), &movers); err != nil {
		return nil, fmt.Errorf("failed to unmarshal top movers: %w", err)
	}

	return &movers, nil
}

// GetLastUpdateTime returns the timestamp of the last data update
func (r *IndexRepository) GetLastUpdateTime(ctx context.Context) (time.Time, error) {
	data, err := r.redis.Get(ctx, lastUpdateKey)
	if err != nil {
		return time.Time{}, err
	}

	var timestamp int64
	if _, err := fmt.Sscanf(data, "%d", &timestamp); err != nil {
		return time.Time{}, err
	}

	return time.Unix(timestamp, 0), nil
}

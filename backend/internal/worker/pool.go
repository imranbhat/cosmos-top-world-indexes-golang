package worker

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
	"github.com/imranbhat/gim/internal/domain"
	"github.com/imranbhat/gim/pkg/logger"
	"github.com/imranbhat/gim/pkg/metrics"
)

// Fetcher defines the interface for fetching index data
type Fetcher interface {
	Fetch(ctx context.Context, symbol string) (*domain.Index, error)
}

// Pool manages a pool of workers for concurrent API calls
type Pool struct {
	numWorkers int
	jobs       chan domain.FetchJob
	results    chan domain.FetchResult
	fetcher    Fetcher
	logger     *logger.Logger
	metrics    *metrics.Metrics
	wg         sync.WaitGroup
}

// NewPool creates a new worker pool
func NewPool(numWorkers int, fetcher Fetcher, log *logger.Logger, m *metrics.Metrics) *Pool {
	return &Pool{
		numWorkers: numWorkers,
		jobs:       make(chan domain.FetchJob, 100),
		results:    make(chan domain.FetchResult, 100),
		fetcher:    fetcher,
		logger:     log,
		metrics:    m,
	}
}

// Start initializes the worker pool
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.numWorkers; i++ {
		p.wg.Add(1)
		go p.worker(ctx, i)
	}
	p.logger.Info("worker pool started", zap.Int("workers", p.numWorkers))
}

// worker is the goroutine that processes jobs
func (p *Pool) worker(ctx context.Context, id int) {
	defer p.wg.Done()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("worker shutting down", zap.Int("worker_id", id))
			return
		case job, ok := <-p.jobs:
			if !ok {
				return
			}
			p.processJob(ctx, job)
		}
	}
}

// processJob handles a single fetch job
func (p *Pool) processJob(parentCtx context.Context, job domain.FetchJob) {
	start := time.Now()

	// Create context with timeout for this specific request
	ctx, cancel := context.WithTimeout(parentCtx, job.Timeout)
	defer cancel()

	index, err := p.fetcher.Fetch(ctx, job.Symbol)
	duration := time.Since(start).Seconds()

	if err != nil {
		p.metrics.IndexFetchDuration.WithLabelValues(job.Symbol, "error").Observe(duration)
		p.metrics.APIErrorsTotal.WithLabelValues(job.Symbol, "fetch_error").Inc()
		p.logger.Error("failed to fetch index",
			zap.String("symbol", job.Symbol),
			zap.Error(err),
		)
		p.results <- domain.FetchResult{Error: err}
		return
	}

	p.metrics.IndexFetchDuration.WithLabelValues(job.Symbol, "success").Observe(duration)
	p.metrics.IndexesUpdated.Inc()
	p.results <- domain.FetchResult{Index: index}
}

// Submit adds a job to the pool
func (p *Pool) Submit(job domain.FetchJob) {
	p.jobs <- job
}

// Results returns the results channel
func (p *Pool) Results() <-chan domain.FetchResult {
	return p.results
}

// Stop gracefully shuts down the worker pool
func (p *Pool) Stop() {
	close(p.jobs)
	p.wg.Wait()
	close(p.results)
	p.logger.Info("worker pool stopped")
}


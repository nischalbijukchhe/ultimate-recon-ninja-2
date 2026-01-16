package engine

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/intelligence/attribution"
	"github.com/ultimate-recon/usr/intelligence/historical"
	"github.com/ultimate-recon/usr/intelligence/scoring"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Engine coordinates all intelligence features
type Engine struct {
	config      *config.Config
	logger      *logger.Logger
	scorer      *scoring.Scorer
	attribution *attribution.Attribution
	historical  *historical.Historical
}

// NewEngine creates a new intelligence engine
func NewEngine(cfg *config.Config, log *logger.Logger) (*Engine, error) {
	// Create scorer
	scorer := scoring.NewScorer()

	// Create attribution tracker
	attribution := attribution.NewAttribution()

	// Create historical tracker (optional)
	var historicalTracker *historical.Historical
	if cfg.Output.OutputDir != "" {
		dbPath := filepath.Join(cfg.Output.OutputDir, "usr_history.db")
		var err error
		historicalTracker, err = historical.NewHistorical(dbPath, log)
		if err != nil {
			log.WithError(err).Warn("Failed to initialize historical tracker, continuing without it")
		}
	}

	return &Engine{
		config:      cfg,
		logger:      log,
		scorer:      scorer,
		attribution: attribution,
		historical:  historicalTracker,
	}, nil
}

// ScoreSubdomain calculates confidence score for a subdomain
func (e *Engine) ScoreSubdomain(subdomain *types.Subdomain) float64 {
	score := e.scorer.CalculateScore(subdomain)
	subdomain.Confidence = score
	return score
}

// ScoreSubdomains scores multiple subdomains
func (e *Engine) ScoreSubdomains(subdomains []*types.Subdomain) {
	for _, subdomain := range subdomains {
		e.ScoreSubdomain(subdomain)
	}
}

// GetScoreBreakdown returns detailed score breakdown
func (e *Engine) GetScoreBreakdown(subdomain *types.Subdomain) map[string]float64 {
	return e.scorer.GetScoreBreakdown(subdomain)
}

// RecordDiscovery records a subdomain discovery for attribution
func (e *Engine) RecordDiscovery(source string, subdomain *types.Subdomain) {
	e.attribution.RecordDiscovery(source, subdomain)
}

// GetSourceStats returns statistics for a source
func (e *Engine) GetSourceStats(source string) *attribution.SourceStats {
	return e.attribution.GetSourceStats(source)
}

// GetAllSourceStats returns statistics for all sources
func (e *Engine) GetAllSourceStats() map[string]*attribution.SourceStats {
	return e.attribution.GetAllSourceStats()
}

// GetSourceRanking returns sources ranked by performance
func (e *Engine) GetSourceRanking() []*attribution.SourceStats {
	return e.attribution.GetSourceRanking()
}

// RecordHistorical records subdomain in historical database with session ID
func (e *Engine) RecordHistorical(ctx context.Context, subdomain *types.Subdomain, sessionID string) error {
	if e.historical == nil {
		return nil // Historical tracking disabled
	}
	return e.historical.RecordSubdomain(ctx, subdomain, sessionID)
}

// CompareWithHistory compares current results with historical data
func (e *Engine) CompareWithHistory(ctx context.Context, rootDomain string, current []*types.Subdomain) (*historical.Comparison, error) {
	if e.historical == nil {
		return nil, fmt.Errorf("historical tracking not enabled")
	}
	return e.historical.CompareScans(ctx, rootDomain, current)
}

// GetSubdomainHistory returns historical data for a subdomain
func (e *Engine) GetSubdomainHistory(ctx context.Context, domain string) ([]*types.Subdomain, error) {
	if e.historical == nil {
		return nil, fmt.Errorf("historical tracking not enabled")
	}
	return e.historical.GetSubdomainHistory(ctx, domain)
}

// GetRootDomainHistory returns all historical subdomains for a root domain
func (e *Engine) GetRootDomainHistory(ctx context.Context, rootDomain string) ([]*types.Subdomain, error) {
	if e.historical == nil {
		return nil, fmt.Errorf("historical tracking not enabled")
	}
	return e.historical.GetRootDomainHistory(ctx, rootDomain)
}

// Close closes resources
func (e *Engine) Close() error {
	if e.historical != nil {
		return e.historical.Close()
	}
	return nil
}

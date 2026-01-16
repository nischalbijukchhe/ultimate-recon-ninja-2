package engine

import (
	"context"
	"fmt"

	"github.com/ultimate-recon/usr/ai/filter"
	"github.com/ultimate-recon/usr/ai/ollama"
	"github.com/ultimate-recon/usr/ai/wordlist"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Engine coordinates all AI functionality
type Engine struct {
	config    *config.Config
	logger    *logger.Logger
	client    *ollama.Client
	wordlist  *wordlist.Generator
	filter    *filter.Filter
	enabled   bool
}

// NewEngine creates a new AI engine
func NewEngine(cfg *config.Config, log *logger.Logger) (*Engine, error) {
	if !cfg.AI.Enabled {
		return &Engine{
			enabled: false,
			config:  cfg,
			logger:  log,
		}, nil
	}

	// Create Ollama client
	client, err := ollama.NewClient(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create Ollama client: %w", err)
	}

	// Create wordlist generator
	wordlistGen := wordlist.NewGenerator(client, log)

	// Create filter
	aiFilter := filter.NewFilter(client, log)

	return &Engine{
		config:  cfg,
		logger:  log,
		client:  client,
		wordlist: wordlistGen,
		filter:   aiFilter,
		enabled: true,
	}, nil
}

// IsEnabled returns true if AI is enabled
func (e *Engine) IsEnabled() bool {
	return e.enabled
}

// GenerateWordlist generates a wordlist using AI
func (e *Engine) GenerateWordlist(ctx context.Context, domain string, existingSubdomains []*types.Subdomain, industry string) ([]string, error) {
	if !e.enabled {
		return nil, fmt.Errorf("AI is not enabled")
	}

	return e.wordlist.GenerateWordlist(ctx, domain, existingSubdomains, industry)
}

// GenerateFromPatterns generates wordlist from discovered patterns
func (e *Engine) GenerateFromPatterns(ctx context.Context, domain string, discoveredSubdomains []*types.Subdomain) ([]string, error) {
	if !e.enabled {
		return nil, fmt.Errorf("AI is not enabled")
	}

	return e.wordlist.GenerateFromPatterns(ctx, domain, discoveredSubdomains)
}

// GenerateRecursive generates recursive mutations
func (e *Engine) GenerateRecursive(ctx context.Context, domain string, parentSubdomain string, discoveredSubdomains []*types.Subdomain) ([]string, error) {
	if !e.enabled {
		return nil, fmt.Errorf("AI is not enabled")
	}

	return e.wordlist.GenerateRecursive(ctx, domain, parentSubdomain, discoveredSubdomains)
}

// FilterNoise filters noise from subdomains using AI
func (e *Engine) FilterNoise(ctx context.Context, subdomains []*types.Subdomain, context string) ([]*types.Subdomain, []*types.Subdomain, error) {
	if !e.enabled {
		// Return all as legitimate if AI is disabled
		return subdomains, nil, nil
	}

	return e.filter.FilterBatch(ctx, subdomains, context)
}

// IsLegitimate checks if a subdomain is legitimate
func (e *Engine) IsLegitimate(ctx context.Context, subdomain *types.Subdomain, context string) (bool, error) {
	if !e.enabled {
		return true, nil // Default to legitimate if AI disabled
	}

	return e.filter.IsLegitimate(ctx, subdomain, context)
}

package filter

import (
	"context"
	"fmt"
	"strings"

	"github.com/ultimate-recon/usr/ai/ollama"
	"github.com/ultimate-recon/usr/ai/prompts"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Filter uses AI to filter noise from subdomain results
type Filter struct {
	client *ollama.Client
	logger *logger.Logger
}

// NewFilter creates a new AI filter
func NewFilter(client *ollama.Client, log *logger.Logger) *Filter {
	return &Filter{
		client: client,
		logger: log,
	}
}

// IsLegitimate uses AI to determine if a subdomain is legitimate
func (f *Filter) IsLegitimate(ctx context.Context, subdomain *types.Subdomain, context string) (bool, error) {
	// Build context string
	contextStr := f.buildContext(subdomain, context)

	// Generate prompt
	prompt := prompts.NoiseFilteringPrompt(subdomain.Domain, subdomain.RootDomain, contextStr)

	// Get AI response
	response, err := f.client.Generate(ctx, prompt)
	if err != nil {
		return true, fmt.Errorf("AI filtering failed: %w", err) // Default to legitimate on error
	}

	// Parse response
	response = strings.ToLower(strings.TrimSpace(response))
	
	// Check for legitimate indicators
	if strings.Contains(response, "legitimate") {
		return true, nil
	}

	// Default to noise if unclear
	return false, nil
}

// FilterBatch filters multiple subdomains
func (f *Filter) FilterBatch(ctx context.Context, subdomains []*types.Subdomain, context string) ([]*types.Subdomain, []*types.Subdomain, error) {
	var legitimate []*types.Subdomain
	var noise []*types.Subdomain

	for _, subdomain := range subdomains {
		isLegit, err := f.IsLegitimate(ctx, subdomain, context)
		if err != nil {
			f.logger.WithError(err).WithField("subdomain", subdomain.Domain).Warn("Filtering failed, keeping subdomain")
			legitimate = append(legitimate, subdomain) // Default to keeping on error
			continue
		}

		if isLegit {
			legitimate = append(legitimate, subdomain)
		} else {
			noise = append(noise, subdomain)
		}
	}

	f.logger.WithFields(map[string]interface{}{
		"total":      len(subdomains),
		"legitimate": len(legitimate),
		"noise":      len(noise),
	}).Info("AI filtering complete")

	return legitimate, noise, nil
}

// buildContext builds context string for filtering
func (f *Filter) buildContext(subdomain *types.Subdomain, additionalContext string) string {
	var parts []string

	// Add source information
	if len(subdomain.Sources) > 0 {
		parts = append(parts, fmt.Sprintf("Sources: %s", strings.Join(subdomain.Sources, ", ")))
	}

	// Add validation status
	if subdomain.Validated {
		parts = append(parts, "DNS: Validated")
	} else {
		parts = append(parts, "DNS: Not validated")
	}

	// Add confidence
	parts = append(parts, fmt.Sprintf("Confidence: %.2f", subdomain.Confidence))

	// Add IP addresses if available
	if len(subdomain.IPAddresses) > 0 {
		parts = append(parts, fmt.Sprintf("IPs: %s", strings.Join(subdomain.IPAddresses[:min(3, len(subdomain.IPAddresses))], ", ")))
	}

	// Add HTTP status if available
	if subdomain.HTTPStatus > 0 {
		parts = append(parts, fmt.Sprintf("HTTP: %d", subdomain.HTTPStatus))
	}

	// Add additional context
	if additionalContext != "" {
		parts = append(parts, additionalContext)
	}

	return strings.Join(parts, "; ")
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

package wordlist

import (
	"context"
	"fmt"
	"strings"

	"github.com/ultimate-recon/usr/ai/ollama"
	"github.com/ultimate-recon/usr/ai/prompts"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Generator creates AI-generated wordlists
type Generator struct {
	client *ollama.Client
	logger *logger.Logger
}

// NewGenerator creates a new wordlist generator
func NewGenerator(client *ollama.Client, log *logger.Logger) *Generator {
	return &Generator{
		client: client,
		logger: log,
	}
}

// GenerateWordlist generates a wordlist based on domain and context
func (g *Generator) GenerateWordlist(ctx context.Context, domain string, existingSubdomains []*types.Subdomain, industry string) ([]string, error) {
	g.logger.WithFields(map[string]interface{}{
		"domain":   domain,
		"existing": len(existingSubdomains),
		"industry": industry,
	}).Info("Generating AI wordlist")

	// Extract subdomain names
	subdomainNames := make([]string, 0, len(existingSubdomains))
	for _, sub := range existingSubdomains {
		subdomainNames = append(subdomainNames, sub.Domain)
	}

	// Generate prompt
	prompt := prompts.WordlistGenerationPrompt(domain, subdomainNames, industry)

	// Get AI response
	response, err := g.client.Generate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("AI generation failed: %w", err)
	}

	// Parse response into wordlist
	wordlist := g.parseWordlist(response)

	g.logger.WithField("count", len(wordlist)).Info("Generated wordlist")

	return wordlist, nil
}

// GenerateFromPatterns generates wordlist based on discovered patterns
func (g *Generator) GenerateFromPatterns(ctx context.Context, domain string, discoveredSubdomains []*types.Subdomain) ([]string, error) {
	if len(discoveredSubdomains) == 0 {
		return nil, fmt.Errorf("no subdomains provided for pattern analysis")
	}

	g.logger.WithField("domain", domain).Info("Generating wordlist from patterns")

	// Extract subdomain names
	subdomainNames := make([]string, 0, len(discoveredSubdomains))
	for _, sub := range discoveredSubdomains {
		subdomainNames = append(subdomainNames, sub.Domain)
	}

	// Generate prompt
	prompt := prompts.PatternInferencePrompt(domain, subdomainNames)

	// Get AI response
	response, err := g.client.Generate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("AI generation failed: %w", err)
	}

	// Parse response
	wordlist := g.parseWordlist(response)

	g.logger.WithField("count", len(wordlist)).Info("Generated wordlist from patterns")

	return wordlist, nil
}

// GenerateRecursive generates child subdomains for a parent subdomain
func (g *Generator) GenerateRecursive(ctx context.Context, domain string, parentSubdomain string, discoveredSubdomains []*types.Subdomain) ([]string, error) {
	g.logger.WithFields(map[string]interface{}{
		"domain":           domain,
		"parent":           parentSubdomain,
		"discovered_count": len(discoveredSubdomains),
	}).Info("Generating recursive mutations")

	// Extract discovered names
	discoveredNames := make([]string, 0, len(discoveredSubdomains))
	for _, sub := range discoveredSubdomains {
		discoveredNames = append(discoveredNames, sub.Domain)
	}

	// Generate prompt
	prompt := prompts.RecursiveMutationPrompt(domain, parentSubdomain, discoveredNames)

	// Get AI response
	response, err := g.client.Generate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("AI generation failed: %w", err)
	}

	// Parse response
	wordlist := g.parseWordlist(response)

	g.logger.WithField("count", len(wordlist)).Info("Generated recursive mutations")

	return wordlist, nil
}

// parseWordlist parses AI response into a wordlist with hard caps
func (g *Generator) parseWordlist(response string) []string {
	var wordlist []string
	seen := make(map[string]bool)

	// Hard cap: max 200 words per wordlist (safety)
	maxWords := 200

	lines := strings.Split(response, "\n")
	for _, line := range lines {
		// Hard cap check
		if len(wordlist) >= maxWords {
			g.logger.WithField("max_words", maxWords).Debug("Wordlist capped at maximum")
			break
		}

		// Clean line
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Remove common prefixes/suffixes
		line = strings.TrimPrefix(line, "- ")
		line = strings.TrimPrefix(line, "* ")
		line = strings.TrimPrefix(line, "• ")
		line = strings.TrimPrefix(line, "1. ")
		line = strings.TrimPrefix(line, "2. ")

		// Remove root domain if present
		if idx := strings.Index(line, "."); idx > 0 {
			line = line[:idx]
		}

		// Validate length (DNS label max is 63)
		if len(line) == 0 || len(line) > 63 {
			continue
		}

		// Check for invalid characters
		if !isValidSubdomainPrefix(line) {
			continue
		}

		// Deduplicate (case-insensitive)
		lower := strings.ToLower(line)
		if !seen[lower] {
			seen[lower] = true
			wordlist = append(wordlist, lower)
		}
	}

	return wordlist
}

// isValidSubdomainPrefix validates a subdomain prefix
func isValidSubdomainPrefix(prefix string) bool {
	if len(prefix) == 0 {
		return false
	}

	// DNS label rules: alphanumeric and hyphens, can't start/end with hyphen
	if prefix[0] == '-' || prefix[len(prefix)-1] == '-' {
		return false
	}

	for _, char := range prefix {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-') {
			return false
		}
	}

	return true
}

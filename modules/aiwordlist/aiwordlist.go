package aiwordlist

import (
	"context"
	"fmt"

	"github.com/ultimate-recon/usr/ai/engine"
	"github.com/ultimate-recon/usr/core/dns"
	"github.com/ultimate-recon/usr/core/orchestrator"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/modules/base"
)

// AIWordlist is an AI-enhanced wordlist enumeration source
type AIWordlist struct {
	*base.BaseSource
	config    *config.Config
	logger    *logger.Logger
	aiEngine  *engine.Engine
	dnsEngine *dns.Engine
	domain    string
}

// New creates a new AI wordlist source
func New(cfg *config.Config, log *logger.Logger, aiEngine *engine.Engine, dnsEngine *dns.Engine) *AIWordlist {
	return &AIWordlist{
		BaseSource: base.NewBaseSource("ai-wordlist", false, true),
		config:     cfg,
		logger:     log,
		aiEngine:   aiEngine,
		dnsEngine:  dnsEngine,
	}
}

// Enumerate discovers subdomains using AI-generated wordlists
func (a *AIWordlist) Enumerate(ctx context.Context, domain string, results chan<- *types.Subdomain) error {
	if a.aiEngine == nil || !a.aiEngine.IsEnabled() {
		return fmt.Errorf("AI engine not available")
	}

	a.domain = domain
	a.logger.WithField("domain", domain).Info("Starting AI wordlist enumeration")

	// Generate initial wordlist
	wordlist, err := a.aiEngine.GenerateWordlist(ctx, domain, nil, "")
	if err != nil {
		return fmt.Errorf("wordlist generation failed: %w", err)
	}

	a.logger.WithField("wordlist_size", len(wordlist)).Info("Generated AI wordlist")

	// Resolve subdomains from wordlist
	discovered := a.resolveWordlist(ctx, domain, wordlist, results)

	// If we discovered subdomains, generate recursive mutations (with hard cap)
	if len(discovered) > 0 && a.config.DNS.RecursiveDepth > 0 {
		// Hard cap: max 3 recursive depth levels
		maxDepth := a.config.DNS.RecursiveDepth
		if maxDepth > 3 {
			maxDepth = 3 // Hard cap for safety
			a.logger.Warn("Recursive depth capped at 3 for safety")
		}
		
		// Limit number of parent subdomains for recursion (performance)
		maxParents := 20
		if len(discovered) > maxParents {
			discovered = discovered[:maxParents]
			a.logger.WithField("limited", maxParents).Debug("Limited parent subdomains for recursion")
		}
		
		a.logger.WithField("discovered", len(discovered)).Info("Generating recursive mutations")
		a.generateRecursive(ctx, domain, discovered, results, 1, maxDepth)
	}

	return nil
}

// resolveWordlist resolves subdomains from a wordlist
func (a *AIWordlist) resolveWordlist(ctx context.Context, domain string, wordlist []string, results chan<- *types.Subdomain) []*types.Subdomain {
	var discovered []*types.Subdomain

	for _, word := range wordlist {
		select {
		case <-ctx.Done():
			return discovered
		default:
		}

		subdomain := fmt.Sprintf("%s.%s", word, domain)
		
		// Check if subdomain resolves
		if a.dnsEngine.IsResolvable(ctx, subdomain) {
			// Resolve IPs
			ips, err := a.dnsEngine.ResolveAll(ctx, subdomain)
			if err == nil && len(ips) > 0 {
				sub := types.NewSubdomain(subdomain, domain, a.Name())
				sub.IPAddresses = ips
				sub.Validated = true

				if base.SendResult(ctx, results, subdomain, domain, a.Name()) {
					discovered = append(discovered, sub)
				}
			}
		}
	}

	return discovered
}

// generateRecursive generates recursive mutations with depth control
func (a *AIWordlist) generateRecursive(ctx context.Context, domain string, discovered []*types.Subdomain, results chan<- *types.Subdomain, currentDepth, maxDepth int) {
	// Hard cap: stop recursion at max depth
	if currentDepth > maxDepth {
		return
	}

	// Limit number of parents per recursion level (performance)
	maxParentsPerLevel := 10
	if len(discovered) > maxParentsPerLevel {
		discovered = discovered[:maxParentsPerLevel]
	}

	for _, parent := range discovered {
		select {
		case <-ctx.Done():
			return
		default:
		}

		// Generate recursive mutations (limit to 15 per parent)
		mutations, err := a.aiEngine.GenerateRecursive(ctx, domain, parent.Domain, discovered)
		if err != nil {
			a.logger.WithError(err).WithField("parent", parent.Domain).Debug("Recursive generation failed")
			continue
		}

		// Hard cap: max 15 mutations per parent
		if len(mutations) > 15 {
			mutations = mutations[:15]
		}

		// Resolve mutations
		for _, mutation := range mutations {
			select {
			case <-ctx.Done():
				return
			default:
			}

			subdomain := fmt.Sprintf("%s.%s", mutation, domain)
			
			if a.dnsEngine.IsResolvable(ctx, subdomain) {
				ips, err := a.dnsEngine.ResolveAll(ctx, subdomain)
				if err == nil && len(ips) > 0 {
					sub := types.NewSubdomain(subdomain, domain, a.Name())
					sub.IPAddresses = ips
					sub.Validated = true
					
					if base.SendResult(ctx, results, subdomain, domain, a.Name()) {
						// Recursively generate for this new subdomain (if depth allows)
						if currentDepth < maxDepth {
							childDiscovered := []*types.Subdomain{sub}
							a.generateRecursive(ctx, domain, childDiscovered, results, currentDepth+1, maxDepth)
						}
					}
				}
			}
		}
	}
}

// Ensure AIWordlist implements orchestrator.Source
var _ orchestrator.Source = (*AIWordlist)(nil)

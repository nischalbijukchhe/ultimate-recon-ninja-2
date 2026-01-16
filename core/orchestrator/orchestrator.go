package orchestrator

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	aiengine "github.com/ultimate-recon/usr/ai/engine"
	"github.com/ultimate-recon/usr/core/dns"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/core/validation"
	intelengine "github.com/ultimate-recon/usr/intelligence/engine"
	"github.com/ultimate-recon/usr/plugins/hooks"
	"github.com/ultimate-recon/usr/plugins/registry"
	webengine "github.com/ultimate-recon/usr/web/engine"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"golang.org/x/time/rate"
)

// Orchestrator coordinates all enumeration sources and validation
type Orchestrator struct {
	config         *config.Config
	logger         *logger.Logger
	dnsEngine      *dns.Engine
	validator      *validation.Validator
	aiEngine       *aiengine.Engine
	intelEngine    *intelengine.Engine
	webEngine      *webengine.Engine
	pluginRegistry *registry.Registry
	hooks          *hooks.Hooks
	sources        []Source
	results        chan *types.Subdomain
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	collectorWg    sync.WaitGroup
	mu             sync.RWMutex
	discovered     map[string]*types.Subdomain
	stats          *Stats
	rateLimiter    *rate.Limiter
	workerPool     chan struct{} // Semaphore for worker pool
	signals        chan os.Signal
	shutdownOnce   sync.Once
	sessionID      string // Unique session ID for this scan
}

// Stats tracks enumeration statistics
type Stats struct {
	TotalDiscovered int
	Validated       int
	Filtered        int
	SourcesRun      int
	StartTime       time.Time
	Duration        time.Duration
	mu              sync.RWMutex
}

// Source is the interface that all enumeration sources must implement
type Source interface {
	// Name returns the source identifier
	Name() string

	// Enumerate discovers subdomains for the given domain
	Enumerate(ctx context.Context, domain string, results chan<- *types.Subdomain) error

	// RequiresDNS returns true if this source makes DNS queries
	RequiresDNS() bool

	// IsPassive returns true if this source is passive (no DNS queries)
	IsPassive() bool
}

// New creates a new orchestrator instance
func New(cfg *config.Config, log *logger.Logger) (*Orchestrator, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Initialize DNS engine
	dnsEngine, err := dns.NewEngine(cfg, log)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create DNS engine: %w", err)
	}

	// Initialize validator
	validator := validation.NewValidator(cfg, log, dnsEngine)

	// Initialize AI engine
	aiEngine, err := aiengine.NewEngine(cfg, log)
	if err != nil {
		log.WithError(err).Warn("AI engine initialization failed, continuing without AI")
		aiEngine = nil
	}

	// Initialize intelligence engine
	intelEngine, err := intelengine.NewEngine(cfg, log)
	if err != nil {
		log.WithError(err).Warn("Intelligence engine initialization failed, continuing without it")
		intelEngine = nil
	}

	// Initialize web engine
	webEngine := webengine.NewEngine(cfg, log)

	// Initialize plugin registry
	pluginRegistry := registry.NewRegistry()

	// Initialize hooks
	hooksManager := hooks.NewHooks(log)

	// Initialize rate limiter
	var rateLimiter *rate.Limiter
	if cfg.RateLimit.Enabled {
		rateLimiter = rate.NewLimiter(rate.Limit(cfg.RateLimit.Requests), cfg.RateLimit.Burst)
	} else {
		// Unlimited rate limiter
		rateLimiter = rate.NewLimiter(rate.Inf, 1000)
	}

	// Initialize worker pool semaphore
	maxWorkers := cfg.Threads.MaxConcurrent
	if maxWorkers == 0 {
		maxWorkers = 100 // Safe default
	}
	workerPool := make(chan struct{}, maxWorkers)

	// Setup signal handling for graceful shutdown
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	// Generate unique session ID for this scan
	sessionID := fmt.Sprintf("%d_%s", time.Now().Unix(), generateSessionID())

	orch := &Orchestrator{
		config:         cfg,
		logger:         log,
		dnsEngine:      dnsEngine,
		validator:      validator,
		aiEngine:       aiEngine,
		intelEngine:    intelEngine,
		webEngine:      webEngine,
		pluginRegistry: pluginRegistry,
		hooks:          hooksManager,
		sources:        make([]Source, 0),
		results:        make(chan *types.Subdomain, 1000),
		ctx:            ctx,
		cancel:         cancel,
		discovered:     make(map[string]*types.Subdomain),
		rateLimiter:    rateLimiter,
		workerPool:     workerPool,
		signals:        signals,
		sessionID:      sessionID,
		stats: &Stats{
			StartTime: time.Now(),
		},
	}

	// Start signal handler goroutine
	go orch.handleSignals()

	return orch, nil
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano())
}

// RegisterSource registers an enumeration source
func (o *Orchestrator) RegisterSource(source Source) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.sources = append(o.sources, source)
	o.logger.WithField("source", source.Name()).Debug("Registered enumeration source")
}

// GetPluginRegistry returns the plugin registry
func (o *Orchestrator) GetPluginRegistry() *registry.Registry {
	return o.pluginRegistry
}

// GetHooks returns the hooks manager
func (o *Orchestrator) GetHooks() *hooks.Hooks {
	return o.hooks
}

// Run executes the enumeration process
func (o *Orchestrator) Run(domain string, mode string) error {
	o.logger.WithFields(map[string]interface{}{
		"domain": domain,
		"mode":   mode,
	}).Info("Starting enumeration orchestration")

	// Set root domain for web engine
	o.webEngine.SetRootDomain(domain)

	// Detect wildcards first
	wildcards, err := o.validator.DetectWildcards(context.Background(), domain)
	if err != nil {
		o.logger.WithError(err).Warn("Wildcard detection failed, continuing anyway")
	} else if len(wildcards) > 0 {
		o.logger.WithField("wildcards", wildcards).Info("Detected wildcard domains")
		o.validator.SetWildcards(wildcards)
	}

	// Filter sources based on mode
	filteredSources := o.filterSourcesByMode(mode)
	o.logger.WithField("sources", len(filteredSources)).Info("Sources selected for enumeration")

	// Hard cap: max 50 sources per scan (safety)
	if len(filteredSources) > 50 {
		filteredSources = filteredSources[:50]
		o.logger.WithField("capped", 50).Warn("Source count capped at 50 for safety")
	}

	// Start result collector
	o.collectorWg.Add(1)
	go o.collectResults()

	// Run sources concurrently with worker pool limiting
	for _, source := range filteredSources {
		// Acquire worker from pool
		select {
		case o.workerPool <- struct{}{}:
			o.wg.Add(1)
			go func(src Source) {
				defer func() {
					<-o.workerPool // Release worker
					o.wg.Done()
				}()
				o.runSource(src, domain)
			}(source)
		case <-o.ctx.Done():
			// Context cancelled, stop starting new sources
			break
		}
	}

	// Wait for all sources to complete
	o.wg.Wait()
	
	// Close results channel to signal collector to finish
	close(o.results)

	// Wait for result collector to finish
	o.collectorWg.Wait()

	// Calculate final stats
	o.stats.mu.Lock()
	o.stats.Duration = time.Since(o.stats.StartTime)
	o.stats.mu.Unlock()

	// Extract cloud assets from discovered subdomains
	if o.webEngine != nil {
		results := o.GetResults()
		assets := o.webEngine.ExtractCloudAssets(context.Background(), results)
		if len(assets) > 0 {
			o.logger.WithField("cloud_assets", len(assets)).Info("Discovered cloud assets")
		}
	}

	// Call hooks for enumeration completion
	if o.hooks != nil {
		results := o.GetResults()
		o.hooks.OnEnumerationComplete(context.Background(), results, domain)
	}

	// Execute export plugins
	if o.pluginRegistry != nil {
		exportPlugins := o.pluginRegistry.GetExportPlugins()
		results := o.GetResults()
		for _, exportPlugin := range exportPlugins {
			if err := exportPlugin.Export(context.Background(), results, domain); err != nil {
				o.logger.WithError(err).WithField("plugin", exportPlugin.Name()).Warn("Export plugin failed")
			}
		}
	}

	o.logStats()

	return nil
}

// filterSourcesByMode filters sources based on execution mode
func (o *Orchestrator) filterSourcesByMode(mode string) []Source {
	var filtered []Source

	for _, source := range o.sources {
		switch mode {
		case "stealth":
			// Only passive sources, no DNS
			if source.IsPassive() && !source.RequiresDNS() {
				filtered = append(filtered, source)
			}
		case "passive":
			// Passive sources only (may include DNS lookups from passive data)
			if source.IsPassive() {
				filtered = append(filtered, source)
			}
		case "active":
			// All sources including active DNS
			filtered = append(filtered, source)
		case "aggressive":
			// All sources
			filtered = append(filtered, source)
		default:
			// Default to passive
			if source.IsPassive() {
				filtered = append(filtered, source)
			}
		}
	}

	return filtered
}

// runSource executes a single enumeration source with timeout and panic recovery
func (o *Orchestrator) runSource(source Source, domain string) {
	defer func() {
		// Recover from panics to prevent crashes
		if r := recover(); r != nil {
			o.logger.WithField("panic", r).WithField("source", source.Name()).Error("Source panicked, recovered")
		}
	}()

	o.logger.WithField("source", source.Name()).Info("Starting source enumeration")

	o.stats.mu.Lock()
	o.stats.SourcesRun++
	o.stats.mu.Unlock()

	// Create source-specific context with timeout (hard cap: 10 minutes max)
	ctx, cancel := context.WithTimeout(o.ctx, 10*time.Minute)
	defer cancel()

	// Run enumeration with rate limiting
	if o.rateLimiter != nil {
		if err := o.rateLimiter.Wait(ctx); err != nil {
			o.logger.WithError(err).WithField("source", source.Name()).Debug("Rate limit wait cancelled")
			return
		}
	}

	// Run enumeration
	if err := source.Enumerate(ctx, domain, o.results); err != nil {
		if err != context.Canceled && err != context.DeadlineExceeded {
			o.logger.WithError(err).WithField("source", source.Name()).Error("Source enumeration failed")
		}
	}
}

// collectResults collects and deduplicates results with false positive elimination
func (o *Orchestrator) collectResults() {
	defer o.collectorWg.Done()

	for result := range o.results {
		// Check context cancellation
		select {
		case <-o.ctx.Done():
			return
		default:
		}

		// Rate limit result processing
		if err := o.rateLimiter.Wait(o.ctx); err != nil {
			// Context cancelled
			return
		}

		o.mu.Lock()

		// Normalize domain key (case-insensitive deduplication)
		key := strings.ToLower(strings.TrimSpace(result.Domain))
		if key == "" {
			o.mu.Unlock()
			continue
		}

		// Basic validation: must contain root domain
		if !strings.HasSuffix(key, "."+strings.ToLower(result.RootDomain)) && key != strings.ToLower(result.RootDomain) {
			o.mu.Unlock()
			o.stats.mu.Lock()
			o.stats.Filtered++
			o.stats.mu.Unlock()
			continue
		}

		if existing, exists := o.discovered[key]; exists {
			// Merge sources (deduplicate)
			for _, newSource := range result.Sources {
				found := false
				for _, existingSource := range existing.Sources {
					if existingSource == newSource {
						found = true
						break
					}
				}
				if !found {
					existing.Sources = append(existing.Sources, newSource)
				}
			}
			
			// Merge IP addresses (deduplicate and sort)
			if len(result.IPAddresses) > 0 {
				ipMap := make(map[string]bool)
				for _, ip := range existing.IPAddresses {
					ipMap[ip] = true
				}
				for _, ip := range result.IPAddresses {
					if !ipMap[ip] {
						existing.IPAddresses = append(existing.IPAddresses, ip)
					}
				}
				// Sort IPs for deterministic output
				sort.Strings(existing.IPAddresses)
			}
			
			// Update validation status (if new result is validated)
			if result.Validated && !existing.Validated {
				existing.Validated = true
			}
			
			// Recalculate confidence using intelligence engine
			if o.intelEngine != nil {
				existing.Confidence = o.intelEngine.ScoreSubdomain(existing)
			} else {
				existing.Confidence = o.calculateConfidence(existing)
			}
		} else {
			// New subdomain - apply false positive filters
			
			// Filter 1: Enhanced multi-level wildcard detection
			if o.config.DNS.WildcardCheck {
				if o.validator.IsWildcard(result.Domain) {
					// Additional check: compare IPs if available
					if len(result.IPAddresses) > 0 {
						if o.validator.IsWildcardWithIPs(o.ctx, result.Domain, result.IPAddresses) {
							// Set wildcard confidence to 0
							result.WildcardConfidence = 0.0
							o.mu.Unlock()
							o.stats.mu.Lock()
							o.stats.Filtered++
							o.stats.mu.Unlock()
							continue
						} else {
							// IPs don't match wildcard pattern - likely legitimate
							result.WildcardConfidence = 0.8
						}
					} else {
						// No IPs yet, but wildcard pattern matches - filter it
						result.WildcardConfidence = 0.2 // Low confidence, likely wildcard
						o.mu.Unlock()
						o.stats.mu.Lock()
						o.stats.Filtered++
						o.stats.mu.Unlock()
						continue
					}
				} else {
					// Not matching wildcard pattern - high confidence
					result.WildcardConfidence = 0.9
				}
			} else {
				// Wildcard check disabled - assume high confidence
				result.WildcardConfidence = 0.9
			}

			// Filter 2: Require DNS validation for single-source discoveries (unless passive source)
			needsValidation := true
			for _, source := range result.Sources {
				// Passive sources are more reliable, allow unvalidated
				if strings.Contains(source, "passive") || strings.Contains(source, "certificate") {
					needsValidation = false
					break
				}
			}

			// Enhanced DNS validation with full record expansion
			validated, err := o.validator.ValidateDNS(o.ctx, result.Domain)
			if err == nil && validated {
				result.Validated = true
				
				// Perform comprehensive DNS resolution
				dnsRecords, dnsErr := o.dnsEngine.ResolveFull(o.ctx, result.Domain)
				if dnsErr == nil && dnsRecords != nil {
					// Store all DNS records
					result.DNSRecords = dnsRecords
					
					// Set IP addresses (A + AAAA)
					var allIPs []string
					allIPs = append(allIPs, dnsRecords.A...)
					allIPs = append(allIPs, dnsRecords.AAAA...)
					if len(allIPs) > 0 {
						sort.Strings(allIPs)
						result.IPAddresses = allIPs
					}
					
					// Set CNAME chain
					if len(dnsRecords.CNAME) > 0 {
						result.CNAME = dnsRecords.CNAME[0] // First CNAME
						result.CNAMEChain = dnsRecords.CNAME
					}
					
					// Extract subdomains from TXT records (SPF, DKIM, DMARC)
					if len(dnsRecords.TXT) > 0 {
						extracted := o.dnsEngine.ExtractSubdomainsFromTXT(dnsRecords.TXT, result.RootDomain)
						if len(extracted) > 0 {
							if result.Metadata == nil {
								result.Metadata = make(map[string]interface{})
							}
							result.Metadata["extracted_subdomains"] = extracted
						}
					}
					
					// Check for split-horizon / Geo DNS
					splitHorizonResults, hasVariance := o.dnsEngine.CheckSplitHorizon(o.ctx, result.Domain)
					if hasVariance {
						result.GeoVariance = true
						if result.Metadata == nil {
							result.Metadata = make(map[string]interface{})
						}
						result.Metadata["split_horizon_results"] = splitHorizonResults
					}
					
					// Assess takeover risk
					takeoverRisk, takeoverErr := o.dnsEngine.AssessTakeoverRisk(o.ctx, result.Domain)
					if takeoverErr == nil && takeoverRisk != nil {
						result.TakeoverRisk = takeoverRisk.Risk
						if result.Metadata == nil {
							result.Metadata = make(map[string]interface{})
						}
						result.Metadata["takeover_reason"] = takeoverRisk.Reason
						if takeoverRisk.Candidate != "" {
							result.Metadata["takeover_candidate"] = takeoverRisk.Candidate
						}
					}
					
					// Get TTL from A record (if available)
					if len(dnsRecords.A) > 0 {
						// TTL is stored in DNSRecords, we'll get it from the query
						_, ttl, _ := o.dnsEngine.queryWithTTL(o.ctx, result.Domain, dns.TypeA)
						result.TTL = ttl
					}
					
					// Store resolver source
					result.ResolverSource = o.dnsEngine.getNextResolver()
				} else {
					// Fallback to basic resolution
					ips, ipErr := o.dnsEngine.ResolveAll(o.ctx, result.Domain)
					if ipErr == nil && len(ips) > 0 {
						sort.Strings(ips)
						result.IPAddresses = ips
					}
				}
			} else {
				result.Validated = false
				
				// Check for negative caching / DNS firewall
				negativeCache, ncErr := o.dnsEngine.CheckNegativeCache(o.ctx, result.Domain)
				if ncErr == nil && negativeCache != nil {
					if result.Metadata == nil {
						result.Metadata = make(map[string]interface{})
					}
					result.Metadata["negative_cache"] = negativeCache
					
					// Retry with different resolver/query type if NXDOMAIN
					if err != nil && strings.Contains(err.Error(), "NXDOMAIN") {
						retryIPs, retryErr := o.dnsEngine.RetryWithDifferentResolver(o.ctx, result.Domain, err)
						if retryErr == nil && len(retryIPs) > 0 {
							result.Validated = true
							result.IPAddresses = retryIPs
							sort.Strings(result.IPAddresses)
						}
					}
				}
			}

			// Filter 3: Drop unvalidated single-source discoveries (unless from trusted passive source)
			if needsValidation && !result.Validated && len(result.Sources) == 1 {
				o.mu.Unlock()
				o.stats.mu.Lock()
				o.stats.Filtered++
				o.stats.mu.Unlock()
				continue
			}

			// Filter 4: AI filtering (if enabled and in aggressive mode)
			if o.aiEngine != nil && o.aiEngine.IsEnabled() {
				// Use AI to filter noise
				isLegit, err := o.aiEngine.IsLegitimate(o.ctx, result, "enumeration")
				if err == nil && !isLegit {
					// Filtered as noise
					o.mu.Unlock()
					o.stats.mu.Lock()
					o.stats.Filtered++
					o.stats.mu.Unlock()
					continue
				}
			}

			// Score subdomain using intelligence engine
			if o.intelEngine != nil {
				result.Confidence = o.intelEngine.ScoreSubdomain(result)
				
				// Record for attribution
				for _, source := range result.Sources {
					o.intelEngine.RecordDiscovery(source, result)
				}
				
				// Record historical (async, don't block)
				go func(sub *types.Subdomain) {
					if err := o.intelEngine.RecordHistorical(context.Background(), sub, o.sessionID); err != nil {
						o.logger.WithError(err).Debug("Failed to record historical data")
					}
				}(result)
			} else {
				result.Confidence = o.calculateConfidence(result)
			}

			// HTTP probing and JS intelligence extraction (async, don't block, rate limited)
			if result.Validated {
				// Use worker pool to limit concurrent HTTP probes
				select {
				case o.workerPool <- struct{}{}:
					go func(sub *types.Subdomain) {
						defer func() { <-o.workerPool }()
						
						// Probe subdomain (includes JS extraction)
						if err := o.webEngine.ProbeSubdomain(context.Background(), sub); err != nil {
							o.logger.WithError(err).WithField("subdomain", sub.Domain).Debug("HTTP probe failed")
							return
						}

						// Extract JS-discovered subdomains and feed back into pipeline
						if sub.Metadata != nil {
							// Get JS-discovered subdomains
							if jsSubdomains, ok := sub.Metadata["js_subdomains"].([]string); ok {
								for _, jsSub := range jsSubdomains {
									// Create new subdomain from JS discovery
									jsSubdomain := types.NewSubdomain(jsSub, sub.RootDomain, "javascript")
									jsSubdomain.Validated = false // Will be validated separately
									
									// Send to results channel for processing
									select {
									case o.results <- jsSubdomain:
									case <-o.ctx.Done():
										return
									default:
										// Channel full, skip
									}
								}
							}
						}
					}(result)
				default:
					// Worker pool full, skip HTTP probe
					o.logger.WithField("subdomain", result.Domain).Debug("Skipping HTTP probe - worker pool full")
				}
			}

			// Store result
			o.discovered[key] = result
			o.stats.mu.Lock()
			o.stats.TotalDiscovered++
			if result.Validated {
				o.stats.Validated++
			}
			o.stats.mu.Unlock()

			// Call hooks for subdomain discovery
			if o.hooks != nil {
				o.hooks.OnSubdomainDiscovered(o.ctx, result)
			}
		}

		o.mu.Unlock()
	}
}

// calculateConfidence calculates confidence score based on multiple sources
func (o *Orchestrator) calculateConfidence(subdomain *types.Subdomain) float64 {
	// Base confidence from number of sources
	sourceCount := len(subdomain.Sources)
	confidence := float64(sourceCount) * 0.2

	// Boost if validated
	if subdomain.Validated {
		confidence += 0.4
	}

	// Cap at 1.0
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

// GetResults returns all discovered subdomains (deterministically sorted)
func (o *Orchestrator) GetResults() []*types.Subdomain {
	o.mu.RLock()
	defer o.mu.RUnlock()

	results := make([]*types.Subdomain, 0, len(o.discovered))
	for _, subdomain := range o.discovered {
		results = append(results, subdomain)
	}

	// Sort for deterministic output (by domain name)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Domain < results[j].Domain
	})

	return results
}

// GetStats returns current statistics
func (o *Orchestrator) GetStats() *Stats {
	o.stats.mu.RLock()
	defer o.stats.mu.RUnlock()

	// Create a copy
	stats := *o.stats
	return &stats
}

// logStats logs final statistics
func (o *Orchestrator) logStats() {
	stats := o.GetStats()
	o.logger.WithFields(map[string]interface{}{
		"total_discovered": stats.TotalDiscovered,
		"validated":        stats.Validated,
		"filtered":         stats.Filtered,
		"sources_run":      stats.SourcesRun,
		"duration":         stats.Duration.String(),
	}).Info("Enumeration complete")
}

// Stop cancels the orchestration gracefully
func (o *Orchestrator) Stop() {
	o.shutdownOnce.Do(func() {
		o.logger.Info("Initiating graceful shutdown...")
		
		// Cancel context to stop all operations
		o.cancel()
		
		// Wait for all goroutines to finish (with timeout)
		done := make(chan struct{})
		go func() {
			o.wg.Wait()
			o.collectorWg.Wait()
			close(done)
		}()
		
		select {
		case <-done:
			o.logger.Info("All operations completed")
		case <-time.After(30 * time.Second):
			o.logger.Warn("Shutdown timeout - some operations may not have completed")
		}
		
		// Close intelligence engine
		if o.intelEngine != nil {
			o.intelEngine.Close()
		}
		
		o.logger.Info("Shutdown complete")
	})
}

// handleSignals handles OS signals for graceful shutdown
func (o *Orchestrator) handleSignals() {
	select {
	case sig := <-o.signals:
		o.logger.WithField("signal", sig.String()).Info("Received shutdown signal")
		o.Stop()
	case <-o.ctx.Done():
		return
	}
}

// GetIntelligenceEngine returns the intelligence engine
func (o *Orchestrator) GetIntelligenceEngine() *intelengine.Engine {
	return o.intelEngine
}

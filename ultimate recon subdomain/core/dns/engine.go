package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Engine handles DNS resolution with resolver rotation
type Engine struct {
	config     *config.Config
	logger     *logger.Logger
	resolvers  []string
	resolverHealth map[string]bool // Track resolver health
	resolverFailures map[string]int // Track consecutive failures per resolver
	resolverThrottled map[string]time.Time // Track throttled resolvers
	mu         sync.RWMutex
	index      int
	client     *dns.Client
	lastHealthCheck time.Time
	healthCheckMu   sync.RWMutex
}

// NewEngine creates a new DNS engine
func NewEngine(cfg *config.Config, log *logger.Logger) (*Engine, error) {
	if len(cfg.DNS.Resolvers) == 0 {
		return nil, fmt.Errorf("no DNS resolvers configured")
	}

	client := &dns.Client{
		Timeout:        time.Duration(cfg.DNS.Timeout) * time.Second,
		DialTimeout:    time.Duration(cfg.DNS.Timeout) * time.Second,
		ReadTimeout:    time.Duration(cfg.DNS.Timeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.DNS.Timeout) * time.Second,
		SingleInflight: false,
	}

	engine := &Engine{
		config:           cfg,
		logger:           log,
		resolvers:        cfg.DNS.Resolvers,
		resolverHealth:   make(map[string]bool),
		resolverFailures: make(map[string]int),
		resolverThrottled: make(map[string]time.Time),
		client:           client,
	}

	// Initialize all resolvers as healthy
	for _, resolver := range cfg.DNS.Resolvers {
		engine.resolverHealth[resolver] = true
		engine.resolverFailures[resolver] = 0
	}

	// Perform initial health check
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	engine.checkResolverHealth(ctx)

	return engine, nil
}

// Resolve resolves a domain to IP addresses
func (e *Engine) Resolve(ctx context.Context, domain string) ([]string, error) {
	resolver := e.getNextResolver()

	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeA)

	// Try A record first
	ips, err := e.query(ctx, resolver, msg, dns.TypeA)
	if err != nil {
		// Try AAAA if A fails
		msg.SetQuestion(dns.Fqdn(domain), dns.TypeAAAA)
		ips, err = e.query(ctx, resolver, msg, dns.TypeAAAA)
		if err != nil {
			return nil, err
		}
	}

	return ips, nil
}

// ResolveCNAME resolves CNAME record
func (e *Engine) ResolveCNAME(ctx context.Context, domain string) (string, error) {
	resolver := e.getNextResolver()

	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeCNAME)

	r, err := e.client.ExchangeContext(ctx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return "", err
	}

	if r.Rcode != dns.RcodeSuccess {
		return "", fmt.Errorf("DNS query failed with code %d", r.Rcode)
	}

	for _, answer := range r.Answer {
		if cname, ok := answer.(*dns.CNAME); ok {
			return cname.Target, nil
		}
	}

	return "", fmt.Errorf("no CNAME record found")
}

// ResolveAll resolves both A and AAAA records
func (e *Engine) ResolveAll(ctx context.Context, domain string) ([]string, error) {
	var allIPs []string

	// Resolve A records
	msgA := new(dns.Msg)
	msgA.SetQuestion(dns.Fqdn(domain), dns.TypeA)
	ipsA, err := e.query(ctx, e.getNextResolver(), msgA, dns.TypeA)
	if err == nil {
		allIPs = append(allIPs, ipsA...)
	}

	// Resolve AAAA records
	msgAAAA := new(dns.Msg)
	msgAAAA.SetQuestion(dns.Fqdn(domain), dns.TypeAAAA)
	ipsAAAA, err := e.query(ctx, e.getNextResolver(), msgAAAA, dns.TypeAAAA)
	if err == nil {
		allIPs = append(allIPs, ipsAAAA...)
	}

	if len(allIPs) == 0 {
		return nil, fmt.Errorf("no IP addresses found")
	}

	return allIPs, nil
}

// query performs a DNS query with exponential backoff and health-aware retry
func (e *Engine) query(ctx context.Context, resolver string, msg *dns.Msg, qtype uint16) ([]string, error) {
	var ips []string

	// Check resolver health before querying
	e.healthCheckMu.RLock()
	healthy := e.resolverHealth[resolver]
	e.healthCheckMu.RUnlock()

	if !healthy {
		// Try to recover by checking health
		e.checkResolverHealth(ctx)
		e.healthCheckMu.RLock()
		healthy = e.resolverHealth[resolver]
		e.healthCheckMu.RUnlock()
		if !healthy {
			return nil, fmt.Errorf("resolver %s is unhealthy", resolver)
		}
	}

	// Retry logic with exponential backoff
	var lastErr error
	baseDelay := 100 * time.Millisecond
	for attempt := 0; attempt < e.config.DNS.Retries; attempt++ {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Create context with timeout for this attempt
		queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
		r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
		cancel()

		if err != nil {
			lastErr = err
			// Exponential backoff: 100ms, 200ms, 400ms, etc.
			backoff := baseDelay * time.Duration(1<<uint(attempt))
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
			continue
		}

		// Check for NXDOMAIN (non-existent domain) - this is a valid response
		if r.Rcode == dns.RcodeNameError {
			return nil, fmt.Errorf("NXDOMAIN: domain does not exist")
		}

		if r.Rcode != dns.RcodeSuccess {
			// Check for throttling indicators
			if r.Rcode == dns.RcodeServerFailure || r.Rcode == dns.RcodeRefused {
				e.recordResolverFailure(resolver)
				// Check if resolver is throttled (too many failures)
				if e.isResolverThrottled(resolver) {
					e.markResolverThrottled(resolver)
					// Try next resolver if available
					if len(e.resolvers) > 1 {
						continue
					}
				}
			}
			return nil, fmt.Errorf("DNS query failed with code %d", r.Rcode)
		}

		// Extract IPs from answer
		for _, answer := range r.Answer {
			switch qtype {
			case dns.TypeA:
				if a, ok := answer.(*dns.A); ok {
					ips = append(ips, a.A.String())
				}
			case dns.TypeAAAA:
				if aaaa, ok := answer.(*dns.AAAA); ok {
					ips = append(ips, aaaa.AAAA.String())
				}
			}
		}

		if len(ips) > 0 {
			// Mark resolver as healthy on success and reset failure count
			e.markResolverHealthy(resolver)
			e.resetResolverFailures(resolver)
			return ips, nil
		}
	}

	// Mark resolver as unhealthy after all retries failed
	e.markResolverUnhealthy(resolver)
	return nil, fmt.Errorf("DNS query failed after %d attempts: %w", e.config.DNS.Retries, lastErr)
}

// getNextResolver returns the next healthy resolver in round-robin fashion
func (e *Engine) getNextResolver() string {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Try to find a healthy resolver
	startIndex := e.index
	for i := 0; i < len(e.resolvers); i++ {
		resolver := e.resolvers[e.index]
		e.index = (e.index + 1) % len(e.resolvers)

		e.healthCheckMu.RLock()
		healthy := e.resolverHealth[resolver]
		e.healthCheckMu.RUnlock()

		if healthy {
			return resolver
		}
	}

	// If no healthy resolver found, return the next one anyway (will fail gracefully)
	e.index = (startIndex + 1) % len(e.resolvers)
	return e.resolvers[startIndex]
}

// checkResolverHealth checks health of all resolvers
func (e *Engine) checkResolverHealth(ctx context.Context) {
	e.healthCheckMu.Lock()
	defer e.healthCheckMu.Unlock()

	// Throttle health checks (max once per 30 seconds)
	if time.Since(e.lastHealthCheck) < 30*time.Second {
		return
	}
	e.lastHealthCheck = time.Now()

	// Test each resolver with a simple query
	testMsg := new(dns.Msg)
	testMsg.SetQuestion(dns.Fqdn("google.com"), dns.TypeA)

	for _, resolver := range e.resolvers {
		testCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := e.client.ExchangeContext(testCtx, testMsg, net.JoinHostPort(resolver, "53"))
		cancel()

		if err == nil {
			e.resolverHealth[resolver] = true
		} else {
			e.resolverHealth[resolver] = false
			e.logger.WithError(err).WithField("resolver", resolver).Debug("Resolver health check failed")
		}
	}
}

// markResolverHealthy marks a resolver as healthy
func (e *Engine) markResolverHealthy(resolver string) {
	e.healthCheckMu.Lock()
	defer e.healthCheckMu.Unlock()
	e.resolverHealth[resolver] = true
}

// markResolverUnhealthy marks a resolver as unhealthy
func (e *Engine) markResolverUnhealthy(resolver string) {
	e.healthCheckMu.Lock()
	defer e.healthCheckMu.Unlock()
	e.resolverHealth[resolver] = false
}

// recordResolverFailure records a failure for a resolver
func (e *Engine) recordResolverFailure(resolver string) {
	e.healthCheckMu.Lock()
	defer e.healthCheckMu.Unlock()
	e.resolverFailures[resolver]++
}

// resetResolverFailures resets failure count for a resolver
func (e *Engine) resetResolverFailures(resolver string) {
	e.healthCheckMu.Lock()
	defer e.healthCheckMu.Unlock()
	e.resolverFailures[resolver] = 0
	delete(e.resolverThrottled, resolver)
}

// isResolverThrottled checks if resolver has too many consecutive failures
func (e *Engine) isResolverThrottled(resolver string) bool {
	e.healthCheckMu.RLock()
	defer e.healthCheckMu.RUnlock()
	
	// Check if already throttled
	if throttledUntil, ok := e.resolverThrottled[resolver]; ok {
		if time.Now().Before(throttledUntil) {
			return true
		}
	}
	
	// Check failure count (threshold: 5 consecutive failures)
	return e.resolverFailures[resolver] >= 5
}

// markResolverThrottled marks a resolver as throttled for a period
func (e *Engine) markResolverThrottled(resolver string) {
	e.healthCheckMu.Lock()
	defer e.healthCheckMu.Unlock()
	// Throttle for 5 minutes
	e.resolverThrottled[resolver] = time.Now().Add(5 * time.Minute)
	e.resolverHealth[resolver] = false
}

// IsResolvable checks if a domain resolves
func (e *Engine) IsResolvable(ctx context.Context, domain string) bool {
	_, err := e.Resolve(ctx, domain)
	return err == nil
}

// queryWithTTL performs a DNS query and returns IPs with TTL (exported for validator)
func (e *Engine) queryWithTTL(ctx context.Context, domain string, qtype uint16) ([]string, uint32, error) {
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), qtype)

	var ips []string
	var ttl uint32

	queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return nil, 0, err
	}

	if r.Rcode != dns.RcodeSuccess {
		return nil, 0, fmt.Errorf("DNS query failed with code %d", r.Rcode)
	}

	// Extract IPs and TTL
	for _, answer := range r.Answer {
		switch qtype {
		case dns.TypeA:
			if a, ok := answer.(*dns.A); ok {
				ips = append(ips, a.A.String())
				if ttl == 0 {
					ttl = a.Hdr.Ttl
				}
			}
		case dns.TypeAAAA:
			if aaaa, ok := answer.(*dns.AAAA); ok {
				ips = append(ips, aaaa.AAAA.String())
				if ttl == 0 {
					ttl = aaaa.Hdr.Ttl
				}
			}
		}
	}

	return ips, ttl, nil
}

// resolveCNAMEChain resolves full CNAME chain recursively (exported for validator)
func (e *Engine) resolveCNAMEChain(ctx context.Context, domain string, maxHops int) ([]string, error) {
	var chain []string
	visited := make(map[string]bool)
	current := domain
	hopCount := 0

	for hopCount < maxHops {
		// Prevent infinite loops
		if visited[current] {
			return chain, fmt.Errorf("CNAME loop detected")
		}
		visited[current] = true

		resolver := e.getNextResolver()
		msg := new(dns.Msg)
		msg.SetQuestion(dns.Fqdn(current), dns.TypeCNAME)

		queryCtx, cancel := context.WithTimeout(ctx, time.Duration(e.config.DNS.Timeout)*time.Second)
		r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
		cancel()

		if err != nil {
			break
		}

		if r.Rcode != dns.RcodeSuccess {
			break
		}

		var cnameTarget string
		for _, answer := range r.Answer {
			if cname, ok := answer.(*dns.CNAME); ok {
				cnameTarget = strings.TrimSuffix(cname.Target, ".")
				chain = append(chain, cnameTarget)
				current = cnameTarget
				hopCount++
				break
			}
		}

		if cnameTarget == "" {
			break // No more CNAME records
		}
	}

	return chain, nil
}

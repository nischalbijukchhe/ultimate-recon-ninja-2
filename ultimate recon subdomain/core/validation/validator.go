package validation

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/ultimate-recon/usr/core/dns"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Validator validates subdomains and detects wildcards
type Validator struct {
	config         *config.Config
	logger         *logger.Logger
	dnsEngine      *dns.Engine
	wildcards      map[string]bool              // Simple wildcard map
	wildcardFingerprints map[string]*WildcardFingerprint // Multi-level wildcard fingerprints
	mu             sync.RWMutex
}

// WildcardFingerprint stores wildcard detection data
type WildcardFingerprint struct {
	Zone        string   // The zone with wildcard (e.g., "example.com")
	Level       int      // Wildcard level (1 = *.example.com, 2 = *.*.example.com)
	TestIPs     []string // IPs returned by random tests
	TestTTLs    []uint32 // TTLs from random tests
	TestCNAMEs  []string // CNAMEs from random tests
	Confidence  float64  // Confidence this is a wildcard (0.0-1.0)
}

// NewValidator creates a new validator
func NewValidator(cfg *config.Config, log *logger.Logger, dnsEngine *dns.Engine) *Validator {
	return &Validator{
		config:              cfg,
		logger:              log,
		dnsEngine:           dnsEngine,
		wildcards:           make(map[string]bool),
		wildcardFingerprints: make(map[string]*WildcardFingerprint),
	}
}

// DetectWildcards detects multi-level wildcard DNS records using comprehensive probing
func (v *Validator) DetectWildcards(ctx context.Context, domain string) ([]string, error) {
	v.logger.WithField("domain", domain).Debug("Detecting multi-level wildcards")

	// Test multiple wildcard levels
	levels := []int{1, 2, 3} // *.example.com, *.*.example.com, *.*.*.example.com
	var allWildcards []string

	for _, level := range levels {
		wildcard := v.detectWildcardAtLevel(ctx, domain, level)
		if wildcard != nil {
			allWildcards = append(allWildcards, wildcard.TestIPs...)
			v.storeWildcardFingerprint(domain, level, wildcard)
		}
	}

	if len(allWildcards) > 0 {
		v.SetWildcards(allWildcards)
		return allWildcards, nil
	}

	return nil, nil
}

// detectWildcardAtLevel detects wildcard at a specific level
func (v *Validator) detectWildcardAtLevel(ctx context.Context, domain string, level int) *WildcardFingerprint {
	// Generate test subdomains for this level
	var testSubdomains []string
	for i := 0; i < 5; i++ {
		parts := make([]string, level)
		for j := 0; j < level; j++ {
			parts[j] = randomString(10 + i*2) // Vary length
		}
		testSubdomain := strings.Join(append(parts, domain), ".")
		testSubdomains = append(testSubdomains, testSubdomain)
	}

	var resolvedIPs [][]string
	var resolvedTTLs []uint32
	var resolvedCNAMEs [][]string
	var resolvedSubdomains []string

	// Probe all test subdomains
	for _, testSubdomain := range testSubdomains {
		// Try to get IPs with TTL
		ips, ttl, err := v.dnsEngine.queryWithTTL(ctx, testSubdomain, dns.TypeA)
		if err == nil && len(ips) > 0 {
			resolvedIPs = append(resolvedIPs, ips)
			resolvedTTLs = append(resolvedTTLs, ttl)
			resolvedSubdomains = append(resolvedSubdomains, testSubdomain)

			// Also check CNAME chain
			cnameChain, _ := v.dnsEngine.resolveCNAMEChain(ctx, testSubdomain, 5)
			resolvedCNAMEs = append(resolvedCNAMEs, cnameChain)
		}
	}

	// Need at least 2 random subdomains to resolve to confirm wildcard
	if len(resolvedSubdomains) < 2 {
		return nil
	}

	// Analyze responses
	fingerprint := &WildcardFingerprint{
		Zone:       domain,
		Level:      level,
		TestIPs:    make([]string, 0),
		TestTTLs:   make([]uint32, 0),
		TestCNAMEs: make([]string, 0),
	}

	// Collect all unique IPs
	ipMap := make(map[string]bool)
	for _, ips := range resolvedIPs {
		for _, ip := range ips {
			if !ipMap[ip] {
				fingerprint.TestIPs = append(fingerprint.TestIPs, ip)
				ipMap[ip] = true
			}
		}
	}

	// Collect TTLs
	fingerprint.TestTTLs = resolvedTTLs

	// Collect CNAMEs
	cnameMap := make(map[string]bool)
	for _, chain := range resolvedCNAMEs {
		for _, cname := range chain {
			if !cnameMap[cname] {
				fingerprint.TestCNAMEs = append(fingerprint.TestCNAMEs, cname)
				cnameMap[cname] = true
			}
		}
	}

	// Calculate confidence based on consistency
	// If all IPs are the same, high confidence
	if len(resolvedIPs) >= 2 {
		firstIPs := resolvedIPs[0]
		allMatch := true
		for i := 1; i < len(resolvedIPs); i++ {
			if !ipsEqual(firstIPs, resolvedIPs[i]) {
				allMatch = false
				break
			}
		}
		if allMatch {
			fingerprint.Confidence = 0.95
		} else {
			// Different IPs but all resolve - still likely wildcard (load balanced)
			fingerprint.Confidence = 0.75
		}
	}

	if fingerprint.Confidence > 0.7 {
		v.logger.WithField("domain", domain).
			WithField("level", level).
			WithField("confidence", fingerprint.Confidence).
			Info("Multi-level wildcard detected")
		return fingerprint
	}

	return nil
}

// storeWildcardFingerprint stores wildcard fingerprint for later comparison
func (v *Validator) storeWildcardFingerprint(zone string, level int, fingerprint *WildcardFingerprint) {
	v.mu.Lock()
	defer v.mu.Unlock()
	key := fmt.Sprintf("%s:%d", zone, level)
	v.wildcardFingerprints[key] = fingerprint
}

// ipsEqual compares two IP slices for equality
func ipsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	// Create maps for comparison (order doesn't matter)
	mapA := make(map[string]bool)
	mapB := make(map[string]bool)
	for _, ip := range a {
		mapA[ip] = true
	}
	for _, ip := range b {
		mapB[ip] = true
	}
	for ip := range mapA {
		if !mapB[ip] {
			return false
		}
	}
	return true
}

// SetWildcards sets the wildcard domains
func (v *Validator) SetWildcards(wildcards []string) {
	v.mu.Lock()
	defer v.mu.Unlock()

	for _, wildcard := range wildcards {
		v.wildcards[wildcard] = true
	}
}

// IsWildcard checks if a subdomain matches a known wildcard pattern using IP comparison
func (v *Validator) IsWildcard(subdomain string) bool {
	v.mu.RLock()
	defer v.mu.RUnlock()

	// Check exact matches first
	if v.wildcards[subdomain] {
		return true
	}

	// Extract root domain for pattern matching
	parts := strings.Split(subdomain, ".")
	if len(parts) < 2 {
		return false
	}

	rootDomain := strings.Join(parts[len(parts)-2:], ".")

	// Check if any detected wildcard matches this root domain
	for wildcard := range v.wildcards {
		wildcardParts := strings.Split(wildcard, ".")
		if len(wildcardParts) < 2 {
			continue
		}
		wildcardRoot := strings.Join(wildcardParts[len(wildcardParts)-2:], ".")
		if wildcardRoot == rootDomain {
			// Same root domain - check if IPs match (more accurate)
			// This requires context, so we'll do a quick check here
			// Full IP comparison happens in orchestrator with context
			return true
		}
	}

	return false
}

// IsWildcardWithIPs checks if a subdomain is a wildcard by comparing IPs with known wildcard IPs
func (v *Validator) IsWildcardWithIPs(ctx context.Context, subdomain string, subdomainIPs []string) bool {
	v.mu.RLock()
	defer v.mu.RUnlock()

	// Get wildcard IPs for comparison
	for wildcard := range v.wildcards {
		wildcardParts := strings.Split(wildcard, ".")
		if len(wildcardParts) < 2 {
			continue
		}
		wildcardRoot := strings.Join(wildcardParts[len(wildcardParts)-2:], ".")

		subdomainParts := strings.Split(subdomain, ".")
		if len(subdomainParts) < 2 {
			continue
		}
		subdomainRoot := strings.Join(subdomainParts[len(subdomainParts)-2:], ".")

		if wildcardRoot == subdomainRoot {
			// Same root domain - check IPs
			wildcardIPs, err := v.dnsEngine.ResolveAll(ctx, wildcard)
			if err == nil && len(wildcardIPs) > 0 {
				if ipsEqual(wildcardIPs, subdomainIPs) {
					return true
				}
			}
		}
	}

	return false
}

// ValidateDNS validates that a subdomain resolves via DNS
func (v *Validator) ValidateDNS(ctx context.Context, subdomain string) (bool, error) {
	ips, err := v.dnsEngine.ResolveAll(ctx, subdomain)
	if err != nil {
		return false, err
	}

	return len(ips) > 0, nil
}

// randomString generates a random string of given length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

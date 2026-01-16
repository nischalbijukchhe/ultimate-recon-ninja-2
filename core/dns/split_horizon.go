package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

// SplitHorizonResult contains results from multiple resolvers
type SplitHorizonResult struct {
	Resolver string
	IPs      []string
	TTL      uint32
	CNAME    string
	Error    error
}

// CheckSplitHorizon checks if a domain returns different answers from different resolvers
func (e *Engine) CheckSplitHorizon(ctx context.Context, domain string) ([]SplitHorizonResult, bool) {
	var results []SplitHorizonResult
	var wg sync.WaitGroup
	resultsChan := make(chan SplitHorizonResult, len(e.resolvers))
	
	// Query all resolvers concurrently
	for _, resolver := range e.resolvers {
		wg.Add(1)
		go func(res string) {
			defer wg.Done()
			result := e.queryResolver(ctx, domain, res)
			resultsChan <- result
		}(resolver)
	}

	wg.Wait()
	close(resultsChan)

	// Collect results
	for result := range resultsChan {
		results = append(results, result)
	}

	// Check for variance
	hasVariance := e.detectVariance(results)
	return results, hasVariance
}

// queryResolver queries a specific resolver
func (e *Engine) queryResolver(ctx context.Context, domain, resolver string) SplitHorizonResult {
	result := SplitHorizonResult{
		Resolver: resolver,
	}

	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeA)

	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		result.Error = err
		return result
	}

	if r.Rcode != dns.RcodeSuccess {
		result.Error = fmt.Errorf("DNS query failed with code %d", r.Rcode)
		return result
	}

	// Extract A records
	for _, answer := range r.Answer {
		if a, ok := answer.(*dns.A); ok {
			result.IPs = append(result.IPs, a.A.String())
			if result.TTL == 0 {
				result.TTL = a.Hdr.Ttl
			}
		}
		if cname, ok := answer.(*dns.CNAME); ok {
			result.CNAME = strings.TrimSuffix(cname.Target, ".")
		}
	}

	return result
}

// detectVariance checks if results vary across resolvers
func (e *Engine) detectVariance(results []SplitHorizonResult) bool {
	if len(results) < 2 {
		return false
	}

	// Get first successful result
	var firstIPs []string
	for _, result := range results {
		if result.Error == nil && len(result.IPs) > 0 {
			firstIPs = result.IPs
			break
		}
	}

	if len(firstIPs) == 0 {
		return false
	}

	// Compare with other results
	for _, result := range results {
		if result.Error != nil || len(result.IPs) == 0 {
			continue
		}

		if !ipsEqual(firstIPs, result.IPs) {
			return true // Variance detected
		}
	}

	return false
}

// ipsEqual compares two IP slices
func ipsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ipMap := make(map[string]bool)
	for _, ip := range a {
		ipMap[ip] = true
	}
	for _, ip := range b {
		if !ipMap[ip] {
			return false
		}
	}
	return true
}

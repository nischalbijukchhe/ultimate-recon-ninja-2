package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// NegativeCacheInfo contains information about negative caching
type NegativeCacheInfo struct {
	HasSOA        bool
	SOAMinTTL     uint32
	IsSinkholed   bool
	IsDNSFirewall bool
	RetryAfter    time.Duration
}

// CheckNegativeCache checks for SOA-based negative caching and DNS firewalls
func (e *Engine) CheckNegativeCache(ctx context.Context, domain string) (*NegativeCacheInfo, error) {
	info := &NegativeCacheInfo{}

	// Query for NXDOMAIN and check authority section for SOA
	resolver := e.getNextResolver()
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeA)

	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	cancel()

	if err != nil {
		return nil, err
	}

	// Check for NXDOMAIN
	if r.Rcode == dns.RcodeNameError {
		// Check authority section for SOA
		for _, ns := range r.Ns {
			if soa, ok := ns.(*dns.SOA); ok {
				info.HasSOA = true
				info.SOAMinTTL = soa.Minttl
				info.RetryAfter = time.Duration(soa.Minttl) * time.Second
			}
		}

		// Check for DNS firewall patterns (some firewalls return specific IPs)
		// This is heuristic-based
		if len(r.Answer) > 0 {
			for _, answer := range r.Answer {
				if a, ok := answer.(*dns.A); ok {
					ip := a.A.String()
					// Common sinkhole IPs (heuristic)
					if ip == "127.0.0.1" || ip == "0.0.0.0" || strings.HasPrefix(ip, "10.") {
						info.IsSinkholed = true
					}
				}
			}
		}

		// Check for DNS firewall (returns SERVFAIL or REFUSED for blocked domains)
		if r.Rcode == dns.RcodeServerFailure || r.Rcode == dns.RcodeRefused {
			info.IsDNSFirewall = true
		}
	}

	return info, nil
}

// RetryWithDifferentResolver retries NXDOMAIN with different resolver and query type
func (e *Engine) RetryWithDifferentResolver(ctx context.Context, domain string, originalError error) ([]string, error) {
	// Try different query types
	queryTypes := []uint16{dns.TypeA, dns.TypeAAAA, dns.TypeCNAME}

	for _, qtype := range queryTypes {
		// Try each resolver
		for _, resolver := range e.resolvers {
			msg := new(dns.Msg)
			msg.SetQuestion(dns.Fqdn(domain), qtype)

			queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
			cancel()

			if err != nil {
				continue
			}

			if r.Rcode == dns.RcodeSuccess {
				// Extract IPs
				var ips []string
				for _, answer := range r.Answer {
					if a, ok := answer.(*dns.A); ok {
						ips = append(ips, a.A.String())
					}
					if aaaa, ok := answer.(*dns.AAAA); ok {
						ips = append(ips, aaaa.AAAA.String())
					}
				}
				if len(ips) > 0 {
					return ips, nil
				}
			}
		}
	}

	return nil, originalError
}

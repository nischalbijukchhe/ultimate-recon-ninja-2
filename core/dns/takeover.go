package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// TakeoverRisk represents subdomain takeover risk assessment
type TakeoverRisk struct {
	Risk      float64 // 0.0-1.0
	Reason    string
	Candidate string // Potential takeover target
}

// AssessTakeoverRisk assesses takeover risk for a subdomain based on CNAME chain
func (e *Engine) AssessTakeoverRisk(ctx context.Context, domain string) (*TakeoverRisk, error) {
	// Resolve CNAME chain
	cnameChain, err := e.resolveCNAMEChain(ctx, domain, 10)
	if err != nil {
		return nil, err
	}

	if len(cnameChain) == 0 {
		return &TakeoverRisk{Risk: 0.0, Reason: "No CNAME chain"}, nil
	}

	// Check final CNAME target
	finalTarget := cnameChain[len(cnameChain)-1]
	finalTarget = strings.ToLower(finalTarget)

	// Known SaaS providers with potential takeover risk
	riskyProviders := map[string]float64{
		"github.io":           0.9,
		"github-pages":        0.9,
		"herokuapp.com":       0.8,
		"heroku":              0.8,
		"azurewebsites.net":   0.7,
		"azure":               0.7,
		"cloudfront.net":      0.6,
		"amazonaws.com":       0.6,
		"s3.amazonaws.com":    0.8,
		"fastly.com":          0.5,
		"fastly":              0.5,
		"readthedocs.io":      0.7,
		"readthedocs":         0.7,
		"tumblr.com":          0.6,
		"wordpress.com":      0.6,
		"shopify.com":         0.5,
		"shopify":             0.5,
		"unbounce.com":        0.7,
		"pantheonsite.io":     0.6,
		"pantheon":            0.6,
		"bitbucket.io":       0.7,
		"bitbucket":           0.7,
		"surge.sh":            0.8,
		"surge":               0.8,
		"firebase":            0.6,
		"firebaseapp.com":     0.6,
		"ghost.io":            0.6,
		"ghost":               0.6,
	}

	// Check if target matches risky providers
	for provider, risk := range riskyProviders {
		if strings.Contains(finalTarget, provider) {
			// Additional check: verify if the target actually resolves
			// If it doesn't resolve, it's a dangling CNAME (high risk)
			targetResolves := e.isTargetResolvable(ctx, finalTarget)
			if !targetResolves {
				return &TakeoverRisk{
					Risk:      risk + 0.2, // Increase risk for dangling
					Reason:     fmt.Sprintf("Dangling CNAME to %s", provider),
					Candidate:  finalTarget,
				}, nil
			}

			return &TakeoverRisk{
				Risk:      risk,
				Reason:    fmt.Sprintf("CNAME points to %s", provider),
				Candidate: finalTarget,
			}, nil
		}
	}

	// Check for generic cloud patterns
	if strings.Contains(finalTarget, ".s3.") || strings.Contains(finalTarget, "s3-website") {
		// Check if bucket exists
		targetResolves := e.isTargetResolvable(ctx, finalTarget)
		if !targetResolves {
			return &TakeoverRisk{
				Risk:      0.8,
				Reason:    "Potential dangling S3 bucket",
				Candidate: finalTarget,
			}, nil
		}
	}

	return &TakeoverRisk{Risk: 0.0, Reason: "No known takeover risk"}, nil
}

// isTargetResolvable checks if a target domain resolves
func (e *Engine) isTargetResolvable(ctx context.Context, target string) bool {
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(target), dns.TypeA)

	resolver := e.getNextResolver()
	queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	r, err := e.client.ExchangeContext(queryCtx, msg, net.JoinHostPort(resolver, "53"))
	if err != nil {
		return false
	}

	return r.Rcode == dns.RcodeSuccess && len(r.Answer) > 0
}

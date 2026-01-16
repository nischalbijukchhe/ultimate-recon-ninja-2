package passivedns

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ultimate-recon/usr/core/orchestrator"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/modules/base"
)

// PassiveDNS is a passive DNS enumeration source using crt.sh
type PassiveDNS struct {
	*base.BaseSource
	config *config.Config
	logger *logger.Logger
	client *http.Client
}

// New creates a new PassiveDNS source
func New(cfg *config.Config, log *logger.Logger) *PassiveDNS {
	return &PassiveDNS{
		BaseSource: base.NewBaseSource("passivedns", true, false),
		config:     cfg,
		logger:     log,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Enumerate discovers subdomains from Certificate Transparency logs
func (p *PassiveDNS) Enumerate(ctx context.Context, domain string, results chan<- *types.Subdomain) error {
	p.logger.WithField("domain", domain).Debug("Starting passive DNS enumeration")

	// Query crt.sh
	subdomains, err := p.queryCrtSh(ctx, domain)
	if err != nil {
		return fmt.Errorf("crt.sh query failed: %w", err)
	}

	rootDomain := base.ExtractRootDomain(domain)

	// Send results
	for _, subdomain := range subdomains {
		// Normalize subdomain
		subdomain = strings.ToLower(strings.TrimSpace(subdomain))
		subdomain = strings.TrimSuffix(subdomain, ".")
		
		// Filter invalid subdomains
		if subdomain == "" || subdomain == domain {
			continue
		}
		
		// Validate subdomain format
		if !isValidSubdomain(subdomain) {
			continue
		}

		// Only send if it's actually a subdomain of the target domain
		if strings.HasSuffix(subdomain, "."+domain) || subdomain == domain {
			if !base.SendResult(ctx, results, subdomain, rootDomain, p.Name()) {
				return ctx.Err()
			}
		}
	}

	return nil
}

// queryCrtSh queries crt.sh for subdomains
func (p *PassiveDNS) queryCrtSh(ctx context.Context, domain string) ([]string, error) {
	url := fmt.Sprintf("https://crt.sh/?q=%%25.%s&output=json", domain)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "USR/1.0")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	subdomains, err := parseCrtShJSON(body, domain)
	if err != nil {
		// Fallback to simple extraction
		p.logger.WithError(err).Debug("JSON parsing failed, using fallback")
		subdomains = extractSubdomainsFromCrtSh(string(body), domain)
	}

	return subdomains, nil
}

// crtShEntry represents a crt.sh API response entry
type crtShEntry struct {
	NameValue string `json:"name_value"`
}

// parseCrtShJSON parses crt.sh JSON response
func parseCrtShJSON(body []byte, domain string) ([]string, error) {
	var entries []crtShEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, err
	}

	var subdomains []string
	seen := make(map[string]bool)

	for _, entry := range entries {
		// name_value can contain multiple domains separated by newlines
		names := strings.Split(entry.NameValue, "\n")
		for _, name := range names {
			name = strings.ToLower(strings.TrimSpace(name))
			if name == "" {
				continue
			}

			// Remove wildcard prefix if present
			if strings.HasPrefix(name, "*.") {
				name = name[2:]
			}

			// Check if it's a subdomain of our target
			if name == domain || strings.HasSuffix(name, "."+domain) {
				if !seen[name] {
					seen[name] = true
					subdomains = append(subdomains, name)
				}
			}
		}
	}

	return subdomains, nil
}

// extractSubdomainsFromCrtSh extracts subdomains from crt.sh response (fallback)
func extractSubdomainsFromCrtSh(body, domain string) []string {
	var subdomains []string
	seen := make(map[string]bool)

	// Simple extraction - look for domain patterns
	lines := strings.Split(body, "\n")
	for _, line := range lines {
		// Look for JSON objects with "name_value" containing the domain
		if strings.Contains(line, `"name_value"`) && strings.Contains(line, domain) {
			// Extract the value
			parts := strings.Split(line, `"name_value"`)
			if len(parts) > 1 {
				valuePart := parts[1]
				// Find the value between quotes
				start := strings.Index(valuePart, `"`)
				if start != -1 {
					valuePart = valuePart[start+1:]
					end := strings.Index(valuePart, `"`)
					if end != -1 {
						subdomain := strings.ToLower(strings.TrimSpace(valuePart[:end]))
						// Handle multiple domains separated by newlines
						for _, sd := range strings.Split(subdomain, "\n") {
							sd = strings.TrimSpace(sd)
							if sd != "" && !seen[sd] {
								seen[sd] = true
								subdomains = append(subdomains, sd)
							}
						}
					}
				}
			}
		}
	}

	return subdomains
}

// isValidSubdomain validates subdomain format
func isValidSubdomain(subdomain string) bool {
	if len(subdomain) == 0 || len(subdomain) > 253 { // Max DNS label length
		return false
	}
	
	parts := strings.Split(subdomain, ".")
	for _, part := range parts {
		if len(part) == 0 || len(part) > 63 { // Max label length
			return false
		}
		// Check for invalid characters
		for _, char := range part {
			if !((char >= 'a' && char <= 'z') ||
				(char >= '0' && char <= '9') ||
				char == '-') {
				return false
			}
		}
		// Can't start or end with hyphen
		if part[0] == '-' || part[len(part)-1] == '-' {
			return false
		}
	}
	
	return true
}

// Ensure PassiveDNS implements orchestrator.Source
var _ orchestrator.Source = (*PassiveDNS)(nil)

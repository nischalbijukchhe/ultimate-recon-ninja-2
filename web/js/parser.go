package js

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Parser extracts subdomains and endpoints from JavaScript files
type Parser struct {
	config     *config.Config
	logger     *logger.Logger
	client     *http.Client
	domain     string
	rootDomain string
	tokenizer   *Tokenizer
	noiseFilter *NoiseFilter
}

// NewParser creates a new JavaScript parser
func NewParser(cfg *config.Config, log *logger.Logger) *Parser {
	noiseFilter := NewNoiseFilter("")
	tokenizer := NewTokenizer(noiseFilter)
	
	return &Parser{
		config:     cfg,
		logger:     log,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		tokenizer:   tokenizer,
		noiseFilter: noiseFilter,
	}
}

// ParseResult contains parsing results
type ParseResult struct {
	URL           string
	Subdomains    []string
	Endpoints     []string
	APIKeys       []string
	Secrets       []string
	CloudAssets   []string
	WebSockets    []string
	ConfigVars    map[string]string
	SourceType    string // "inline", "external", "sourcemap"
}

// Parse parses a JavaScript file URL
func (p *Parser) Parse(ctx context.Context, url string) (*ParseResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "USR/1.0")
	req.Header.Set("Accept", "*/*")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Limit body size (10MB max for JS files)
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		return nil, err
	}

	return p.parseContent(string(body), url)
}

// ParseContent parses JavaScript content directly (exported for inline JS)
func (p *Parser) ParseContent(content, url string) (*ParseResult, error) {
	return p.parseContent(content, url)
}

// parseContent parses JavaScript content using tokenizer
func (p *Parser) parseContent(content, url string) (*ParseResult, error) {
	result := &ParseResult{
		URL:         url,
		Subdomains:  make([]string, 0),
		Endpoints:   make([]string, 0),
		APIKeys:     make([]string, 0),
		Secrets:     make([]string, 0),
		CloudAssets: make([]string, 0),
		WebSockets:  make([]string, 0),
		ConfigVars:  make(map[string]string),
		SourceType:  "external",
	}

	// Use tokenizer for intelligent extraction
	if p.tokenizer != nil {
		tokenResult := p.tokenizer.Tokenize(content, url, p.rootDomain)
		
		// Extract domains from URLs
		for _, u := range tokenResult.URLs {
			domain := p.extractDomainFromURL(u)
			if domain != "" {
				result.Subdomains = append(result.Subdomains, domain)
			}
		}
		
		result.Subdomains = append(result.Subdomains, tokenResult.Domains...)
		result.Endpoints = tokenResult.Endpoints
		result.WebSockets = tokenResult.WebSockets
		result.ConfigVars = tokenResult.ConfigVars
		result.APIKeys = tokenResult.APIKeys
		result.Secrets = tokenResult.Secrets
	} else {
		// Fallback to regex-based extraction
		result.Subdomains = p.extractSubdomains(content)
		result.Endpoints = p.extractEndpoints(content)
		result.APIKeys = p.extractAPIKeys(content)
		result.Secrets = p.extractSecrets(content)
	}

	// Extract cloud assets (enhanced)
	result.CloudAssets = p.extractCloudAssets(content)

	return result, nil
}

// extractDomainFromURL extracts domain from URL
func (p *Parser) extractDomainFromURL(urlStr string) string {
	// Remove protocol
	if idx := strings.Index(urlStr, "://"); idx != -1 {
		urlStr = urlStr[idx+3:]
	}
	
	// Remove path
	if idx := strings.Index(urlStr, "/"); idx != -1 {
		urlStr = urlStr[:idx]
	}
	
	// Remove port
	if idx := strings.Index(urlStr, ":"); idx != -1 {
		urlStr = urlStr[:idx]
	}
	
	return urlStr
}

// extractSubdomains extracts subdomains from JavaScript
func (p *Parser) extractSubdomains(content string) []string {
	var subdomains []string
	seen := make(map[string]bool)

	// Pattern: subdomain.domain.com
	pattern := regexp.MustCompile(`([a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]*\.)+[a-zA-Z]{2,}`)
	matches := pattern.FindAllString(content, -1)

	for _, match := range matches {
		// Filter to only include subdomains of root domain
		if p.rootDomain != "" && strings.HasSuffix(match, "."+p.rootDomain) {
			if !seen[match] {
				seen[match] = true
				subdomains = append(subdomains, match)
			}
		} else if p.rootDomain == "" {
			// If no root domain set, include all domains
			if !seen[match] {
				seen[match] = true
				subdomains = append(subdomains, match)
			}
		}
	}

	return subdomains
}

// extractEndpoints extracts API endpoints from JavaScript
func (p *Parser) extractEndpoints(content string) []string {
	var endpoints []string
	seen := make(map[string]bool)

	// Pattern: /api/v1/endpoint or /api/endpoint
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`["'](/api/[^"']+)["']`),
		regexp.MustCompile(`["'](/v\d+/[^"']+)["']`),
		regexp.MustCompile(`["'](/[a-z]+/[^"']+)["']`),
		regexp.MustCompile(`fetch\(["']([^"']+)["']`),
		regexp.MustCompile(`axios\.(get|post|put|delete)\(["']([^"']+)["']`),
		regexp.MustCompile(`\.ajax\([^,]*["']([^"']+)["']`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			endpoint := match[1]
			if strings.HasPrefix(endpoint, "/") || strings.HasPrefix(endpoint, "http") {
				if !seen[endpoint] {
					seen[endpoint] = true
					endpoints = append(endpoints, endpoint)
				}
			}
		}
	}

	return endpoints
}

// extractAPIKeys extracts potential API keys
func (p *Parser) extractAPIKeys(content string) []string {
	var keys []string
	seen := make(map[string]bool)

	// Common API key patterns
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`["']?api[_-]?key["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
		regexp.MustCompile(`["']?apikey["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
		regexp.MustCompile(`["']?access[_-]?token["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
		regexp.MustCompile(`["']?secret[_-]?key["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			key := match[1]
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}

	return keys
}

// extractSecrets extracts potential secrets
func (p *Parser) extractSecrets(content string) []string {
	var secrets []string
	seen := make(map[string]bool)

	// Secret patterns
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`["']?password["']?\s*[:=]\s*["']([^"']{8,})["']`),
		regexp.MustCompile(`["']?secret["']?\s*[:=]\s*["']([A-Za-z0-9_-]{16,})["']`),
		regexp.MustCompile(`["']?token["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			secret := match[1]
			if !seen[secret] {
				seen[secret] = true
				secrets = append(secrets, secret)
			}
		}
	}

	return secrets
}

// extractCloudAssets extracts cloud asset references (enhanced)
func (p *Parser) extractCloudAssets(content string) []string {
	var assets []string
	seen := make(map[string]bool)

	// Enhanced S3 patterns
	s3Patterns := []*regexp.Regexp{
		// bucket.s3.amazonaws.com
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.s3\.amazonaws\.com`),
		// bucket.s3-region.amazonaws.com
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.s3-([a-z0-9-]+)\.amazonaws\.com`),
		// bucket.s3.region.amazonaws.com
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.s3\.([a-z0-9-]+)\.amazonaws\.com`),
		// s3://bucket
		regexp.MustCompile(`s3://([a-z0-9][a-z0-9-]*[a-z0-9]*)`),
	}

	for _, pattern := range s3Patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				bucket := match[1]
				key := "s3:" + bucket
				if !seen[key] {
					seen[key] = true
					assets = append(assets, fmt.Sprintf("s3://%s", bucket))
				}
			}
		}
	}

	// CloudFront
	cloudfrontPattern := regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.cloudfront\.net`)
	matches := cloudfrontPattern.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 {
			distID := match[1]
			key := "cloudfront:" + distID
			if !seen[key] {
				seen[key] = true
				assets = append(assets, fmt.Sprintf("cloudfront://%s", distID))
			}
		}
	}

	// Enhanced GCS patterns
	gcsPatterns := []*regexp.Regexp{
		// bucket.storage.googleapis.com
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.storage\.googleapis\.com`),
		// gs://bucket
		regexp.MustCompile(`gs://([a-z0-9][a-z0-9-]*[a-z0-9]*)`),
	}

	for _, pattern := range gcsPatterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				bucket := match[1]
				key := "gcs:" + bucket
				if !seen[key] {
					seen[key] = true
					assets = append(assets, fmt.Sprintf("gs://%s", bucket))
				}
			}
		}
	}

	// GCP App Engine
	appspotPattern := regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.appspot\.com`)
	matches = appspotPattern.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 {
			project := match[1]
			key := "appspot:" + project
			if !seen[key] {
				seen[key] = true
				assets = append(assets, fmt.Sprintf("appspot://%s", project))
			}
		}
	}

	// Enhanced Azure patterns
	azurePatterns := []*regexp.Regexp{
		// account.blob.core.windows.net
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.blob\.core\.windows\.net`),
		// account.azurewebsites.net
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.azurewebsites\.net`),
	}

	for _, pattern := range azurePatterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				account := match[1]
				key := "azure:" + account
				if !seen[key] {
					seen[key] = true
					assets = append(assets, fmt.Sprintf("azure://%s", account))
				}
			}
		}
	}

	// Enhanced Firebase patterns
	firebasePatterns := []*regexp.Regexp{
		// project.firebaseio.com
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.firebaseio\.com`),
		// project.firebaseapp.com
		regexp.MustCompile(`([a-z0-9][a-z0-9-]*[a-z0-9]*)\.firebaseapp\.com`),
	}

	for _, pattern := range firebasePatterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				project := match[1]
				key := "firebase:" + project
				if !seen[key] {
					seen[key] = true
					assets = append(assets, fmt.Sprintf("firebase://%s", project))
				}
			}
		}
	}

	// API subdomain patterns (api.*, dev-api.*, staging-api.*)
	if p.rootDomain != "" {
		apiPattern := regexp.MustCompile(`(api|dev-api|staging-api|internal-api|private-api)\.([a-z0-9][a-z0-9-]*[a-z0-9]*\.)?` + regexp.QuoteMeta(p.rootDomain))
		matches := apiPattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 0 {
				apiDomain := match[0]
				key := "api:" + apiDomain
				if !seen[key] {
					seen[key] = true
					assets = append(assets, apiDomain)
				}
			}
		}
	}

	return assets
}

// SetDomain sets the root domain for filtering
func (p *Parser) SetDomain(rootDomain string) {
	p.rootDomain = rootDomain
	if p.noiseFilter != nil {
		p.noiseFilter.rootDomain = rootDomain
	}
	if p.tokenizer != nil && p.tokenizer.noiseFilter != nil {
		p.tokenizer.noiseFilter.rootDomain = rootDomain
	}
}

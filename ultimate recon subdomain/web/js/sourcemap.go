package js

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// SourceMapParser parses source maps
type SourceMapParser struct {
	config    *config.Config
	logger    *logger.Logger
	client    *http.Client
	rootDomain string
}

// NewSourceMapParser creates a new source map parser
func NewSourceMapParser(cfg *config.Config, log *logger.Logger) *SourceMapParser {
	return &SourceMapParser{
		config: cfg,
		logger: log,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// SourceMap represents a parsed source map
type SourceMap struct {
	Version        int               `json:"version"`
	Sources        []string          `json:"sources"`
	SourcesContent []string          `json:"sourcesContent,omitempty"`
	Names          []string          `json:"names,omitempty"`
	Mappings      string            `json:"mappings,omitempty"`
	File           string            `json:"file,omitempty"`
	SourceRoot    string            `json:"sourceRoot,omitempty"`
}

// SourceMapResult contains extracted intelligence from source map
type SourceMapResult struct {
	URL           string
	OriginalPaths []string
	Domains       []string
	Comments      []string
}

// ParseSourceMap parses a source map URL
func (s *SourceMapParser) ParseSourceMap(ctx context.Context, mapURL string) (*SourceMapResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", mapURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "USR/1.0")
	req.Header.Set("Accept", "*/*")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Limit source map size (5MB max)
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5*1024*1024))
	if err != nil {
		return nil, err
	}

	// Parse JSON source map
	var sourceMap SourceMap
	if err := json.Unmarshal(body, &sourceMap); err != nil {
		return nil, fmt.Errorf("failed to parse source map JSON: %w", err)
	}

	result := &SourceMapResult{
		URL:           mapURL,
		OriginalPaths: make([]string, 0),
		Domains:       make([]string, 0),
		Comments:      make([]string, 0),
	}

	// Extract original source paths
	seen := make(map[string]bool)
	for _, source := range sourceMap.Sources {
		if source != "" && !seen[source] {
			seen[source] = true
			result.OriginalPaths = append(result.OriginalPaths, source)
			
			// Extract domains from paths
			domain := s.extractDomainFromPath(source)
			if domain != "" {
				result.Domains = append(result.Domains, domain)
			}
		}
	}

	// Extract domains from sourceRoot
	if sourceMap.SourceRoot != "" {
		domain := s.extractDomainFromPath(sourceMap.SourceRoot)
		if domain != "" {
			result.Domains = append(result.Domains, domain)
		}
	}

	// Extract from sourcesContent (original source code)
	for _, content := range sourceMap.SourcesContent {
		if content != "" {
			// Extract domains from source content
			domains := s.extractDomainsFromContent(content)
			result.Domains = append(result.Domains, domains...)
		}
	}

	return result, nil
}

// extractDomainFromPath extracts domain from a file path/URL
func (s *SourceMapParser) extractDomainFromPath(path string) string {
	// Check if it's a URL
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		// Extract domain from URL
		if idx := strings.Index(path, "://"); idx != -1 {
			remainder := path[idx+3:]
			if idx := strings.Index(remainder, "/"); idx != -1 {
				domain := remainder[:idx]
				// Remove port
				if idx := strings.Index(domain, ":"); idx != -1 {
					domain = domain[:idx]
				}
				return domain
			}
		}
	}

	return ""
}

// extractDomainsFromContent extracts domains from source content
func (s *SourceMapParser) extractDomainsFromContent(content string) []string {
	var domains []string
	seen := make(map[string]bool)

	// Pattern: domain.com
	pattern := regexp.MustCompile(`([a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]*\.)+[a-zA-Z]{2,}`)
	matches := pattern.FindAllString(content, -1)

	for _, match := range matches {
		domain := strings.ToLower(strings.TrimRight(match, ".,;:!?)"))
		
		// Filter by root domain if specified
		if s.rootDomain != "" {
			if !strings.HasSuffix(domain, "."+s.rootDomain) && domain != s.rootDomain {
				continue
			}
		}

		if !seen[domain] {
			seen[domain] = true
			domains = append(domains, domain)
		}
	}

	return domains
}

// SetRootDomain sets the root domain for filtering
func (s *SourceMapParser) SetRootDomain(rootDomain string) {
	s.rootDomain = rootDomain
}

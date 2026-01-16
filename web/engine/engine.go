package engine

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/web/cloud"
	"github.com/ultimate-recon/usr/web/http"
	"github.com/ultimate-recon/usr/web/js"
	"github.com/ultimate-recon/usr/web/page"
)

// Engine coordinates all web intelligence features
type Engine struct {
	config         *config.Config
	logger         *logger.Logger
	prober         *http.Prober
	parser         *js.Parser
	extractor      *cloud.Extractor
	enumerator     *page.Enumerator
	sourceMapParser *js.SourceMapParser
	discoveredJS   map[string]bool // Track discovered JS files
	jsMu           sync.RWMutex
}

// NewEngine creates a new web intelligence engine
func NewEngine(cfg *config.Config, log *logger.Logger) *Engine {
	prober := http.NewProber(cfg, log)
	parser := js.NewParser(cfg, log)
	extractor := cloud.NewExtractor(cfg, log)
	enumerator := page.NewEnumerator(cfg, log)
	sourceMapParser := js.NewSourceMapParser(cfg, log)

	return &Engine{
		config:          cfg,
		logger:          log,
		prober:          prober,
		parser:          parser,
		extractor:       extractor,
		enumerator:      enumerator,
		sourceMapParser: sourceMapParser,
		discoveredJS:    make(map[string]bool),
	}
}

// ProbeSubdomain probes a subdomain via HTTP/HTTPS and extracts JS intelligence
func (e *Engine) ProbeSubdomain(ctx context.Context, subdomain *types.Subdomain) error {
	result, err := e.prober.Probe(ctx, subdomain.Domain)
	if err != nil {
		return err
	}

	// Update subdomain with HTTP metadata
	subdomain.HTTPStatus = result.StatusCode
	subdomain.HTTPTitle = result.Title

	if subdomain.Metadata == nil {
		subdomain.Metadata = make(map[string]interface{})
	}

	subdomain.Metadata["content_type"] = result.ContentType
	subdomain.Metadata["technologies"] = result.Technologies
	subdomain.Metadata["headers"] = result.Headers
	subdomain.Metadata["body_preview"] = result.BodyPreview

	// If HTML content, enumerate pages and extract JS
	if strings.Contains(result.ContentType, "text/html") && result.StatusCode == 200 {
		// Enumerate common entry points
		pageResults, err := e.enumerator.EnumeratePages(ctx, subdomain.Domain)
		if err == nil {
			// Extract JS from all pages
			var allJSSubdomains []string
			var allJSEndpoints []string
			var allCloudAssets []string
			seenSubdomains := make(map[string]bool)
			seenEndpoints := make(map[string]bool)

			for _, pageResult := range pageResults {
				// Parse external JS files
				for _, jsURL := range pageResult.JSURLs {
					jsResult, err := e.parseJSFile(ctx, jsURL)
					if err == nil && jsResult != nil {
						// Collect subdomains
						for _, sub := range jsResult.Subdomains {
							if !seenSubdomains[sub] {
								seenSubdomains[sub] = true
								allJSSubdomains = append(allJSSubdomains, sub)
							}
						}
						// Collect endpoints
						for _, endpoint := range jsResult.Endpoints {
							if !seenEndpoints[endpoint] {
								seenEndpoints[endpoint] = true
								allJSEndpoints = append(allJSEndpoints, endpoint)
							}
						}
						// Collect cloud assets
						allCloudAssets = append(allCloudAssets, jsResult.CloudAssets...)
					}
				}

				// Parse inline JS
				for _, inlineJS := range pageResult.InlineJS {
					jsResult, err := e.parser.ParseContent(inlineJS, pageResult.URL)
					if err == nil && jsResult != nil {
						jsResult.SourceType = "inline"
						// Collect subdomains
						for _, sub := range jsResult.Subdomains {
							if !seenSubdomains[sub] {
								seenSubdomains[sub] = true
								allJSSubdomains = append(allJSSubdomains, sub)
							}
						}
						// Collect endpoints
						for _, endpoint := range jsResult.Endpoints {
							if !seenEndpoints[endpoint] {
								seenEndpoints[endpoint] = true
								allJSEndpoints = append(allJSEndpoints, endpoint)
							}
						}
						// Collect cloud assets
						allCloudAssets = append(allCloudAssets, jsResult.CloudAssets...)
					}
				}

				// Parse source maps
				for _, mapURL := range pageResult.SourceMapURLs {
					mapResult, err := e.sourceMapParser.ParseSourceMap(ctx, mapURL)
					if err == nil && mapResult != nil {
						// Collect domains from source maps
						for _, domain := range mapResult.Domains {
							if !seenSubdomains[domain] {
								seenSubdomains[domain] = true
								allJSSubdomains = append(allJSSubdomains, domain)
							}
						}
					}
				}
			}

			// Store extracted intelligence in metadata
			if len(allJSSubdomains) > 0 {
				subdomain.Metadata["js_subdomains"] = allJSSubdomains
			}
			if len(allJSEndpoints) > 0 {
				subdomain.Metadata["js_endpoints"] = allJSEndpoints
			}
			if len(allCloudAssets) > 0 {
				subdomain.Metadata["js_cloud_assets"] = allCloudAssets
			}
		}
	}

	return nil
}

// parseJSFile parses a JavaScript file (with deduplication)
func (e *Engine) parseJSFile(ctx context.Context, jsURL string) (*js.ParseResult, error) {
	// Check if already parsed
	e.jsMu.RLock()
	if e.discoveredJS[jsURL] {
		e.jsMu.RUnlock()
		return nil, fmt.Errorf("already parsed")
	}
	e.jsMu.RUnlock()

	// Mark as discovered
	e.jsMu.Lock()
	e.discoveredJS[jsURL] = true
	e.jsMu.Unlock()

	// Parse JS file
	return e.parser.Parse(ctx, jsURL)
}

// ProbeSubdomains probes multiple subdomains concurrently
func (e *Engine) ProbeSubdomains(ctx context.Context, subdomains []*types.Subdomain) {
	maxConcurrent := e.config.Threads.HTTPWorkers
	if maxConcurrent == 0 {
		maxConcurrent = 10 // Default
	}

	e.prober.ProbeBatch(ctx, subdomains, maxConcurrent)
}

// ParseJavaScript parses JavaScript files for subdomains and endpoints
func (e *Engine) ParseJavaScript(ctx context.Context, subdomain *types.Subdomain) ([]string, []string, error) {
	// Find JavaScript files from HTTP response
	if subdomain.Metadata == nil {
		return nil, nil, fmt.Errorf("no metadata available")
	}

	bodyPreview, ok := subdomain.Metadata["body_preview"].(string)
	if !ok {
		return nil, nil, fmt.Errorf("no body preview available")
	}

	// Extract JS file URLs
	jsURLs := e.extractJSFileURLs(bodyPreview, subdomain.Domain)
	if len(jsURLs) == 0 {
		return nil, nil, fmt.Errorf("no JavaScript files found")
	}

	var allSubdomains []string
	var allEndpoints []string
	seenSubdomains := make(map[string]bool)
	seenEndpoints := make(map[string]bool)

	// Parse each JS file
	for _, jsURL := range jsURLs {
		result, err := e.parser.Parse(ctx, jsURL)
		if err != nil {
			e.logger.WithError(err).WithField("url", jsURL).Debug("Failed to parse JavaScript")
			continue
		}

		// Collect subdomains
		for _, sub := range result.Subdomains {
			if !seenSubdomains[sub] {
				seenSubdomains[sub] = true
				allSubdomains = append(allSubdomains, sub)
			}
		}

		// Collect endpoints
		for _, endpoint := range result.Endpoints {
			if !seenEndpoints[endpoint] {
				seenEndpoints[endpoint] = true
				allEndpoints = append(allEndpoints, endpoint)
			}
		}
	}

	return allSubdomains, allEndpoints, nil
}

// extractJSFileURLs extracts JavaScript file URLs from HTML
func (e *Engine) extractJSFileURLs(html, baseDomain string) []string {
	var urls []string
	seen := make(map[string]bool)

	// Pattern: <script src="..."></script>
	pattern := regexp.MustCompile(`<script[^>]+src=["']([^"']+\.js[^"']*)["']`)
	matches := pattern.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		if len(match) > 1 {
			url := match[1]
			
			// Convert relative URLs to absolute
			if strings.HasPrefix(url, "//") {
				url = "https:" + url
			} else if strings.HasPrefix(url, "/") {
				url = fmt.Sprintf("https://%s%s", baseDomain, url)
			} else if !strings.HasPrefix(url, "http") {
				url = fmt.Sprintf("https://%s/%s", baseDomain, url)
			}

			if !seen[url] {
				seen[url] = true
				urls = append(urls, url)
			}
		}
	}

	return urls
}

// ExtractCloudAssets extracts cloud assets from subdomains
func (e *Engine) ExtractCloudAssets(ctx context.Context, subdomains []*types.Subdomain) []*cloud.CloudAsset {
	var allAssets []*cloud.CloudAsset
	seen := make(map[string]bool)

	for _, subdomain := range subdomains {
		assets := e.extractor.ExtractFromSubdomain(ctx, subdomain)
		for _, asset := range assets {
			key := fmt.Sprintf("%s:%s", asset.Type, asset.Name)
			if !seen[key] {
				seen[key] = true
				allAssets = append(allAssets, asset)
			}
		}
	}

	return allAssets
}

// SetRootDomain sets the root domain for filtering
func (e *Engine) SetRootDomain(rootDomain string) {
	e.parser.SetDomain(rootDomain)
	e.extractor.SetRootDomain(rootDomain)
	if e.sourceMapParser != nil {
		e.sourceMapParser.SetRootDomain(rootDomain)
	}
}

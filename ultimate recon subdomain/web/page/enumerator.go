package page

package page

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Enumerator enumerates pages and extracts JavaScript files
type Enumerator struct {
	config    *config.Config
	logger    *logger.Logger
	client    *http.Client
	robotsTxt map[string]bool // Cached robots.txt disallowed paths
}

// NewEnumerator creates a new page enumerator
func NewEnumerator(cfg *config.Config, log *logger.Logger) *Enumerator {
	transport := &http.Transport{
		MaxIdleConns:        50,
		MaxIdleConnsPerHost: 5,
		IdleConnTimeout:     90 * time.Second,
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 { // Limit redirects
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	return &Enumerator{
		config:    cfg,
		logger:    log,
		client:    client,
		robotsTxt: make(map[string]bool),
	}
}

// PageResult contains enumeration results
type PageResult struct {
	URL           string
	StatusCode    int
	Content       string
	JSURLs        []string
	InlineJS      []string
	SourceMapURLs []string
}

// EnumeratePages enumerates common entry points for a subdomain
func (e *Enumerator) EnumeratePages(ctx context.Context, subdomain string) ([]*PageResult, error) {
	// Check robots.txt first
	if err := e.checkRobotsTxt(ctx, subdomain); err != nil {
		e.logger.WithError(err).Debug("Failed to fetch robots.txt")
	}

	// Common entry points
	entryPoints := []string{
		"/",
		"/index.html",
		"/app",
		"/login",
		"/api",
		"/admin",
		"/dashboard",
		"/main.js",
		"/app.js",
		"/bundle.js",
	}

	var results []*PageResult
	seen := make(map[string]bool)

	for _, path := range entryPoints {
		// Skip if disallowed by robots.txt
		if e.robotsTxt[path] {
			continue
		}

		fullURL := fmt.Sprintf("https://%s%s", subdomain, path)
		if seen[fullURL] {
			continue
		}
		seen[fullURL] = true

		result, err := e.fetchPage(ctx, fullURL)
		if err != nil {
			// Try HTTP if HTTPS fails
			if strings.HasPrefix(fullURL, "https://") {
				httpURL := strings.Replace(fullURL, "https://", "http://", 1)
				result, err = e.fetchPage(ctx, httpURL)
			}
			if err != nil {
				continue
			}
		}

		if result != nil {
			results = append(results, result)
		}
	}

	return results, nil
}

// checkRobotsTxt fetches and parses robots.txt
func (e *Enumerator) checkRobotsTxt(ctx context.Context, subdomain string) error {
	robotsURL := fmt.Sprintf("https://%s/robots.txt", subdomain)
	
	req, err := http.NewRequestWithContext(ctx, "GET", robotsURL, nil)
	if err != nil {
		return err
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("robots.txt not found")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024)) // Limit 64KB
	if err != nil {
		return err
	}

	// Parse robots.txt (simple implementation)
	lines := strings.Split(string(body), "\n")
	inUserAgent := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "User-agent:") {
			ua := strings.TrimSpace(strings.TrimPrefix(line, "User-agent:"))
			inUserAgent = (ua == "*" || strings.Contains(strings.ToLower(ua), "usr"))
		} else if inUserAgent && strings.HasPrefix(line, "Disallow:") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "Disallow:"))
			if path != "" {
				e.robotsTxt[path] = true
			}
		} else if strings.HasPrefix(line, "User-agent:") {
			inUserAgent = false
		}
	}

	return nil
}

// fetchPage fetches a page and extracts JavaScript references
func (e *Enumerator) fetchPage(ctx context.Context, pageURL string) (*PageResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", pageURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "USR/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Only process HTML content
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") && !strings.Contains(contentType, "application/javascript") {
		return nil, fmt.Errorf("not HTML or JS content")
	}

	// Limit body size (2MB max)
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}

	content := string(body)
	
	// Extract JavaScript URLs
	jsURLs := e.extractJSURLs(content, pageURL)
	
	// Extract inline JavaScript
	inlineJS := e.extractInlineJS(content)
	
	// Extract source map URLs
	sourceMapURLs := e.extractSourceMapURLs(content, pageURL)

	result := &PageResult{
		URL:           pageURL,
		StatusCode:    resp.StatusCode,
		Content:       content,
		JSURLs:        jsURLs,
		InlineJS:      inlineJS,
		SourceMapURLs: sourceMapURLs,
	}

	return result, nil
}

// extractJSURLs extracts JavaScript file URLs from HTML
func (e *Enumerator) extractJSURLs(html, baseURL string) []string {
	var urls []string
	seen := make(map[string]bool)

	// Pattern: <script src="..."></script>
	patterns := []string{
		`<script[^>]+src=["']([^"']+\.js[^"']*)["']`,
		`<script[^>]+src=["']([^"']+\.mjs[^"']*)["']`,
		`import\s+.*?from\s+["']([^"']+\.js[^"']*)["']`, // ES6 imports
		`require\(["']([^"']+\.js[^"']*)["']\)`,        // CommonJS
	}

	for _, patternStr := range patterns {
		pattern := regexp.MustCompile(patternStr)
		matches := pattern.FindAllStringSubmatch(html, -1)
		for _, match := range matches {
			if len(match) > 1 {
				jsURL := e.normalizeURL(match[1], baseURL)
				if jsURL != "" && !seen[jsURL] {
					seen[jsURL] = true
					urls = append(urls, jsURL)
				}
			}
		}
	}

	return urls
}

// extractInlineJS extracts inline JavaScript blocks
func (e *Enumerator) extractInlineJS(html string) []string {
	var inlineBlocks []string

	// Pattern: <script>...</script> (without src)
	pattern := regexp.MustCompile(`<script[^>]*>(.*?)</script>`)
	matches := pattern.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		if len(match) > 1 {
			js := strings.TrimSpace(match[1])
			if js != "" && !strings.Contains(match[0], "src=") {
				inlineBlocks = append(inlineBlocks, js)
			}
		}
	}

	return inlineBlocks
}

// extractSourceMapURLs extracts source map references
func (e *Enumerator) extractSourceMapURLs(content, baseURL string) []string {
	var urls []string
	seen := make(map[string]bool)

	// Pattern: //# sourceMappingURL=...
	pattern := regexp.MustCompile(`//#\s*sourceMappingURL=([^\s]+)`)
	matches := pattern.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) > 1 {
			mapURL := e.normalizeURL(match[1], baseURL)
			if mapURL != "" && !seen[mapURL] {
				seen[mapURL] = true
				urls = append(urls, mapURL)
			}
		}
	}

	return urls
}

// normalizeURL normalizes a URL (relative to absolute, handles versioning/hashing)
func (e *Enumerator) normalizeURL(urlStr, baseURL string) string {
	// Handle protocol-relative URLs
	if strings.HasPrefix(urlStr, "//") {
		urlStr = "https:" + urlStr
	}

	// Handle absolute URLs
	if strings.HasPrefix(urlStr, "http://") || strings.HasPrefix(urlStr, "https://") {
		return urlStr
	}

	// Handle relative URLs
	base, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}

	rel, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}

	absolute := base.ResolveReference(rel)
	return absolute.String()
}

package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Prober performs HTTP/HTTPS probing
type Prober struct {
	config    *config.Config
	logger    *logger.Logger
	client    *http.Client
	userAgent string
}

// NewProber creates a new HTTP prober with connection pooling
func NewProber(cfg *config.Config, log *logger.Logger) *Prober {
	// Use connection pooling for better performance
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:   false,
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Prevent redirect loops (max 10 redirects)
			if len(via) >= 10 {
				return fmt.Errorf("redirect loop detected: too many redirects")
			}
			// Check for redirect loops (same URL)
			for _, prev := range via {
				if prev.URL.String() == req.URL.String() {
					return fmt.Errorf("redirect loop detected: %s", req.URL.String())
				}
			}
			return nil
		},
	}

	return &Prober{
		config:    cfg,
		logger:    log,
		client:    client,
		userAgent: "USR/1.0",
	}
}

// ProbeResult contains HTTP probing results
type ProbeResult struct {
	URL          string
	StatusCode   int
	StatusText   string
	Title        string
	ContentType  string
	ContentLength int64
	Headers      map[string]string
	BodyPreview  string
	Technologies []string
	Redirects    []string
}

// Probe probes a subdomain via HTTP/HTTPS
func (p *Prober) Probe(ctx context.Context, subdomain string) (*ProbeResult, error) {
	// Try HTTPS first
	result, err := p.probeURL(ctx, fmt.Sprintf("https://%s", subdomain))
	if err == nil {
		return result, nil
	}

	// Fallback to HTTP
	result, err = p.probeURL(ctx, fmt.Sprintf("http://%s", subdomain))
	if err != nil {
		return nil, fmt.Errorf("both HTTPS and HTTP failed: %w", err)
	}

	return result, nil
}

// probeURL probes a specific URL (tries HEAD first, falls back to GET)
func (p *Prober) probeURL(ctx context.Context, url string) (*ProbeResult, error) {
	// Try HEAD first (more efficient, no body transfer)
	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := p.client.Do(req)
	if err != nil {
		// HEAD failed, try GET
		return p.probeURLWithGET(ctx, url)
	}
	defer resp.Body.Close()

	// Some servers don't support HEAD, return 405 or similar
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
		return p.probeURLWithGET(ctx, url)
	}

	return p.buildProbeResult(resp, url, false)
}

// probeURLWithGET probes using GET method (for body content)
func (p *Prober) probeURLWithGET(ctx context.Context, url string) (*ProbeResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return p.buildProbeResult(resp, url, true)
}

// buildProbeResult builds ProbeResult from HTTP response
func (p *Prober) buildProbeResult(resp *http.Response, url string, readBody bool) (*ProbeResult, error) {
	// Sanity check status code
	if resp.StatusCode < 100 || resp.StatusCode >= 600 {
		return nil, fmt.Errorf("invalid HTTP status code: %d", resp.StatusCode)
	}

	result := &ProbeResult{
		URL:          url,
		StatusCode:   resp.StatusCode,
		StatusText:   resp.Status,
		ContentType:  resp.Header.Get("Content-Type"),
		ContentLength: resp.ContentLength,
		Headers:      make(map[string]string),
		Technologies: make([]string, 0),
		Redirects:    make([]string, 0),
	}

	// Extract headers (limit to prevent memory issues)
	headerCount := 0
	for key, values := range resp.Header {
		if headerCount >= 50 { // Limit headers
			break
		}
		if len(values) > 0 {
			result.Headers[key] = values[0]
		}
		headerCount++
	}

	// Detect technologies from headers
	result.Technologies = p.detectTechnologies(resp.Header)

	// Extract title and body preview (only if GET request)
	if readBody {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024)) // Limit to 64KB
		if err == nil {
			result.BodyPreview = string(body)
			result.Title = p.extractTitle(result.BodyPreview)
		}
	}

	return result, nil
}

// extractTitle extracts page title from HTML
func (p *Prober) extractTitle(body string) string {
	// Simple title extraction
	titleStart := strings.Index(strings.ToLower(body), "<title>")
	if titleStart == -1 {
		return ""
	}

	titleStart += 7 // Skip "<title>"
	titleEnd := strings.Index(body[titleStart:], "</title>")
	if titleEnd == -1 {
		return ""
	}

	title := body[titleStart : titleStart+titleEnd]
	title = strings.TrimSpace(title)
	
	// Limit title length
	if len(title) > 200 {
		title = title[:200] + "..."
	}

	return title
}

// detectTechnologies detects technologies from HTTP headers
func (p *Prober) detectTechnologies(headers http.Header) []string {
	var technologies []string

	// Server header
	if server := headers.Get("Server"); server != "" {
		technologies = append(technologies, fmt.Sprintf("Server: %s", server))
	}

	// X-Powered-By
	if poweredBy := headers.Get("X-Powered-By"); poweredBy != "" {
		technologies = append(technologies, fmt.Sprintf("Powered-By: %s", poweredBy))
	}

	// Framework detection
	if headers.Get("X-Drupal-Cache") != "" {
		technologies = append(technologies, "Drupal")
	}
	if headers.Get("X-Generator") != "" {
		technologies = append(technologies, headers.Get("X-Generator"))
	}
	if headers.Get("X-AspNet-Version") != "" {
		technologies = append(technologies, "ASP.NET")
	}

	// CDN detection
	if headers.Get("CF-Ray") != "" {
		technologies = append(technologies, "Cloudflare")
	}
	if headers.Get("X-Amz-Cf-Id") != "" {
		technologies = append(technologies, "AWS CloudFront")
	}

	return technologies
}

// ProbeBatch probes multiple subdomains concurrently with panic recovery
func (p *Prober) ProbeBatch(ctx context.Context, subdomains []*types.Subdomain, maxConcurrent int) map[string]*ProbeResult {
	results := make(map[string]*ProbeResult)
	semaphore := make(chan struct{}, maxConcurrent)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Hard cap: max 1000 subdomains per batch (safety)
	if len(subdomains) > 1000 {
		subdomains = subdomains[:1000]
		p.logger.WithField("capped", 1000).Warn("HTTP probe batch capped at 1000 subdomains")
	}

	for _, subdomain := range subdomains {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return results
		default:
		}

		wg.Add(1)
		go func(sub *types.Subdomain) {
			defer func() {
				// Recover from panics
				if r := recover(); r != nil {
					p.logger.WithField("panic", r).WithField("subdomain", sub.Domain).Error("HTTP probe panicked, recovered")
				}
				wg.Done()
			}()

			// Acquire semaphore
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				return
			}

			result, err := p.Probe(ctx, sub.Domain)
			if err != nil {
				p.logger.WithError(err).WithField("subdomain", sub.Domain).Debug("HTTP probe failed")
				return
			}

			mu.Lock()
			results[sub.Domain] = result
			mu.Unlock()

			// Update subdomain with HTTP metadata
			sub.HTTPStatus = result.StatusCode
			sub.HTTPTitle = result.Title
			if sub.Metadata == nil {
				sub.Metadata = make(map[string]interface{})
			}
			sub.Metadata["content_type"] = result.ContentType
			sub.Metadata["technologies"] = result.Technologies
		}(subdomain)
	}

	wg.Wait()
	return results
}

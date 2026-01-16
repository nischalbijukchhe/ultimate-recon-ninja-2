package js

import (
	"strings"
)

// NoiseFilter filters out third-party libraries and known noise
type NoiseFilter struct {
	rootDomain string
	noiseDomains map[string]bool
	noiseURLs    map[string]bool
}

// NewNoiseFilter creates a new noise filter
func NewNoiseFilter(rootDomain string) *NoiseFilter {
	nf := &NoiseFilter{
		rootDomain:   rootDomain,
		noiseDomains: make(map[string]bool),
		noiseURLs:    make(map[string]bool),
	}

	// Initialize known noise domains
	nf.initNoiseDomains()
	nf.initNoiseURLs()

	return nf
}

// initNoiseDomains initializes known third-party domains to filter
func (nf *NoiseFilter) initNoiseDomains() {
	noise := []string{
		// CDNs
		"cdnjs.cloudflare.com",
		"cdn.jsdelivr.net",
		"unpkg.com",
		"cdn.skypack.dev",
		"ajax.googleapis.com",
		"fonts.googleapis.com",
		"fonts.gstatic.com",
		
		// Analytics
		"google-analytics.com",
		"googletagmanager.com",
		"analytics.google.com",
		"www.google-analytics.com",
		"facebook.com",
		"connect.facebook.net",
		"doubleclick.net",
		"googlesyndication.com",
		
		// Social
		"twitter.com",
		"platform.twitter.com",
		"linkedin.com",
		"instagram.com",
		
		// Common libraries
		"jquery.com",
		"code.jquery.com",
		"reactjs.org",
		"vuejs.org",
		"angular.io",
		"bootstrap.com",
		
		// Public APIs
		"api.github.com",
		"api.twitter.com",
		"graph.facebook.com",
		
		// Common services
		"stripe.com",
		"paypal.com",
		"recaptcha.net",
		"gstatic.com",
	}

	for _, domain := range noise {
		nf.noiseDomains[domain] = true
		// Also add www. variant
		nf.noiseDomains["www."+domain] = true
	}
}

// initNoiseURLs initializes known noise URL patterns
func (nf *NoiseFilter) initNoiseURLs() {
	noise := []string{
		"google-analytics.com",
		"googletagmanager.com",
		"gstatic.com",
		"googleapis.com",
		"jquery",
		"bootstrap",
		"react",
		"vue",
		"angular",
		"cdnjs",
		"jsdelivr",
		"unpkg",
		"polyfill",
		"fontawesome",
		"font-awesome",
	}

	for _, pattern := range noise {
		nf.noiseURLs[pattern] = true
	}
}

// IsNoiseDomain checks if a domain is noise
func (nf *NoiseFilter) IsNoiseDomain(domain string) bool {
	domain = strings.ToLower(domain)
	
	// Check exact match
	if nf.noiseDomains[domain] {
		return true
	}

	// Check if contains noise patterns
	for noiseDomain := range nf.noiseDomains {
		if strings.Contains(domain, noiseDomain) {
			return true
		}
	}

	// If root domain is set, only allow subdomains of root domain
	if nf.rootDomain != "" {
		if !strings.HasSuffix(domain, "."+nf.rootDomain) && domain != nf.rootDomain {
			// Allow if it's a known cloud provider pattern (might be legitimate)
			if !nf.isCloudProvider(domain) {
				return true
			}
		}
	}

	return false
}

// IsNoiseURL checks if a URL is noise
func (nf *NoiseFilter) IsNoiseURL(url string) bool {
	url = strings.ToLower(url)

	// Check if URL contains noise patterns
	for pattern := range nf.noiseURLs {
		if strings.Contains(url, pattern) {
			return true
		}
	}

	// Extract domain from URL and check
	domain := nf.extractDomainFromURL(url)
	if domain != "" {
		return nf.IsNoiseDomain(domain)
	}

	return false
}

// isCloudProvider checks if domain is a cloud provider (legitimate)
func (nf *NoiseFilter) isCloudProvider(domain string) bool {
	cloudProviders := []string{
		"amazonaws.com",
		"cloudfront.net",
		"storage.googleapis.com",
		"appspot.com",
		"firebaseio.com",
		"azurewebsites.net",
		"blob.core.windows.net",
		"firebaseapp.com",
	}

	for _, provider := range cloudProviders {
		if strings.Contains(domain, provider) {
			return true
		}
	}

	return false
}

// extractDomainFromURL extracts domain from URL
func (nf *NoiseFilter) extractDomainFromURL(url string) string {
	// Remove protocol
	if idx := strings.Index(url, "://"); idx != -1 {
		url = url[idx+3:]
	}

	// Remove path
	if idx := strings.Index(url, "/"); idx != -1 {
		url = url[:idx]
	}

	// Remove port
	if idx := strings.Index(url, ":"); idx != -1 {
		url = url[:idx]
	}

	return url
}

package js

import (
	"regexp"
	"strings"
)

// Tokenizer tokenizes JavaScript for intelligent extraction
type Tokenizer struct {
	noiseFilter *NoiseFilter
}

// NewTokenizer creates a new JavaScript tokenizer
func NewTokenizer(noiseFilter *NoiseFilter) *Tokenizer {
	return &Tokenizer{
		noiseFilter: noiseFilter,
	}
}

// TokenizeResult contains tokenization results
type TokenizeResult struct {
	URLs        []string
	Domains     []string
	Endpoints   []string
	WebSockets  []string
	ConfigVars  map[string]string
	APIKeys     []string
	Secrets     []string
}

// Tokenize tokenizes JavaScript content and extracts intelligence
func (t *Tokenizer) Tokenize(content, sourceURL, rootDomain string) *TokenizeResult {
	result := &TokenizeResult{
		URLs:       make([]string, 0),
		Domains:    make([]string, 0),
		Endpoints:  make([]string, 0),
		WebSockets:  make([]string, 0),
		ConfigVars: make(map[string]string),
		APIKeys:    make([]string, 0),
		Secrets:    make([]string, 0),
	}

	// Extract URLs (http/https)
	result.URLs = t.extractURLs(content, rootDomain)

	// Extract domains
	result.Domains = t.extractDomains(content, rootDomain)

	// Extract API endpoints
	result.Endpoints = t.extractEndpoints(content)

	// Extract WebSocket URLs
	result.WebSockets = t.extractWebSockets(content, rootDomain)

	// Extract config objects
	result.ConfigVars = t.extractConfigVars(content)

	// Extract API keys and secrets
	result.APIKeys = t.extractAPIKeys(content)
	result.Secrets = t.extractSecrets(content)

	return result
}

// extractURLs extracts HTTP/HTTPS URLs
func (t *Tokenizer) extractURLs(content, rootDomain string) []string {
	var urls []string
	seen := make(map[string]bool)

	// Pattern: https:// or http://
	pattern := regexp.MustCompile(`https?://[^\s"'` + "`" + `<>{}()\[\]]+`)
	matches := pattern.FindAllString(content, -1)

	for _, match := range matches {
		// Clean up URL (remove trailing punctuation)
		url := strings.TrimRight(match, ".,;:!?)")
		
		// Filter noise
		if t.noiseFilter != nil && t.noiseFilter.IsNoiseURL(url) {
			continue
		}

		// Filter by root domain if specified
		if rootDomain != "" && !strings.Contains(url, rootDomain) {
			// Allow if it's a subdomain pattern
			if !strings.Contains(url, "."+rootDomain) {
				continue
			}
		}

		if !seen[url] {
			seen[url] = true
			urls = append(urls, url)
		}
	}

	return urls
}

// extractDomains extracts domain names
func (t *Tokenizer) extractDomains(content, rootDomain string) []string {
	var domains []string
	seen := make(map[string]bool)

	// Pattern: domain.com or subdomain.domain.com
	pattern := regexp.MustCompile(`([a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]*\.)+[a-zA-Z]{2,}`)
	matches := pattern.FindAllString(content, -1)

	for _, match := range matches {
		domain := strings.ToLower(strings.TrimRight(match, ".,;:!?)"))

		// Filter noise
		if t.noiseFilter != nil && t.noiseFilter.IsNoiseDomain(domain) {
			continue
		}

		// Filter by root domain if specified
		if rootDomain != "" {
			if !strings.HasSuffix(domain, "."+rootDomain) && domain != rootDomain {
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

// extractEndpoints extracts API endpoints
func (t *Tokenizer) extractEndpoints(content string) []string {
	var endpoints []string
	seen := make(map[string]bool)

	// Multiple patterns for API endpoints
	patterns := []*regexp.Regexp{
		// fetch("https://domain.com/api/endpoint")
		regexp.MustCompile(`fetch\(["']([^"']+)["']`),
		// axios.get("/api/endpoint")
		regexp.MustCompile(`axios\.(get|post|put|delete|patch)\(["']([^"']+)["']`),
		// $.ajax({ url: "/api/endpoint" })
		regexp.MustCompile(`\.ajax\([^)]*url\s*:\s*["']([^"']+)["']`),
		// "/api/v1/endpoint"
		regexp.MustCompile(`["'](/api/[^"']+)["']`),
		// "/v1/endpoint" or "/v2/endpoint"
		regexp.MustCompile(`["'](/v\d+/[^"']+)["']`),
		// baseURL + "/endpoint"
		regexp.MustCompile(`baseURL\s*\+\s*["']([^"']+)["']`),
		// process.env.API_URL + "/endpoint"
		regexp.MustCompile(`process\.env\.\w+\s*\+\s*["']([^"']+)["']`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			var endpoint string
			if len(match) > 2 {
				endpoint = match[2] // For patterns with method name
			} else if len(match) > 1 {
				endpoint = match[1]
			}

			if endpoint != "" && (strings.HasPrefix(endpoint, "/") || strings.HasPrefix(endpoint, "http")) {
				if !seen[endpoint] {
					seen[endpoint] = true
					endpoints = append(endpoints, endpoint)
				}
			}
		}
	}

	return endpoints
}

// extractWebSockets extracts WebSocket URLs
func (t *Tokenizer) extractWebSockets(content, rootDomain string) []string {
	var wsURLs []string
	seen := make(map[string]bool)

	// Pattern: ws:// or wss://
	pattern := regexp.MustCompile(`wss?://[^\s"'` + "`" + `<>{}()\[\]]+`)
	matches := pattern.FindAllString(content, -1)

	for _, match := range matches {
		url := strings.TrimRight(match, ".,;:!?)")

		// Filter by root domain if specified
		if rootDomain != "" && !strings.Contains(url, rootDomain) {
			continue
		}

		if !seen[url] {
			seen[url] = true
			wsURLs = append(wsURLs, url)
		}
	}

	return wsURLs
}

// extractConfigVars extracts configuration variables
func (t *Tokenizer) extractConfigVars(content string) map[string]string {
	config := make(map[string]string)

	// Pattern: window.__CONFIG__ = { ... }
	patterns := []*regexp.Regexp{
		// window.__CONFIG__ = { apiUrl: "https://..." }
		regexp.MustCompile(`window\.__CONFIG__\s*=\s*\{([^}]+)\}`),
		// process.env.API_URL
		regexp.MustCompile(`process\.env\.(\w+)\s*=\s*["']([^"']+)["']`),
		// const config = { apiUrl: "https://..." }
		regexp.MustCompile(`(?:const|let|var)\s+config\s*=\s*\{([^}]+)\}`),
		// baseURL: "https://..."
		regexp.MustCompile(`baseURL\s*:\s*["']([^"']+)["']`),
		// apiUrl: "https://..."
		regexp.MustCompile(`apiUrl\s*:\s*["']([^"']+)["']`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 2 {
				key := match[1]
				value := match[2]
				config[key] = value
			} else if len(match) > 1 {
				// Extract key-value pairs from object
				objContent := match[1]
				kvPattern := regexp.MustCompile(`(\w+)\s*:\s*["']([^"']+)["']`)
				kvMatches := kvPattern.FindAllStringSubmatch(objContent, -1)
				for _, kvMatch := range kvMatches {
					if len(kvMatch) > 2 {
						config[kvMatch[1]] = kvMatch[2]
					}
				}
			}
		}
	}

	return config
}

// extractAPIKeys extracts API keys
func (t *Tokenizer) extractAPIKeys(content string) []string {
	var keys []string
	seen := make(map[string]bool)

	patterns := []*regexp.Regexp{
		regexp.MustCompile(`["']?api[_-]?key["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
		regexp.MustCompile(`["']?apikey["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
		regexp.MustCompile(`["']?access[_-]?token["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
		regexp.MustCompile(`["']?auth[_-]?token["']?\s*[:=]\s*["']([A-Za-z0-9_-]{20,})["']`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				key := match[1]
				if !seen[key] {
					seen[key] = true
					keys = append(keys, key)
				}
			}
		}
	}

	return keys
}

// extractSecrets extracts secrets
func (t *Tokenizer) extractSecrets(content string) []string {
	var secrets []string
	seen := make(map[string]bool)

	patterns := []*regexp.Regexp{
		regexp.MustCompile(`["']?secret[_-]?key["']?\s*[:=]\s*["']([A-Za-z0-9_-]{16,})["']`),
		regexp.MustCompile(`["']?password["']?\s*[:=]\s*["']([^"']{8,})["']`),
		regexp.MustCompile(`["']?private[_-]?key["']?\s*[:=]\s*["']([A-Za-z0-9_/+=]{40,})["']`), // Base64 encoded
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 1 {
				secret := match[1]
				if !seen[secret] {
					seen[secret] = true
					secrets = append(secrets, secret)
				}
			}
		}
	}

	return secrets
}

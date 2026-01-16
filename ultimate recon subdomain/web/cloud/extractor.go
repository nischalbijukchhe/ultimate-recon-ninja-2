package cloud

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Extractor extracts cloud assets from various sources
type Extractor struct {
	config    *config.Config
	logger    *logger.Logger
	rootDomain string
}

// NewExtractor creates a new cloud asset extractor
func NewExtractor(cfg *config.Config, log *logger.Logger) *Extractor {
	return &Extractor{
		config: cfg,
		logger: log,
	}
}

// CloudAsset represents a discovered cloud asset
type CloudAsset struct {
	Type     string // s3, gcs, azure, firebase
	Name     string
	URL      string
	Public   bool
	Metadata map[string]interface{}
}

// ExtractFromSubdomain extracts cloud assets from a subdomain
func (e *Extractor) ExtractFromSubdomain(ctx context.Context, subdomain *types.Subdomain) []*CloudAsset {
	var assets []*CloudAsset

	// Extract from subdomain name patterns
	assets = append(assets, e.extractFromName(subdomain.Domain)...)

	// Extract from metadata
	if subdomain.Metadata != nil {
		if body, ok := subdomain.Metadata["body"].(string); ok {
			assets = append(assets, e.extractFromContent(body)...)
		}
	}

	return assets
}

// extractFromName extracts cloud assets from domain name patterns
func (e *Extractor) extractFromName(domain string) []*CloudAsset {
	var assets []*CloudAsset

	// S3 bucket pattern: bucket-name.s3.amazonaws.com or bucket-name.s3-region.amazonaws.com
	s3Pattern := regexp.MustCompile(`^([a-z0-9][a-z0-9-]*[a-z0-9]*)\.s3[.-]([a-z0-9-]+)\.amazonaws\.com$`)
	if matches := s3Pattern.FindStringSubmatch(domain); len(matches) > 2 {
		assets = append(assets, &CloudAsset{
			Type: "s3",
			Name: matches[1],
			URL:  fmt.Sprintf("https://%s.s3.amazonaws.com", matches[1]),
			Metadata: map[string]interface{}{
				"region": matches[2],
			},
		})
	}

	// GCS bucket pattern: bucket-name.storage.googleapis.com
	gcsPattern := regexp.MustCompile(`^([a-z0-9][a-z0-9-]*[a-z0-9]*)\.storage\.googleapis\.com$`)
	if matches := gcsPattern.FindStringSubmatch(domain); len(matches) > 1 {
		assets = append(assets, &CloudAsset{
			Type: "gcs",
			Name: matches[1],
			URL:  fmt.Sprintf("https://storage.googleapis.com/%s", matches[1]),
		})
	}

	// Azure blob pattern: account.blob.core.windows.net
	azurePattern := regexp.MustCompile(`^([a-z0-9][a-z0-9-]*[a-z0-9]*)\.blob\.core\.windows\.net$`)
	if matches := azurePattern.FindStringSubmatch(domain); len(matches) > 1 {
		assets = append(assets, &CloudAsset{
			Type: "azure",
			Name: matches[1],
			URL:  fmt.Sprintf("https://%s.blob.core.windows.net", matches[1]),
		})
	}

	// Firebase pattern: project-id.firebaseio.com
	firebasePattern := regexp.MustCompile(`^([a-z0-9][a-z0-9-]*[a-z0-9]*)\.firebaseio\.com$`)
	if matches := firebasePattern.FindStringSubmatch(domain); len(matches) > 1 {
		assets = append(assets, &CloudAsset{
			Type: "firebase",
			Name: matches[1],
			URL:  fmt.Sprintf("https://%s.firebaseio.com", matches[1]),
		})
	}

	return assets
}

// extractFromContent extracts cloud assets from content (enhanced)
func (e *Extractor) extractFromContent(content string) []*CloudAsset {
	var assets []*CloudAsset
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
					assets = append(assets, &CloudAsset{
						Type: "s3",
						Name: bucket,
						URL:  fmt.Sprintf("https://%s.s3.amazonaws.com", bucket),
					})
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
				assets = append(assets, &CloudAsset{
					Type: "cloudfront",
					Name: distID,
					URL:  fmt.Sprintf("https://%s.cloudfront.net", distID),
				})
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
					assets = append(assets, &CloudAsset{
						Type: "gcs",
						Name: bucket,
						URL:  fmt.Sprintf("https://storage.googleapis.com/%s", bucket),
					})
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
				assets = append(assets, &CloudAsset{
					Type: "appspot",
					Name: project,
					URL:  fmt.Sprintf("https://%s.appspot.com", project),
				})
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
					assets = append(assets, &CloudAsset{
						Type: "azure",
						Name: account,
						URL:  fmt.Sprintf("https://%s.azurewebsites.net", account),
					})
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
					assets = append(assets, &CloudAsset{
						Type: "firebase",
						Name: project,
						URL:  fmt.Sprintf("https://%s.firebaseio.com", project),
					})
				}
			}
		}
	}

	// API subdomain patterns (if root domain set)
	if e.rootDomain != "" {
		apiPattern := regexp.MustCompile(`(api|dev-api|staging-api|internal-api|private-api)\.([a-z0-9][a-z0-9-]*[a-z0-9]*\.)?` + regexp.QuoteMeta(e.rootDomain))
		matches := apiPattern.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			if len(match) > 0 {
				apiDomain := match[0]
				key := "api:" + apiDomain
				if !seen[key] {
					seen[key] = true
					assets = append(assets, &CloudAsset{
						Type: "api",
						Name: apiDomain,
						URL:  fmt.Sprintf("https://%s", apiDomain),
					})
				}
			}
		}
	}

	return assets
}

// CheckPublic checks if a cloud asset is publicly accessible
func (e *Extractor) CheckPublic(ctx context.Context, asset *CloudAsset) bool {
	// This is a placeholder - actual implementation would make HTTP requests
	// For S3, check if bucket allows public read
	// For GCS, check bucket permissions
	// For Azure, check container permissions
	// For Firebase, check database rules

	// For now, return false (assume private)
	// In production, this would make actual HTTP requests to check
	return false
}

// SetRootDomain sets the root domain for filtering
func (e *Extractor) SetRootDomain(rootDomain string) {
	e.rootDomain = rootDomain
}

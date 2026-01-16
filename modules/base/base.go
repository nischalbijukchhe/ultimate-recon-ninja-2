package base

import (
	"context"
	"strings"

	"github.com/ultimate-recon/usr/core/orchestrator"
	"github.com/ultimate-recon/usr/core/types"
)

// BaseSource provides common functionality for enumeration sources
type BaseSource struct {
	name      string
	passive   bool
	requiresDNS bool
}

// NewBaseSource creates a new base source
func NewBaseSource(name string, passive, requiresDNS bool) *BaseSource {
	return &BaseSource{
		name:        name,
		passive:     passive,
		requiresDNS: requiresDNS,
	}
}

// Name returns the source name
func (b *BaseSource) Name() string {
	return b.name
}

// IsPassive returns true if this is a passive source
func (b *BaseSource) IsPassive() bool {
	return b.passive
}

// RequiresDNS returns true if this source requires DNS queries
func (b *BaseSource) RequiresDNS() bool {
	return b.requiresDNS
}

// ExtractRootDomain extracts the root domain from a subdomain
func ExtractRootDomain(domain string) string {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return domain
	}
	// Return last two parts (e.g., example.com from api.example.com)
	return strings.Join(parts[len(parts)-2:], ".")
}

// SendResult sends a result to the results channel
func SendResult(ctx context.Context, results chan<- *types.Subdomain, domain, rootDomain, source string) bool {
	select {
	case <-ctx.Done():
		return false
	case results <- types.NewSubdomain(domain, rootDomain, source):
		return true
	}
}

// Source implements orchestrator.Source interface
var _ orchestrator.Source = (*BaseSource)(nil)

package plugins

import (
	"context"

	"github.com/ultimate-recon/usr/core/types"
)

// Plugin is the interface that all plugins must implement
type Plugin interface {
	// Name returns the plugin name
	Name() string

	// Version returns the plugin version
	Version() string

	// Initialize initializes the plugin
	Initialize(config map[string]interface{}) error

	// Cleanup cleans up plugin resources
	Cleanup() error
}

// SourcePlugin extends enumeration sources
type SourcePlugin interface {
	Plugin

	// Enumerate discovers subdomains
	Enumerate(ctx context.Context, domain string, results chan<- *types.Subdomain) error

	// RequiresDNS returns true if this plugin makes DNS queries
	RequiresDNS() bool

	// IsPassive returns true if this plugin is passive
	IsPassive() bool
}

// FilterPlugin filters or processes subdomains
type FilterPlugin interface {
	Plugin

	// Filter filters subdomains
	Filter(ctx context.Context, subdomains []*types.Subdomain) ([]*types.Subdomain, error)
}

// ExportPlugin exports results to external systems
type ExportPlugin interface {
	Plugin

	// Export exports subdomains
	Export(ctx context.Context, subdomains []*types.Subdomain, domain string) error
}

// HookPlugin provides hook points for processing
type HookPlugin interface {
	Plugin

	// OnSubdomainDiscovered is called when a subdomain is discovered
	OnSubdomainDiscovered(ctx context.Context, subdomain *types.Subdomain) error

	// OnEnumerationComplete is called when enumeration completes
	OnEnumerationComplete(ctx context.Context, subdomains []*types.Subdomain, domain string) error
}

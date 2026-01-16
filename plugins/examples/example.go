package examples

import (
	"context"
	"fmt"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/plugins"
)

// ExampleSourcePlugin is an example source plugin
type ExampleSourcePlugin struct {
	name    string
	version string
}

// NewExampleSourcePlugin creates a new example source plugin
func NewExampleSourcePlugin() *ExampleSourcePlugin {
	return &ExampleSourcePlugin{
		name:    "example-source",
		version: "1.0.0",
	}
}

// Name returns the plugin name
func (p *ExampleSourcePlugin) Name() string {
	return p.name
}

// Version returns the plugin version
func (p *ExampleSourcePlugin) Version() string {
	return p.version
}

// Initialize initializes the plugin
func (p *ExampleSourcePlugin) Initialize(config map[string]interface{}) error {
	return nil
}

// Cleanup cleans up plugin resources
func (p *ExampleSourcePlugin) Cleanup() error {
	return nil
}

// Enumerate discovers subdomains
func (p *ExampleSourcePlugin) Enumerate(ctx context.Context, domain string, results chan<- *types.Subdomain) error {
	// Example: Add a test subdomain
	testSubdomain := fmt.Sprintf("test.%s", domain)
	subdomain := types.NewSubdomain(testSubdomain, domain, p.name)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case results <- subdomain:
		return nil
	}
}

// RequiresDNS returns true if this plugin makes DNS queries
func (p *ExampleSourcePlugin) RequiresDNS() bool {
	return false
}

// IsPassive returns true if this plugin is passive
func (p *ExampleSourcePlugin) IsPassive() bool {
	return true
}

// Plugin is the exported symbol for plugin loading
var Plugin plugins.SourcePlugin = NewExampleSourcePlugin()

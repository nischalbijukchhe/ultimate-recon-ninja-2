package hooks

import (
	"context"
	"sync"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/plugins"
)

// Hooks manages hook execution
type Hooks struct {
	logger     *logger.Logger
	hookPlugins []plugins.HookPlugin
	mu         sync.RWMutex
}

// NewHooks creates a new hooks manager
func NewHooks(log *logger.Logger) *Hooks {
	return &Hooks{
		logger:     log,
		hookPlugins: make([]plugins.HookPlugin, 0),
	}
}

// RegisterHookPlugin registers a hook plugin
func (h *Hooks) RegisterHookPlugin(plugin plugins.HookPlugin) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.hookPlugins = append(h.hookPlugins, plugin)
}

// OnSubdomainDiscovered calls all hook plugins when a subdomain is discovered
func (h *Hooks) OnSubdomainDiscovered(ctx context.Context, subdomain *types.Subdomain) {
	h.mu.RLock()
	plugins := make([]plugins.HookPlugin, len(h.hookPlugins))
	copy(plugins, h.hookPlugins)
	h.mu.RUnlock()

	// Execute hooks concurrently
	var wg sync.WaitGroup
	for _, hook := range plugins {
		wg.Add(1)
		go func(hook plugins.HookPlugin) {
			defer wg.Done()
			if err := hook.OnSubdomainDiscovered(ctx, subdomain); err != nil {
				h.logger.WithError(err).WithField("plugin", hook.Name()).Debug("Hook execution failed")
			}
		}(hook)
	}
	wg.Wait()
}

// OnEnumerationComplete calls all hook plugins when enumeration completes
func (h *Hooks) OnEnumerationComplete(ctx context.Context, subdomains []*types.Subdomain, domain string) {
	h.mu.RLock()
	plugins := make([]plugins.HookPlugin, len(h.hookPlugins))
	copy(plugins, h.hookPlugins)
	h.mu.RUnlock()

	// Execute hooks concurrently
	var wg sync.WaitGroup
	for _, hook := range plugins {
		wg.Add(1)
		go func(hook plugins.HookPlugin) {
			defer wg.Done()
			if err := hook.OnEnumerationComplete(ctx, subdomains, domain); err != nil {
				h.logger.WithError(err).WithField("plugin", hook.Name()).Debug("Hook execution failed")
			}
		}(hook)
	}
	wg.Wait()
}

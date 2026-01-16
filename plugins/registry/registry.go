package registry

import (
	"fmt"
	"sync"

	"github.com/ultimate-recon/usr/plugins"
)

// Registry manages plugin registration
type Registry struct {
	mu              sync.RWMutex
	sourcePlugins   []plugins.SourcePlugin
	filterPlugins   []plugins.FilterPlugin
	exportPlugins   []plugins.ExportPlugin
	hookPlugins     []plugins.HookPlugin
	allPlugins      []plugins.Plugin
}

// NewRegistry creates a new plugin registry
func NewRegistry() *Registry {
	return &Registry{
		sourcePlugins: make([]plugins.SourcePlugin, 0),
		filterPlugins: make([]plugins.FilterPlugin, 0),
		exportPlugins: make([]plugins.ExportPlugin, 0),
		hookPlugins:   make([]plugins.HookPlugin, 0),
		allPlugins:    make([]plugins.Plugin, 0),
	}
}

// RegisterSourcePlugin registers a source plugin
func (r *Registry) RegisterSourcePlugin(plugin plugins.SourcePlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicates
	for _, p := range r.sourcePlugins {
		if p.Name() == plugin.Name() {
			return fmt.Errorf("source plugin %s already registered", plugin.Name())
		}
	}

	r.sourcePlugins = append(r.sourcePlugins, plugin)
	r.allPlugins = append(r.allPlugins, plugin)
	return nil
}

// RegisterFilterPlugin registers a filter plugin
func (r *Registry) RegisterFilterPlugin(plugin plugins.FilterPlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicates
	for _, p := range r.filterPlugins {
		if p.Name() == plugin.Name() {
			return fmt.Errorf("filter plugin %s already registered", plugin.Name())
		}
	}

	r.filterPlugins = append(r.filterPlugins, plugin)
	r.allPlugins = append(r.allPlugins, plugin)
	return nil
}

// RegisterExportPlugin registers an export plugin
func (r *Registry) RegisterExportPlugin(plugin plugins.ExportPlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicates
	for _, p := range r.exportPlugins {
		if p.Name() == plugin.Name() {
			return fmt.Errorf("export plugin %s already registered", plugin.Name())
		}
	}

	r.exportPlugins = append(r.exportPlugins, plugin)
	r.allPlugins = append(r.allPlugins, plugin)
	return nil
}

// RegisterHookPlugin registers a hook plugin
func (r *Registry) RegisterHookPlugin(plugin plugins.HookPlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check for duplicates
	for _, p := range r.hookPlugins {
		if p.Name() == plugin.Name() {
			return fmt.Errorf("hook plugin %s already registered", plugin.Name())
		}
	}

	r.hookPlugins = append(r.hookPlugins, plugin)
	r.allPlugins = append(r.allPlugins, plugin)
	return nil
}

// GetSourcePlugins returns all source plugins
func (r *Registry) GetSourcePlugins() []plugins.SourcePlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]plugins.SourcePlugin, len(r.sourcePlugins))
	copy(result, r.sourcePlugins)
	return result
}

// GetFilterPlugins returns all filter plugins
func (r *Registry) GetFilterPlugins() []plugins.FilterPlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]plugins.FilterPlugin, len(r.filterPlugins))
	copy(result, r.filterPlugins)
	return result
}

// GetExportPlugins returns all export plugins
func (r *Registry) GetExportPlugins() []plugins.ExportPlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]plugins.ExportPlugin, len(r.exportPlugins))
	copy(result, r.exportPlugins)
	return result
}

// GetHookPlugins returns all hook plugins
func (r *Registry) GetHookPlugins() []plugins.HookPlugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]plugins.HookPlugin, len(r.hookPlugins))
	copy(result, r.hookPlugins)
	return result
}

// GetAllPlugins returns all registered plugins
func (r *Registry) GetAllPlugins() []plugins.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]plugins.Plugin, len(r.allPlugins))
	copy(result, r.allPlugins)
	return result
}

// UnregisterPlugin unregisters a plugin by name
func (r *Registry) UnregisterPlugin(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Remove from source plugins
	for i, p := range r.sourcePlugins {
		if p.Name() == name {
			r.sourcePlugins = append(r.sourcePlugins[:i], r.sourcePlugins[i+1:]...)
			break
		}
	}

	// Remove from filter plugins
	for i, p := range r.filterPlugins {
		if p.Name() == name {
			r.filterPlugins = append(r.filterPlugins[:i], r.filterPlugins[i+1:]...)
			break
		}
	}

	// Remove from export plugins
	for i, p := range r.exportPlugins {
		if p.Name() == name {
			r.exportPlugins = append(r.exportPlugins[:i], r.exportPlugins[i+1:]...)
			break
		}
	}

	// Remove from hook plugins
	for i, p := range r.hookPlugins {
		if p.Name() == name {
			r.hookPlugins = append(r.hookPlugins[:i], r.hookPlugins[i+1:]...)
			break
		}
	}

	// Remove from all plugins
	for i, p := range r.allPlugins {
		if p.Name() == name {
			r.allPlugins = append(r.allPlugins[:i], r.allPlugins[i+1:]...)
			break
		}
	}

	return nil
}

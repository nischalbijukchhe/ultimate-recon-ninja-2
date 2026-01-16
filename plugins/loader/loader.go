package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"plugin"

	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/plugins"
	"github.com/ultimate-recon/usr/plugins/registry"
)

// Loader loads plugins from filesystem
type Loader struct {
	config   *config.Config
	logger   *logger.Logger
	registry *registry.Registry
}

// NewLoader creates a new plugin loader
func NewLoader(cfg *config.Config, log *logger.Logger, reg *registry.Registry) *Loader {
	return &Loader{
		config:   cfg,
		logger:   log,
		registry: reg,
	}
}

// LoadPlugins loads plugins from the configured directory
func (l *Loader) LoadPlugins(pluginDir string) error {
	if pluginDir == "" {
		pluginDir = "./plugins"
	}

	// Check if directory exists
	if _, err := os.Stat(pluginDir); os.IsNotExist(err) {
		l.logger.WithField("dir", pluginDir).Debug("Plugin directory does not exist, skipping")
		return nil
	}

	// Walk directory and load .so files
	return filepath.Walk(pluginDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Only load .so files (Go plugins)
		if !info.IsDir() && filepath.Ext(path) == ".so" {
			if err := l.loadPlugin(path); err != nil {
				l.logger.WithError(err).WithField("plugin", path).Warn("Failed to load plugin")
				// Continue loading other plugins
			}
		}

		return nil
	})
}

// loadPlugin loads a single plugin file
func (l *Loader) loadPlugin(path string) error {
	l.logger.WithField("plugin", path).Debug("Loading plugin")

	// Open plugin
	p, err := plugin.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open plugin: %w", err)
	}

	// Look for plugin symbol
	symbol, err := p.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("plugin does not export 'Plugin' symbol: %w", err)
	}

	// Type assert to Plugin interface
	pluginInstance, ok := symbol.(plugins.Plugin)
	if !ok {
		return fmt.Errorf("plugin does not implement Plugin interface")
	}

	// Initialize plugin
	config := make(map[string]interface{})
	if err := pluginInstance.Initialize(config); err != nil {
		return fmt.Errorf("failed to initialize plugin: %w", err)
	}

	// Register plugin based on type
	switch p := pluginInstance.(type) {
	case plugins.SourcePlugin:
		if err := l.registry.RegisterSourcePlugin(p); err != nil {
			return err
		}
		l.logger.WithField("plugin", pluginInstance.Name()).Info("Registered source plugin")
	case plugins.FilterPlugin:
		if err := l.registry.RegisterFilterPlugin(p); err != nil {
			return err
		}
		l.logger.WithField("plugin", pluginInstance.Name()).Info("Registered filter plugin")
	case plugins.ExportPlugin:
		if err := l.registry.RegisterExportPlugin(p); err != nil {
			return err
		}
		l.logger.WithField("plugin", pluginInstance.Name()).Info("Registered export plugin")
	case plugins.HookPlugin:
		if err := l.registry.RegisterHookPlugin(p); err != nil {
			return err
		}
		l.logger.WithField("plugin", pluginInstance.Name()).Info("Registered hook plugin")
	default:
		l.logger.WithField("plugin", pluginInstance.Name()).Warn("Plugin type not recognized, skipping")
	}

	return nil
}

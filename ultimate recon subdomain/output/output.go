package output

import (
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/output/exporter"
)

// NewExporter creates a new exporter instance
func NewExporter(cfg *config.Config, log *logger.Logger) *exporter.Exporter {
	return exporter.NewExporter(cfg, log)
}

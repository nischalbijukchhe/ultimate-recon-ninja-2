package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/output/html"
)

// Exporter handles exporting results to various formats
type Exporter struct {
	config *config.Config
	logger *logger.Logger
}

// NewExporter creates a new exporter
func NewExporter(cfg *config.Config, log *logger.Logger) *Exporter {
	return &Exporter{
		config: cfg,
		logger: log,
	}
}

// Export exports subdomains to the specified formats
func (e *Exporter) Export(subdomains []*types.Subdomain, domain string, formats []string) error {
	outputDir := e.config.Output.OutputDir
	if outputDir == "" {
		outputDir = "."
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate base filename
	baseFilename := e.config.Output.Filename
	if baseFilename == "" {
		timestamp := time.Now().Format("20060102_150405")
		baseFilename = fmt.Sprintf("%s_%s", domain, timestamp)
	}

	// Export to each requested format
	for _, format := range formats {
		switch strings.ToLower(format) {
		case "json":
			if err := e.ExportJSON(subdomains, outputDir, baseFilename); err != nil {
				e.logger.WithError(err).Error("Failed to export JSON")
			}
		case "csv":
			if err := e.ExportCSV(subdomains, outputDir, baseFilename); err != nil {
				e.logger.WithError(err).Error("Failed to export CSV")
			}
		case "html":
			if err := e.ExportHTML(subdomains, domain, outputDir, baseFilename); err != nil {
				e.logger.WithError(err).Error("Failed to export HTML")
			}
		case "nuclei":
			if err := e.ExportNuclei(subdomains, outputDir, baseFilename); err != nil {
				e.logger.WithError(err).Error("Failed to export Nuclei format")
			}
		case "burp":
			if err := e.ExportBurp(subdomains, outputDir, baseFilename); err != nil {
				e.logger.WithError(err).Error("Failed to export Burp format")
			}
		default:
			e.logger.WithField("format", format).Warn("Unknown export format")
		}
	}

	return nil
}

// ExportJSON exports subdomains to JSON format (deterministically sorted)
func (e *Exporter) ExportJSON(subdomains []*types.Subdomain, outputDir, baseFilename string) error {
	filename := filepath.Join(outputDir, baseFilename+".json")
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Sort for deterministic output
	sorted := make([]*types.Subdomain, len(subdomains))
	copy(sorted, subdomains)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Domain < sorted[j].Domain
	})

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(sorted); err != nil {
		return err
	}

	e.logger.WithField("file", filename).Info("Exported JSON")
	return nil
}

// ExportCSV exports subdomains to CSV format
func (e *Exporter) ExportCSV(subdomains []*types.Subdomain, outputDir, baseFilename string) error {
	filename := filepath.Join(outputDir, baseFilename+".csv")
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"Domain",
		"Root Domain",
		"Validated",
		"Confidence",
		"IP Addresses",
		"CNAME",
		"HTTP Status",
		"HTTP Title",
		"Sources",
		"Discovered At",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data (deterministically sorted)
	sorted := make([]*types.Subdomain, len(subdomains))
	copy(sorted, subdomains)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Domain < sorted[j].Domain
	})

	for _, subdomain := range sorted {
		record := []string{
			subdomain.Domain,
			subdomain.RootDomain,
			fmt.Sprintf("%t", subdomain.Validated),
			fmt.Sprintf("%.2f", subdomain.Confidence),
			strings.Join(subdomain.IPAddresses, "; "),
			subdomain.CNAME,
			fmt.Sprintf("%d", subdomain.HTTPStatus),
			subdomain.HTTPTitle,
			strings.Join(subdomain.Sources, "; "),
			subdomain.DiscoveredAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	e.logger.WithField("file", filename).Info("Exported CSV")
	return nil
}

// ExportHTML exports subdomains to HTML format
func (e *Exporter) ExportHTML(subdomains []*types.Subdomain, domain string, outputDir, baseFilename string) error {
	generator := html.NewReportGenerator(e.logger)
	return generator.Generate(subdomains, domain, outputDir, baseFilename)
}

// ExportNuclei exports subdomains to Nuclei target format
func (e *Exporter) ExportNuclei(subdomains []*types.Subdomain, outputDir, baseFilename string) error {
	filename := filepath.Join(outputDir, baseFilename+".txt")
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Nuclei format: one domain per line
	for _, subdomain := range subdomains {
		if subdomain.Validated {
			// Write both HTTP and HTTPS
			fmt.Fprintf(file, "https://%s\n", subdomain.Domain)
			fmt.Fprintf(file, "http://%s\n", subdomain.Domain)
		}
	}

	e.logger.WithField("file", filename).Info("Exported Nuclei format")
	return nil
}

// ExportBurp exports subdomains to Burp Suite format
func (e *Exporter) ExportBurp(subdomains []*types.Subdomain, outputDir, baseFilename string) error {
	filename := filepath.Join(outputDir, baseFilename+".txt")
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// Burp format: one URL per line (prefer HTTPS)
	for _, subdomain := range subdomains {
		if subdomain.Validated {
			// Prefer HTTPS, fallback to HTTP
			if subdomain.HTTPStatus >= 200 && subdomain.HTTPStatus < 400 {
				fmt.Fprintf(file, "https://%s\n", subdomain.Domain)
			} else {
				fmt.Fprintf(file, "http://%s\n", subdomain.Domain)
			}
		}
	}

	e.logger.WithField("file", filename).Info("Exported Burp format")
	return nil
}

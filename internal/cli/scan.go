package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/ultimate-recon/usr/ai/engine"
	"github.com/ultimate-recon/usr/core/dns"
	"github.com/ultimate-recon/usr/core/orchestrator"
	"github.com/ultimate-recon/usr/modules/aiwordlist"
	"github.com/ultimate-recon/usr/modules/passivedns"
	"github.com/ultimate-recon/usr/output"
)

// newScanCmd creates the scan command
func (c *CLI) newScanCmd() *cobra.Command {
	var (
		domain      string
		passive     bool
		active      bool
		aggressive  bool
		stealth     bool
		outputFormats []string
		outputDir   string
	)

	cmd := &cobra.Command{
		Use:   "scan [flags] <domain>",
		Short: "Perform subdomain enumeration",
		Long: `Scan a domain using various enumeration techniques.

Execution modes:
  --passive      Bug bounty safe - no DNS queries, passive sources only
  --active       DNS brute force + recursive discovery
  --aggressive   AI-enhanced + mutation loops + all techniques
  --stealth      No DNS queries, maximum stealth

Examples:
  usr scan example.com --passive
  usr scan example.com --active --output json,csv
  usr scan example.com --aggressive --output-dir ./results`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			domain = args[0]

			// Validate domain
			if domain == "" {
				return fmt.Errorf("domain is required")
			}

			// Normalize domain
			domain = strings.ToLower(strings.TrimSpace(domain))
			domain = strings.TrimSuffix(domain, ".")
			
			// Basic domain validation
			if !strings.Contains(domain, ".") {
				return fmt.Errorf("invalid domain format: %s", domain)
			}
			
			// Check for invalid characters
			if strings.ContainsAny(domain, " \t\n\r") {
				return fmt.Errorf("domain contains invalid characters: %s", domain)
			}

			// Warn for aggressive modes
			mode := determineMode(passive, active, aggressive, stealth)
			if mode == "aggressive" {
				c.logger.Warn("⚠️  AGGRESSIVE MODE: This will perform active DNS enumeration and AI-enhanced discovery")
				c.logger.Warn("⚠️  Ensure you have permission to scan this domain")
			} else if mode == "active" {
				c.logger.Warn("⚠️  ACTIVE MODE: This will perform DNS queries")
				c.logger.Warn("⚠️  Ensure you have permission to scan this domain")
			}

			// Determine execution mode
			mode := determineMode(passive, active, aggressive, stealth)

			c.logger.WithFields(map[string]interface{}{
				"domain": domain,
				"mode":   mode,
			}).Info("Starting subdomain enumeration")

			// Update config with CLI flags
			if len(outputFormats) > 0 {
				c.config.Output.Format = outputFormats
			}
			if outputDir != "" {
				c.config.Output.OutputDir = outputDir
			}

			// Create orchestrator
			orch, err := orchestrator.New(c.config, c.logger)
			if err != nil {
				return fmt.Errorf("failed to create orchestrator: %w", err)
			}
			defer orch.Stop()

			// Load plugins if configured
			if c.config.General.ConfigFile != "" {
				// Plugin loading would go here
				// For now, plugins are loaded via registry registration
			}

			// Register enumeration sources
			passiveDNS := passivedns.New(c.config, c.logger)
			orch.RegisterSource(passiveDNS)

			// Register AI wordlist source if AI is enabled and mode is aggressive
			if mode == "aggressive" && c.config.AI.Enabled {
				aiEngine, err := engine.NewEngine(c.config, c.logger)
				if err == nil && aiEngine.IsEnabled() {
					dnsEngine, err := dns.NewEngine(c.config, c.logger)
					if err == nil {
						aiWordlist := aiwordlist.New(c.config, c.logger, aiEngine, dnsEngine)
						orch.RegisterSource(aiWordlist)
						c.logger.Info("AI wordlist source registered")
					}
				}
			}

			// Run enumeration
			if err := orch.Run(domain, mode); err != nil {
				return fmt.Errorf("enumeration failed: %w", err)
			}

			// Get results
			results := orch.GetResults()
			c.logger.WithField("count", len(results)).Info("Enumeration complete")

			// Export results
			if len(outputFormats) > 0 {
				exporter := output.NewExporter(c.config, c.logger)
				if err := exporter.Export(results, domain, outputFormats); err != nil {
					c.logger.WithError(err).Error("Failed to export results")
				}
			}

			return nil
		},
	}

	// Mode flags
	cmd.Flags().BoolVar(&passive, "passive", false, "Passive enumeration only (bug bounty safe)")
	cmd.Flags().BoolVar(&active, "active", false, "Active DNS enumeration")
	cmd.Flags().BoolVar(&aggressive, "aggressive", false, "Aggressive enumeration with AI")
	cmd.Flags().BoolVar(&stealth, "stealth", false, "Stealth mode (no DNS queries)")

	// Output flags
	cmd.Flags().StringSliceVar(&outputFormats, "output", c.config.Output.Format, "Output formats (json,csv,html,nuclei,burp)")
	cmd.Flags().StringVar(&outputDir, "output-dir", c.config.Output.OutputDir, "Output directory")

	return cmd
}

// determineMode determines the execution mode based on flags
func determineMode(passive, active, aggressive, stealth bool) string {
	if stealth {
		return "stealth"
	}
	if aggressive {
		return "aggressive"
	}
	if active {
		return "active"
	}
	if passive {
		return "passive"
	}
	// Default to passive for safety
	return "passive"
}

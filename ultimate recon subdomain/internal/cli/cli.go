package cli

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/internal/version"
)

// CLI represents the command-line interface
type CLI struct {
	rootCmd *cobra.Command
	config  *config.Config
	logger  *logger.Logger
}

// New creates a new CLI instance
func New(cfg *config.Config, log *logger.Logger) *CLI {
	cli := &CLI{
		config: cfg,
		logger: log,
	}

	cli.rootCmd = &cobra.Command{
		Use:   "usr",
		Short: "Ultimate Subdomain Reconnaissance - Advanced subdomain enumeration framework",
		Long: `USR (Ultimate Subdomain Reconnaissance) is a production-grade
subdomain enumeration framework that combines passive, active, recursive,
historical, and AI-enhanced discovery methods.

Built for bug bounty hunters, security researchers, and penetration testers.`,
		Version: version.String(),
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// Set log level based on flags
			if cfg.General.Verbose {
				log.SetLevel(logrus.DebugLevel)
			}
			if cfg.General.Quiet {
				log.SetLevel(logrus.ErrorLevel)
			}
		},
	}

	// Add commands
	cli.addCommands()

	// Add flags
	cli.addFlags()

	return cli
}

// Execute runs the CLI
func (c *CLI) Execute() error {
	return c.rootCmd.Execute()
}

// addCommands adds all subcommands
func (c *CLI) addCommands() {
	c.rootCmd.AddCommand(c.newScanCmd())
	c.rootCmd.AddCommand(c.newVersionCmd())
	c.rootCmd.AddCommand(c.newUpdateCmd())
}

// addFlags adds global flags
func (c *CLI) addFlags() {
	c.rootCmd.PersistentFlags().BoolVarP(
		&c.config.General.Verbose,
		"verbose", "v",
		c.config.General.Verbose,
		"Enable verbose output",
	)

	c.rootCmd.PersistentFlags().BoolVarP(
		&c.config.General.Quiet,
		"quiet", "q",
		c.config.General.Quiet,
		"Suppress non-error output",
	)

	c.rootCmd.PersistentFlags().StringVar(
		&c.config.General.ConfigFile,
		"config",
		c.config.General.ConfigFile,
		"Path to config file",
	)
}

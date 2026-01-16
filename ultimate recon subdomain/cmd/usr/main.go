package main

import (
	"os"

	"github.com/ultimate-recon/usr/internal/cli"
	"github.com/ultimate-recon/usr/internal/config"
	"github.com/ultimate-recon/usr/internal/logger"
	"github.com/ultimate-recon/usr/internal/version"
)

func main() {
	// Initialize logger first
	log := logger.New()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration")
	}

	// Check environment
	if !cfg.Environment.IsKali() {
		log.Warn("Not running on Kali Linux - some features may be unavailable")
	}

	// Security disclaimer for bug bounty hunters
	log.Info("USR - Ultimate Subdomain Reconnaissance Framework")
	log.Info("⚠️  IMPORTANT: Only scan domains you have permission to test")
	log.Info("⚠️  Default mode is PASSIVE (bug bounty safe)")
	log.Info("⚠️  Active/Aggressive modes require explicit flags")

	// Create CLI application
	app := cli.New(cfg, log)

	// Execute CLI
	if err := app.Execute(); err != nil {
		log.WithError(err).Error("Command execution failed")
		os.Exit(1)
	}
}

func init() {
	// Set version info at build time
	if version.BuildDate == "" {
		version.BuildDate = "unknown"
	}
	if version.GitCommit == "" {
		version.GitCommit = "dev"
	}
	if version.Version == "" {
		version.Version = "0.1.0-dev"
	}
}

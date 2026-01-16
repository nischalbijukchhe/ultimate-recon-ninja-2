package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/ultimate-recon/usr/internal/version"
)

// newVersionCmd creates the version command
func (c *CLI) newVersionCmd() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Long:  "Display version, build date, git commit, and environment information",
		Run: func(cmd *cobra.Command, args []string) {
			if jsonOutput {
				// JSON output
				fmt.Printf(`{
  "version": "%s",
  "commit": "%s",
  "buildDate": "%s",
  "goVersion": "%s",
  "osArch": "%s",
  "environment": "%s"
}
`, version.Version, version.GitCommit, version.BuildDate,
					version.GoVersion, version.OSArch, c.config.Environment.String())
			} else {
				// Human-readable output
				fmt.Println("USR - Ultimate Subdomain Reconnaissance")
				fmt.Println("========================================")
				fmt.Printf("Version:    %s\n", version.Version)
				fmt.Printf("Commit:     %s\n", version.GitCommit)
				fmt.Printf("Build Date: %s\n", version.BuildDate)
				fmt.Printf("Go Version: %s\n", version.GoVersion)
				fmt.Printf("OS/Arch:    %s\n", version.OSArch)
				fmt.Printf("Environment: %s\n", c.config.Environment.String())
				if c.config.Environment.IsKali {
					fmt.Println("✓ Running on Kali Linux")
				} else {
					fmt.Println("⚠ Not running on Kali Linux")
				}
			}
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	return cmd
}

// Package cmd defines the CLI entry point.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tracker",
	Short: "A terminal job application tracker",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("tracker: TUI coming soon")
		return nil
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// Package cmd defines the CLI entry point.
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/louiesinadjan/tracker/db"
	"github.com/louiesinadjan/tracker/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tracker",
	Short: "A terminal job application tracker",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbPath, err := resolveDBPath()
		if err != nil {
			return err
		}
		store, err := db.Open(dbPath)
		if err != nil {
			return fmt.Errorf("open database: %w", err)
		}
		defer store.Close()
		return tui.Run(store)
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func resolveDBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve config dir: %w", err)
	}
	appDir := filepath.Join(dir, "tracker")
	if err := os.MkdirAll(appDir, 0o700); err != nil {
		return "", fmt.Errorf("create config dir: %w", err)
	}
	return filepath.Join(appDir, "tracker.db"), nil
}

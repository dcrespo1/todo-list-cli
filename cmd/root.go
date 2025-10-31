package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple CLI to manage your tasks",
	Long: `todo is a simple command-line tool to help you manage tasks
using a local CSV file for persistence.`,
}

// Execute is the entrypoint called from main.go
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

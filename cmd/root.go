package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
	rootCmd = &cobra.Command{
		Use:   "template",
		Short: "Template is a modern backend application template",
		Long: `Template - A production-ready backend application template for Go.

This template provides a solid foundation for building scalable backend applications
with best practices, modular architecture, and ready-to-use utilities.

Features:
  - Modular package structure with zero internal dependencies
  - Rate limiting, validation, encryption, and more utilities
  - Database support with migrations
  - Structured logging and error handling
  - HTTP and gRPC support
  - Docker and deployment ready`,
	}
)

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ./config/config.yaml)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	// Will be implemented based on your config package
	if cfgFile != "" {
		// Use config file from the flag
		fmt.Printf("Using config file: %s\n", cfgFile)
	}
}

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Long:  `Print the version information of the application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Template Backend v1.0.0")
		fmt.Println("Build Date: 2026-01-28")
		fmt.Println("Go Version: go1.25.6")
		fmt.Println()
		fmt.Println("For more information visit: https://github.com/yourusername/golang-template")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

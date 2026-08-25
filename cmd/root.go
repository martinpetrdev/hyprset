package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "hyprset",
	Short: "Settings CLI for Hyprland",
}

func init() {
	rootCmd.AddCommand(KeyboardCmd)
	rootCmd.AddCommand(VersionCmd)
	rootCmd.AddCommand(InitCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)

		os.Exit(1)
	}
}

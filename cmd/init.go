package cmd

import (
	"fmt"
	"os"

	"github.com/martinpetrdev/hyprset/internal/hyprland"
	"github.com/spf13/cobra"
)

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize hyprset",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Do you want to initialize hyprset? This will create a new file and override your hyprland settings with hyprset defaults, which you may need to change via hyprset after this operation. (y/N) ")

		var input string
		_, err := fmt.Scanln(&input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading input: %s", err)
			os.Exit(1)
		}

		if input != "y" {
			fmt.Println("Aborting initialization.")
			os.Exit(0)
		}

		hyprconfig, err := hyprland.NewHyprconfig()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating hyprconfig: %s", err)
			os.Exit(1)
		}

		err = hyprconfig.Save()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving hyprconfig: %s", err)
			os.Exit(1)
		}

		fmt.Println("Hyprset initialized successfully. Please add `require(\"hyprset\")` at the end of your hyprland config file.")
	},
}

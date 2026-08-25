package cmd

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/martinpetrdev/hyprset/internal/hyprland"
	"github.com/spf13/cobra"
)

var KeyboardCmd = &cobra.Command{
	Use:   "keyboard",
	Short: "Manage keyboard settings",
}

var KeyboardLayoutCmd = &cobra.Command{
	Use:   "layout",
	Short: "Manage keyboard layouts",
}

var KeyboardLayoutSetCmd = &cobra.Command{
	Use:   "set [layout id]",
	Short: "Set active keyboard layout",
	Args:  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		config, err := hyprland.NewHyprconfig()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error loading hyprland config:", err)
			os.Exit(1)
		}

		// TODO: Add validation (xkb)
		config.Config.Input.KbLayout = args[0]

		err = config.Save()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error saving hyprland config:", err)
			os.Exit(1)
		}
	},
}

var KeyboardLayoutGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get active keyboard layout",
	Run: func(cmd *cobra.Command, args []string) {
		config, err := hyprland.NewHyprconfig()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error loading hyprland config:", err)
			os.Exit(1)
		}

		fmt.Println(config.Config.Input.KbLayout)
	},
}

var KeyboardLayoutToggleCmd = &cobra.Command{
	Use:   "toggle [layout id 1],[layout id 2],...",
	Short: "Toggle between keyboard layouts",
	Run: func(cmd *cobra.Command, args []string) {
		config, err := hyprland.NewHyprconfig()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error loading hyprland config:", err)
			os.Exit(1)
		}

		// TODO: Validate layout ids (xkb)
		layoutList := strings.Split(args[0], ",")
		activeLayout := config.Config.Input.KbLayout
		activeLayoutIndex := slices.Index(layoutList, activeLayout)

		nextIndex := (activeLayoutIndex + 1) % len(layoutList)
		newLayout := layoutList[nextIndex]
		config.Config.Input.KbLayout = newLayout

		err = config.Save()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error saving hyprland config:", err)
			os.Exit(1)
		}

		fmt.Println(config.Config.Input.KbLayout)
	},
}

func init() {
	KeyboardCmd.AddCommand(KeyboardLayoutCmd)

	KeyboardLayoutCmd.AddCommand(KeyboardLayoutSetCmd)
	KeyboardLayoutCmd.AddCommand(KeyboardLayoutGetCmd)
	KeyboardLayoutCmd.AddCommand(KeyboardLayoutToggleCmd)
}

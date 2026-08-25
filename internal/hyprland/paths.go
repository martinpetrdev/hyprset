package hyprland

import (
	"os"
	"path"
)

// GetHyprlandConfigPath returns the hyprland config path, which is usually ~/.config/hypr/hyprland.lua
// TODO: Make this configurable
func GetHyprlandConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return path.Join(home, ".config/hypr/hyprland.lua"), nil
}

func GetHyprsetHyprlandConfigPath() (string, error) {
	hyprconfigPath, err := GetHyprlandConfigPath()
	if err != nil {
		return "", err
	}

	return path.Join(path.Dir(hyprconfigPath), "hyprset.lua"), nil
}

func GetHyprsetConfigPath() (string, error) {
	hyprconfigPath, err := GetHyprlandConfigPath()
	if err != nil {
		return "", err
	}

	return path.Join(path.Dir(hyprconfigPath), "hyprset.json"), nil
}

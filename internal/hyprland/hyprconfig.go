// Package hyprland provides methods and structs to interact with
// hyprland and it's configuration files.
package hyprland

import (
	"encoding/json"
	"os"

	"github.com/martinpetrdev/hyprset/internal/luastr"
)

type HyprlandConfigInput struct {
	KbLayout string `json:"kb_layout"`
}

type HyprlandConfig struct {
	Input *HyprlandConfigInput `json:"input"`
}

type Hyprconfig struct {
	Config         *HyprlandConfig
	luaStringifier *luastr.LuaStringifier
}

func NewHyprconfig() (*Hyprconfig, error) {
	c := &Hyprconfig{
		Config: &HyprlandConfig{
			Input: &HyprlandConfigInput{
				KbLayout: "us",
			},
		},
		luaStringifier: luastr.NewLuaStringifier(),
	}

	err := c.Load()
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Hyprconfig) Save() error {
	err := c.saveJSON()
	if err != nil {
		return err
	}

	err = c.saveLua()
	if err != nil {
		return err
	}

	return nil
}

func (c *Hyprconfig) saveLua() error {
	// Get file path
	filePath, err := GetHyprsetHyprlandConfigPath()
	if err != nil {
		return err
	}

	// Build the string
	str, err := c.buildLuaConfig()
	if err != nil {
		return err
	}

	// Write into the file
	err = os.WriteFile(filePath, []byte(str), 0o644)
	if err != nil {
		return err
	}

	return nil
}

func (c *Hyprconfig) saveJSON() error {
	// Get file path
	filePath, err := GetHyprsetConfigPath()
	if err != nil {
		return err
	}

	// Stringify the config
	json, err := json.MarshalIndent(c.Config, "", "  ")
	if err != nil {
		return err
	}

	// Write into the file
	err = os.WriteFile(filePath, json, 0o644)
	if err != nil {
		return err
	}

	return nil
}

func (c *Hyprconfig) Load() error {
	// Get file path
	filePath, err := GetHyprsetConfigPath()
	if err != nil {
		return err
	}

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil
	}

	// Read the file
	contents, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	// Parse the json
	err = json.Unmarshal(contents, c.Config)
	if err != nil {
		return err
	}

	return nil
}

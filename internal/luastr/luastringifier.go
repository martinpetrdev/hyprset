// Package luastr provides a LuaStringifier struct that implements the Stringer
// interface for converting data to a Hyprland's lua config.
package luastr

import "strings"

type LuaStringifier struct {
	objects []LuaCodeObject
}

func NewLuaStringifier() *LuaStringifier {
	return &LuaStringifier{}
}

func (s *LuaStringifier) String() (string, error) {
	var b strings.Builder

	for _, obj := range s.objects {
		str, err := obj.String()
		if err != nil {
			return "", err
		}

		b.WriteString(str)
		b.WriteString("\n")
	}

	return b.String(), nil
}

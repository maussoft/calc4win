// Package config keeps the settings of calc4win in
// %APPDATA%\calc4win\settings.json.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Modes is the number of calculator modes: standard, scientific and
// programmer, in the order of the View menu.
const Modes = 3

// Precisions are the choices for the number of digits of a number that
// does not end.
var Precisions = []int{32, 64, 128, 256, 512, 1024}

// Settings is everything that is remembered between runs.
type Settings struct {
	Mode      int  `json:"mode"`      // 0 standard, 1 scientific, 2 programmer
	Precision int  `json:"precision"` // digits
	Grouping  bool `json:"digitGrouping"`
	History   bool `json:"history"`
	OnTop     bool `json:"alwaysOnTop"`
	Angle     int  `json:"angle"` // 0 degrees, 1 radians, 2 gradians
	Radix     int  `json:"radix"` // of the programmer mode

	// The window, in pixels. Each mode has its own size, without the
	// history; a width of 0 is the default size.
	X      int        `json:"x"`
	Y      int        `json:"y"`
	Placed bool       `json:"placed"` // X and Y are set
	Width  [Modes]int `json:"width"`
	Height [Modes]int `json:"height"`
}

// Default returns the settings of a first run.
func Default() *Settings {
	return &Settings{Precision: 32, Grouping: true, Radix: 10}
}

// Dir returns the folder of the settings file.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "calc4win"), nil
}

// Load reads the settings; without a readable file it returns the defaults.
func Load(dir string) *Settings {
	s := Default()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	if json.Unmarshal(data, s) != nil {
		return Default()
	}
	d := Default()
	if s.Mode < 0 || s.Mode >= Modes {
		s.Mode = d.Mode
	}
	if s.Angle < 0 || s.Angle > 2 {
		s.Angle = d.Angle
	}
	switch s.Radix {
	case 2, 8, 10, 16:
	default:
		s.Radix = d.Radix
	}
	valid := false
	for _, p := range Precisions {
		valid = valid || p == s.Precision
	}
	if !valid {
		s.Precision = d.Precision
	}
	return s
}

// Save writes the settings.
func (s *Settings) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "settings.json"))
}

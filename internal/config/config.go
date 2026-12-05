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
var Precisions = []int{16, 32, 64, 128, 256, 512, 1024}

// defaultDigits are the digits of the Windows Calculator: 16 in the standard
// mode and 32 in the scientific mode.
var defaultDigits = [2]int{16, 32}

// Settings is everything that is remembered between runs.
type Settings struct {
	Mode int `json:"mode"` // 0 standard, 1 scientific, 2 programmer
	// Formula is for typing a formula that = works out. Without it every key
	// is worked out at once, as in the Windows Calculator.
	Formula bool `json:"formulaInput"`
	// Digits is the number of digits of a number that does not end, in the
	// standard and in the scientific mode. The programmer mode has whole
	// numbers only, which are never rounded.
	Digits   [2]int `json:"digits"`
	Grouping bool   `json:"digitGrouping"`
	History  bool   `json:"history"`
	OnTop    bool   `json:"alwaysOnTop"`
	Angle    int    `json:"angle"` // 0 degrees, 1 radians, 2 gradians
	Radix    int    `json:"radix"` // of the programmer mode
	Bits     int    `json:"bits"`  // of a number in the programmer mode; 0 is no size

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
	return &Settings{Digits: defaultDigits, Grouping: true, Radix: 10}
}

// ModeDigits returns the number of digits for the mode that is set.
func (s *Settings) ModeDigits() int {
	if s.Mode < len(s.Digits) {
		return s.Digits[s.Mode]
	}
	return defaultDigits[1]
}

// SetModeDigits sets the number of digits for the mode that is set.
func (s *Settings) SetModeDigits(digits int) {
	if s.Mode < len(s.Digits) {
		s.Digits[s.Mode] = digits
	}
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
	switch s.Bits {
	case 0, 8, 16, 32, 64, 128:
	default:
		s.Bits = d.Bits
	}
	for i, digits := range s.Digits {
		valid := false
		for _, p := range Precisions {
			valid = valid || p == digits
		}
		if !valid {
			s.Digits[i] = d.Digits[i]
		}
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

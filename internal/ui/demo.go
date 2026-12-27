//go:build windows

package ui

import "github.com/maussoft/calc4win/internal/config"

// With --demo calc4win opens with calculations that are made up, to make a
// screenshot without those of the user. The settings of the user are not
// read, and nothing is saved.

// demoSums are typed at the start, the last one without the =.
const demoSums = "1249.95*12=" + "365*24*60=" + "2^64=" + "(1+5@)/2=" + "2p*6371"

func demoSettings() *config.Settings {
	s := config.Default()
	s.Mode, s.History = 1, true // scientific
	return s
}

func (a *App) demoKeys() {
	for _, ch := range demoSums {
		if c, ok := charKey(ch, a.mode(), a.eng.Radix(), false); ok {
			a.press(c)
		}
	}
}

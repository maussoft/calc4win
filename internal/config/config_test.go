package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	if got := Load(dir); *got != *Default() {
		t.Fatalf("without a file: %+v", got)
	}
	s := Default()
	s.Mode, s.Digits[1], s.Grouping, s.Radix, s.Bits, s.Width[2], s.Placed, s.Formula = 2, 256, false, 16, 64, 480, true, true
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	if got := Load(dir); *got != *s {
		t.Fatalf("got %+v, want %+v", got, s)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{broken"), 0o600)
	if got := Load(dir); *got != *Default() {
		t.Fatalf("with a broken file: %+v", got)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"mode":7,"digits":[33,64],"radix":5,"bits":24,"angle":9,"history":true}`), 0o600)
	if got := Load(dir); got.Mode != 0 || got.Digits != [2]int{16, 64} || got.Radix != 10 || got.Bits != 0 || got.Angle != 0 || !got.History {
		t.Fatalf("with values out of range: %+v", got)
	}
	// The digits of the Windows Calculator, per mode.
	d := Default()
	for mode, want := range []int{16, 32, 32} {
		if d.Mode = mode; d.ModeDigits() != want {
			t.Errorf("mode %d has %d digits", mode, d.ModeDigits())
		}
	}
	d.Mode = 0
	if d.SetModeDigits(128); d.Digits != [2]int{128, 32} {
		t.Errorf("digits %v", d.Digits)
	}
}

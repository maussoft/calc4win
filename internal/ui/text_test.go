package ui

import (
	"strings"
	"testing"

	"github.com/mevdschee/calc4win/internal/calc"
)

func TestGroupNumber(t *testing.T) {
	for _, tc := range []struct {
		in    string
		radix int
		want  string
	}{
		{"0", 10, "0"},
		{"123", 10, "123"},
		{"1234", 10, "1,234"},
		{"-1234567", 10, "-1,234,567"},
		{"123456", 10, "123,456"},
		{"1234.5678", 10, "1,234.5678"},
		{"-0.000123", 10, "-0.000123"},
		{"12345.", 10, "12,345."},
		{"1.2345e+1000", 10, "1.2345e+1000"},
		{"12345e+5", 10, "12,345e+5"},
		{"FF", 16, "FF"},
		{"FFFFF", 16, "F FFFF"},
		{"-DEADBEEF", 16, "-DEAD BEEF"},
		{"11111111", 2, "1111 1111"},
		{"111111111", 2, "1 1111 1111"},
		{"1234567", 8, "1 234 567"},
	} {
		if got := groupNumber(tc.in, tc.radix, true, ".", ","); got != tc.want {
			t.Errorf("groupNumber(%q, %d) = %q, want %q", tc.in, tc.radix, got, tc.want)
		}
	}
	if got := groupNumber("-1234567.5", 10, true, ",", "."); got != "-1.234.567,5" {
		t.Errorf("with a decimal comma: %q", got)
	}
	if got := groupNumber("1234567.5", 10, false, ",", "."); got != "1234567,5" {
		t.Errorf("without grouping: %q", got)
	}
	if got := groupNumber("DEADBEEF", 16, false, ".", ","); got != "DEADBEEF" {
		t.Errorf("hex without grouping: %q", got)
	}
	for in, want := range map[string]int{"0": 1, "-1234.5": 5, "1.5e+100": 2, "-12": 2} {
		if got := digitCount(in, 10); got != want {
			t.Errorf("digitCount(%q) = %d, want %d", in, got, want)
		}
	}
	if got := digitCount("DEADBEEF", 16); got != 8 {
		t.Errorf("digitCount in hex = %d", got)
	}
}

func TestCharKey(t *testing.T) {
	for _, tc := range []struct {
		ch    rune
		mode  calc.Mode
		radix int
		ctrl  bool
		want  calc.Cmd
	}{
		{'7', calc.Standard, 10, false, calc.Digit7},
		{'+', calc.Standard, 10, false, calc.Add},
		{'%', calc.Standard, 10, false, calc.Percent},
		{'%', calc.Scientific, 10, false, calc.Percent},
		{'y', calc.Programmer, 10, false, calc.Pow},
		{'%', calc.Programmer, 10, false, calc.Mod},
		{'^', calc.Scientific, 10, false, calc.Pow},
		{'^', calc.Programmer, 10, false, calc.Xor},
		{'^', calc.Standard, 10, false, calc.None},
		{'s', calc.Scientific, 10, false, calc.Sin},
		{'S', calc.Scientific, 10, false, calc.Asin},
		{'s', calc.Scientific, 10, true, calc.Sinh},
		{'S', calc.Scientific, 10, true, calc.Asinh},
		{'s', calc.Standard, 10, false, calc.None},
		{'Q', calc.Standard, 10, false, calc.Sqr},
		{'e', calc.Programmer, 16, false, calc.DigitE},
		{'E', calc.Programmer, 10, false, calc.DigitE},
		{'E', calc.Scientific, 10, false, calc.Euler},
		{'e', calc.Scientific, 10, false, calc.None},
		{',', calc.Standard, 10, false, calc.Point},
		{'\r', calc.Standard, 10, false, calc.Equals},
		{0x1B, calc.Programmer, 2, false, calc.Clear},
		{'\b', calc.Scientific, 10, false, calc.Back},
		{'(', calc.Standard, 10, false, calc.None},
		{'<', calc.Programmer, 10, false, calc.Lsh},
		{'j', calc.Programmer, 16, false, calc.RoL},
		{'k', calc.Programmer, 16, false, calc.RoR},
		{'J', calc.Programmer, 16, false, calc.RcL},
		{'K', calc.Programmer, 16, false, calc.RcR},
		{'j', calc.Scientific, 10, false, calc.None},
	} {
		got, ok := charKey(tc.ch, tc.mode, tc.radix, tc.ctrl)
		if got != tc.want || ok != (tc.want != calc.None) {
			t.Errorf("charKey(%q, mode %d, ctrl %v) = %v, %v", tc.ch, tc.mode, tc.ctrl, got, ok)
		}
	}
}

func TestBitsLabel(t *testing.T) {
	var got []string
	for _, bits := range bitSizes {
		got = append(got, bitsLabel(bits))
	}
	if want := "8 bit, 16 bit, 32 bit, 64 bit, 128 bit, ∞ bit"; strings.Join(got, ", ") != want {
		t.Errorf("the sizes are %s, want %s", strings.Join(got, ", "), want)
	}
}

// paste types text into a calculator and returns the display.
func paste(mode calc.Mode, radix int, dec, sep rune, text string) string {
	return pasteSized(mode, radix, 0, dec, sep, text)
}

// pasteSized does so in a programmer mode with numbers of a size in bits.
func pasteSized(mode calc.Mode, radix, bits int, dec, sep rune, text string) string {
	e := calc.New(mode, nil, 32)
	e.Process(map[int]calc.Cmd{2: calc.Bin, 8: calc.Oct, 10: calc.Dec, 16: calc.Hex}[radix])
	e.Process(calc.BitsCmd(bits))
	e.Paste(pasteKeys(text, mode, radix, dec, sep))
	if e.Err() != "" {
		return e.Err()
	}
	return e.Text()
}

func TestPaste(t *testing.T) {
	for _, tc := range []struct {
		mode     calc.Mode
		radix    int
		dec, sep rune
		text     string
		want     string
	}{
		{calc.Standard, 10, '.', ',', "42", "42"},
		{calc.Standard, 10, '.', ',', "  1,234,567.89\r\n", "1234567.89"},
		{calc.Standard, 10, '.', ',', "-12.5", "-12.5"},
		{calc.Standard, 10, '.', ',', "−12.5", "-12.5"},
		{calc.Standard, 10, '.', ',', "1,234", "1234"},
		{calc.Standard, 10, '.', ',', "3,14", "3.14"},
		{calc.Standard, 10, '.', ',', "1,5", "1.5"},
		{calc.Standard, 10, '.', ',', "1 234 567", "1234567"},
		{calc.Standard, 10, '.', ',', "1_000_000", "1000000"},
		{calc.Standard, 10, '.', ',', ".5", "0.5"},
		{calc.Standard, 10, '.', ',', "5.", "5"},
		{calc.Standard, 10, '.', ',', "€ 19.99", "19.99"},
		{calc.Standard, 10, '.', ',', "abc", "0"},
		{calc.Standard, 10, '.', ',', "2+3=", "5"},
		{calc.Standard, 10, '.', ',', "2 * -3 =", "-6"},
		{calc.Standard, 10, '.', ',', "10 - 4 =", "6"},
		{calc.Standard, 10, '.', ',', "10-4=", "6"},
		{calc.Standard, 10, '.', ',', "1.5e3", "1.5e+3"},
		{calc.Standard, 10, '.', ',', "1.5E-3 =", "0.0015"},
		{calc.Standard, 10, '.', ',', "6.02e+23=", "602000000000000000000000"},
		// A decimal comma, as in the Netherlands.
		{calc.Standard, 10, ',', '.', "1.234.567,89", "1234567.89"},
		{calc.Standard, 10, ',', '.', "3,14", "3.14"},
		{calc.Standard, 10, ',', '.', "3.14", "3.14"},
		{calc.Standard, 10, ',', '.', "1.234", "1234"},
		{calc.Standard, 10, ',', '.', "1.2345", "1.2345"},
		{calc.Standard, 10, ',', '.', "1,234.5", "1234.5"},
		{calc.Standard, 10, ',', '.', "0.5", "0.5"},
		{calc.Standard, 10, ',', ' ', "1 234,5", "1234.5"},
		{calc.Standard, 10, ',', ' ', "1.5", "1.5"},
		{calc.Scientific, 10, '.', ',', "(1+2)*3^2=", "27"},
		{calc.Scientific, 10, '.', ',', "2 × 3 ÷ 4 =", "1.5"},
		{calc.Scientific, 10, '.', ',', "sin(30)", "30"},
		{calc.Programmer, 16, '.', ',', "0xFF", "FF"},
		{calc.Programmer, 16, '.', ',', "ff", "FF"},
		{calc.Programmer, 16, '.', ',', "DEAD BEEF", "DEADBEEF"},
		{calc.Programmer, 16, '.', ',', "-0x10", "-10"},
		{calc.Programmer, 16, '.', ',', "0xFF & 0x0F =", "F"},
		{calc.Programmer, 2, '.', ',', "0b1010_1010", "10101010"},
		{calc.Programmer, 8, '.', ',', "0o777", "777"},
		{calc.Programmer, 10, '.', ',', "0xFF", "0"},
		{calc.Programmer, 10, '.', ',', "3.99", "3"},
		{calc.Programmer, 10, '.', ',', "1,234", "1234"},
		{calc.Programmer, 10, '.', ',', "7/2=", "3"},
		{calc.Programmer, 10, '.', ',', "1 << 4", "4"},
		{calc.Programmer, 10, '.', ',', "340282366920938463463374607431768211456", "340282366920938463463374607431768211456"},
	} {
		if got := paste(tc.mode, tc.radix, tc.dec, tc.sep, tc.text); got != tc.want {
			t.Errorf("paste %q (mode %d, base %d, decimal %q): %s, want %s", tc.text, tc.mode, tc.radix, tc.dec, got, tc.want)
		}
	}
	// Numbers of a size.
	for _, tc := range []struct {
		radix, bits int
		text, want  string
	}{
		{16, 8, "0xFF", "FF"},
		{16, 8, "-0x10", "F0"},
		{16, 16, "0xFF + 1 =", "100"},
		{16, 8, "0xFF + 1 =", "0"},
		{10, 8, "-128", "-128"},
		{10, 8, "127", "127"},
		{10, 8, "100 + 100 =", "-56"},
		// A number that does not fit is cut to size, not to its first digits.
		{10, 8, "200 + 100 =", "44"},
		{10, 8, "200", "-56"},
		{10, 8, "-200", "56"},
		{10, 16, "70000 - 1 =", "4463"},
		{16, 8, "0x1FF", "FF"},
		{16, 8, "100 + 100 =", "0"},
		{16, 8, "1234 + 1 =", "35"},
		{2, 8, "111100001111", "1111"},
		{10, 64, "-9223372036854775808", "-9223372036854775808"},
		{2, 8, "0b1000_0001", "10000001"},
	} {
		if got := pasteSized(calc.Programmer, tc.radix, tc.bits, '.', ',', tc.text); got != tc.want {
			t.Errorf("paste %q (base %d, %d bits): %s, want %s", tc.text, tc.radix, tc.bits, got, tc.want)
		}
	}
	long := strings.Repeat("9", 5000)
	if got := paste(calc.Standard, 10, '.', ',', long+" + 1 ="); got != "1"+strings.Repeat("0", 5000) {
		t.Errorf("a long number: %d digits", len(got))
	}
}

func TestFormulaText(t *testing.T) {
	for _, tc := range []struct {
		mode     calc.Mode
		radix    calc.Cmd
		in, want string
	}{
		{calc.Scientific, calc.Dec, "1234567.12345+12", "1.234.567,12345+12"},
		{calc.Scientific, calc.Dec, "2×1000sin 3000", "2×1.000sin 3.000"},
		{calc.Scientific, calc.Dec, "", ""},
		{calc.Programmer, calc.Hex, "DEADBEEF AND 12345", "DEAD BEEF AND 1 2345"},
	} {
		f := calc.NewFormula(tc.mode, nil, 32)
		f.Process(tc.radix)
		f.Insert(tc.in)
		shown, pos := formulaText(f, true, ",", ".")
		if string(shown) != tc.want {
			t.Errorf("%q is shown as %q, want %q", tc.in, string(shown), tc.want)
		}
		if len(pos) != len(f.Runes())+1 || pos[len(pos)-1] != len(shown) {
			t.Fatalf("%q: positions %v", tc.in, pos)
		}
		for i, r := range f.Runes() {
			if got := shown[pos[i]]; got != r && r != '.' {
				t.Errorf("%q: character %d is %q, want %q", tc.in, i, got, r)
			}
		}
	}
	f := calc.NewFormula(calc.Standard, nil, 32)
	f.Insert("0−1234567")
	f.Process(calc.Equals)
	if shown, _ := formulaText(f, true, ".", ","); string(shown) != "−1,234,567" {
		t.Errorf("a negative outcome: %q", string(shown))
	}
}

func TestPasteFormula(t *testing.T) {
	for _, tc := range []struct {
		mode     calc.Mode
		radix    int
		dec, sep rune
		text     string
		want     string
		solve    bool
	}{
		{calc.Standard, 10, '.', ',', " 1,234,567.89\r\n", "1234567.89", false},
		{calc.Standard, 10, ',', '.', "1.234,5 * 2 =", "1234.5 × 2", true},
		{calc.Standard, 10, '.', ',', "-12.5", "−12.5", false},
		{calc.Scientific, 10, '.', ',', "sin(30)/2**3", "sin(30)÷2^3", false},
		{calc.Scientific, 10, '.', ',', "1.5e-3", "1.5×10⁻³", false},
		{calc.Scientific, 10, '.', ',', "6/1.5e3", "6÷(1.5×10³)", false},
		{calc.Scientific, 10, '.', ',', "€ 19.99", "19.99", false},
		{calc.Programmer, 16, '.', ',', "0xFF and 0x0f", "FF and 0F", false},
		{calc.Programmer, 16, '.', ',', "1 << 4", "1 << 4", false},
	} {
		got, solve := pasteFormula(tc.text, tc.mode, tc.radix, tc.dec, tc.sep, true)
		if got != tc.want || solve != tc.solve {
			t.Errorf("paste %q: %q, %v, want %q", tc.text, got, solve, tc.want)
		}
	}
}

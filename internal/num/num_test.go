package num

import (
	"math/big"
	"strings"
	"testing"
)

func parse(t *testing.T, s string) Num {
	t.Helper()
	n, err := Parse(s, 10)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return n
}

// eval works out "function argument [argument]", as in reference_test.go.
func eval(t *testing.T, c *Ctx, expr string) (Num, error) {
	t.Helper()
	f := strings.Fields(expr)
	var x, y Num
	if len(f) > 1 {
		x = parse(t, f[1])
	}
	if len(f) > 2 {
		y = parse(t, f[2])
	}
	unit := map[byte]Angle{'d': Degrees, 'r': Radians, 'g': Gradians}[f[0][len(f[0])-1]]
	switch f[0] {
	case "add":
		return c.Add(x, y)
	case "sub":
		return c.Sub(x, y)
	case "mul":
		return c.Mul(x, y)
	case "div":
		return c.Div(x, y)
	case "mod":
		return c.Mod(x, y)
	case "sqrt":
		return c.Sqrt(x)
	case "exp":
		return c.Exp(x)
	case "ln":
		return c.Ln(x)
	case "log":
		return c.Log10(x)
	case "logbase":
		return c.LogBase(x, y)
	case "pow":
		return c.Pow(x, y)
	case "root":
		return c.Root(x, y)
	case "sinr", "sind", "sing":
		return c.Sin(x, unit)
	case "cosr", "cosd", "cosg":
		return c.Cos(x, unit)
	case "tanr", "tand", "tang":
		return c.Tan(x, unit)
	case "asinr", "asind", "asing":
		return c.Asin(x, unit)
	case "acosr", "acosd", "acosg":
		return c.Acos(x, unit)
	case "atanr", "atand", "atang":
		return c.Atan(x, unit)
	case "sinh":
		return c.Sinh(x)
	case "cosh":
		return c.Cosh(x)
	case "tanh":
		return c.Tanh(x)
	case "asinh":
		return c.Asinh(x)
	case "acosh":
		return c.Acosh(x)
	case "atanh":
		return c.Atanh(x)
	case "fact":
		return c.Fact(x)
	case "and":
		return c.And(x, y)
	case "or":
		return c.Or(x, y)
	case "xor":
		return c.Xor(x, y)
	case "not":
		return c.Not(x)
	case "lsh":
		return c.Lsh(x, y)
	case "rsh":
		return c.Rsh(x, y)
	case "pi":
		return c.Pi(), nil
	case "e":
		return c.E(), nil
	}
	t.Fatalf("unknown function in %q", expr)
	return Num{}, nil
}

// TestReference compares every function with mpmath, in all digits that
// are shown, at the default precision and at higher ones.
func TestReference(t *testing.T) {
	for _, digits := range []int{32, 100, 5, 120} {
		c := &Ctx{Digits: digits}
		// The last digit may be off by a half, which is the rounding.
		tol := new(big.Float).SetPrec(600).SetRat(new(big.Rat).SetFrac(big.NewInt(51), pow10(digits+1)))
		for _, ref := range reference {
			got, err := eval(t, c, ref.expr)
			if err != nil {
				t.Errorf("%s at %d digits: %v", ref.expr, digits, err)
				continue
			}
			text := c.Text(got, 10, true)
			g, _, err1 := big.ParseFloat(text, 10, 600, big.ToNearestEven)
			w, _, err2 := big.ParseFloat(ref.want, 10, 600, big.ToNearestEven)
			if err1 != nil || err2 != nil {
				t.Fatalf("%s: cannot parse %q or %q", ref.expr, text, ref.want)
			}
			diff := new(big.Float).Sub(g, w)
			diff.Quo(diff.Abs(diff), new(big.Float).Abs(w))
			if diff.Cmp(tol) > 0 {
				t.Errorf("%s at %d digits:\n got %s\nwant %s", ref.expr, digits, text, ref.want)
			}
		}
	}
}

// TestExact has the results that are fractions, and how they are written.
func TestExact(t *testing.T) {
	c := &Ctx{Digits: 32}
	for _, tc := range []struct{ expr, want string }{
		{"add 0.1 0.2", "0.3"},
		{"sub 1 0.9", "0.1"},
		{"mul 1.1 1.1", "1.21"},
		{"div 1 3", "0.33333333333333333333333333333333"},
		{"div 2 3", "0.66666666666666666666666666666667"},
		{"div 10 3", "3.3333333333333333333333333333333"},
		{"div 1 30", "0.03333333333333333333333333333333"},
		{"div 1 300", "0.00333333333333333333333333333333"},
		{"div 1 3000", "3.3333333333333333333333333333333e-4"},
		{"div 2 30", "0.06666666666666666666666666666667"},
		{"div 1 1024", "0.0009765625"},
		{"div 1 8", "0.125"},
		{"div -7 2", "-3.5"},
		{"div 1e40 3", "3.3333333333333333333333333333333e+39"},
		{"div 1e31 3", "3333333333333333333333333333333.3"},
		{"div 1e32 3", "33333333333333333333333333333333"},
		{"div 1e33 3", "3.3333333333333333333333333333333e+32"},
		{"div 123456789012345678901234567890123456789 1000", "123456789012345678901234567890123456.789"},
		{"pow 2 100", "1267650600228229401496703205376"},
		{"pow 2 -4", "0.0625"},
		{"pow 2 -70", "0.0000000000000000000008470329472543003390683225006796419620513916015625"},
		{"pow 10 -40", "1e-40"},
		{"pow 0.5 3", "0.125"},
		{"pow -2 3", "-8"},
		{"pow -2 -3", "-0.125"},
		{"pow 0 0", "1"},
		{"pow 5 0", "1"},
		{"pow 0 5", "0"},
		{"pow 4 0.5", "2"},
		{"pow 8 -0.5", "0.35355339059327376220042218105242"},
		{"pow 2.25 0.5", "1.5"},
		{"pow 2.25 1.5", "3.375"},
		{"pow 1 123456789012345678901234567890", "1"},
		{"pow -1 123456789012345678901234567891", "-1"},
		{"pow 2 4194303", ""},
		{"sqrt 0", "0"},
		{"sqrt 16", "4"},
		{"sqrt 0.25", "0.5"},
		{"sqrt 1e100", "100000000000000000000000000000000000000000000000000"},
		{"sqrt 152415787532388367501905199875019052100", "12345678901234567890"},
		{"root 27 3", "3"},
		{"root -27 3", "-3"},
		{"root 1024 10", "2"},
		{"root 0.001 3", "0.1"},
		{"root 16 -2", "0.25"},
		{"exp 0", "1"},
		{"ln 1", "0"},
		{"log 1000", "3"},
		{"log 0.001", "-3"},
		{"log 1", "0"},
		{"log 1e500", "500"},
		{"logbase 1024 2", "10"},
		{"logbase 0.125 2", "-3"},
		{"logbase 81 3", "4"},
		{"sind 0", "0"},
		{"sind 30", "0.5"},
		{"sind 90", "1"},
		{"sind 150", "0.5"},
		{"sind 180", "0"},
		{"sind 210", "-0.5"},
		{"sind 270", "-1"},
		{"sind -30", "-0.5"},
		{"sind 36000000000000000000000000000000000030", "0.5"},
		{"cosd 0", "1"},
		{"cosd 60", "0.5"},
		{"cosd 90", "0"},
		{"cosd 120", "-0.5"},
		{"cosd 180", "-1"},
		{"cosd 270", "0"},
		{"cosd -60", "0.5"},
		{"tand 0", "0"},
		{"tand 45", "1"},
		{"tand 135", "-1"},
		{"tand 180", "0"},
		{"tand 225", "1"},
		{"tand -45", "-1"},
		{"sing 100", "1"},
		{"cosg 200", "-1"},
		{"tang 50", "1"},
		{"sinr 0", "0"},
		{"cosr 0", "1"},
		{"asind 0.5", "30"},
		{"asind -1", "-90"},
		{"acosd 0.5", "60"},
		{"acosd -0.5", "120"},
		{"acosd 0", "90"},
		{"acosd -1", "180"},
		{"acosd 1", "0"},
		{"atand 1", "45"},
		{"atand -1", "-45"},
		{"asing 1", "100"},
		{"atang 1", "50"},
		{"acosr 1", "0"},
		{"sinh 0", "0"},
		{"cosh 0", "1"},
		{"acosh 1", "0"},
		{"fact 0", "1"},
		{"fact 5", "120"},
		{"fact 25", "15511210043330985984000000"},
		{"mod 7 3", "1"},
		{"mod -7 3", "2"},
		{"mod 7 -3", "-2"},
		{"mod 7.5 2", "1.5"},
		{"mod -7.5 2", "0.5"},
	} {
		got, err := eval(t, c, tc.expr)
		if err != nil {
			t.Errorf("%s: %v", tc.expr, err)
			continue
		}
		if !got.Exact() && tc.expr != "pow 8 -0.5" {
			t.Errorf("%s: not exact", tc.expr)
		}
		if text := c.Text(got, 10, false); tc.want != "" && text != tc.want {
			t.Errorf("%s = %s, want %s", tc.expr, text, tc.want)
		}
	}
}

// TestApprox has approximations that come back to whole numbers.
func TestApprox(t *testing.T) {
	c := &Ctx{Digits: 32}
	must := func(n Num, err error) Num {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	text := func(n Num) string { return c.Text(n, 10, false) }
	root2 := must(c.Sqrt(Int(2)))
	two := must(c.Mul(root2, root2))
	if got := text(two); got != "2" {
		t.Errorf("√2 × √2 = %s", got)
	}
	if got := must(c.Sub(two, Int(2))); got.Sign() != 0 {
		t.Errorf("√2 × √2 - 2 = %s", text(got))
	}
	if got := text(must(c.Sin(c.Pi(), Radians))); got != "0" {
		t.Errorf("sin π = %s", got)
	}
	if got := text(must(c.Cos(c.Pi(), Radians))); got != "-1" {
		t.Errorf("cos π = %s", got)
	}
	halfPi := must(c.Div(c.Pi(), Int(2)))
	if got := text(must(c.Sin(halfPi, Radians))); got != "1" {
		t.Errorf("sin π/2 = %s", got)
	}
	if _, err := c.Tan(halfPi, Radians); err != ErrDomain {
		t.Errorf("tan π/2: %v", err)
	}
	if got := text(must(c.Ln(c.E()))); got != "1" {
		t.Errorf("ln e = %s", got)
	}
	if got := text(must(c.Exp(must(c.Ln(Int(10)))))); got != "10" {
		t.Errorf("e^ln 10 = %s", got)
	}
	if got := text(must(c.Pow(must(c.Pow(Int(2), Frac(1, 3))), Int(3)))); got != "2" {
		t.Errorf("(2^⅓)³ = %s", got)
	}
	if got := text(c.Pi()); got != "3.1415926535897932384626433832795" {
		t.Errorf("π = %s", got)
	}
	if got := text(c.E()); got != "2.7182818284590452353602874713527" {
		t.Errorf("e = %s", got)
	}
	big := must(c.Exp(Int(1000)))
	if got := text(big); got != "1.9700711140170469938888793522433e+434" {
		t.Errorf("e^1000 = %s", got)
	}
	if got := text(must(c.Exp(Int(-1000)))); got != "5.0759588975494567652918094795743e-435" {
		t.Errorf("e^-1000 = %s", got)
	}
	// Too large to keep in full: an approximation with an exponent.
	if got := text(must(c.Pow(Int(10), Int(10000000)))); got != "1e+10000000" {
		t.Errorf("10^10000000 = %s", got)
	}
	if got := text(must(c.Fact(Int(1000000)))); got != "8.2639316883312400623766461031727e+5565708" {
		t.Errorf("1000000! = %s", got)
	}
	huge := must(c.Pow(Int(10), Int(300000000)))
	if got := text(must(c.Mul(huge, Int(3)))); got != "3e+300000000" {
		t.Errorf("3 × 10^300000000 = %s", got)
	}
	if got := text(must(c.Div(Int(1), huge))); got != "1e-300000000" {
		t.Errorf("1 / 10^300000000 = %s", got)
	}
	if r := c.Rand(); r.Sign() < 0 || Cmp(r, Int(1)) >= 0 || !r.Exact() {
		t.Errorf("rand = %s", text(r))
	}
}

func TestErrors(t *testing.T) {
	c := &Ctx{Digits: 32}
	for expr, want := range map[string]error{
		"div 1 0":                ErrDivideByZero,
		"div 0 0":                ErrUndefined,
		"mod 5 0":                ErrUndefined,
		"sqrt -1":                ErrDomain,
		"ln 0":                   ErrDomain,
		"ln -1":                  ErrDomain,
		"log -5":                 ErrDomain,
		"logbase 8 1":            ErrDivideByZero,
		"logbase 8 -2":           ErrDomain,
		"pow 0 -1":               ErrDivideByZero,
		"pow -8 0.5":             ErrDomain,
		"pow -8 0.25":            ErrDomain,
		"root 5 0":               ErrDivideByZero,
		"root -16 4":             ErrDomain,
		"tand 90":                ErrDomain,
		"tand 270":               ErrDomain,
		"tang 100":               ErrDomain,
		"asinr 1.5":              ErrDomain,
		"acosd -2":               ErrDomain,
		"acosh 0.5":              ErrDomain,
		"atanh 1":                ErrDomain,
		"atanh -1":               ErrDomain,
		"fact -1":                ErrDomain,
		"fact -5":                ErrDomain,
		"exp 10000000000":        ErrOverflow,
		"exp -10000000000":       ErrOverflow,
		"pow 10 1e30":            ErrOverflow,
		"fact 1e30":              ErrOverflow,
		"fact 100000000000":      ErrOverflow,
		"lsh 1 5000000":          ErrOverflow,
		"lsh 1 1e30":             ErrOverflow,
		"sinr 1e30000":           ErrDomain,
		"pow 10 3000000000":      ErrOverflow,
		"pow 1e99999 1000000000": ErrOverflow,
	} {
		if _, err := eval(t, c, expr); err != want {
			t.Errorf("%s: %v, want %v", expr, err, want)
		}
	}
	if _, err := Parse("1e100000", 10); err != ErrOverflow {
		t.Errorf("Parse: %v", err)
	}
	if _, err := Parse("12G", 16); err != ErrDomain {
		t.Errorf("Parse: %v", err)
	}
}

// TestInteger is the arithmetic of the programmer mode: whole numbers of
// any size, where a negative number has endless ones in front.
func TestInteger(t *testing.T) {
	c := &Ctx{Digits: 32, Integer: true}
	for _, tc := range []struct{ expr, want string }{
		{"div 7 2", "3"},
		{"div -7 2", "-3"},
		{"div 7 -2", "-3"},
		{"mod 7 2", "1"},
		{"mod -7 2", "-1"},
		{"mod 7 -2", "1"},
		{"and 12 10", "8"},
		{"or 12 10", "14"},
		{"xor 12 10", "6"},
		{"not 0", "-1"},
		{"not -1", "0"},
		{"not 255", "-256"},
		{"and -1 255", "255"},
		{"and -256 4095", "3840"},
		{"or -256 15", "-241"},
		{"xor -1 5", "-6"},
		{"lsh 1 100", "1267650600228229401496703205376"},
		{"lsh -3 2", "-12"},
		{"lsh 5 -1", "2"},
		{"rsh 1267650600228229401496703205376 100", "1"},
		{"rsh -1 5", "-1"},
		{"rsh -16 2", "-4"},
		{"rsh -17 2", "-5"},
		{"rsh 5 1e30", "0"},
		{"rsh -5 1e30", "-1"},
		{"rsh 3 -2", "12"},
		{"pow 2 64", "18446744073709551616"},
		{"pow 2 128", "340282366920938463463374607431768211456"},
		{"pow 2 -1", "0"},
		{"pow -1 -3", "-1"},
		{"pow 1 -3", "1"},
		{"pow 7 0", "1"},
		{"fact 20", "2432902008176640000"},
		{"mul 18446744073709551616 18446744073709551616", "340282366920938463463374607431768211456"},
		{"sub 0 1", "-1"},
	} {
		got, err := eval(t, c, tc.expr)
		if err != nil {
			t.Errorf("%s: %v", tc.expr, err)
			continue
		}
		if text := c.Text(got, 10, false); text != tc.want {
			t.Errorf("%s = %s, want %s", tc.expr, text, tc.want)
		}
	}
	for expr, want := range map[string]error{
		"div 1 0":         ErrDivideByZero,
		"div 0 0":         ErrUndefined,
		"mod 1 0":         ErrUndefined,
		"pow 2 5000000":   ErrOverflow,
		"pow 0 -1":        ErrDivideByZero,
		"lsh 1 4194304":   ErrOverflow,
		"fact 300000":     ErrOverflow,
		"fact -1":         ErrDomain,
		"pow 3 100000000": ErrOverflow,
	} {
		if _, err := eval(t, c, expr); err != want {
			t.Errorf("%s: %v, want %v", expr, err, want)
		}
	}
	// A product that no longer fits is an overflow, not an approximation.
	big, err := c.Lsh(Int(1), Int(MaxBits-2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Mul(big, big); err != ErrOverflow {
		t.Errorf("overflow: %v", err)
	}
	if _, err := c.Add(big, big); err != nil {
		t.Errorf("no overflow yet: %v", err)
	}
}

func TestText(t *testing.T) {
	c := &Ctx{Digits: 32}
	n := parse(t, "255")
	for base, want := range map[int]string{2: "11111111", 8: "377", 10: "255", 16: "FF"} {
		if got := c.Text(n, base, false); got != want {
			t.Errorf("255 in base %d = %s", base, got)
		}
	}
	if got := c.Text(Neg(n), 16, false); got != "-FF" {
		t.Errorf("-255 in hex = %s", got)
	}
	for _, s := range []string{"-FF", "0", "DEADBEEFDEADBEEFDEADBEEFDEADBEEFDEADBEEF"} {
		v, err := Parse(s, 16)
		if err != nil || c.Text(v, 16, false) != s {
			t.Errorf("hex %s: %v, %s", s, err, c.Text(v, 16, false))
		}
	}
	for in, want := range map[string]string{
		"0":           "0",
		"-0":          "0",
		"0.5":         "0.5",
		"-.5":         "-0.5",
		"5.":          "5",
		"1.50":        "1.5",
		"1e3":         "1000",
		"1.5e+3":      "1500",
		"1.5e-3":      "0.0015",
		"12.345e1":    "123.45",
		"1e-33":       "0.000000000000000000000000000000001",
		"1e-34":       "1e-34",
		"1.25e-40":    "1.25e-40",
		"-6.626e-34":  "-6.626e-34",
		"1e40":        "10000000000000000000000000000000000000000",
		"0.000123":    "0.000123",
		"99999.99999": "99999.99999",
		"1.00000000000000000000000000000000000000000000000001": "1.00000000000000000000000000000000000000000000000001",
	} {
		if got := c.Text(parse(t, in), 10, false); got != want {
			t.Errorf("%s is shown as %s, want %s", in, got, want)
		}
	}
	// F-E: always an exponent, rounded to the digits.
	for in, want := range map[string]string{
		"0":       "0",
		"1":       "1e+0",
		"1500":    "1.5e+3",
		"-0.0015": "-1.5e-3",
		"123456789012345678901234567890123456789": "1.2345678901234567890123456789012e+38",
		"99999999999999999999999999999999999":     "1e+35",
	} {
		if got := c.Text(parse(t, in), 10, true); got != want {
			t.Errorf("%s with F-E is %s, want %s", in, got, want)
		}
	}
	// Rounding that carries.
	c5 := &Ctx{Digits: 5}
	for in, want := range map[string]string{"div 2 3": "0.66667", "div 99999.7 1": "99999.7", "div 999998 7": "1.4286e+5", "div 9999995 7": "1.4286e+6", "div 99999 7": "14286", "div 99999.5 3": "33333"} {
		got, _ := eval(t, c5, in)
		if text := c5.Text(got, 10, false); text != want {
			t.Errorf("%s at 5 digits = %s, want %s", in, text, want)
		}
	}
}

func TestParts(t *testing.T) {
	c := &Ctx{Digits: 32}
	for in, want := range map[string][4]string{
		"2.5":  {"2", "2", "3", "0.5"},
		"-2.5": {"-2", "-3", "-2", "-0.5"},
		"7":    {"7", "7", "7", "0"},
		"-7":   {"-7", "-7", "-7", "0"},
		"0.25": {"0", "0", "1", "0.25"},
	} {
		n := parse(t, in)
		frac, _ := c.FracPart(n)
		got := [4]string{c.Text(Trunc(n), 10, false), c.Text(Floor(n), 10, false), c.Text(Ceil(n), 10, false), c.Text(frac, 10, false)}
		if got != want {
			t.Errorf("%s: trunc, floor, ceil, frac = %v, want %v", in, got, want)
		}
	}
	root, _ := c.Sqrt(Int(10))
	if got := c.Text(Floor(Neg(root)), 10, false); got != "-4" {
		t.Errorf("floor -√10 = %s", got)
	}
	if Cmp(root, Int(3)) <= 0 || Cmp(root, Frac(317, 100)) >= 0 || Cmp(Neg(root), root) >= 0 {
		t.Error("Cmp with an approximation")
	}
}

// TestLarge works with numbers at the size limit.
func TestLarge(t *testing.T) {
	c := &Ctx{Digits: 32}
	n, err := c.Pow(Int(2), Int(MaxBits-1))
	if err != nil || !n.Exact() {
		t.Fatalf("2^%d: %v", MaxBits-1, err)
	}
	if got := len(c.Text(n, 16, false)); got != MaxBits/4 {
		t.Errorf("%d hex digits", got)
	}
	if got := len(c.Text(n, 10, false)); got != 1262612 {
		t.Errorf("%d decimal digits", got)
	}
	if got := len(c.Text(n, 2, false)); got != MaxBits {
		t.Errorf("%d bits", got)
	}
	f, err := c.Fact(Int(maxExactFact))
	if err != nil || !f.Exact() {
		t.Fatalf("%d!: %v", maxExactFact, err)
	}
	if got := len(c.Text(f, 10, false)); got != 973351 {
		t.Errorf("%d digits in %d!", got, maxExactFact)
	}
	// One step further it becomes an approximation.
	sq, err := c.Mul(n, n)
	if err != nil || sq.Exact() {
		t.Fatalf("square: %v", err)
	}
	if got := c.Text(sq, 10, false); got != "1.0661218558898819681081822315214e+2525222" {
		t.Errorf("square = %s", got)
	}
	// Roots and divisions of long numbers: exact when they come out even.
	sixth, _ := c.Pow(Int(6), Int(700000))
	if r, err := c.Sqrt(sixth); err != nil || !r.Exact() || c.Text(r, 10, true) != "8.662321038099414786669054424986e+272352" {
		t.Errorf("root of 6^700000: %v %s", err, c.Text(r, 10, true))
	}
	if r, err := c.Root(sixth, Int(7)); err != nil || !r.Exact() {
		t.Errorf("7th root of 6^700000: %v", err)
	}
	if r, err := c.Sqrt(c.add(sixth, Int(1))); err != nil || r.Exact() || c.Text(r, 10, true) != "8.662321038099414786669054424986e+272352" {
		t.Errorf("root of 6^700000+1: %v", err)
	}
	fifth, _ := c.Pow(Int(5), Int(600000))
	if r, err := c.Div(sixth, fifth); err != nil || r.Exact() || c.Text(r, 10, false) != "7.4587652578911534459269643542354e+125323" {
		t.Errorf("6^700000 / 5^600000: %v %s", err, c.Text(r, 10, false))
	}
	third6, _ := c.Pow(Int(6), Int(300000))
	if r, err := c.Div(sixth, third6); err != nil || !r.Exact() || !r.IsInt() {
		t.Errorf("6^700000 / 6^300000: %v", err)
	}
	if r, err := c.Mod(sixth, fifth); err != nil || !r.Exact() || r.Sign() <= 0 || Cmp(r, fifth) >= 0 {
		t.Errorf("6^700000 mod 5^600000: %v", err)
	}
	// A fraction with a long denominator still shows its digits.
	third, _ := c.Div(n, Int(3))
	if got := c.Text(third, 10, false); !strings.HasPrefix(got, "3.441772566393146540665199157636") || !strings.HasSuffix(got, "e+1262610") {
		t.Errorf("third = %s", got)
	}
}

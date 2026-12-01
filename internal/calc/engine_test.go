package calc

import (
	"strings"
	"testing"

	"github.com/mevdschee/calc4win/internal/num"
)

// keys are the names of the keys in the tests. A word that is not one of
// them is typed digit by digit.
var keys = map[string]Cmd{
	".": Point, "neg": Sign, "exp": Exp, "back": Back, "C": Clear, "CE": ClearEntry, "=": Equals, "(": OpenParen, ")": CloseParen,
	"+": Add, "-": Sub, "*": Mul, "/": Div, "mod": Mod, "^": Pow, "root": Root, "logy": LogBase,
	"and": And, "or": Or, "xor": Xor, "lsh": Lsh, "rsh": Rsh, "ursh": URsh, "rol": RoL, "ror": RoR, "rcl": RcL, "rcr": RcR,
	"%": Percent, "inv": Recip, "sqr": Sqr, "sqrt": Sqrt, "cube": Cube, "cbrt": CubeRoot, "fact": Fact, "abs": Abs,
	"floor": Floor, "ceil": Ceil, "not": Not, "ln": Ln, "log": Log, "10^": Pow10, "2^": Pow2, "e^": PowE,
	"sin": Sin, "cos": Cos, "tan": Tan, "asin": Asin, "acos": Acos, "atan": Atan,
	"sinh": Sinh, "cosh": Cosh, "tanh": Tanh, "asinh": Asinh, "acosh": Acosh, "atanh": Atanh, "dms": DMS, "degrees": Degrees,
	"pi": Pi, "e": Euler, "mc": MemClear, "mr": MemRecall, "ms": MemStore, "m+": MemAdd, "m-": MemSub,
	"fe": FE, "hex": Hex, "dec": Dec, "oct": Oct, "bin": Bin, "deg": Deg, "rad": Rad, "grad": Grad,
	"any": BitsAny, "8bit": Bits8, "16bit": Bits16, "32bit": Bits32, "64bit": Bits64, "128bit": Bits128,
}

func press(e *Engine, sequence string) {
	for _, word := range strings.Fields(sequence) {
		if c, ok := keys[word]; ok {
			e.Process(c)
			continue
		}
		for _, ch := range word {
			switch {
			case ch == '.':
				e.Process(Point)
			case ch >= '0' && ch <= '9':
				e.Process(Digit0 + Cmd(ch-'0'))
			case ch >= 'A' && ch <= 'F':
				e.Process(DigitA + Cmd(ch-'A'))
			default:
				panic("unknown key in " + word)
			}
		}
	}
}

// display is the number or the error, as the window shows it.
func display(e *Engine) string {
	if e.Err() != "" {
		return e.Err()
	}
	return e.Text()
}

type keyTest struct{ keys, display, expression string }

func run(t *testing.T, mode Mode, tests []keyTest) {
	t.Helper()
	for _, tc := range tests {
		e := New(mode, nil, 32)
		press(e, tc.keys)
		if got := display(e); got != tc.display {
			t.Errorf("%s: display %q, want %q", tc.keys, got, tc.display)
		}
		if got := e.Expression(); tc.expression != "-" && got != tc.expression {
			t.Errorf("%s: expression %q, want %q", tc.keys, got, tc.expression)
		}
	}
}

func TestStandard(t *testing.T) {
	run(t, Standard, []keyTest{
		{"", "0", ""},
		{"12", "12", ""},
		{"007", "7", ""},
		{"1.50", "1.50", ""},
		{".5", "0.5", ""},
		{"1..5", "1.5", ""},
		{"1 + 2 =", "3", "1 + 2 ="},
		{"1 + 2", "2", "1 + "},
		{"1 +", "1", "1 + "},
		// Every operator is worked out at once.
		{"1 + 2 * 3 =", "9", "3 × 3 ="},
		{"1 + 2 *", "3", "3 × "},
		{"10 - 4 - 3 =", "3", "6 - 3 ="},
		{"8 / 2 / 2 =", "2", "4 ÷ 2 ="},
		// = again repeats the operation.
		{"2 + 3 = =", "8", "5 + 3 ="},
		{"2 + 3 = = =", "11", "8 + 3 ="},
		{"2 * 3 = =", "18", "6 × 3 ="},
		{"5 + =", "10", "5 + 5 ="},
		{"5 * =", "25", "5 × 5 ="},
		{"5 =", "5", "5 ="},
		{"5 = =", "5", "5 ="},
		// An operator after an operator replaces it.
		{"3 + - 2 =", "1", "3 - 2 ="},
		{"3 + * / 2 =", "1.5", "3 ÷ 2 ="},
		// A new number after = starts again.
		{"1 + 2 = 4 + 1 =", "5", "4 + 1 ="},
		{"1 + 2 = + 4 =", "7", "3 + 4 ="},
		// Percent.
		{"200 + 10 %", "20", "200 + 20"},
		{"200 + 10 % =", "220", "200 + 20 ="},
		{"200 - 10 % =", "180", "200 - 20 ="},
		{"200 * 10 % =", "20", "200 × 0.1 ="},
		{"200 / 10 % =", "2000", "200 ÷ 0.1 ="},
		{"50 %", "0", "0"},
		// Functions.
		{"9 sqrt", "3", "√(9)"},
		{"2 sqrt", "1.4142135623730950488016887242097", "√(2)"},
		{"2 sqrt sqr", "2", "sqr(√(2))"},
		{"4 inv", "0.25", "1/(4)"},
		{"3 inv", "0.33333333333333333333333333333333", "1/(3)"},
		{"3 inv inv", "3", "1/(1/(3))"},
		{"5 sqr", "25", "sqr(5)"},
		{"1 + 9 sqrt =", "4", "1 + √(9) ="},
		{"1 + 9 sqrt 5 =", "6", "1 + 5 ="},
		{"5 + inv", "0.2", "5 + 1/(5)"},
		{"5 + inv =", "5.2", "5 + 1/(5) ="},
		{"9 sqrt 5", "5", ""},
		{"9 sqrt + 1 =", "4", "√(9) + 1 ="},
		// The sign.
		{"5 neg", "-5", ""},
		{"5 neg neg", "5", ""},
		{"neg 5", "5", ""},
		{"5 + 3 = neg", "-8", "negate(8)"},
		{"5 neg + 3 =", "-2", "-5 + 3 ="},
		{"5 + neg =", "0", "5 + negate(5) ="},
		// Exact fractions.
		{"1 / 3 * 3 =", "1", "0.33333333333333333333333333333333 × 3 ="},
		{"0.1 + 0.2 =", "0.3", "0.1 + 0.2 ="},
		{"1 / 1024 =", "0.0009765625", "1 ÷ 1024 ="},
		{"2 / 3 =", "0.66666666666666666666666666666667", "2 ÷ 3 ="},
		// Clearing.
		{"12 back", "1", ""},
		{"12 back back", "0", ""},
		{"12 back back back 5", "5", ""},
		{"1.5 back back", "1", ""},
		{"1.5 back", "1.", ""},
		{"5 neg back", "0", ""},
		{"5 + back", "5", "5 + "},
		{"5 + 3 = back", "8", "5 + 3 ="},
		{"2 * 3 CE 4 =", "8", "2 × 4 ="},
		{"2 * 3 CE", "0", "2 × "},
		{"2 * 3 C", "0", ""},
		{"2 * 3 C 4 =", "4", "4 ="},
		// Errors stay until C or CE.
		{"1 / 0 =", "Cannot divide by zero", "1 ÷ 0"},
		{"0 / 0 =", "Result is undefined", "0 ÷ 0"},
		{"1 / 0 = 5 + 3", "Cannot divide by zero", "-"},
		{"1 / 0 = C", "0", ""},
		{"1 / 0 = CE 7", "7", ""},
		{"0 inv", "Cannot divide by zero", "1/(0)"},
		{"1 neg sqrt", "Invalid input", "√(-1)"},
		// More digits than any calculator has.
		{"123456789012345678901234567890123456789012345678901234567890 * 10 =", "1234567890123456789012345678901234567890123456789012345678900", "-"},
		{"99999999999999999999999999999999 + 1 =", "100000000000000000000000000000000", "99999999999999999999999999999999 + 1 ="},
		{"1.000000000000000000000000000000000000000000000001 * 2 =", "2.000000000000000000000000000000000000000000000002", "-"},
		{"2 sqr sqr sqr sqr sqr sqr sqr", "340282366920938463463374607431768211456", "-"},
	})
}

// TestStandardDigits has the standard mode with the 16 digits that the
// Windows Calculator has there. Only what does not end is rounded.
func TestStandardDigits(t *testing.T) {
	for keys, want := range map[string]string{
		"1 / 3 =":                     "0.3333333333333333",
		"2 / 3 =":                     "0.6666666666666667",
		"10 / 3 =":                    "3.333333333333333",
		"1 / 3 * 3 =":                 "1",
		"2 sqrt":                      "1.414213562373095",
		"2 sqrt sqr":                  "2",
		"1 / 30000 =":                 "3.333333333333333e-5",
		"100000000000000000000 / 3 =": "3.333333333333333e+19",
		"12345678901234567890 * 10 =": "123456789012345678900",
		"1 / 1024 =":                  "0.0009765625",
		"0.1234567890123456789 * 2 =": "0.2469135780246913578",
		"99999999999999999999 + 1 =":  "100000000000000000000",
	} {
		e := New(Standard, nil, 16)
		press(e, keys)
		if got := display(e); got != want {
			t.Errorf("%s: %s, want %s", keys, got, want)
		}
	}
}

func TestScientific(t *testing.T) {
	run(t, Scientific, []keyTest{
		// The order of operations.
		{"1 + 2 * 3 =", "7", "1 + 2 × 3 ="},
		{"1 + 2 * 3", "3", "1 + 2 × "},
		{"1 + 2 * 3 +", "7", "1 + 2 × 3 + "},
		{"2 * 3 + 4 =", "10", "2 × 3 + 4 ="},
		{"1 + 2 * 3 ^ 2 =", "19", "1 + 2 × 3 ^ 2 ="},
		{"2 ^ 3 ^ 2 =", "64", "2 ^ 3 ^ 2 ="},
		{"2 ^ 10 =", "1024", "2 ^ 10 ="},
		{"10 - 2 - 3 =", "5", "10 - 2 - 3 ="},
		{"2 + 3 = =", "8", "5 + 3 ="},
		// = again repeats the operation that was worked out last.
		{"1 + 2 * 3 = =", "13", "7 + 6 ="},
		// The brackets show what was worked out first.
		{"1 + 2 * + 3 =", "6", "1 + (2 + 3) ="},
		{"1 * 2 + ^ 3 =", "8", "(1 × 2) ^ 3 ="},
		{"7 mod 3 =", "1", "7 Mod 3 ="},
		{"7 neg mod 3 =", "2", "-7 Mod 3 ="},
		// Brackets.
		{"( 1 + 2 ) * 3 =", "9", "(1 + 2) × 3 ="},
		{"( 1 + 2 )", "3", "(1 + 2)"},
		{"2 * ( 3 + 4 ) =", "14", "2 × (3 + 4) ="},
		{"2 ( 3 + 4 ) =", "14", "2 × (3 + 4) ="},
		{"( 2 + 3 ) 4 =", "20", "(2 + 3) × 4 ="},
		{"( 2 + 3 ) ( 4 + 5 ) =", "45", "(2 + 3) × (4 + 5) ="},
		{"2 + ( 3 ) 4 =", "14", "2 + (3) × 4 ="},
		{"1 + ( 2 * ( 3 + 4 =", "15", "1 + (2 × (3 + 4)) ="},
		{"( ( 2 + 3 ) * ( 4 - 1 ) ) ^ 2 =", "225", "((2 + 3) × (4 - 1)) ^ 2 ="},
		{") 5", "5", ""},
		{"1 + ( 2 + 3 ) sqr =", "26", "1 + sqr(2 + 3) ="},
		{"pi ( 2 ) =", "6.283185307179586476925286766559", "-"},
		// Functions.
		{"30 sin", "0.5", "sind(30)"},
		{"60 cos", "0.5", "cosd(60)"},
		{"45 tan", "1", "tand(45)"},
		{"90 tan", "Invalid input", "tand(90)"},
		{"0.5 asin", "30", "asind(0.5)"},
		{"rad 1 sin", "0.8414709848078965066525023216303", "sin(1)"},
		{"rad pi sin", "0", "sin(3.1415926535897932384626433832795)"},
		{"rad pi cos", "-1", "-"},
		{"grad 100 sin", "1", "sing(100)"},
		{"grad 1 atan", "50", "atang(1)"},
		{"1 sinh", "1.1752011936438014568823818505956", "sinh(1)"},
		{"0 acosh", "Invalid input", "acosh(0)"},
		{"5 fact", "120", "fact(5)"},
		{"0.5 fact", "0.88622692545275801364908374167057", "fact(0.5)"},
		{"3 neg fact", "Invalid input", "fact(-3)"},
		{"8 cbrt", "2", "cuberoot(8)"},
		{"3 cube", "27", "cube(3)"},
		{"8 root 3 =", "2", "8 yroot 3 ="},
		{"1024 logy 2 =", "10", "1024 log base 2 ="},
		{"1000 log", "3", "log(1000)"},
		{"e ln", "1", "ln(2.7182818284590452353602874713527)"},
		{"3 10^", "1000", "10^(3)"},
		{"10 2^", "1024", "2^(10)"},
		{"1 e^", "2.7182818284590452353602874713527", "e^(1)"},
		{"2.5 neg abs", "2.5", "abs(-2.5)"},
		{"2.5 neg floor", "-3", "floor(-2.5)"},
		{"2.5 neg ceil", "-2", "ceil(-2.5)"},
		{"12.5 dms", "12.3", "dms(12.5)"},
		{"12.3045 degrees", "12.5125", "degrees(12.3045)"},
		{"2 sqrt sqr - 2 =", "0", "sqr(√(2)) - 2 ="},
		{"0 ln", "Invalid input", "ln(0)"},
		// Numbers with an exponent.
		{"1 exp 3", "1e+3", ""},
		{"1 exp 3 =", "1000", "1000 ="},
		{"1.5 exp 3 neg", "1.5e-3", ""},
		{"1.5 exp 3 neg =", "0.0015", "0.0015 ="},
		{"1 exp 3 back back", "1", ""},
		{"1 exp 123456", "1e+12345", ""},
		{"6.02 exp 23 * 2 =", "1204000000000000000000000", "602000000000000000000000 × 2 ="},
		{"1 exp 40 neg =", "1e-40", "1e-40 ="},
		{"1234.5 fe", "1.2345e+3", ""},
		{"1234.5 fe fe", "1234.5", ""},
		{"fe 2 * 3 =", "6e+0", "2e+0 × 3e+0 ="},
		// Large and small.
		{"100 fact", "93326215443944152681699238856266700490715968264381621468592963895217599993229915608941463976156518286253697920827223758251185210916864000000000000000000000000", "fact(100)"},
		{"2 ^ 200 =", "1606938044258990275541962092341162602522202993782792835301376", "2 ^ 200 ="},
		// A fraction that ends is written out in full.
		{"2 ^ 200 neg =", "6.2230152778611417071440640537801242405902521687211671331011166147896988340353834411839448231257136169569665895551224821247160434722900390625e-61", "2 ^ -200 ="},
		{"2 ^ 200 neg = / 3 =", "2.0743384259537139023813546845934e-61", "-"},
		{"1000 e^", "1.9700711140170469938888793522433e+434", "e^(1000)"},
		{"10 ^ 10 ^ 10 =", "10000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", "10 ^ 10 ^ 10 ="},
		{"1 / 0 = 3 sin", "Cannot divide by zero", "-"},
	})
}

func TestProgrammer(t *testing.T) {
	run(t, Programmer, []keyTest{
		{"7 / 2 =", "3", "7 ÷ 2 ="},
		{"7 neg / 2 =", "-3", "-7 ÷ 2 ="},
		{"7 mod 3 =", "1", "7 % 3 ="},
		{"7 neg mod 3 =", "-1", "-7 % 3 ="},
		{"1 + 2 * 3 =", "7", "1 + 2 × 3 ="},
		{"1.5", "15", ""},
		{"pi", "0", ""},
		{"1 exp 5", "15", ""},
		// The bases.
		{"hex FF", "FF", ""},
		{"hex FF dec", "255", ""},
		{"hex FF oct", "377", ""},
		{"hex FF bin", "11111111", ""},
		{"bin 1012", "101", ""},
		{"oct 789", "7", ""},
		{"1A", "1", ""},
		{"255 hex", "FF", ""},
		{"hex 10 + dec", "16", "16 + "},
		{"hex 10 + 10 = dec", "32", "16 + 16 ="},
		{"hex 10 + 10 = dec bin", "100000", "10000 + 10000 ="},
		{"hex 10 + 10 = dec 5", "5", ""},
		{"2 ^ 64 = hex oct dec", "18446744073709551616", "2 ^ 64 ="},
		{"hex A + B =", "15", "A + B ="},
		{"hex FF neg", "-FF", ""},
		{"255 neg + 0 = hex", "-FF", "-FF + 0 ="},
		{"255 neg + 0 = bin", "-11111111", "-11111111 + 0 ="},
		// The bits. A negative number has endless ones in front.
		{"12 and 10 =", "8", "12 AND 10 ="},
		{"12 or 10 =", "14", "12 OR 10 ="},
		{"12 xor 10 =", "6", "12 XOR 10 ="},
		{"0 not", "-1", "NOT(0)"},
		{"255 not", "-256", "NOT(255)"},
		{"255 not not", "255", "NOT(NOT(255))"},
		{"1 neg and 255 =", "255", "-1 AND 255 ="},
		{"1 lsh 100 =", "1267650600228229401496703205376", "1 Lsh 100 ="},
		{"1 lsh 100 = rsh 99 =", "2", "1267650600228229401496703205376 Rsh 99 ="},
		{"16 neg rsh 2 =", "-4", "-16 Rsh 2 ="},
		{"1 or 2 and 3 =", "3", "1 OR 2 AND 3 ="},
		{"1 + 2 and 3 =", "3", "1 + 2 AND 3 ="},
		{"6 and 3 + 1 =", "4", "6 AND 3 + 1 ="},
		{"( 1 or 2 ) and 3 =", "3", "(1 OR 2) AND 3 ="},
		// No size.
		{"2 ^ 64 =", "18446744073709551616", "2 ^ 64 ="},
		{"2 ^ 64 = hex", "10000000000000000", "2 ^ 40 ="},
		{"2 ^ 128 - 1 = hex", "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF", "2 ^ 80 - 1 ="},
		{"hex FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF + 1 =", "100000000000000000000000000000000", "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF + 1 ="},
		{"hex FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF * FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF =", "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFE00000000000000000000000000000001", "-"},
		{"18446744073709551615 + 1 =", "18446744073709551616", "18446744073709551615 + 1 ="},
		{"2 ^ 1 neg =", "0", "2 ^ -1 ="},
		{"1 / 0 =", "Cannot divide by zero", "1 ÷ 0"},
		{"5 mod 0 =", "Result is undefined", "5 % 0"},
		{"1 lsh 5000000 =", "Overflow", "1 Lsh 5000000"},
	})
}

// TestSized has the programmer mode with numbers of 8 to 128 bits.
func TestSized(t *testing.T) {
	run(t, Programmer, []keyTest{
		// What does not fit is dropped, at every step.
		{"8bit 127 + 1 =", "-128", "127 + 1 ="},
		{"8bit 100 + 100 = / 2 =", "-28", "-56 ÷ 2 ="},
		{"8bit ( 100 + 100 ) / 2 =", "-28", "(100 + 100) ÷ 2 ="},
		{"8bit 7 neg / 2 =", "-3", "-7 ÷ 2 ="},
		{"8bit 12 neg 8 / 1 neg =", "-128", "-128 ÷ -1 ="},
		{"16bit 300 * 300 =", "24464", "300 × 300 ="},
		{"32bit 65536 * 65536 =", "0", "65536 × 65536 ="},
		{"64bit 2 ^ 63 =", "-9223372036854775808", "2 ^ 63 ="},
		{"64bit 2 ^ 64 =", "0", "2 ^ 64 ="},
		{"64bit 9223372036854775807 + 1 =", "-9223372036854775808", "9223372036854775807 + 1 ="},
		{"128bit 2 ^ 127 = hex", "80000000000000000000000000000000", "2 ^ 7F ="},
		{"128bit 2 ^ 128 =", "0", "2 ^ 128 ="},
		// A number that is typed has to fit: with its sign in base 10, as
		// bits in the other bases.
		{"8bit 127", "127", ""},
		{"8bit 128", "12", ""},
		{"8bit 12 neg 8", "-128", ""},
		{"8bit 12 neg 8 neg", "-128", ""},
		{"8bit 12 neg 9", "-12", ""},
		{"8bit 12 neg neg 8", "12", ""},
		{"8bit hex FF", "FF", ""},
		{"8bit hex FFF", "FF", ""},
		{"8bit hex 100", "10", ""},
		{"8bit bin 111111111", "11111111", ""},
		{"8bit oct 377", "377", ""},
		{"8bit oct 400", "40", ""},
		{"16bit 32768", "3276", ""},
		{"64bit hex FFFFFFFFFFFFFFFFF", "FFFFFFFFFFFFFFFF", ""},
		{"64bit 9223372036854775808", "922337203685477580", ""},
		{"128bit 170141183460469231731687303715884105728", "17014118346046923173168730371588410572", ""},
		// The other bases show the bits of a negative number.
		{"8bit hex FF dec", "-1", ""},
		{"8bit 1 neg hex", "FF", ""},
		{"8bit 1 neg + 0 = hex", "FF", "FF + 0 ="},
		{"8bit 1 neg + 0 = bin", "11111111", "11111111 + 0 ="},
		{"8bit 1 neg + 0 = oct", "377", "377 + 0 ="},
		{"16bit hex FFFF + 1 =", "0", "FFFF + 1 ="},
		{"32bit 0 not hex", "FFFFFFFF", "NOT(0)"},
		{"64bit 1 neg hex", "FFFFFFFFFFFFFFFF", ""},
		// There ± is a function: there is no minus sign to type.
		{"8bit hex 5 neg", "FB", "negate(5)"},
		{"8bit hex 5 neg neg", "5", "negate(negate(5))"},
		{"8bit hex 5 neg 1", "1", ""},
		{"8bit hex 5 neg + 1 =", "FC", "negate(5) + 1 ="},
		{"8bit hex 80 neg", "80", "negate(80)"},
		{"8bit bin 1 neg", "11111111", "negate(1)"},
		// Another size: less bits drop the ones on the left, more keep the
		// sign.
		{"16bit 300 8bit", "44", ""},
		{"255 8bit", "-1", ""},
		{"1 neg hex 8bit", "FF", ""},
		{"8bit hex FF 16bit", "FFFF", ""},
		{"8bit hex 7F 16bit", "7F", ""},
		{"8bit 1 neg 64bit hex", "FFFFFFFFFFFFFFFF", ""},
		{"8bit 1 neg any hex", "-1", ""},
		{"16bit hex 1234 + 8bit", "34", "34 + "},
		{"16bit hex 1234 + 8bit 1 =", "35", "34 + 1 ="},
		{"8bit 100 + 100 = any", "-56", "100 + 100 ="},
		{"2 ^ 64 = 64bit", "0", "2 ^ 64 ="},
		{"2 ^ 64 = 128bit", "18446744073709551616", "2 ^ 64 ="},
		{"8bit 1 / 0 = 16bit", "Cannot divide by zero", "1 ÷ 0"},
		// The shifts. Rsh keeps the sign, >>> brings in zeros.
		{"8bit hex 1 lsh 7 =", "80", "1 Lsh 7 ="},
		{"8bit hex 1 lsh 8 =", "0", "1 Lsh 8 ="},
		{"8bit hex 80 rsh 1 =", "C0", "80 Rsh 1 ="},
		{"8bit hex 80 ursh 1 =", "40", "80 >>> 1 ="},
		{"8bit hex 80 ursh 7 =", "1", "80 >>> 7 ="},
		{"8bit 16 neg rsh 2 =", "-4", "-16 Rsh 2 ="},
		{"8bit 16 neg ursh 2 =", "60", "-16 >>> 2 ="},
		{"64bit 1 neg ursh 1 =", "9223372036854775807", "-1 >>> 1 ="},
		// The rotations, by a number of bits.
		{"8bit hex 81 rol 1 =", "3", "81 RoL 1 ="},
		{"8bit hex 81 ror 1 =", "C0", "81 RoR 1 ="},
		{"8bit hex 81 rol 1 = =", "6", "3 RoL 1 ="},
		{"8bit hex 81 rol 8 =", "81", "81 RoL 8 ="},
		{"16bit hex 1234 rol 4 =", "2341", "1234 RoL 4 ="},
		{"32bit hex 12345678 rol 8 =", "34567812", "12345678 RoL 8 ="},
		{"32bit hex 12345678 ror 8 =", "78123456", "12345678 RoR 8 ="},
		{"64bit hex 1 ror 1 =", "8000000000000000", "1 RoR 1 ="},
		{"128bit hex 1 ror 4 =", "10000000000000000000000000000000", "1 RoR 4 ="},
		{"8bit 1 + 1 rol 1 =", "3", "1 + 1 RoL 1 ="},
		{"8bit 1 rol 1 + 1 =", "3", "1 RoL 1 + 1 ="},
		{"8bit 3 rol ror 1 =", "-127", "3 RoR 1 ="},
		// Through the carry, which is a bit more on the left.
		{"8bit hex 80 rcl 1 =", "0", "80 RcL 1 ="},
		{"8bit hex 80 rcl 1 = rcl 1 =", "1", "0 RcL 1 ="},
		{"8bit hex 1 rcr 1 = rcr 1 =", "80", "0 RcR 1 ="},
		{"8bit hex 80 rcl 1 = C 0 rcl 1 =", "0", "0 RcL 1 ="},
		{"8bit hex 80 rcl 1 = 16bit 0 rcl 1 =", "0", "0 RcL 1 ="},
		// Without a size there is nothing to turn around: the keys do
		// nothing.
		{"5 rol 1 =", "51", "51 ="},
		{"5 ursh 1 =", "51", "51 ="},
		{"5 + rcr 1 =", "6", "5 + 1 ="},
		{"8bit 5 rol any 1 =", "Invalid input", "5 RoL 1"},
	})

	// The carry, for the window.
	e := New(Programmer, nil, 32)
	press(e, "8bit hex 80 rcl 1 =")
	if !e.Carry() || e.Bits() != 8 {
		t.Errorf("after 80 RcL 1: carry %v, %d bits", e.Carry(), e.Bits())
	}
	press(e, "rcl 1 =")
	if e.Carry() || display(e) != "1" {
		t.Errorf("after another RcL 1: carry %v, %s", e.Carry(), display(e))
	}
	// A number in the other bases while it is typed.
	press(e, "C FF")
	if dec, bin := e.TextIn(10), e.TextIn(2); dec != "-1" || bin != "11111111" || !e.Recording() {
		t.Errorf("FF while typing: %s, %s", dec, bin)
	}
	if head, more := e.Head(10, 96); head != "-1" || more {
		t.Errorf("the head of FF while typing: %s", head)
	}
	if v := e.Value(); num.Cmp(v, num.Int(-1)) != 0 {
		t.Errorf("the value of FF while typing: %s", e.TextIn(10))
	}
	// The size is of the programmer mode only.
	s := New(Scientific, nil, 32)
	press(s, "8bit 200 + 100 =")
	if display(s) != "300" || s.Bits() != 0 {
		t.Errorf("in the scientific mode: %s, %d bits", display(s), s.Bits())
	}
	// A number from elsewhere is cut to size; the memory keeps what it got.
	mem := new(Memory)
	p := New(Programmer, mem, 32)
	press(p, "8bit")
	p.Recall(num.Int(300))
	if display(p) != "44" {
		t.Errorf("300 in 8 bits: %s", display(p))
	}
	press(p, "C 100 ms m+ m+ mr")
	if display(p) != "44" {
		t.Errorf("300 from the memory in 8 bits: %s", display(p))
	}
	std := New(Standard, mem, 32)
	press(std, "mr")
	if display(std) != "300" {
		t.Errorf("the memory in the standard mode: %s", display(std))
	}
	press(p, "C hex FF ms")
	press(std, "mr")
	if display(std) != "-1" {
		t.Errorf("FF of 8 bits in the standard mode: %s", display(std))
	}
	// Pasted text: a number that does not fit is cut to size, where a digit
	// that is typed is refused.
	for _, tc := range []struct {
		keys, typed, pasted, expression string
		recording                       bool
	}{
		{"200 + 100 =", "120", "44", "-56 + 100 =", false},
		{"300", "30", "44", "", false},
		{"127", "127", "127", "", true},
		{"12 neg 8", "-128", "-128", "", true},
		{"128 neg", "-12", "-128", "", true},
		{"hex 1FF", "1F", "FF", "", false},
		{"hex 1FF + 1 =", "20", "0", "FF + 1 =", false},
	} {
		typed, pasted := New(Programmer, nil, 32), New(Programmer, nil, 32)
		press(typed, "8bit "+tc.keys)
		press(pasted, "8bit")
		var cmds []Cmd
		for _, word := range strings.Fields(tc.keys) {
			if c, ok := keys[word]; ok {
				cmds = append(cmds, c)
				continue
			}
			for _, ch := range word {
				if ch >= 'A' {
					cmds = append(cmds, DigitA+Cmd(ch-'A'))
				} else {
					cmds = append(cmds, Digit0+Cmd(ch-'0'))
				}
			}
		}
		pasted.Paste(cmds)
		if display(typed) != tc.typed || display(pasted) != tc.pasted || pasted.Expression() != tc.expression || pasted.Recording() != tc.recording {
			t.Errorf("%s in 8 bits: typed %s, pasted %s with %q (recording %v)", tc.keys, display(typed), display(pasted), pasted.Expression(), pasted.Recording())
		}
	}
	// After a paste a digit that is typed is refused as before.
	p = New(Programmer, nil, 32)
	press(p, "8bit")
	p.Paste([]Cmd{Digit1, Digit2})
	press(p, "89")
	if display(p) != "12" {
		t.Errorf("typing after a paste: %s", display(p))
	}
	for bits, c := range map[int]Cmd{0: BitsAny, 8: Bits8, 16: Bits16, 32: Bits32, 64: Bits64, 128: Bits128, 24: BitsAny} {
		if BitsCmd(bits) != c {
			t.Errorf("BitsCmd(%d) = %d", bits, BitsCmd(bits))
		}
	}
}

func TestBigNumbers(t *testing.T) {
	e := New(Programmer, nil, 32)
	press(e, "2 ^ 4096 =")
	if got := len(e.Text()); got != 1234 {
		t.Errorf("2^4096 has %d digits", got)
	}
	press(e, "hex")
	if got := e.Text(); got != "1"+strings.Repeat("0", 1024) {
		t.Errorf("2^4096 in hex is %d digits", len(got))
	}
	if got := len(e.TextIn(2)); got != 4097 {
		t.Errorf("2^4096 in binary is %d digits", got)
	}
	press(e, "- 1 =")
	if got := e.Text(); got != strings.Repeat("F", 1024) {
		t.Errorf("2^4096-1 in hex is %d digits", len(got))
	}
	// A long number in the expression is cut short.
	if got := e.Expression(); got != "1000000000000000…0000000000000000 - 1 =" {
		t.Errorf("expression %q", got)
	}
}

func TestMemory(t *testing.T) {
	mem := new(Memory)
	e := New(Standard, mem, 32)
	press(e, "mr")
	if display(e) != "0" || mem.Set {
		t.Errorf("recall of nothing: %s", display(e))
	}
	press(e, "5 ms C")
	if !mem.Set || display(e) != "0" {
		t.Fatalf("store: %v %s", mem.Set, display(e))
	}
	press(e, "mr")
	if display(e) != "5" {
		t.Errorf("recall: %s", display(e))
	}
	press(e, "3 m+ 10 m- mr")
	if display(e) != "-2" {
		t.Errorf("after M+ and M-: %s", display(e))
	}
	press(e, "C 2 * mr =")
	if display(e) != "-4" || e.Expression() != "2 × -2 =" {
		t.Errorf("recall as second number: %s, %q", display(e), e.Expression())
	}
	// The memory is shared with the other modes.
	p := New(Programmer, mem, 32)
	press(p, "2.5 sqr") // nothing with a fraction here
	press(p, "C 7 m+ mr hex")
	if display(p) != "5" {
		t.Errorf("in programmer mode: %s", display(p))
	}
	press(p, "mc")
	if mem.Set {
		t.Error("memory not cleared")
	}
}

func TestHistory(t *testing.T) {
	collect := func(mode Mode, sequence string) string {
		var lines []string
		e := New(mode, nil, 32)
		e.OnResult = func(expression, result string, _ num.Num) { lines = append(lines, expression+" "+result) }
		press(e, sequence)
		return strings.Join(lines, "|")
	}
	for _, tc := range []struct {
		mode Mode
		keys string
		want string
	}{
		{Standard, "1 + 2 =", "1 + 2 = 3"},
		{Standard, "1 + 2 * 3 =", "1 + 2 = 3|3 × 3 = 9"},
		{Standard, "2 + 3 = =", "2 + 3 = 5|5 + 3 = 8"},
		{Standard, "9 sqrt 5 + 1 =", "√(9) = 3|5 + 1 = 6"},
		{Standard, "9 sqrt C", ""},
		{Standard, "1 / 0 =", ""},
		{Scientific, "1 + 2 * 3 =", "1 + 2 × 3 = 7"},
		{Scientific, "( 1 + 2 ) 4", ""},
		{Scientific, "( 1 + 2 ) 4 =", "(1 + 2) × 4 = 12"},
		{Scientific, "( 1 + 2 ) pi", "(1 + 2) = 3"},
		{Scientific, "30 sin + 1 =", "sind(30) + 1 = 1.5"},
		{Programmer, "hex FF + 1 =", "FF + 1 = 100"},
		{Programmer, "8bit hex FF + 1 =", "FF + 1 = 0"},
		{Programmer, "8bit hex 81 rol 4 =", "81 RoL 4 = 18"},
	} {
		if got := collect(tc.mode, tc.keys); got != tc.want {
			t.Errorf("%s: history %q, want %q", tc.keys, got, tc.want)
		}
	}
}

func TestRecallAndDigits(t *testing.T) {
	e := New(Scientific, nil, 32)
	press(e, "2 sqrt")
	v := e.Value()
	// The number goes to another mode.
	p := New(Programmer, nil, 32)
	p.Recall(v)
	if display(p) != "1" {
		t.Errorf("√2 in programmer mode: %s", display(p))
	}
	s := New(Standard, nil, 32)
	press(s, "3 *")
	s.Recall(v)
	press(s, "=")
	if display(s) != "4.2426406871192851464050661726291" || s.Expression() != "3 × 1.4142135623730950488016887242097 =" {
		t.Errorf("3 × √2: %s, %q", display(s), s.Expression())
	}
	// More digits of a number that is already there.
	e.SetDigits(50)
	if display(e) != "1.4142135623730950488016887242096980785696718753769" {
		t.Errorf("√2 with 50 digits: %s", display(e))
	}
	press(e, "C 1 / 3 =")
	if display(e) != "0."+strings.Repeat("3", 50) {
		t.Errorf("1/3 with 50 digits: %s", display(e))
	}
	e.SetDigits(8)
	if display(e) != "0.33333333" {
		t.Errorf("1/3 with 8 digits: %s", display(e))
	}
	// What is typed is the value while it is typed.
	press(e, "C 12.5")
	if got := e.TextIn(10); got != "12.5" || !e.Recording() {
		t.Errorf("value while typing: %s", got)
	}
}

// TestLimits presses on where the numbers stop being exact, and then stop.
func TestLimits(t *testing.T) {
	// Squares of 10: exact up to a million digits, then an approximation
	// with an exponent, then an overflow.
	e := New(Standard, nil, 32)
	press(e, "10")
	seen := map[string]bool{}
	for i := 0; i < 40 && e.Err() == ""; i++ {
		press(e, "sqr")
		switch {
		case e.Err() != "":
			seen[e.Err()] = true
		case strings.Contains(e.Text(), "e+"):
			seen["approximation"] = true
		case len(e.Text()) > 1000000:
			seen["a million digits"] = true
		}
	}
	for _, want := range []string{"a million digits", "approximation", "Overflow"} {
		if !seen[want] {
			t.Errorf("squaring 10: no %s, ended with %s", want, display(e))
		}
	}
	// In the programmer mode nothing is approximated.
	p := New(Programmer, nil, 32)
	press(p, "2")
	for i := 0; i < 40 && p.Err() == ""; i++ {
		press(p, "* =")
		if strings.Contains(p.Text(), "e") {
			t.Fatalf("an approximation in the programmer mode: %s", p.Text())
		}
	}
	if p.Err() != "Overflow" {
		t.Errorf("doubling the digits: %s", display(p))
	}
	// More brackets than can be open.
	s := New(Scientific, nil, 32)
	press(s, strings.Repeat("( ", maxDepth+10))
	if s.Parens() != maxDepth {
		t.Errorf("%d brackets open", s.Parens())
	}
	press(s, "2 + 3 =")
	if display(s) != "5" || s.Parens() != 0 {
		t.Errorf("after closing them all: %s, %d open", display(s), s.Parens())
	}
	// A long row of operators that wait for each other.
	s = New(Scientific, nil, 32)
	for i := 0; i < 100; i++ {
		press(s, "1 + 2 * 2 ^")
	}
	press(s, "1 =") // 1 + 2 × 2^1, a hundred times
	if display(s) != "401" {
		t.Errorf("a long expression: %s", display(s))
	}
}

// TestRandomKeys presses keys at random: whatever is pressed, the calculator
// shows a number or an error.
func TestRandomKeys(t *testing.T) {
	var all []Cmd
	for c := Digit0; c <= Bits128; c++ {
		all = append(all, c)
	}
	seed := uint64(1)
	next := func(n int) int { // a small generator, the same on every run
		seed = seed*6364136223846793005 + 1442695040888963407
		return int((seed >> 33) % uint64(n))
	}
	for _, mode := range []Mode{Standard, Scientific, Programmer} {
		e := New(mode, nil, 32)
		for i := 0; i < 30000; i++ {
			c := all[next(len(all))]
			switch {
			case next(3) == 0:
				c = Digit0 + Cmd(next(10)) // enough digits to work with
			case next(40) == 0:
				c = Clear
			}
			// Keep the numbers from growing into the slow range.
			if len(e.Text()) > 2000 {
				c = Clear
			}
			e.Process(c)
			if e.Err() == "" && e.Text() == "" {
				t.Fatalf("mode %d: nothing in the display after key %d", mode, c)
			}
			if mode == Programmer && e.Err() == "" && strings.ContainsAny(e.Text(), ".e") {
				t.Fatalf("mode %d: %s is not a whole number", mode, e.Text())
			}
			if bits := e.Bits(); bits > 0 && e.Err() == "" {
				if !e.ctx.Fits(e.Value(), 10) || len(e.TextIn(2)) > bits || strings.HasPrefix(e.TextIn(16), "-") {
					t.Fatalf("mode %d: %s does not fit in %d bits after key %d", mode, e.TextIn(10), bits, c)
				}
			}
		}
	}
}

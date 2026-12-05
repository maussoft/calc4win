package calc

import (
	"strings"
	"testing"

	"github.com/mevdschee/calc4win/internal/num"
)

// typeKeys types words: a word between < and > is a key of the tests of the
// engine or one of those below, the rest is typed by character.
func typeKeys(f *Formula, s string) {
	for s != "" {
		if s[0] == '<' {
			name, rest, ok := strings.Cut(s[1:], ">")
			if ok {
				s = rest
				switch name {
				case "left":
					f.Move(-1, false)
				case "right":
					f.Move(1, false)
				case "shift-left":
					f.Move(-1, true)
				case "home":
					f.MoveTo(0, false)
				case "end":
					f.MoveTo(len(f.Runes()), false)
				case "all":
					f.SelectAll()
				case "del":
					f.Delete()
				case "undo":
					f.Undo()
				case "redo":
					f.Redo()
				default:
					c, ok := keys[name]
					if !ok {
						panic("unknown key " + name)
					}
					f.Process(c)
				}
				continue
			}
		}
		r := []rune(s)[0]
		s = s[len(string(r)):]
		f.Type(r)
	}
}

func formulaShows(f *Formula) string {
	if f.Err() != "" {
		return f.Err()
	}
	return f.Text()
}

// TestFormulaValues has formulas with their outcome, which is that of
// gnome-calculator 41 but for the last group.
func TestFormulaValues(t *testing.T) {
	for in, want := range map[string]string{
		"1+2*3": "7", "100+10%": "110", "200*10%": "20", "50%": "0.5", "2(3+4)": "14", "(2+3)4": "20",
		"2^3^2": "512", "-2^2": "−4", "1/2(3)": "1.5", "6/2*3": "9", "sqrt 9": "3", "sqrt(9)+1": "4",
		"√9+1": "4", "2√9": "6", "sin 30": "0.5", "sin 30+1": "1.5", "sin(30)*2": "1", "5!": "120", "-5!": "−120",
		"3!!": "720", "10 mod 3": "1", "-7 mod 3": "2", "1++2": "3", "1+-2": "−1", "1--2": "3", "2*-3": "−6",
		"|−5|": "5", "|-3|+|-4|": "7", "||-3|-5|": "2", "log 100": "2", "5²": "25", "2³²": "4294967296",
		"5⁻¹": "0.2", "∛27": "3", "4√16": "16", "abs -5": "5", "sin⁻¹ 0.5": "30", "asin 0.5": "30",
		"sin² 30": "0.25", "sin 30²": "0.25", "2^-1": "0.5", "2^-1+1": "1.5", "2^-1^2": "0.5", "5%%": "0.0005",
		"√9²": "9", "2*-3^2": "−18", "-5²": "−25", "(-5)²": "25", "5!²": "14400", "50%*2": "1", "2*3+50%": "9",
		"100-10%": "90", "100+20+10%": "132", "10*(5+10%)": "55", "sqrt 16/4": "1", "2 sqrt 9": "6", ".5": "0.5",
		"2×10³": "2000", "2×10⁻³": "0.002", "10÷2×10²": "500", "2^3²": "512", "√√16": "2", "2√3√3": "6",
		"2^(1+2)×2": "16", "(1+2": "3", "log 10*10": "10", "sin -30": "−0.5", "10 mod 4*2": "4", "frac 3.5": "0.5",
		// Where gnome-calculator gives up, or has an order of its own.
		"10-5%+1": "10.5", "10+5%*2": "10.1", "2|-3|": "6", "sin cos 90": "0", "2²!": "24", "|3-5|2": "4", "5.": "5",
		"round -2.5": "−3", "int -2.5": "−2", "sgn -2": "−1", "8 yroot 3": "2", "1024logbase2": "10", "2**10": "1024",
		"pie-πe": "0", "tau-2pi": "0", "1.50": "1.5",
	} {
		f := NewFormula(Scientific, nil, 32)
		typeKeys(f, in+"=")
		if got := formulaShows(f); got != want {
			t.Errorf("%s = %s, want %s", in, got, want)
		}
	}
}

func TestFormulaInteger(t *testing.T) {
	for in, want := range map[string]string{
		"7/2": "3", "7 mod 3": "1", "7%3": "1", "12 and 10": "8", "12or10": "14", "12 XOR 10": "6", "12&10": "8",
		"not 0": "−1", "~255": "−256", "1+2 and 3": "3", "6 and 3+1": "4", "1<100": "1267650600228229401496703205376",
		"2^64": "18446744073709551616", "2^-1": "0", "<hex>FF+1": "100", "<hex>ff and 0f": "F", "<hex>FFand3": "3",
		"<hex>notFF": "−100", "<hex>abs -F": "F", "<bin>101+1": "110", "<bin>12": "1",
		"<8bit>127+1": "−128", "<8bit>-128": "−128", "<8bit>128": "Does not fit in 8 bits", "<8bit><hex>FF+1": "0",
		"<8bit><hex>-5": "FB", "<8bit><hex>81<rol>1": "3", "<8bit><hex>80<ursh>1": "40", "5<rol>1": "51",
		"<hex>2³": "8", "1<pi>": "1", "sin 1": "Unknown name “sin”", "1/0": "Cannot divide by zero",
	} {
		f := NewFormula(Programmer, nil, 32)
		typeKeys(f, in+"=")
		if got := formulaShows(f); got != want {
			t.Errorf("%s = %s, want %s", in, got, want)
		}
	}
}

// TestFormulaFlow types as in gnome-calculator. The cursor is written as |
// and a selection between [ and ].
func TestFormulaFlow(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"", "|"},
		{"=", "|"},
		{"1+2*3", "1+2×3|"},
		{"1+2*3=", "7|"},
		{"1+2*3=+4", "7+4|"},
		{"1+2*3=+4=", "11|"},
		{"1+2*3=5", "5|"}, // a digit starts again
		{"1+2*3=.5", ".5|"},
		{"1+2*3=<left>5", "5|7"},
		{"1+2*3=<sqr>", "7²|"},
		{"1+2*3=(", "7(|"},
		{"1+2*3==", "1+2×3|"}, // back to the formula
		{"1+2*3===", "7|"},
		{"100+23=<back>", "12|"},
		{"100+23=<back>7", "127|"},
		{"100+23=<left><back>", "1|3"},
		{"2+7=<left>1+=", "10|"},
		{"1/3=*3=", "1|"}, // the number, not its digits
		{"1/3=*3=<undo>", "0.33333333×3|"},
		{"1/3=*3=<undo><undo>", "0.33333333×|"},
		{"1/3=*3=<undo><undo><redo>", "0.33333333×3|"},
		{"1/3=<back>3*3=", "0.99999999|"}, // its digits, once they are changed
		{"12+34<home>9", "9|12+34"},
		{"12+34<left><left><del>", "12+|4"},
		{"12+34<shift-left><shift-left>7", "12+7|"},
		{"12+34<all>7", "7|"},
		{"12+34<C>", "|"},
		{"12+34<C><undo>", "12+34|"},
		{"12+34<CE>", "12+|"},
		{"12+34<CE><CE>", "12|"},
		{"2 sin <CE>", "2 |"},
		{"2**3", "2^3|"},
		{"2<exp>12", "2×10¹²|"},
		{"2<exp>-12+1", "2×10⁻¹²+1|"},
		{"2<exp>-3=", "0.002|"},
		{"9<sqrt>", "9√|"},
		{"2<10^>3=", "2000|"},
		{"2+7=<10^>2", "10^2|"},
		// The sign of the number at the cursor.
		{"5<neg>", "−5|"},
		{"5<neg><neg>", "5|"},
		{"5+3<neg>", "5+−3|"},
		{"5-3<neg>", "5−−3|"},
		{"5-3<neg><neg>", "5−3|"},
		{"2+7=<neg>", "−9|"},
		{"2-7=<sqr>=", "25|"}, // of the number, not of its digits
		{"<neg>5", "−5|"},
		// What is wrong is selected, and replaced by what is typed.
		{"1/0=", "1÷[0] Cannot divide by zero"},
		{"1/0=4=", "0.25|"},
		{"1+=", "1+| Malformed expression"},
		{"1+=2=", "3|"},
		{"2+foo=", "2+[foo] Unknown name “foo”"},
		{"1+2)=", "1+2[)] Malformed expression"},
		{"2 3=", "2 [3] Malformed expression"},
		{"1.2.3=", "1.2[.3] Malformed expression"},
		{"2*/3=", "2×[÷]3 Malformed expression"},
		{"()=", "([)] Malformed expression"},
		{"sqrt -1=", "sqrt [−1] Invalid input"},
		{"9^9^9^9^9=", "9^9^9^[9^9] Overflow"},
		// The memory.
		{"2+3<ms><C>4*<mr>=", "20|"},
		{"1/3=<ms><C>3*<mr>=", "1|"},
		{"5<ms>2<mr>", "52×5|"},
		{"2+3<ms><m+><m-><mr>", "2+3×5|"},
		{"2+7=*2=+ans=", "36|"},
	} {
		f := NewFormula(Scientific, nil, 8)
		typeKeys(f, tc.keys)
		start, end := f.Selection()
		r := f.Runes()
		got := string(r[:start]) + "|" + string(r[end:])
		if start != end {
			got = string(r[:start]) + "[" + string(r[start:end]) + "]" + string(r[end:])
		}
		if f.Err() != "" {
			got += " " + f.Err()
		}
		if got != tc.want {
			t.Errorf("%s: %s, want %s", tc.keys, got, tc.want)
		}
	}
}

func TestFormulaFormat(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"255+1<hex>", "FF+1"},
		{"255+1=<hex>", "100"},
		{"255+1=<hex>=", "FF+1"}, // the formula comes back in the base of now
		{"255+1<hex><dec><bin>", "11111111+1"},
		{"<hex>FF AND 3<dec>", "255 AND 3"},
		{"<8bit><hex>FF<dec>", "−1"},
		{"<8bit><hex>FF*FF<dec>=", "1"},
		{"300+1<8bit>", "44+1"},
		{"<8bit>0-1=<hex>", "FF"},
		{"2²<hex>", "2²"},
	} {
		f := NewFormula(Programmer, nil, 32)
		typeKeys(f, tc.keys)
		if got := formulaShows(f); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.keys, got, tc.want)
		}
	}

	f := NewFormula(Scientific, nil, 8)
	typeKeys(f, "1/3=+1.50")
	f.SetDigits(16)
	if got := f.Text(); got != "0.3333333333333333+1.50" || f.Cursor() != len(f.Runes()) {
		t.Errorf("with more digits: %s, cursor at %d", got, f.Cursor())
	}
	typeKeys(f, "<C>12345*10=<fe>")
	if got := f.Text(); got != "1.2345×10⁵" {
		t.Errorf("F-E: %s", got)
	}
	typeKeys(f, "/<fe>")
	if got := f.Text(); got != "123450÷" {
		t.Errorf("F-E off: %s", got)
	}

	// The carry goes back with the formula.
	p := NewFormula(Programmer, nil, 32)
	typeKeys(p, "<8bit><hex>80<rcl>1=")
	if !p.Carry() || p.Text() != "0" {
		t.Errorf("80 RcL 1: %s, carry %v", p.Text(), p.Carry())
	}
	typeKeys(p, "==")
	if !p.Carry() || p.Text() != "0" {
		t.Errorf("80 RcL 1 again: %s, carry %v", p.Text(), p.Carry())
	}
	// The other bases show the number at the cursor.
	typeKeys(p, "<C>1F+2A")
	if head, _ := p.Head(10, 96); head != "42" {
		t.Errorf("the number at the cursor: %s", head)
	}
}

func TestFormulaHistory(t *testing.T) {
	f := NewFormula(Scientific, nil, 8)
	var lines []string
	var kept []Line
	f.OnResult = func(expression, result string, _ num.Num, line Line) {
		lines = append(lines, expression+" = "+result)
		kept = append(kept, line)
	}
	typeKeys(f, "1/3=== *3= 1/0=<C>2+2=")
	if got := strings.Join(lines, "|"); got != "1÷3 = 0.33333333|0.33333333 ×3 = 1|2+2 = 4" {
		t.Errorf("history %s", got)
	}
	f.Load(kept[1])
	typeKeys(f, "=")
	if f.Text() != "1" || f.Expression() != "0.33333333 ×3" {
		t.Errorf("from the history: %s of %s", f.Text(), f.Expression())
	}
	f.Process(Clear)
	typeKeys(f, "3*")
	f.Recall(num.Frac(1, 3))
	typeKeys(f, "=")
	if f.Text() != "1" {
		t.Errorf("3 × a third: %s", f.Text())
	}
}

// TestFormulaRandom presses keys at random: nothing breaks, and undo goes
// all the way back.
func TestFormulaRandom(t *testing.T) {
	seed := uint64(1)
	next := func(n int) int {
		seed = seed*6364136223846793005 + 1442695040888963407
		return int((seed >> 33) % uint64(n))
	}
	chars := []rune("0123456789.+-*/^()|!% abcdefsinlogmodπ√²⁻")
	for _, mode := range []Mode{Standard, Scientific, Programmer} {
		f := NewFormula(mode, nil, 16)
		for i := 0; i < 30000; i++ {
			switch next(8) {
			case 0, 1:
				f.Process(Cmd(next(int(Bits128) + 1)))
			case 2:
				f.MoveTo(next(len(f.text)+1), next(3) == 0)
			case 3:
				f.Undo()
			case 4:
				f.Process(Equals)
			default:
				f.Type(chars[next(len(chars))])
			}
			if len(f.text) > 60 {
				f.Process(Clear)
			}
			if f.cursor < 0 || f.cursor > len(f.text) || f.anchor < 0 || f.anchor > len(f.text) {
				t.Fatalf("the cursor is at %d and %d of %q", f.cursor, f.anchor, f.Text())
			}
			at := 0
			for _, s := range f.spans {
				if s.start < at || s.end <= s.start || s.end > len(f.text) {
					t.Fatalf("a number from %d to %d in %q", s.start, s.end, f.Text())
				}
				at = s.end
			}
		}
		for f.CanUndo() {
			f.Undo()
		}
	}
}

func TestFormulaLimits(t *testing.T) {
	f := NewFormula(Scientific, nil, 16)
	f.Insert(strings.Repeat("(", 100000) + "1")
	f.Process(Equals)
	if f.Err() != errMalformed {
		t.Errorf("many brackets: %s", formulaShows(f))
	}
	f.Process(Clear)
	f.Insert("0" + strings.Repeat("+1", 100000))
	f.Process(Equals)
	if f.Text() != "100000" {
		t.Errorf("a long sum: %s", formulaShows(f))
	}
	f.Process(Clear)
	f.Insert(strings.Repeat("9", 1000000) + "+1")
	f.Process(Equals)
	if len(f.Text()) != 1000001 {
		t.Errorf("a million digits: %d", len(f.Text()))
	}
}

// TestFormulaKeys has what the function keys type.
func TestFormulaKeys(t *testing.T) {
	for in, want := range map[string]string{
		"<sin>30": "0.5", "<cos>60": "0.5", "<tan>45": "1", "<asin>0.5": "30", "<acos>0.5": "60", "<atan>1": "45",
		"<sinh>0": "0", "<cosh>0": "1", "<tanh>0": "0", "<asinh>0": "0", "<acosh>1": "0", "<atanh>0": "0",
		"<log>1000": "3", "<ln><e>": "1", "<e^>0": "1", "<10^>3": "1000", "<2^>10": "1024", "5<fact>": "120",
		"4<inv>": "0.25", "3<cube>": "27", "<cbrt>27": "3", "<abs>-3<abs>": "3", "<floor>2.5": "2", "<ceil>2.5": "3",
		"8<root>3": "2", "1024<logy>2": "10", "7<mod>3": "1", "<dms>12.5": "12.3", "<degrees>12.3": "12.5", "<pi>-<pi>": "0",
	} {
		f := NewFormula(Scientific, nil, 32)
		typeKeys(f, in+"=")
		if got := formulaShows(f); got != want {
			t.Errorf("%s = %s, want %s", in, got, want)
		}
	}
}

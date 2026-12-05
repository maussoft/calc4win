package ui

// The text side of the window, without Windows in it: how a number is
// grouped for the display, which key of the keyboard is which key of the
// calculator and how pasted text becomes keys. Tested on any platform.

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/mevdschee/calc4win/internal/calc"
	"github.com/mevdschee/calc4win/internal/num"
)

// groupSize is the number of digits between two separators in a base.
func groupSize(radix int) int {
	if radix == 10 || radix == 8 {
		return 3
	}
	return 4
}

// groupNumber makes the number of the engine ready for the display: the
// whole part gets a separator every few digits (the one of Windows in base
// 10, a space in the other bases) and the decimal point becomes the one of
// Windows.
func groupNumber(s string, radix int, grouping bool, dec, sep string) string {
	mant, exp := s, ""
	if radix == 10 {
		if i := strings.IndexByte(s, 'e'); i >= 0 {
			mant, exp = s[:i], s[i:]
		}
	} else {
		sep = " "
	}
	neg := strings.HasPrefix(mant, "-")
	mant = strings.TrimPrefix(mant, "-")
	whole, frac, point := strings.Cut(mant, ".")
	size := groupSize(radix)
	var b strings.Builder
	b.Grow(len(s) + len(s)/size*len(sep) + 4)
	if neg {
		b.WriteByte('-')
	}
	if !grouping || len(whole) <= size {
		b.WriteString(whole)
	} else {
		first := len(whole) % size
		if first == 0 {
			first = size
		}
		b.WriteString(whole[:first])
		for i := first; i < len(whole); i += size {
			b.WriteString(sep)
			b.WriteString(whole[i : i+size])
		}
	}
	if point {
		b.WriteString(dec)
		b.WriteString(frac)
	}
	b.WriteString(exp)
	return b.String()
}

// digitCount returns the number of digits of a number of the engine,
// without its exponent.
func digitCount(s string, radix int) int {
	if radix == 10 {
		if i := strings.IndexByte(s, 'e'); i >= 0 {
			s = s[:i]
		}
	}
	return len(s) - strings.Count(s, "-") - strings.Count(s, ".")
}

// ---- the size of a number ----

// bitSizes are the sizes in bits that a number of the programmer mode can
// have, in the order of the menu; 0 is no size.
var bitSizes = append(append([]int{}, num.Sizes...), 0)

// bitsLabel is how the key of the size reads.
func bitsLabel(bits int) string {
	if bits == 0 {
		return "∞ bit"
	}
	return strconv.Itoa(bits) + " bit"
}

// ---- the keyboard ----

// charKey returns the key of the calculator for a character that is typed.
// The keys are those of the Windows Calculator, but % is the % key in the
// scientific mode too. ctrl is for a letter that is typed with Ctrl.
func charKey(ch rune, mode calc.Mode, radix int, ctrl bool) (calc.Cmd, bool) {
	if ctrl {
		if mode != calc.Scientific {
			return calc.None, false
		}
		c, ok := map[rune]calc.Cmd{
			's': calc.Sinh, 'o': calc.Cosh, 't': calc.Tanh,
			'S': calc.Asinh, 'O': calc.Acosh, 'T': calc.Atanh,
			'n': calc.PowE, 'y': calc.Root, 'g': calc.Pow10,
		}[ch]
		return c, ok
	}
	switch {
	case ch >= '0' && ch <= '9':
		return calc.Digit0 + calc.Cmd(ch-'0'), true
	case mode == calc.Programmer && unicode.ToUpper(ch) >= 'A' && unicode.ToUpper(ch) <= 'F':
		// The letters are digits in every base, so that they do nothing
		// (and not something else) outside base 16.
		return calc.DigitA + calc.Cmd(unicode.ToUpper(ch)-'A'), true
	}
	switch ch {
	case '+':
		return calc.Add, true
	case '-', '−':
		return calc.Sub, true
	case '*', '×':
		return calc.Mul, true
	case '/', '÷':
		return calc.Div, true
	case '=', '\r':
		return calc.Equals, true
	case '.', ',':
		return calc.Point, true
	case '\b':
		return calc.Back, true
	case 0x1B:
		return calc.Clear, true
	}
	var keys map[rune]calc.Cmd
	switch mode {
	case calc.Standard:
		keys = map[rune]calc.Cmd{'%': calc.Percent, '@': calc.Sqrt, 'q': calc.Sqr, 'r': calc.Recip}
	case calc.Scientific:
		keys = map[rune]calc.Cmd{
			'%': calc.Percent, '@': calc.Sqrt, 'q': calc.Sqr, 'r': calc.Recip, '(': calc.OpenParen, ')': calc.CloseParen,
			'^': calc.Pow, 'y': calc.Pow, '!': calc.Fact, '#': calc.Cube, 'b': calc.CubeRoot, '|': calc.Abs,
			'[': calc.Floor, ']': calc.Ceil, 's': calc.Sin, 'o': calc.Cos, 't': calc.Tan,
			'S': calc.Asin, 'O': calc.Acos, 'T': calc.Atan, 'l': calc.Log, 'L': calc.LogBase, 'n': calc.Ln,
			'g': calc.Pow2, 'x': calc.Exp, 'p': calc.Pi, 'E': calc.Euler, 'm': calc.DMS, 'v': calc.FE, 'R': calc.Rand,
		}
	case calc.Programmer:
		keys = map[rune]calc.Cmd{
			'%': calc.Mod, '(': calc.OpenParen, ')': calc.CloseParen, '^': calc.Xor, '|': calc.Or, '&': calc.And,
			'~': calc.Not, '<': calc.Lsh, '>': calc.Rsh, 'y': calc.Pow,
			'j': calc.RoL, 'k': calc.RoR, 'J': calc.RcL, 'K': calc.RcR,
		}
	}
	c, ok := keys[ch]
	if !ok && unicode.IsUpper(ch) {
		c, ok = keys[unicode.ToLower(ch)] // Caps Lock
	}
	return c, ok
}

// ---- paste ----

func isDigitOf(r rune, radix int) (int, bool) {
	v := -1
	switch {
	case r >= '0' && r <= '9':
		v = int(r - '0')
	case r >= 'a' && r <= 'f':
		v = int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		v = int(r-'A') + 10
	}
	return v, v >= 0 && v < radix
}

// isSeparator tells the characters that only make a number readable.
func isSeparator(r rune) bool {
	return r == ' ' || r == '_' || r == '\'' || r == ' ' || r == ' ' || r == ' '
}

// pasteKeys turns text into keys: numbers and the operators + - * / ^ %
// ( ) =. A number may have separators, a sign and an exponent, and in the
// other bases a prefix like 0x. dec and sep are the decimal point and the
// thousands separator of Windows; a point or comma that cannot be the
// separator is the decimal point, so 3.14 is read right everywhere.
func pasteKeys(text string, mode calc.Mode, radix int, dec, sep rune) []calc.Cmd {
	rs := []rune(strings.TrimSpace(text))
	var out []calc.Cmd
	value := false // the last thing was a number or a closing bracket
	for i := 0; i < len(rs); {
		r := rs[i]
		if unicode.IsSpace(r) || isSeparator(r) {
			i++
			continue
		}
		sign := (r == '-' || r == '+' || r == '−') && !value
		if n, keys := scanNumber(rs[i:], mode, radix, dec, sep, sign); n > 0 {
			out = append(out, keys...)
			i += n
			value = true
			continue
		}
		i++
		if unicode.IsLetter(r) {
			continue // no functions from text
		}
		if c, ok := charKey(r, mode, radix, false); ok && c != calc.Point && c != calc.Back && c != calc.Clear {
			out = append(out, c)
			value = c == calc.CloseParen
		}
	}
	return out
}

// scanNumber reads a number at the start of rs. It returns how many
// characters it took, 0 when there is no number, and the keys to type it.
func scanNumber(rs []rune, mode calc.Mode, radix int, dec, sep rune, sign bool) (int, []calc.Cmd) {
	i := 0
	neg := false
	if sign {
		neg = rs[0] != '+'
		i++
	}
	digit := func(j int) bool {
		if j >= len(rs) {
			return false
		}
		_, ok := isDigitOf(rs[j], radix)
		return ok
	}
	mark := func(r rune) bool { return r == '.' || r == ',' || r == dec || r == sep }
	// A prefix of the base.
	if i+2 < len(rs) && rs[i] == '0' && digit(i+2) {
		if p := unicode.ToLower(rs[i+1]); (p == 'x' && radix == 16) || (p == 'b' && radix == 2) || (p == 'o' && radix == 8) {
			i += 2
		}
	}
	// The digits with what is between them, up to the last digit.
	if !digit(i) && !(i+1 < len(rs) && mark(rs[i]) && digit(i+1)) {
		return 0, nil
	}
	start, end := i, i
	for ; i < len(rs) && (digit(i) || mark(rs[i]) || isSeparator(rs[i])); i++ {
		if digit(i) {
			end = i + 1
		}
	}
	body := rs[start:end]

	// Which of the points and commas is the decimal point?
	point, last, count, other := -1, -1, 0, false
	for j, r := range body {
		if mark(r) {
			last = j
		}
	}
	for _, r := range body {
		if last >= 0 && mark(r) {
			if r == body[last] {
				count++
			} else {
				other = true
			}
		}
	}
	switch {
	case last < 0 || count > 1: // 1,234,567
	case other, body[last] == dec: // 1.234,5 and 1,234.5
		point = last
	default:
		// The thousands separator of Windows, once: it is one when it has
		// three digits behind it and one to three in front.
		if before, after := last, len(body)-last-1; body[last] != sep || after != 3 || before < 1 || before > 3 {
			point = last
		}
	}

	var keys []calc.Cmd
	for j, r := range body {
		if v, ok := isDigitOf(r, radix); ok {
			keys = append(keys, calc.Digit0+calc.Cmd(v))
		} else if j == point {
			if mode == calc.Programmer || radix != 10 {
				break // whole numbers only
			}
			keys = append(keys, calc.Point)
		}
	}
	if neg {
		keys = append(keys, calc.Sign)
	}
	// An exponent.
	if j := end; radix == 10 && mode != calc.Programmer && j+1 < len(rs) && unicode.ToLower(rs[j]) == 'e' {
		j++
		expNeg := false
		if rs[j] == '-' || rs[j] == '+' || rs[j] == '−' {
			expNeg = rs[j] != '+'
			j++
		}
		var digits []calc.Cmd
		for ; j < len(rs) && rs[j] >= '0' && rs[j] <= '9'; j++ {
			digits = append(digits, calc.Digit0+calc.Cmd(rs[j]-'0'))
		}
		if len(digits) > 0 {
			keys = append(append(keys, calc.Exp), digits...)
			if expNeg {
				keys = append(keys, calc.Sign)
			}
			end = j
		}
	}
	return end, keys
}

// ---- formulas ----

// formulaText makes a formula ready for the display. pos has for every
// character of the formula, and for its end, where it is in the outcome,
// which has the separators of the digit groups too.
func formulaText(f *calc.Formula, grouping bool, dec, sep string) (shown []rune, pos []int) {
	text := f.Runes()
	if f.Radix() != 10 {
		sep = " "
	}
	size := groupSize(f.Radix())
	shown = make([]rune, 0, len(text)+len(text)/size+1)
	pos = make([]int, 0, len(text)+1)
	add := func(r rune) {
		pos = append(pos, len(shown))
		if r == '.' {
			shown = append(shown, []rune(dec)...)
		} else {
			shown = append(shown, r)
		}
	}
	f.Numbers(func(start, end int) {
		for len(pos) < start {
			add(text[len(pos)])
		}
		for start < end && text[start] == '−' {
			add(text[start])
			start++
		}
		whole := start // the end of the digits before the point
		for whole < end {
			if _, ok := isDigitOf(text[whole], f.Radix()); !ok {
				break
			}
			whole++
		}
		for i := start; i < whole; i++ {
			if grouping && i > start && (whole-i)%size == 0 {
				shown = append(shown, []rune(sep)...)
			}
			add(text[i])
		}
		for len(pos) < end {
			add(text[len(pos)])
		}
	})
	for len(pos) < len(text) {
		add(text[len(pos)])
	}
	return shown, append(pos, len(shown))
}

// tailOf returns the end of a text that is too long to show.
func tailOf(s string) string {
	const keep = 300
	if len(s) <= keep {
		return s
	}
	rs := []rune(s)
	if len(rs) <= keep {
		return s
	}
	return "…" + string(rs[len(rs)-keep:])
}

// pasteFormula turns text into a formula. Numbers are read as pasteKeys
// does. alone tells that nothing else is in the display. solve is set when
// the text has an =, which ends it.
func pasteFormula(text string, mode calc.Mode, radix int, dec, sep rune, alone bool) (out string, solve bool) {
	rs := []rune(strings.TrimSpace(text))
	var b strings.Builder
	for i := 0; i < len(rs); {
		r := rs[i]
		if r == '=' {
			return strings.TrimSpace(b.String()), true
		}
		if n := calc.WordAt(rs[i:], mode); n > 0 {
			b.WriteString(string(rs[i : i+n]))
			i += n
			continue
		}
		// A number ends where a name starts: the A of FF AND 3 is no digit.
		end := len(rs)
		for j := i + 1; mode == calc.Programmer && j < len(rs) && !strings.ContainsRune("+-*/()=", rs[j]); j++ {
			if calc.WordAt(rs[j:], mode) > 0 {
				end = j
				break
			}
		}
		if n, keys := scanNumber(rs[i:end], mode, radix, dec, sep, false); n > 0 {
			// 6÷1.5e3 is not 6÷1.5×10³.
			number, raised := numberText(keys)
			if raised && !(alone && i == 0 && n == len(rs)) {
				number = "(" + number + ")"
			}
			b.WriteString(number)
			i += n
			continue
		}
		i++
		switch {
		case unicode.IsSpace(r) || isSeparator(r) && r != '_':
			b.WriteByte(' ')
		case r == '-' || r == '–':
			b.WriteRune('−')
		case r == '*' && i < len(rs) && rs[i] == '*':
			b.WriteByte('^')
			i++
		case r == '*' || r == '·' || r == '⋅':
			b.WriteRune('×')
		case r == '/':
			b.WriteRune('÷')
		case r == dec:
			b.WriteByte('.')
		case unicode.IsLetter(r) || strings.ContainsRune("+−×÷^()%!|√∛&~<>._⁻⁰¹²³⁴⁵⁶⁷⁸⁹", r):
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String()), false
}

// numberText writes the keys of a number as text. raised tells that it has
// an exponent.
func numberText(keys []calc.Cmd) (s string, raised bool) {
	var b strings.Builder
	for i, c := range keys {
		switch {
		case c == calc.Point:
			b.WriteByte('.')
		case c == calc.Exp:
			exp := "e"
			for _, d := range keys[i+1:] {
				if d == calc.Sign {
					exp = "e-" + exp[1:]
				} else {
					exp += string(rune('0' + int(d-calc.Digit0)))
				}
			}
			return calc.Raised(b.String() + exp), true
		default:
			b.WriteByte("0123456789ABCDEF"[c-calc.Digit0])
		}
	}
	return b.String(), false
}

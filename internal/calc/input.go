package calc

import (
	"strings"

	"github.com/mevdschee/calc4win/internal/num"
)

// maxExpDigits is the number of digits of an exponent that is typed.
const maxExpDigits = 5

// input is the number that is being typed.
type input struct {
	neg      bool
	base     []byte // the digits, with the decimal point
	hasPoint bool
	hasExp   bool
	expNeg   bool
	exp      []byte
}

func (in *input) clear() { *in = input{base: in.base[:0], exp: in.exp[:0]} }

// maxDigits is the number of digits that fit in the largest number.
func maxDigits(radix int) int {
	switch radix {
	case 2:
		return num.MaxBits
	case 8:
		return num.MaxBits / 3
	case 16:
		return num.MaxBits / 4
	}
	return 1250000
}

// toggleSign changes the sign of the number or, when that is being typed,
// of its exponent. Zero has no sign.
func (in *input) toggleSign() {
	switch {
	case len(in.base) == 0:
		in.neg, in.expNeg = false, false
	case in.hasExp:
		in.expNeg = !in.expNeg
	default:
		in.neg = !in.neg
	}
}

// addDigit adds a digit; it reports false when the number is full.
func (in *input) addDigit(v, radix int) bool {
	ch := "0123456789ABCDEF"[v]
	if in.hasExp {
		if len(in.exp) == 0 && v == 0 {
			return true // no zeros in front
		}
		if len(in.exp) >= maxExpDigits {
			return false
		}
		in.exp = append(in.exp, ch)
		return true
	}
	if len(in.base) == 0 && v == 0 {
		return true
	}
	if len(in.base) >= maxDigits(radix) {
		return false
	}
	in.base = append(in.base, ch)
	return true
}

func (in *input) addPoint() bool {
	if in.hasPoint || in.hasExp {
		return false
	}
	if len(in.base) == 0 {
		in.base = append(in.base, '0')
	}
	in.base = append(in.base, '.')
	in.hasPoint = true
	return true
}

func (in *input) beginExp() bool {
	if in.hasExp {
		return false
	}
	in.hasExp = true
	return true
}

func (in *input) backspace() {
	if in.hasExp {
		if len(in.exp) > 0 {
			in.exp = in.exp[:len(in.exp)-1]
		} else {
			in.hasExp, in.expNeg = false, false
		}
		return
	}
	if n := len(in.base); n > 0 {
		if in.base[n-1] == '.' {
			in.hasPoint = false
		}
		in.base = in.base[:n-1]
		if string(in.base) == "0" {
			in.base = in.base[:0]
		}
	}
	if len(in.base) == 0 {
		in.neg = false
	}
}

// String returns what was typed: -12.5e+3, and 0 when nothing was.
func (in *input) String() string {
	var b strings.Builder
	if in.neg {
		b.WriteByte('-')
	}
	if len(in.base) == 0 {
		b.WriteByte('0')
	} else {
		b.Write(in.base)
	}
	if in.hasExp {
		b.WriteByte('e')
		if in.expNeg {
			b.WriteByte('-')
		} else {
			b.WriteByte('+')
		}
		if len(in.exp) == 0 {
			b.WriteByte('0')
		} else {
			b.Write(in.exp)
		}
	}
	return b.String()
}

func (in *input) value(radix int) (num.Num, error) { return num.Parse(in.String(), radix) }

// ---- the expression ----

// token is a piece of the expression above the number.
type token struct {
	text string
	val  *num.Num // the number of an operand, to write it in another base
}

// expression builds the line above the number, like "2 + √(9) × ", from
// the keys. A function comes after its number on the keys and before it in
// the text, so the place where the last operand starts is remembered.
type expression struct {
	tokens         []token
	lastOpStart    int // where the operand at the end starts, or -1
	lastBinOpStart int // where the operator at the end starts, or -1
	opndStarts     [maxDepth]int
	curOpnd        int
	lastOpndBrace  bool // the operand at the end has brackets
}

func (x *expression) reset() {
	*x = expression{tokens: x.tokens[:0], lastOpStart: -1, lastBinOpStart: -1}
}

func (x *expression) add(text string, val *num.Num) int {
	x.tokens = append(x.tokens, token{text, val})
	return len(x.tokens) - 1
}

func (x *expression) insert(at int, text string) {
	at = max(0, min(at, len(x.tokens)))
	x.tokens = append(x.tokens, token{})
	copy(x.tokens[at+1:], x.tokens[at:])
	x.tokens[at] = token{text: text}
}

func (x *expression) truncate(at int) {
	if at >= 0 && at < len(x.tokens) {
		x.tokens = x.tokens[:at]
	}
}

func (x *expression) addOpnd(text string, v num.Num) {
	x.lastOpStart = x.add(abbreviate(text), &v)
	x.lastOpndBrace = false
	x.lastBinOpStart = -1
}

func (x *expression) removeLastOpnd() {
	x.truncate(x.lastOpStart)
	x.lastOpStart = -1
}

func (x *expression) addBinOp(name string) {
	x.lastBinOpStart = x.add(" ", nil)
	x.add(name, nil)
	x.add(" ", nil)
	x.lastOpStart = -1
}

// changeLastBinOp replaces the operator at the end. inversion says that
// the new one comes before what was already worked out, which then gets
// brackets: 1 × 2 + becomes (1 × 2) ^.
func (x *expression) changeLastBinOp(name string, inversion bool) {
	x.truncate(x.lastBinOpStart)
	if inversion {
		x.enclose()
	}
	x.addBinOp(name)
}

func (x *expression) pushOpndStart(at int) {
	if at == -1 {
		at = x.lastOpStart
	}
	if x.curOpnd < len(x.opndStarts) {
		x.opndStarts[x.curOpnd] = at
		x.curOpnd++
	}
}

func (x *expression) popOpndStart() {
	if x.curOpnd > 0 {
		x.curOpnd--
		x.lastOpStart = x.opndStarts[x.curOpnd]
	}
}

func (x *expression) openBrace() {
	x.pushOpndStart(x.add("(", nil))
	x.lastBinOpStart = -1
}

func (x *expression) closeBrace() {
	x.add(")", nil)
	x.popOpndStart()
	x.lastBinOpStart = -1
	x.lastOpndBrace = true
}

// enclose puts brackets around what was worked out before its turn.
func (x *expression) enclose() {
	start := 0
	if x.curOpnd > 0 {
		start = x.opndStarts[x.curOpnd-1]
	}
	x.insert(start, "(")
	x.add(")", nil)
}

func (x *expression) opndAdded() bool { return x.lastOpStart != -1 }

// addUnaryOp wraps the operand at the end in a function: 4 becomes √(4).
func (x *expression) addUnaryOp(name string) {
	if !x.lastOpndBrace {
		name += "("
	}
	x.insert(x.lastOpStart, name)
	if !x.lastOpndBrace {
		x.add(")", nil)
	}
	x.lastOpndBrace = false
	x.lastBinOpStart = -1
}

func (x *expression) String() string {
	var b strings.Builder
	for _, t := range x.tokens {
		b.WriteString(t.text)
	}
	return b.String()
}

// abbreviate shortens a long number for the expression: its start and its
// end with … between them.
func abbreviate(s string) string {
	const keep = 16
	if len(s) <= 2*keep+8 {
		return s
	}
	return s[:keep] + "…" + s[len(s)-keep:]
}

package calc

// A formula as text: the pieces it is made of and what it works out to. The
// grammar is that of the calculator of GNOME:
//
//   - × goes before +, and ^ before ×. 2^3^2 is 2^9 and -2^2 is -4.
//   - A function without brackets takes the value that follows and no more:
//     sin 30×2 is (sin 30)×2 and sin 30² is (sin 30)².
//   - No operator between two values multiplies, in the order of ×: 2π,
//     2(3+4), and 1÷2(3) is 1.5.
//   - 100+10% is 110, elsewhere 10% is 0.1.
//   - Brackets that are still open at the end are closed there.
//
// The bit operators have the order that they have in direct input.

import (
	"strings"

	"github.com/mevdschee/calc4win/internal/num"
)

// formulaError is what is wrong with a formula, and where.
type formulaError struct {
	msg        string
	start, end int
}

const (
	errMalformed = "Malformed expression"
	// maxNesting is how deep the parts of a formula can nest.
	maxNesting = 1000
)

type tokenKind int

const (
	tokEnd     tokenKind = iota
	tokNumber            // digits that were typed
	tokValue             // a number that was worked out, see span
	tokConst             // π, e, rand, ans
	tokFunc              // a function in front of its number
	tokOp                // an operator between two numbers
	tokSup               // a raised number: ², ⁻¹
	tokFact              // !
	tokPercent           // %
	tokOpen
	tokClose
	tokBar // | of |x|
	tokUnknown
)

type lexeme struct {
	kind       tokenKind
	cmd        Cmd
	val        num.Num // of a tokValue
	start, end int
}

// Functions that have no key.
const (
	fnInt Cmd = -1 - iota
	fnFrac
	fnRound
	fnSign
	cmdTau
	cmdAns
)

// word is what a name in a formula stands for.
type word struct {
	kind tokenKind
	cmd  Cmd
}

var realWords = map[string]word{
	"sqrt": {tokFunc, Sqrt}, "cbrt": {tokFunc, CubeRoot}, "abs": {tokFunc, Abs},
	"floor": {tokFunc, Floor}, "ceil": {tokFunc, Ceil}, "round": {tokFunc, fnRound},
	"int": {tokFunc, fnInt}, "frac": {tokFunc, fnFrac}, "sgn": {tokFunc, fnSign},
	"ln": {tokFunc, Ln}, "log": {tokFunc, Log},
	"sin": {tokFunc, Sin}, "cos": {tokFunc, Cos}, "tan": {tokFunc, Tan},
	"asin": {tokFunc, Asin}, "acos": {tokFunc, Acos}, "atan": {tokFunc, Atan},
	"sinh": {tokFunc, Sinh}, "cosh": {tokFunc, Cosh}, "tanh": {tokFunc, Tanh},
	"asinh": {tokFunc, Asinh}, "acosh": {tokFunc, Acosh}, "atanh": {tokFunc, Atanh},
	"dms": {tokFunc, DMS}, "deg": {tokFunc, Degrees},
	"mod": {tokOp, Mod}, "yroot": {tokOp, Root}, "logbase": {tokOp, LogBase},
	"pi": {tokConst, Pi}, "e": {tokConst, Euler}, "tau": {tokConst, cmdTau},
	"rand": {tokConst, Rand}, "ans": {tokConst, cmdAns},
}

// integerWords are those of the programmer mode. None of them is made of
// hex digits only, so FF AND 3 is clear without its spaces too.
var integerWords = map[string]word{
	"abs": {tokFunc, Abs}, "sgn": {tokFunc, fnSign}, "not": {tokFunc, Not},
	"mod": {tokOp, Mod}, "and": {tokOp, And}, "or": {tokOp, Or}, "xor": {tokOp, Xor},
	"lsh": {tokOp, Lsh}, "rsh": {tokOp, Rsh}, "rol": {tokOp, RoL}, "ror": {tokOp, RoR},
	"rcl": {tokOp, RcL}, "rcr": {tokOp, RcR}, "ans": {tokConst, cmdAns},
}

const longestWord = 7

var inverses = map[Cmd]Cmd{Sin: Asin, Cos: Acos, Tan: Atan, Sinh: Asinh, Cosh: Acosh, Tanh: Atanh}

const (
	superDigits = "⁰¹²³⁴⁵⁶⁷⁸⁹"
	superMinus  = '⁻'
)

var supers = []rune(superDigits)

func superValue(r rune) int {
	for i, s := range supers {
		if r == s {
			return i
		}
	}
	return -1
}

func isLetter(r rune) bool { return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }

func digitValue(r rune, radix int) int {
	v := -1
	switch {
	case r >= '0' && r <= '9':
		v = int(r - '0')
	case r >= 'a' && r <= 'f':
		v = int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		v = int(r-'A') + 10
	}
	if v >= radix {
		return -1
	}
	return v
}

// wordAt returns the longest name at the start of text, and its length.
func wordAt(text []rune, integer bool) (word, int) {
	words := realWords
	if integer {
		words = integerWords
	}
	n := 0
	for n < len(text) && n < longestWord && isLetter(text[n]) {
		n++
	}
	for ; n > 0; n-- {
		if w, ok := words[strings.ToLower(string(text[:n]))]; ok {
			return w, n
		}
	}
	return word{}, 0
}

// WordAt returns the length of the name that a formula of a mode can have
// at the start of text, or 0.
func WordAt(text []rune, mode Mode) int {
	_, n := wordAt(text, mode == Programmer)
	return n
}

// lex cuts a formula in pieces. What makes no sense is a tokUnknown. The
// last piece is a tokEnd.
func lex(text []rune, spans []span, radix int, integer bool) []lexeme {
	var out []lexeme
	add := func(kind tokenKind, cmd Cmd, start, end int) {
		out = append(out, lexeme{kind: kind, cmd: cmd, start: start, end: end})
	}
	for i := 0; i < len(text); {
		if len(spans) > 0 && spans[0].start == i {
			out = append(out, lexeme{kind: tokValue, val: spans[0].val, start: i, end: spans[0].end})
			i, spans = spans[0].end, spans[1:]
			continue
		}
		limit := len(text) // a piece ends where a value starts
		if len(spans) > 0 {
			limit = spans[0].start
		}
		rest := text[i:limit]
		r := rest[0]
		if r == ' ' {
			i++
			continue
		}
		if isLetter(r) && (!integer || radix < 16 || digitValue(r, 16) < 0) || integer && isLetter(r) && startsWord(rest) {
			n := 0
			for n < len(rest) && isLetter(rest[n]) {
				n++
			}
			// Names can follow each other: 2πsin, pie. Letters that are
			// not all names are one unknown name.
			from := len(out)
			for at := 0; at < n; {
				w, l := wordAt(rest[at:n], integer)
				if l == 0 {
					if integer && radix == 16 && at > 0 && digitValue(rest[at], 16) >= 0 {
						n = at // digits: NOTFF
						break
					}
					out = out[:from]
					add(tokUnknown, None, i, i+n)
					break
				}
				add(w.kind, w.cmd, i+at, i+at+l)
				at += l
			}
			i += n
			continue
		}
		if digitValue(r, radix) >= 0 || r == '.' && !integer {
			n, point := 0, false
			for ; n < len(rest); n++ {
				if rest[n] == '.' && !integer && !point {
					point = true
				} else if digitValue(rest[n], radix) < 0 || integer && isLetter(rest[n]) && startsWord(rest[n:]) {
					break
				}
			}
			if n == 1 && point {
				add(tokUnknown, None, i, i+1)
			} else {
				add(tokNumber, None, i, i+n)
			}
			i += n
			continue
		}
		if superValue(r) >= 0 || r == superMinus {
			n := 1
			for n < len(rest) && superValue(rest[n]) >= 0 {
				n++
			}
			if r == superMinus && n == 1 {
				add(tokUnknown, None, i, i+1)
			} else {
				add(tokSup, None, i, i+n)
			}
			i += n
			continue
		}
		kind, cmd, n := symbol(rest, integer)
		add(kind, cmd, i, i+n)
		i += n
	}
	add(tokEnd, None, len(text), len(text))
	return out
}

func startsWord(text []rune) bool { _, n := wordAt(text, true); return n > 0 }

// symbol reads a piece that is not a number and not a name.
func symbol(rest []rune, integer bool) (tokenKind, Cmd, int) {
	has := func(s string) bool { return strings.HasPrefix(string(rest[:min(len(rest), 3)]), s) }
	switch rest[0] {
	case '+':
		return tokOp, Add, 1
	case '-', '−':
		return tokOp, Sub, 1
	case '×', '*':
		return tokOp, Mul, 1
	case '÷', '/':
		return tokOp, Div, 1
	case '^':
		return tokOp, Pow, 1
	case '(':
		return tokOpen, None, 1
	case ')':
		return tokClose, None, 1
	case '_':
		return tokConst, cmdAns, 1
	}
	if integer {
		switch {
		case has("%"):
			return tokOp, Mod, 1
		case has("&"):
			return tokOp, And, 1
		case has("|"):
			return tokOp, Or, 1
		case has("~"):
			return tokFunc, Not, 1
		case has("<<"):
			return tokOp, Lsh, 2
		case has(">>>"):
			return tokOp, URsh, 3
		case has(">>"):
			return tokOp, Rsh, 2
		}
		return tokUnknown, None, 1
	}
	switch rest[0] {
	case '%':
		return tokPercent, None, 1
	case '!':
		return tokFact, None, 1
	case '|':
		return tokBar, None, 1
	case '√':
		return tokFunc, Sqrt, 1
	case '∛':
		return tokFunc, CubeRoot, 1
	case 'π':
		return tokConst, Pi, 1
	case 'τ':
		return tokConst, cmdTau, 1
	}
	return tokUnknown, None, 1
}

// ---- from pieces to a tree ----

type node struct {
	kind       tokenKind // tokOpen is something between brackets
	cmd        Cmd
	a, b       *node // b is of an operator between two numbers
	val        num.Num
	start, end int
}

type parser struct {
	text  []rune
	toks  []lexeme
	at    int
	depth int
	bars  bool // inside |x|, where the next | closes
}

func (p *parser) peek() lexeme { return p.toks[p.at] }

func (p *parser) next() lexeme {
	t := p.toks[p.at]
	if t.kind != tokEnd {
		p.at++
	}
	return t
}

// fail stops with the piece that does not belong where it is.
func (p *parser) fail(t lexeme) {
	msg := errMalformed
	if t.kind == tokUnknown && isLetter(p.text[t.start]) {
		msg = "Unknown name “" + abbreviate(string(p.text[t.start:t.end])) + "”"
	}
	panic(formulaError{msg, t.start, t.end})
}

func parse(text []rune, toks []lexeme) (n *node, err *formulaError) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(formulaError)
			if !ok {
				panic(r)
			}
			err = &e
		}
	}()
	p := &parser{text: text, toks: toks}
	n = p.expr(0)
	if t := p.peek(); t.kind != tokEnd {
		p.fail(t)
	}
	return n, nil
}

const multiplied = 3 // the precedence of ×

// expr reads operators of a precedence of at least min.
func (p *parser) expr(min int) *node {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxNesting {
		p.fail(p.peek())
	}
	left := p.unary()
	for {
		t := p.peek()
		op, prec := t.cmd, 0
		switch t.kind {
		case tokOp:
			prec = precedence(op)
		case tokNumber, tokValue:
			if before := p.toks[p.at-1].kind; before == tokNumber || before == tokValue {
				p.fail(t) // 2 3
			}
			op, prec = Mul, multiplied
		case tokConst, tokFunc, tokOpen:
			op, prec = Mul, multiplied
		case tokBar:
			if p.bars {
				return left
			}
			op, prec = Mul, multiplied
		default:
			return left
		}
		if prec < min {
			return left
		}
		if t.kind == tokOp {
			p.next()
		}
		above := prec + 1
		if op == Pow {
			above = prec // from right to left
		}
		right := p.expr(above)
		left = &node{kind: tokOp, cmd: op, a: left, b: right, start: left.start, end: right.end}
	}
}

// unary reads a value that can have a sign.
func (p *parser) unary() *node {
	if t := p.peek(); t.kind == tokOp && (t.cmd == Sub || t.cmd == Add) {
		p.next()
		n := p.expr(precedence(Pow))
		if t.cmd == Sub {
			n = &node{kind: tokFunc, cmd: Sign, a: n, start: t.start, end: n.end}
		}
		return n
	}
	n := p.primary()
	for {
		t := p.peek()
		switch t.kind {
		case tokFact:
			n = &node{kind: tokFunc, cmd: Fact, a: n, start: n.start, end: t.end}
		case tokPercent:
			n = &node{kind: tokPercent, a: n, start: n.start, end: t.end}
		case tokSup:
			n = &node{kind: tokOp, cmd: Pow, a: n, b: p.raised(t), start: n.start, end: t.end}
		default:
			return n
		}
		p.next()
	}
}

// raised returns the number of ² or ⁻¹, which is decimal in every base.
func (p *parser) raised(t lexeme) *node {
	digits := make([]byte, 0, t.end-t.start)
	for _, r := range p.text[t.start:t.end] {
		if r == superMinus {
			digits = append(digits, '-')
		} else {
			digits = append(digits, byte('0'+superValue(r)))
		}
	}
	v, err := num.Parse(string(digits), 10)
	if err != nil {
		panic(formulaError{err.Error(), t.start, t.end})
	}
	return &node{kind: tokValue, val: v, start: t.start, end: t.end}
}

func (p *parser) primary() *node {
	t := p.next()
	switch t.kind {
	case tokNumber, tokConst:
		return &node{kind: t.kind, cmd: t.cmd, start: t.start, end: t.end}
	case tokValue:
		return &node{kind: tokValue, val: t.val, start: t.start, end: t.end}
	case tokOpen, tokBar:
		bars := p.bars
		p.bars = t.kind == tokBar
		n := p.expr(0)
		p.bars = bars
		closing := tokClose
		n = &node{kind: tokOpen, a: n, start: t.start, end: n.end}
		if t.kind == tokBar {
			closing = tokBar
			n.kind, n.cmd = tokFunc, Abs
		}
		if c := p.peek(); c.kind == closing {
			n.end = p.next().end
		} else if c.kind != tokEnd {
			p.fail(c)
		}
		return n
	case tokFunc:
		cmd := t.cmd
		var power *node
		if s := p.peek(); s.kind == tokSup { // sin⁻¹ 0.5, sin² 30
			p.next()
			inverse, ok := inverses[cmd]
			if ok && string(p.text[s.start:s.end]) == "⁻¹" {
				cmd = inverse
			} else {
				power = p.raised(s)
			}
		}
		a := p.argument()
		n := &node{kind: tokFunc, cmd: cmd, a: a, start: t.start, end: a.end}
		if power != nil {
			n = &node{kind: tokOp, cmd: Pow, a: n, b: power, start: t.start, end: a.end}
		}
		return n
	}
	p.fail(t)
	return nil
}

// argument reads the number of a function.
func (p *parser) argument() *node {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > maxNesting {
		p.fail(p.peek())
	}
	if t := p.peek(); t.kind == tokOp && t.cmd == Sub {
		p.next()
		a := p.argument()
		return &node{kind: tokFunc, cmd: Sign, a: a, start: t.start, end: a.end}
	}
	n := p.primary()
	for p.peek().kind == tokFact {
		n = &node{kind: tokFunc, cmd: Fact, a: n, start: n.start, end: p.next().end}
	}
	return n
}

// ---- from a tree to a number ----

type evaluator struct {
	arith
	text  []rune
	radix int
	ans   num.Num
}

func (v *evaluator) check(z num.Num, err error, at *node) num.Num {
	if err != nil {
		panic(formulaError{err.Error(), at.start, at.end})
	}
	return z
}

func (v *evaluator) run(n *node) (z num.Num, err *formulaError) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(formulaError)
			if !ok {
				panic(r)
			}
			err = &e
		}
	}()
	return v.value(n), nil
}

// literal returns a number that was typed. negative is for one with a
// minus sign in front: -128 fits in 8 bits and 128 does not.
func (v *evaluator) literal(n *node, negative bool) num.Num {
	z, err := num.Parse(string(v.text[n.start:n.end]), v.radix)
	v.check(z, err, n)
	if negative && v.radix == 10 {
		z = num.Neg(z)
	}
	if !v.ctx.Fits(z, v.radix) {
		panic(formulaError{"Does not fit in " + bitsText(v.ctx.Bits), n.start, n.end})
	}
	z = v.ctx.Wrap(z)
	if negative && v.radix != 10 {
		z = v.ctx.Wrap(num.Neg(z))
	}
	return z
}

func (v *evaluator) value(n *node) num.Num {
	switch n.kind {
	case tokNumber:
		return v.literal(n, false)
	case tokValue:
		return v.ctx.Wrap(n.val)
	case tokOpen:
		return v.value(n.a)
	case tokPercent:
		z, err := v.ctx.Div(v.value(n.a), num.Int(100))
		return v.check(z, err, n)
	case tokConst:
		switch n.cmd {
		case Pi:
			return v.ctx.Pi()
		case Euler:
			return v.ctx.E()
		case Rand:
			return v.ctx.Rand()
		case cmdTau:
			z, err := v.ctx.Mul(num.Int(2), v.ctx.Pi())
			return v.check(z, err, n)
		}
		return v.ctx.Wrap(v.ans)
	case tokFunc:
		if n.cmd == Sign && n.a.kind == tokNumber {
			return v.literal(n.a, true)
		}
		x := v.value(n.a)
		z, err := v.call(n.cmd, x)
		return v.ctx.Wrap(v.check(z, err, n.a))
	}
	x := v.value(n.a)
	y := v.value(n.b)
	if n.b.kind == tokPercent && (n.cmd == Add || n.cmd == Sub) {
		part, err := v.ctx.Mul(x, y)
		y = v.check(part, err, n.b)
	}
	z, err := v.operate(n.cmd, x, y)
	return v.ctx.Wrap(v.check(z, err, n.b))
}

func (v *evaluator) call(c Cmd, x num.Num) (num.Num, error) {
	switch c {
	case Sign:
		return num.Neg(x), nil
	case fnInt:
		return num.Trunc(x), nil
	case fnFrac:
		return v.ctx.FracPart(x)
	case fnSign:
		return num.Int(int64(x.Sign())), nil
	case fnRound: // a half goes away from zero
		z, err := v.ctx.Add(num.Abs(x), num.Frac(1, 2))
		if err != nil {
			return x, err
		}
		if z = num.Floor(z); x.Sign() < 0 {
			z = num.Neg(z)
		}
		return z, nil
	}
	return v.apply(c, x)
}

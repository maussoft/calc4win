package calc

// Formula input: the display is a line of text that is typed, with a cursor
// and a selection, and = works it out. How it reacts follows the calculator
// of GNOME:
//
//   - = puts the outcome in the place of the formula. An operator goes on
//     with it, a digit starts a new formula, and = again brings the formula
//     back.
//   - When something is wrong the formula stays, with the part that is
//     wrong selected, so that typing replaces it.
//   - Every change can be undone, also = and C.

import (
	"strconv"
	"strings"

	"github.com/mevdschee/calc4win/internal/num"
)

// The undo steps that are kept: how many, and how many characters they can
// have together.
const (
	maxUndo      = 500
	maxUndoChars = 8 << 20
)

// span is a number in a formula that was worked out or recalled. It stands
// for the number itself and not for the digits that are shown of it, so
// 1÷3 = ×3 = is 1. Changing its digits makes it text.
type span struct {
	start, end int
	val        num.Num
}

// format is how the numbers of a line are written.
type format struct {
	radix, bits, digits int
	fe                  bool
}

// Line is the text of a formula with its numbers. It does not change.
type Line struct {
	text  []rune
	spans []span
	form  format
}

// lineState is a step that undo goes back to.
type lineState struct {
	Line
	cursor, anchor int // what is between them is selected
	solved         bool
	equation       string // what = worked out
	carry          bool
}

// Formula is the calculator of one mode with formula input.
type Formula struct {
	// OnResult is called with every formula that is worked out, for the
	// history.
	OnResult func(expression, result string, value num.Num, line Line)

	lineState
	angle   num.Angle
	integer bool
	mode    Mode
	mem     *Memory
	err     string
	ans     num.Num // the last outcome
	raised  bool    // digits are typed as an exponent
	undo    []lineState
	redo    []lineState
	last    string // the last line of the history

	toks []lexeme // of the text, or nil
}

// NewFormula returns a calculator with formula input. digits is the number
// of digits of a number that does not end.
func NewFormula(mode Mode, mem *Memory, digits int) *Formula {
	if mem == nil {
		mem = new(Memory)
	}
	f := &Formula{mode: mode, integer: mode == Programmer, mem: mem}
	f.form = format{radix: 10, digits: digits}
	return f
}

// ---- what the display shows ----

// Text returns the formula, with "." as the decimal point and without
// grouping.
func (f *Formula) Text() string { return string(f.text) }

// Runes returns the characters of the formula, which must not be changed.
func (f *Formula) Runes() []rune { return f.text }

// Selection returns where the selection starts and ends. They are the same
// when nothing is selected.
func (f *Formula) Selection() (start, end int) {
	return min(f.cursor, f.anchor), max(f.cursor, f.anchor)
}

// Cursor returns where the cursor is.
func (f *Formula) Cursor() int { return f.cursor }

// Selected returns the text that is selected, or all of it.
func (f *Formula) Selected() string {
	start, end := f.Selection()
	if start == end {
		start, end = 0, len(f.text)
	}
	return string(f.text[start:end])
}

// Err returns what is wrong with the formula, or "".
func (f *Formula) Err() string { return f.err }

// Expression returns the formula that the outcome in the display is of.
func (f *Formula) Expression() string {
	if f.solved && f.IsValue() {
		return f.equation
	}
	return ""
}

// Recording reports whether a number is being typed.
func (f *Formula) Recording() bool { return !f.IsValue() }

// IsValue reports whether the display has a number that was worked out or
// recalled, and nothing else.
func (f *Formula) IsValue() bool {
	return len(f.spans) == 1 && f.spans[0].start == 0 && f.spans[0].end == len(f.text)
}

// Number returns the number in the display as the engine writes it, with e
// for an exponent, when there is nothing else in the display.
func (f *Formula) Number() (string, bool) {
	if !f.IsValue() {
		return "", false
	}
	ctx := f.ctx()
	return ctx.Text(f.spans[0].val, f.form.radix, f.form.fe), true
}

// Radix returns the base of the numbers: 2, 8, 10 or 16.
func (f *Formula) Radix() int { return f.form.radix }

// Bits returns the size of a number in the programmer mode, or 0.
func (f *Formula) Bits() int { return f.form.bits }

// Carry reports whether the bit that RcL and RcR turn through is set.
func (f *Formula) Carry() bool { return f.carry }

// Angle returns the unit of angles.
func (f *Formula) Angle() num.Angle { return f.angle }

// FE reports whether an outcome is shown with an exponent.
func (f *Formula) FE() bool { return f.form.fe }

// Digits returns the number of digits of a number that does not end.
func (f *Formula) Digits() int { return f.form.digits }

// Parens returns the number of brackets that are open.
func (f *Formula) Parens() int {
	n := 0
	for _, t := range f.tokens() {
		switch {
		case t.kind == tokOpen:
			n++
		case t.kind == tokClose && n > 0:
			n--
		}
	}
	return n
}

// Numbers calls fn with the place of every number in the formula.
func (f *Formula) Numbers(fn func(start, end int)) {
	for _, t := range f.tokens() {
		if t.kind == tokNumber || t.kind == tokValue {
			fn(t.start, t.end)
		}
	}
}

// Head returns the first digits, in a base, of the number that the cursor
// is at, and whether it has more; "" when there is none.
func (f *Formula) Head(radix, digits int) (string, bool) {
	i := f.numberAt()
	if i < 0 {
		return "", false
	}
	v, err := f.numberOf(f.tokens()[i])
	if err != nil {
		return "", false
	}
	ctx := f.ctx()
	return ctx.Head(v, radix, digits)
}

// Value returns the outcome of the formula, or zero when it has none.
func (f *Formula) Value() num.Num {
	v, _, _ := f.evaluate()
	return v
}

// Content returns the formula, to keep it.
func (f *Formula) Content() Line { return f.Line }

func (f *Formula) ctx() num.Ctx {
	return num.Ctx{Digits: f.form.digits, Integer: f.integer, Bits: f.form.bits}
}

func (f *Formula) tokens() []lexeme {
	if f.toks == nil {
		f.toks = lex(f.text, f.spans, f.form.radix, f.integer)
	}
	return f.toks
}

// numberAt returns which of the tokens is the number that the cursor is
// at, or -1.
func (f *Formula) numberAt() int {
	for i, t := range f.tokens() {
		if (t.kind == tokNumber || t.kind == tokValue) && t.start <= f.cursor && f.cursor <= t.end {
			return i
		}
	}
	return -1
}

// numberOf returns the value of a number token, cut to size.
func (f *Formula) numberOf(t lexeme) (num.Num, error) {
	v, err := t.val, error(nil)
	if t.kind == tokNumber {
		v, err = num.Parse(string(f.text[t.start:t.end]), f.form.radix)
	}
	ctx := f.ctx()
	return ctx.Wrap(v), err
}

func bitsText(bits int) string { return strconv.Itoa(bits) + " bits" }

// Raised writes a number with an exponent as a formula has it: 1.5e+10
// becomes 1.5×10¹⁰.
func Raised(s string) string {
	mant, exp, ok := strings.Cut(s, "e")
	if !ok {
		return s
	}
	var b strings.Builder
	b.WriteString(mant + "×10")
	for _, r := range exp {
		switch {
		case r == '-' || r == '−':
			b.WriteRune(superMinus)
		case r >= '0' && r <= '9':
			b.WriteRune(supers[r-'0'])
		}
	}
	return b.String()
}

// write returns a number as the line has it.
func write(v num.Num, form format, integer bool) []rune {
	ctx := num.Ctx{Digits: form.digits, Integer: integer, Bits: form.bits}
	s := ctx.Text(v, form.radix, form.fe)
	if form.radix == 10 {
		s = Raised(s)
	}
	return []rune(strings.Replace(s, "-", "−", 1))
}

// ---- changing the line ----

// remember keeps the line for undo, before it is changed.
func (f *Formula) remember() {
	f.undo = append(f.undo, f.lineState)
	f.redo = nil
	chars, from := 0, len(f.undo)
	for from > 0 && len(f.undo)-from < maxUndo {
		chars += len(f.undo[from-1].text)
		if chars > maxUndoChars && from < len(f.undo) {
			break
		}
		from--
	}
	if from > 0 {
		f.undo = append([]lineState(nil), f.undo[from:]...)
	}
}

// Undo goes back a step.
func (f *Formula) Undo() { f.step(&f.undo, &f.redo) }

// Redo does again what was undone.
func (f *Formula) Redo() { f.step(&f.redo, &f.undo) }

// CanUndo and CanRedo report whether there is something to do.
func (f *Formula) CanUndo() bool { return len(f.undo) > 0 }
func (f *Formula) CanRedo() bool { return len(f.redo) > 0 }

func (f *Formula) step(from, to *[]lineState) {
	n := len(*from)
	if n == 0 {
		return
	}
	*to = append(*to, f.lineState)
	form := f.form
	f.lineState = (*from)[n-1]
	*from = (*from)[:n-1]
	f.err, f.raised, f.toks = "", false, nil
	f.setFormat(form)
}

// splice replaces a part of the line. A value that is changed becomes
// text, and so does one that gets a digit next to it: together they read as
// another number.
func (f *Formula) splice(start, end int, text []rune, spans []span) {
	out := make([]rune, 0, len(f.text)+len(text)-(end-start))
	out = append(append(append(out, f.text[:start]...), text...), f.text[end:]...)
	var all []span
	for _, s := range f.spans {
		if s.end <= start {
			all = append(all, s)
		}
	}
	for _, s := range spans {
		all = append(all, span{s.start + start, s.end + start, s.val})
	}
	for _, s := range f.spans {
		if s.start >= end {
			shift := len(text) - (end - start)
			all = append(all, span{s.start + shift, s.end + shift, s.val})
		}
	}
	var kept []span
	for _, s := range all {
		before := s.start > 0 && f.numeral(out[s.start-1])
		after := s.end < len(out) && (f.numeral(out[s.end]) || superValue(out[s.end]) >= 0 && superValue(out[s.end-1]) >= 0)
		if !before && !after {
			kept = append(kept, s)
		}
	}
	f.text, f.spans = out, kept
	f.cursor = start + len(text)
	f.anchor = f.cursor
	f.err, f.toks, f.solved, f.equation = "", nil, false, ""
}

// numeral reports whether a character is one of a number.
func (f *Formula) numeral(r rune) bool { return r == '.' || digitValue(r, f.form.radix) >= 0 }

// place returns what an insertion replaces: the selection, or all of an
// outcome that a new number takes the place of.
func (f *Formula) place(number bool) (start, end int) {
	start, end = f.Selection()
	if number && start == end && f.IsValue() && f.cursor == len(f.text) {
		start = 0
	}
	return start, end
}

// Insert puts text at the cursor, in the place of the selection.
func (f *Formula) Insert(s string) {
	text := []rune(s)
	if len(text) == 0 {
		return
	}
	start, end := f.place(f.numeral(text[0]))
	f.remember()
	f.splice(start, end, text, nil)
}

// insertNumber puts a piece that starts with a number at the cursor, with
// × between it and a number that is there.
func (f *Formula) insertNumber(text []rune, spans []span) {
	start, end := f.place(true)
	if start > 0 && f.numeral(f.text[start-1]) {
		text = append([]rune{'×'}, text...)
		for i := range spans {
			spans[i].start++
			spans[i].end++
		}
	}
	if len(spans) > 0 && end < len(f.text) && f.numeral(f.text[end]) {
		text = append(text, '×')
	}
	f.remember()
	f.splice(start, end, text, spans)
}

// Recall puts a number at the cursor.
func (f *Formula) Recall(v num.Num) {
	if f.integer {
		whole, ok := num.Whole(v)
		if !ok {
			f.err = num.ErrOverflow.Error()
			return
		}
		ctx := f.ctx()
		v = ctx.Wrap(whole)
	}
	text := write(v, f.form, f.integer)
	f.raised = false
	f.insertNumber(text, []span{{0, len(text), v}})
}

// Load replaces the formula by one that was kept. It was made in the same
// mode, or in one with the same names.
func (f *Formula) Load(line Line) {
	f.remember()
	form := f.form
	f.lineState = lineState{Line: line, cursor: len(line.text), anchor: len(line.text), carry: f.carry}
	f.err, f.raised, f.toks = "", false, nil
	f.setFormat(form)
}

// setFormat writes the numbers of the line in another way.
func (f *Formula) setFormat(form format) {
	if f.form == form {
		return
	}
	ctx := num.Ctx{Digits: form.digits, Integer: f.integer, Bits: form.bits}
	var text []rune
	var spans []span
	done, cursor, anchor := 0, f.cursor, f.anchor
	for _, t := range f.tokens() {
		if t.kind != tokNumber && t.kind != tokValue {
			continue
		}
		text = append(text, f.text[done:t.start]...)
		done = t.end
		start := len(text)
		v, err := f.numberOf(t)
		if t.kind == tokNumber && (err != nil || form.radix == f.form.radix && form.bits == f.form.bits) {
			text = append(text, f.text[t.start:t.end]...)
		} else {
			v = ctx.Wrap(v)
			text = append(text, write(v, form, f.integer)...)
			// A minus sign belongs to the number: FF² of 8 bits is (−1)².
			if t.kind == tokValue || text[start] == '−' {
				spans = append(spans, span{start, len(text), v})
			}
		}
		for _, at := range []struct{ old, new *int }{{&f.cursor, &cursor}, {&f.anchor, &anchor}} {
			if *at.old > t.start {
				*at.new = len(text) + max(0, *at.old-t.end)
			}
		}
	}
	text = append(text, f.text[done:]...)
	f.text, f.spans, f.form, f.toks = text, spans, form, nil
	f.cursor, f.anchor = cursor, anchor
}

// SetDigits changes the number of digits of a number that does not end.
func (f *Formula) SetDigits(digits int) {
	form := f.form
	form.digits = digits
	f.setFormat(form)
}

// ---- the cursor ----

// MoveTo puts the cursor somewhere. selecting keeps the other end of the
// selection where it is.
func (f *Formula) MoveTo(at int, selecting bool) {
	f.cursor = max(0, min(at, len(f.text)))
	if !selecting {
		f.anchor = f.cursor
	}
	f.raised = false
}

// Move moves the cursor by a character, or to the end of the selection.
func (f *Formula) Move(by int, selecting bool) {
	start, end := f.Selection()
	switch {
	case selecting || start == end:
		f.MoveTo(f.cursor+by, selecting)
	case by < 0:
		f.MoveTo(start, false)
	default:
		f.MoveTo(end, false)
	}
}

// SelectAll selects the formula.
func (f *Formula) SelectAll() { f.anchor, f.cursor = 0, len(f.text) }

// Delete removes the selection, or the character after the cursor.
func (f *Formula) Delete() { f.remove(0, 1) }

func (f *Formula) remove(before, after int) {
	start, end := f.Selection()
	if start == end {
		start, end = max(0, start-before), min(len(f.text), end+after)
	}
	if start < end {
		f.remember()
		f.splice(start, end, nil, nil)
	}
}

// ---- the keys ----

// inserts is the text of the keys that only put text in the formula.
var inserts = map[Cmd]string{
	Add: "+", Sub: "−", Mul: "×", Div: "÷", Pow: "^", Mod: " mod ", Root: " yroot ", LogBase: " logbase ",
	And: " AND ", Or: " OR ", Xor: " XOR ", Lsh: " Lsh ", Rsh: " Rsh ",
	URsh: " >>> ", RoL: " RoL ", RoR: " RoR ", RcL: " RcL ", RcR: " RcR ",
	OpenParen: "(", CloseParen: ")", Percent: "%", Recip: "⁻¹", Sqr: "²", Cube: "³", Fact: "!",
	Sqrt: "√", CubeRoot: "∛", Abs: "|", Floor: "floor ", Ceil: "ceil ", Not: "NOT ", Ln: "ln ", Log: "log ",
	Sin: "sin ", Cos: "cos ", Tan: "tan ", Asin: "sin⁻¹ ", Acos: "cos⁻¹ ", Atan: "tan⁻¹ ",
	Sinh: "sinh ", Cosh: "cosh ", Tanh: "tanh ", Asinh: "sinh⁻¹ ", Acosh: "cosh⁻¹ ", Atanh: "tanh⁻¹ ",
	DMS: "dms ", Degrees: "deg ", Pi: "π", Euler: "e", Rand: "rand", PowE: "e^",
}

// integerKey tells the keys of inserts that the programmer mode has.
func integerKey(c Cmd) bool {
	return isBinary(c) && c != Root && c != LogBase || c == Not || c == OpenParen || c == CloseParen
}

// Process handles a key.
func (f *Formula) Process(c Cmd) {
	raised := f.raised
	if !isSetting(c) {
		f.raised = false
	}
	form := f.form
	switch {
	case isDigit(c):
		v := int(c - Digit0)
		if v >= f.form.radix {
			return
		}
		if raised {
			f.raised = true
			f.Insert(string(supers[v]))
			return
		}
		f.Insert("0123456789ABCDEF"[v : v+1])
		return
	case c == Sub && raised && f.cursor > 0 && f.text[f.cursor-1] == '0':
		f.raised = true
		f.Insert(string(superMinus))
		return
	case c == Mul && f.cursor == f.anchor && f.cursor > 0 && f.text[f.cursor-1] == '×':
		f.remember() // ** is ^
		f.splice(f.cursor-1, f.cursor, []rune{'^'}, nil)
		return
	case needsBits(c) && f.form.bits == 0:
		return
	case inserts[c] != "":
		if !f.integer || integerKey(c) {
			f.Insert(inserts[c])
		}
		return
	}
	switch c {
	case Point:
		if !f.integer {
			f.Insert(".")
		}
	case Pow10, Pow2:
		if !f.integer {
			f.insertNumber([]rune(map[Cmd]string{Pow10: "10^", Pow2: "2^"}[c]), nil)
		}
	case Exp:
		if !f.integer {
			start, _ := f.Selection()
			text := "×10"
			if start == 0 {
				text = "10"
			}
			f.Insert(text)
			f.raised = true
		}
	case Sign:
		f.toggleSign()
	case Back:
		f.remove(1, 0)
	case Clear:
		if len(f.text) > 0 {
			f.remember()
			f.splice(0, len(f.text), nil, nil)
		}
		f.err, f.carry = "", false
	case ClearEntry:
		f.clearEntry()
	case Equals:
		f.equals()

	case MemRecall:
		if f.mem.Set {
			f.Recall(f.mem.Val)
		}
	case MemClear:
		*f.mem = Memory{}
	case MemStore, MemAdd, MemSub:
		f.store(c)

	case FE:
		form.fe = !form.fe && !f.integer
		f.setFormat(form)
	case Deg, Rad, Grad:
		f.angle = map[Cmd]num.Angle{Deg: num.Degrees, Rad: num.Radians, Grad: num.Gradians}[c]
	case Hex, Dec, Oct, Bin:
		if f.integer {
			form.radix = map[Cmd]int{Hex: 16, Dec: 10, Oct: 8, Bin: 2}[c]
			f.setFormat(form)
		}
	case BitsAny, Bits8, Bits16, Bits32, Bits64, Bits128:
		if f.integer {
			form.bits = bitsOf[c]
			f.setFormat(form)
			f.carry = false
		}
	}
}

// Superscript types a raised digit.
func (f *Formula) Superscript(digit int) { f.Insert(string(supers[digit])) }

// Type handles a character from the keyboard that is not a key of its own.
// It reports whether a formula can have it.
func (f *Formula) Type(r rune) bool {
	if r >= '0' && r <= '9' {
		f.Process(Digit0 + Cmd(r-'0')) // also as an exponent
		return true
	}
	c, ok := map[rune]Cmd{
		'+': Add, '-': Sub, '−': Sub, '*': Mul, '×': Mul, '/': Div, '÷': Div, '^': Pow, '(': OpenParen, ')': CloseParen,
		'.': Point, ',': Point, '=': Equals, '\r': Equals, '\b': Back, 0x1B: Clear,
	}[r]
	if !ok && f.integer {
		c, ok = map[rune]Cmd{'%': Mod, '&': And, '|': Or, '~': Not, '<': Lsh, '>': Rsh}[r]
	} else if !ok {
		c, ok = map[rune]Cmd{'%': Percent, '!': Fact, '|': Abs, '@': Sqrt, '√': Sqrt, '∛': CubeRoot, '#': Cube, 'π': Pi}[r]
	}
	if ok {
		f.Process(c)
		return true
	}
	if isLetter(r) || r == ' ' || r == '_' || r == superMinus || superValue(r) >= 0 {
		f.raised = false
		f.Insert(string(r))
		return true
	}
	return false
}

// toggleSign changes the sign of the number at the cursor. Without one it
// types a minus sign.
func (f *Formula) toggleSign() {
	i := f.numberAt()
	if i < 0 || f.cursor != f.anchor {
		f.Insert("−")
		return
	}
	toks := f.tokens()
	t := toks[i]
	fromEnd := len(f.text) - f.cursor
	f.remember()
	switch {
	case t.kind == tokValue:
		ctx := f.ctx()
		v := ctx.Wrap(num.Neg(t.val))
		text := write(v, f.form, f.integer)
		fromEnd = len(f.text) - t.end
		f.splice(t.start, t.end, text, []span{{0, len(text), v}})
	case i > 0 && toks[i-1].kind == tokOp && toks[i-1].cmd == Sub && (i == 1 || toks[i-2].kind == tokOp || toks[i-2].kind == tokOpen || toks[i-2].kind == tokFunc):
		f.splice(toks[i-1].start, t.start, nil, nil)
	default:
		f.splice(t.start, t.start, []rune{'−'}, nil)
	}
	f.cursor = len(f.text) - fromEnd
	f.anchor = f.cursor
}

// clearEntry removes the number, name or operator before the cursor.
func (f *Formula) clearEntry() {
	if f.cursor != f.anchor {
		f.remove(0, 0)
		return
	}
	for i := len(f.tokens()) - 1; i >= 0; i-- {
		if t := f.toks[i]; t.kind != tokEnd && t.start < f.cursor {
			f.remember()
			f.splice(t.start, max(t.end, f.cursor), nil, nil)
			return
		}
	}
}

// evaluate works out the formula, which is zero when there is none.
func (f *Formula) evaluate() (v num.Num, carry bool, err *formulaError) {
	toks := f.tokens()
	if len(toks) == 1 {
		return num.Num{}, f.carry, nil
	}
	tree, err := parse(f.text, toks)
	if err != nil {
		return num.Num{}, f.carry, err
	}
	e := &evaluator{arith: arith{ctx: f.ctx(), angle: f.angle, carry: f.carry}, text: f.text, radix: f.form.radix, ans: f.ans}
	if f.integer {
		e.ans, _ = num.Whole(f.ans)
	}
	v, err = e.run(tree)
	if err != nil {
		return num.Num{}, f.carry, err
	}
	return v, e.carry, nil
}

// show puts what is wrong in the display and selects it.
func (f *Formula) show(err *formulaError) {
	f.err = err.msg
	f.anchor, f.cursor = err.start, err.end
}

func (f *Formula) equals() {
	if f.IsValue() {
		if f.solved {
			f.Undo() // back to the formula
		}
		return
	}
	if len(f.tokens()) == 1 {
		return
	}
	v, carry, err := f.evaluate()
	if err != nil {
		f.show(err)
		return
	}
	line, equation := f.Line, string(f.text)
	f.remember()
	text := write(v, f.form, f.integer)
	f.splice(0, len(f.text), text, []span{{0, len(text), v}})
	f.solved, f.equation, f.carry, f.ans = true, equation, carry, v
	// The same formula again, after looking back at it, is not news.
	ctx := f.ctx()
	result := ctx.Text(v, f.form.radix, f.form.fe)
	if entry := equation + "=" + result; entry != f.last {
		f.last = entry
		if f.OnResult != nil {
			f.OnResult(equation, result, v, line)
		}
	}
}

// store puts the outcome of the formula in the memory.
func (f *Formula) store(c Cmd) {
	v, _, err := f.evaluate()
	if err != nil {
		f.show(err)
		return
	}
	if c != MemStore {
		if c == MemSub {
			v = num.Neg(v)
		}
		ctx := num.Ctx{Digits: f.form.digits}
		sum, err := ctx.Add(f.mem.Val, v)
		if err != nil {
			return
		}
		v = sum
	}
	f.mem.Val, f.mem.Set = v, true
}

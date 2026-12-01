package calc

import (
	"github.com/mevdschee/calc4win/internal/num"
)

// maxDepth is how deep brackets and waiting operators can nest.
const maxDepth = 64

// Mode is the kind of calculator.
type Mode int

const (
	// Standard works out every operator at once: 1 + 2 × 3 is 9.
	Standard Mode = iota
	// Scientific has functions, brackets and the order of operations:
	// 1 + 2 × 3 is 7.
	Scientific
	// Programmer is for whole numbers in base 2, 8, 10 and 16, with the
	// order of operations and the bit operators. The numbers have no size,
	// or one of 8 to 128 bits.
	Programmer
)

// Memory is the number behind the M keys. All modes share it.
type Memory struct {
	Val num.Num
	Set bool
}

// Engine is the calculator of one mode.
type Engine struct {
	// OnResult is called with every finished calculation, for the history.
	OnResult func(expression, result string, value num.Num)

	precedence bool // × goes before +
	integer    bool // whole numbers only
	ctx        num.Ctx
	mem        *Memory

	record       bool  // a number is being typed
	input        input // that number
	numberString string
	err          string
	fe           bool
	radix        int
	angle        num.Angle
	carry        bool // the bit that RcL and RcR turn through
	pasting      bool // the keys come from text, see Paste

	currentVal num.Num // the number in the display
	lastVal    num.Num // the number before the operator
	holdVal    num.Num // the second number, for = pressed again
	opCode     Cmd     // the operator that waits for its second number
	prevOpCode Cmd     // the operator that gave currentVal, or None
	changeOp   bool    // an operator waits
	noPrevEqu  bool    // the last key was not =
	tempCom    Cmd     // this key
	lastCom    Cmd     // the key before it

	openParens  int
	parenVals   [maxDepth]num.Num
	parenOps    [maxDepth]Cmd
	precVals    [maxDepth]num.Num
	precOps     [maxDepth]Cmd // waiting operators; None marks a bracket
	precOpCount int

	expr  expression
	shown string  // the expression in the display
	done  []token // the expression that = finished, while it is shown

	// What numberString was made of, to not format a long number twice.
	textOf    num.Num
	textRadix int
	textFE    bool
	textValid bool
}

// New returns a calculator. digits is the number of digits of a number
// that does not end.
func New(mode Mode, mem *Memory, digits int) *Engine {
	e := &Engine{
		precedence: mode != Standard,
		integer:    mode == Programmer,
		ctx:        num.Ctx{Digits: digits, Integer: mode == Programmer},
		mem:        mem,
		noPrevEqu:  true,
		radix:      10,
	}
	if e.mem == nil {
		e.mem = new(Memory)
	}
	e.expr.reset()
	e.displayNum()
	return e
}

// ---- what the display shows ----

// Text returns the number in the display: in the current base, without
// grouping, with "." as the decimal point.
func (e *Engine) Text() string { return e.numberString }

// Err returns the error in the display, or "".
func (e *Engine) Err() string { return e.err }

// Expression returns the line above the number.
func (e *Engine) Expression() string { return e.shown }

// Value returns the number in the display.
func (e *Engine) Value() num.Num {
	if e.record {
		if v, err := e.input.value(e.radix); err == nil {
			return e.ctx.Wrap(v)
		}
	}
	return e.currentVal
}

// TextIn returns the number in the display in another base.
func (e *Engine) TextIn(radix int) string { return e.ctx.Text(e.Value(), radix, false) }

// Head returns the first digits of the number in the display in a base,
// and whether it has more.
func (e *Engine) Head(radix, digits int) (string, bool) { return e.ctx.Head(e.Value(), radix, digits) }

// Recording reports whether a number is being typed.
func (e *Engine) Recording() bool { return e.record }

// Radix returns the base of the display: 2, 8, 10 or 16.
func (e *Engine) Radix() int { return e.radix }

// Bits returns the size of a number in the programmer mode, or 0 when it
// has none.
func (e *Engine) Bits() int { return e.ctx.Bits }

// Carry reports whether the bit that RcL and RcR turn through is set.
func (e *Engine) Carry() bool { return e.carry }

// Angle returns the unit of angles.
func (e *Engine) Angle() num.Angle { return e.angle }

// FE reports whether numbers are shown with an exponent.
func (e *Engine) FE() bool { return e.fe }

// Parens returns the number of brackets that are open.
func (e *Engine) Parens() int { return e.openParens }

// Digits returns the number of digits of a number that does not end.
func (e *Engine) Digits() int { return e.ctx.Digits }

// SetDigits changes the number of digits of a number that does not end.
func (e *Engine) SetDigits(digits int) {
	e.ctx.Digits = digits
	e.textValid = false
	if e.err == "" {
		e.displayNum()
	}
}

// Recall puts a number in the display, as if it was typed.
func (e *Engine) Recall(v num.Num) {
	if e.err != "" {
		e.Process(Clear)
	}
	e.lastCom, e.tempCom = e.tempCom, MemRecall
	if !e.noPrevEqu {
		e.shown, e.done = "", nil
	}
	e.record = false
	e.checkAndAddLastBinOp(true)
	e.currentVal = v
	e.displayNum()
}

func (e *Engine) displayNum() {
	if e.record {
		e.numberString = e.input.String()
		e.textValid = false
		return
	}
	if e.integer {
		// Whole numbers only, also for a number from another mode.
		v, ok := num.Whole(e.currentVal)
		if !ok {
			e.currentVal = num.Num{}
			e.setError(num.ErrOverflow)
			return
		}
		e.currentVal = e.ctx.Wrap(v) // what does not fit in the size is dropped
	}
	if e.textValid && e.textOf == e.currentVal && e.textRadix == e.radix && e.textFE == e.fe {
		return
	}
	e.numberString = e.ctx.Text(e.currentVal, e.radix, e.fe)
	e.textOf, e.textRadix, e.textFE, e.textValid = e.currentVal, e.radix, e.fe, true
}

// setError puts an error in the display, above it what was asked.
func (e *Engine) setError(err error) {
	e.err = err.Error()
	if len(e.expr.tokens) > 0 {
		e.show()
	}
}

// reject forgets a key that makes no sense where it was pressed.
func (e *Engine) reject(c Cmd) {
	if !isSetting(c) {
		e.tempCom = e.lastCom
	}
}

func (e *Engine) show() { e.shown = e.expr.String() }

func (e *Engine) addOpnd() {
	if !e.expr.opndAdded() {
		e.expr.addOpnd(e.numberString, e.currentVal)
	}
}

func (e *Engine) binaryName(c Cmd) string {
	if c == Mod && e.integer {
		return "%"
	}
	return binaryNames[c]
}

// completeEquation ends the expression with = and hands it to the history.
func (e *Engine) completeEquation() {
	e.expr.add(" =", nil)
	e.show()
	e.done = append([]token(nil), e.expr.tokens...)
	e.completeLine()
}

func (e *Engine) completeLine() {
	if e.OnResult != nil {
		e.OnResult(e.expr.String(), e.numberString, e.currentVal)
	}
	e.expr.reset()
}

// checkAndAddLastBinOp is called when a new number takes the place of the
// one in the display. An operand that the expression already has, like the
// √(4) in 1 + √(4), is dropped from it. When it was all there is, it goes to
// the history as a calculation of its own: √(4) = 2.
func (e *Engine) checkAndAddLastBinOp(addToHistory bool) {
	if e.changeOp {
		if e.expr.opndAdded() {
			e.expr.removeLastOpnd()
			e.show()
		}
	} else if e.expr.opndAdded() && e.err == "" {
		if (isUnary(e.lastCom) || e.lastCom == Sign || e.lastCom == CloseParen) && e.openParens == 0 {
			if addToHistory {
				e.expr.add(" =", nil)
				e.completeLine()
			} else {
				e.expr.reset()
			}
			e.shown = ""
		} else {
			e.expr.removeLastOpnd()
			e.show()
		}
	}
}

func (e *Engine) clearTemporaryValues() {
	e.input.clear()
	e.record = true
	e.checkAndAddLastBinOp(true)
	e.displayNum()
	e.err = ""
}

// ---- the keys ----

// Process handles a key.
func (e *Engine) Process(c Cmd) {
	// A number right after a closing bracket multiplies: (2 + 3) 4.
	if e.err == "" && e.tempCom == CloseParen && (c == Point && !e.integer || isDigit(c) && int(c-Digit0) < e.radix) {
		e.Process(Mul)
	}
	if !isSetting(c) {
		e.lastCom = e.tempCom
		e.tempCom = c
	}
	// The expression that stays after = goes away with the next key of the
	// calculation.
	if !e.noPrevEqu && !isSetting(c) {
		e.shown, e.done = "", nil
	}
	if e.err != "" {
		switch c {
		case Clear:
		case ClearEntry:
			c = Clear
		default:
			e.reject(c)
			return
		}
	}
	if isDigit(c) && int(c-Digit0) >= e.radix || needsBits(c) && e.ctx.Bits == 0 {
		e.reject(c)
		return
	}

	// From typing a number to showing one, and back.
	if e.record {
		if isBinary(c) || isUnary(c) || isMemory(c) || isRadix(c) || isAngle(c) || isBits(c) ||
			c == FE || c == Pi || c == Euler || c == Rand || c == Equals || c == OpenParen || c == CloseParen ||
			c == Sign && e.bitsShown() {
			if !e.entered() {
				return
			}
		}
	} else if isDigit(c) || c == Point {
		e.record = true
		e.input.clear()
		e.checkAndAddLastBinOp(true)
	}

	switch {
	case isDigit(c):
		if !e.input.addDigit(int(c-Digit0), e.radix) {
			e.reject(c)
			return
		}
		if !e.inputFits() {
			e.input.backspace()
			e.reject(c)
			return
		}
		e.displayNum()
	case isBinary(c):
		e.binary(c)
	case isUnary(c):
		e.unary(c)
	default:
		e.other(c)
	}
}

// entered ends the typing of a number, which becomes the number in the
// display. It reports false when it is not a number that can be kept.
func (e *Engine) entered() bool {
	e.record = false
	v, err := e.input.value(e.radix)
	if err != nil {
		e.setError(err)
		return false
	}
	e.currentVal = v
	e.displayNum() // 3.000 becomes 3
	return true
}

// Paste handles the keys of text that was pasted. A number in it that
// does not fit in the size is cut to size, as a number from the memory is.
// Refusing its last digits, as when it is typed, would make it another
// number.
func (e *Engine) Paste(keys []Cmd) {
	e.pasting = true
	for _, c := range keys {
		e.Process(c)
	}
	e.pasting = false
	if e.record && e.err == "" && !e.inputFits() {
		e.entered()
	}
}

// bitsShown reports whether the display shows the bits of a number with a
// size, where there is no minus sign: ± then gives the number that is the
// negative one, 5 becomes FB in 8 bits.
func (e *Engine) bitsShown() bool { return e.ctx.Bits > 0 && e.radix != 10 }

// inputFits reports whether the number that is typed fits in the size.
func (e *Engine) inputFits() bool {
	if e.ctx.Bits == 0 || e.pasting {
		return true
	}
	v, err := e.input.value(e.radix)
	return err == nil && e.ctx.Fits(v, e.radix)
}

// rewrite writes the numbers of the expression again, also in the
// expression that = finished, after the base or the size changed.
func (e *Engine) rewrite() {
	tokens := e.expr.tokens
	if len(tokens) == 0 && e.shown != "" {
		tokens = e.done
	}
	for i, t := range tokens {
		if t.val != nil {
			tokens[i].text = abbreviate(e.ctx.Text(*t.val, e.radix, false))
		}
	}
	if len(tokens) > 0 {
		e.shown = (&expression{tokens: tokens}).String()
	}
}

// binary handles an operator between two numbers.
func (e *Engine) binary(c Cmd) {
	// An operator after an operator replaces it.
	if isBinary(e.lastCom) {
		inversion := false
		e.opCode = c
		// 1 × 2 + was already worked out to 2. Changing the + to ^ must not
		// make it 1 × 2^: the expression gets brackets, (1 × 2) ^.
		if e.precedence && e.prevOpCode != None {
			prev, last, now := precedence(e.prevOpCode), precedence(e.lastCom), precedence(c)
			if last <= prev && now > prev {
				inversion = true
				e.prevOpCode = None
			}
		}
		e.expr.changeLastBinOp(e.binaryName(c), inversion)
		e.show()
		return
	}
	e.addOpnd()

	// An operator already waits: 3 + 4 and now another +. It is worked out
	// first, unless the new one goes before it, as × does before +.
	if e.changeOp {
		for {
			nx, ni := precedence(c), precedence(e.opCode)
			if nx > ni && e.precedence {
				if e.precOpCount < maxDepth {
					e.precVals[e.precOpCount] = e.lastVal
					e.precOps[e.precOpCount] = e.opCode
					e.expr.pushOpndStart(-1)
				} else {
					e.precOpCount = maxDepth - 1
					e.reject(c)
				}
				e.precOpCount++
				break
			}
			e.currentVal = e.doOperation(e.opCode, e.currentVal, e.lastVal)
			e.prevOpCode = e.opCode
			if e.err == "" {
				e.displayNum()
				if !e.precedence {
					e.completeEquation()
					e.expr.addOpnd(e.numberString, e.currentVal)
				}
			}
			if e.precOpCount == 0 || e.precOps[e.precOpCount-1] == None {
				break
			}
			e.precOpCount--
			e.opCode = e.precOps[e.precOpCount]
			e.lastVal = e.precVals[e.precOpCount]
			if ni <= precedence(e.opCode) {
				e.expr.enclose()
			}
			e.expr.popOpndStart()
		}
	}
	if e.err != "" {
		return
	}
	e.lastVal = e.currentVal
	e.opCode = c
	e.expr.addBinOp(e.binaryName(c))
	e.show()
	e.noPrevEqu, e.changeOp = true, true
}

// unary handles a function of one number.
func (e *Engine) unary(c Cmd) {
	// Right after an operator the function is of the number before it:
	// 5 + 1/x is 5 + 1/5.
	if isBinary(e.lastCom) {
		e.currentVal = e.lastVal
	}
	// The expression gets the outcome of %, not the sign.
	if c != Percent {
		e.addOpnd()
		e.expr.addUnaryOp(unaryName(c, e.angle))
		e.show()
	}
	v, err := e.function(c, e.currentVal)
	if err != nil {
		e.setError(err)
		return
	}
	e.currentVal = v
	e.displayNum()
	if c == Percent {
		e.checkAndAddLastBinOp(true)
		e.expr.addOpnd(e.numberString, e.currentVal)
		e.show()
	}
}

// other handles the keys that are not a digit, an operator or a function.
func (e *Engine) other(c Cmd) {
	switch c {
	case Clear:
		if !e.changeOp {
			// Functions only: what was worked out stays out of the history.
			e.checkAndAddLastBinOp(false)
		}
		e.lastVal = num.Num{}
		e.changeOp = false
		e.openParens, e.precOpCount = 0, 0
		e.tempCom, e.lastCom, e.opCode, e.prevOpCode = None, None, None, None
		e.noPrevEqu = true
		e.carry = false
		e.expr.reset()
		e.shown = ""
		e.clearTemporaryValues()

	case ClearEntry:
		e.clearTemporaryValues()

	case Back:
		if !e.record {
			e.reject(c)
			return
		}
		e.input.backspace()
		e.displayNum()

	case Equals:
		e.equals()

	case OpenParen, CloseParen:
		e.paren(c)

	case Hex, Dec, Oct, Bin:
		if !e.integer {
			return
		}
		e.radix = map[Cmd]int{Hex: 16, Dec: 10, Oct: 8, Bin: 2}[c]
		e.displayNum()
		e.rewrite() // the numbers of the expression change with the base

	case BitsAny, Bits8, Bits16, Bits32, Bits64, Bits128:
		if !e.integer {
			return
		}
		// A number that gets less bits loses the ones on the left; one that
		// gets more keeps its sign.
		e.ctx.Bits = bitsOf[c]
		e.carry = false
		e.textValid = false
		if e.err == "" {
			e.displayNum()
			e.rewrite()
		}

	case Deg, Rad, Grad:
		e.angle = map[Cmd]num.Angle{Deg: num.Degrees, Rad: num.Radians, Grad: num.Gradians}[c]

	case Sign:
		if e.record {
			e.input.toggleSign()
			if !e.inputFits() { // 128 after -128 in 8 bits
				e.input.toggleSign()
				e.reject(c)
				return
			}
			e.displayNum()
			return
		}
		// On a number that is not being typed it is a function.
		if isBinary(e.lastCom) {
			e.currentVal = e.lastVal
		}
		e.addOpnd()
		e.currentVal = num.Neg(e.currentVal)
		e.displayNum()
		e.expr.addUnaryOp(unaryName(Sign, e.angle))
		e.show()

	case MemRecall:
		if !e.mem.Set {
			e.reject(c)
			return
		}
		e.checkAndAddLastBinOp(true)
		e.currentVal = e.mem.Val
		e.displayNum()

	case MemAdd, MemSub:
		v := e.currentVal
		if c == MemSub {
			v = num.Neg(v)
		}
		ctx := num.Ctx{Digits: e.ctx.Digits}
		if sum, err := ctx.Add(e.mem.Val, v); err == nil {
			e.mem.Val, e.mem.Set = sum, true
		}

	case MemStore:
		e.mem.Val, e.mem.Set = e.currentVal, true

	case MemClear:
		*e.mem = Memory{}

	case Pi, Euler, Rand:
		if e.integer {
			e.reject(c)
			return
		}
		e.checkAndAddLastBinOp(true) // like a number that is typed
		switch c {
		case Pi:
			e.currentVal = e.ctx.Pi()
		case Euler:
			e.currentVal = e.ctx.E()
		default:
			e.currentVal = e.ctx.Rand()
		}
		e.displayNum()

	case FE:
		if e.integer {
			return // whole numbers are written out
		}
		e.fe = !e.fe
		e.displayNum()

	case Exp:
		if !e.record || e.integer || !e.input.beginExp() {
			e.reject(c)
			return
		}
		e.displayNum()

	case Point:
		if !e.record || e.integer || !e.input.addPoint() {
			e.reject(c)
			return
		}
		e.displayNum()
	}
}

// equals works out everything that waits. Pressed again, it repeats the
// last operation with the same second number.
func (e *Engine) equals() {
	for open := e.openParens; open > 0 && e.err == ""; open-- {
		// Close the brackets that are still open.
		e.tempCom = e.lastCom
		e.Process(CloseParen)
		e.lastCom = e.tempCom
		e.tempCom = Equals
	}
	if !e.noPrevEqu {
		// A function may have changed the number since the last =.
		e.lastVal = e.currentVal
	}
	// 5 + = is 5 + 5.
	if isBinary(e.lastCom) {
		e.currentVal = e.lastVal
	}
	e.addOpnd()

	e.resolve()
	for e.precedence && e.precOpCount > 0 {
		e.precOpCount--
		e.opCode = e.precOps[e.precOpCount]
		e.lastVal = e.precVals[e.precOpCount]
		if precedence(e.prevOpCode) <= precedence(e.opCode) {
			e.expr.enclose()
		}
		e.expr.popOpndStart()
		e.noPrevEqu = true
		e.resolve()
	}
	if e.err == "" {
		e.completeEquation()
		e.lastVal = e.currentVal
		e.prevOpCode = None
		e.precOpCount = 0
	}
	e.changeOp = false
}

// resolve works out the operator that waits.
func (e *Engine) resolve() {
	if e.opCode == None {
		if e.err == "" {
			e.displayNum()
		}
		return
	}
	// The first = keeps the second number, the next ones use it again.
	if e.noPrevEqu {
		e.holdVal = e.currentVal
	} else {
		e.currentVal = e.holdVal
		e.displayNum()
		e.expr.addBinOp(e.binaryName(e.opCode))
		e.expr.addOpnd(e.numberString, e.currentVal)
	}
	e.currentVal = e.doOperation(e.opCode, e.currentVal, e.lastVal)
	e.prevOpCode = e.opCode
	e.lastVal = e.currentVal
	if e.err == "" {
		e.displayNum()
	}
	e.noPrevEqu = false
}

func (e *Engine) paren(c Cmd) {
	if (c == OpenParen && e.openParens >= maxDepth) || (c == CloseParen && e.openParens == 0) ||
		(e.precOpCount >= maxDepth && e.precOps[e.precOpCount-1] != None) {
		e.reject(c)
		return
	}
	if c == OpenParen {
		// A bracket right after a number multiplies: 2 (3 + 4).
		switch last := e.lastCom; {
		case isDigit(last), isUnary(last), last == Point, last == Sign, last == CloseParen,
			last == Pi, last == Euler, last == Rand, last == MemRecall:
			e.Process(Mul)
		}
		e.checkAndAddLastBinOp(true)
		e.expr.openBrace()
		e.show()

		// Keep the number and the operator that wait for the bracket.
		e.parenVals[e.openParens] = e.lastVal
		e.parenOps[e.openParens] = None
		if e.changeOp {
			e.parenOps[e.openParens] = e.opCode
		}
		e.openParens++
		if e.precOpCount < maxDepth {
			e.precOps[e.precOpCount] = None
			e.precOpCount++
		}
		e.lastVal = num.Num{}
		if isBinary(e.lastCom) {
			// 1 + ( starts as 1 + (0, and a number that is typed replaces
			// the 0.
			e.currentVal = num.Num{}
		}
		e.tempCom = None
		e.opCode = None
		e.changeOp = false
	} else {
		if isBinary(e.lastCom) {
			e.currentVal = e.lastVal
		}
		e.addOpnd()
		e.currentVal = e.doOperation(e.opCode, e.currentVal, e.lastVal)
		e.prevOpCode = e.opCode

		// The operators that wait inside the bracket.
		for e.precOpCount > 0 {
			e.precOpCount--
			e.opCode = e.precOps[e.precOpCount]
			if e.opCode == None {
				break
			}
			if precedence(e.prevOpCode) <= precedence(e.opCode) {
				e.expr.enclose()
			}
			e.expr.popOpndStart()
			e.lastVal = e.precVals[e.precOpCount]
			e.currentVal = e.doOperation(e.opCode, e.currentVal, e.lastVal)
			e.prevOpCode = e.opCode
		}
		e.expr.closeBrace()
		e.show()

		// Back to the number and the operator from before the bracket.
		e.openParens--
		e.lastVal = e.parenVals[e.openParens]
		e.opCode = e.parenOps[e.openParens]
		e.changeOp = e.opCode != None
	}
	if e.err == "" {
		e.displayNum()
	}
}

// doOperation returns last <op> cur.
func (e *Engine) doOperation(op Cmd, cur, last num.Num) num.Num {
	c := &e.ctx
	var z num.Num
	var err error
	switch op {
	case Add:
		z, err = c.Add(last, cur)
	case Sub:
		z, err = c.Sub(last, cur)
	case Mul:
		z, err = c.Mul(last, cur)
	case Div:
		z, err = c.Div(last, cur)
	case Mod:
		z, err = c.Mod(last, cur)
	case Pow:
		z, err = c.Pow(last, cur)
	case Root:
		z, err = c.Root(last, cur)
	case LogBase:
		z, err = c.LogBase(last, cur)
	case And:
		z, err = c.And(last, cur)
	case Or:
		z, err = c.Or(last, cur)
	case Xor:
		z, err = c.Xor(last, cur)
	case Lsh:
		z, err = c.Lsh(last, cur)
	case Rsh:
		z, err = c.Rsh(last, cur)
	case URsh:
		z, err = c.URsh(last, cur)
	case RoL:
		z, err = c.RoL(last, cur)
	case RoR:
		z, err = c.RoR(last, cur)
	case RcL:
		z, e.carry, err = c.RcL(last, cur, e.carry)
	case RcR:
		z, e.carry, err = c.RcR(last, cur, e.carry)
	default:
		return cur
	}
	if err != nil {
		e.setError(err)
		return cur
	}
	return z
}

// function returns the outcome of a key with one number.
func (e *Engine) function(c Cmd, x num.Num) (num.Num, error) {
	ctx := &e.ctx
	switch c {
	case Percent:
		// With × and ÷ it is a hundredth; with + and - a part of the
		// number before it: 200 + 10 % is 200 + 20.
		if e.opCode == Mul || e.opCode == Div {
			return ctx.Div(x, num.Int(100))
		}
		part, err := ctx.Div(e.lastVal, num.Int(100))
		if err != nil {
			return x, err
		}
		return ctx.Mul(x, part)
	case Recip:
		return ctx.Div(num.Int(1), x)
	case Sqr:
		return ctx.Mul(x, x)
	case Sqrt:
		return ctx.Sqrt(x)
	case Cube:
		return ctx.Pow(x, num.Int(3))
	case CubeRoot:
		return ctx.Root(x, num.Int(3))
	case Fact:
		return ctx.Fact(x)
	case Abs:
		return num.Abs(x), nil
	case Floor:
		return num.Floor(x), nil
	case Ceil:
		return num.Ceil(x), nil
	case Not:
		return ctx.Not(x)
	case Ln:
		return ctx.Ln(x)
	case Log:
		return ctx.Log10(x)
	case Pow10:
		return ctx.Pow(num.Int(10), x)
	case Pow2:
		return ctx.Pow(num.Int(2), x)
	case PowE:
		return ctx.Exp(x)
	case Sin:
		return ctx.Sin(x, e.angle)
	case Cos:
		return ctx.Cos(x, e.angle)
	case Tan:
		return ctx.Tan(x, e.angle)
	case Asin:
		return ctx.Asin(x, e.angle)
	case Acos:
		return ctx.Acos(x, e.angle)
	case Atan:
		return ctx.Atan(x, e.angle)
	case Sinh:
		return ctx.Sinh(x)
	case Cosh:
		return ctx.Cosh(x)
	case Tanh:
		return ctx.Tanh(x)
	case Asinh:
		return ctx.Asinh(x)
	case Acosh:
		return ctx.Acosh(x)
	case Atanh:
		return ctx.Atanh(x)
	case DMS:
		return e.sexagesimal(x, 60, 100)
	case Degrees:
		return e.sexagesimal(x, 100, 60)
	}
	return x, nil
}

// sexagesimal changes between degrees with a fraction (from 60, to 100)
// and degrees.minutes-seconds, 12.3045 for 12° 30' 45" (from 100, to 60).
func (e *Engine) sexagesimal(x num.Num, from, to int64) (z num.Num, err error) {
	ctx := &e.ctx
	step := func(a num.Num, op func(a, b num.Num) (num.Num, error), b num.Num) num.Num {
		if err != nil {
			return a
		}
		a, err = op(a, b)
		return a
	}
	f, t := num.Int(from), num.Int(to)
	deg := num.Trunc(x)
	rest := step(step(x, ctx.Sub, deg), ctx.Mul, f)
	min := num.Trunc(rest)
	sec := step(step(step(rest, ctx.Sub, min), ctx.Mul, f), ctx.Div, t)
	return step(deg, ctx.Add, step(step(min, ctx.Add, sec), ctx.Div, t)), err
}

// Package calc is the calculator behind the keys of calc4win. It takes one
// key at a time and keeps the number and the expression that the display
// shows. The way it reacts to the keys follows the engine of the Windows
// Calculator (CalcEngine in github.com/microsoft/calculator, MIT licensed):
// = repeats the last operation, % works on the number before it, an operator
// that is pressed after another replaces it. The numbers are those of
// package num, so they have no fixed size, unless the programmer mode is
// given one. No user interface, tested on any platform.
package calc

import "github.com/mevdschee/calc4win/internal/num"

// Cmd is a key of the calculator.
type Cmd int

const (
	None Cmd = iota

	// The digits, in order.
	Digit0
	Digit1
	Digit2
	Digit3
	Digit4
	Digit5
	Digit6
	Digit7
	Digit8
	Digit9
	DigitA
	DigitB
	DigitC
	DigitD
	DigitE
	DigitF

	Point
	Sign
	Exp // the exponent of a number that is typed: 1.5e+10
	Back
	Clear
	ClearEntry
	Equals
	OpenParen
	CloseParen

	// Operators between two numbers.
	Add
	Sub
	Mul
	Div
	Mod
	Pow
	Root
	LogBase
	And
	Or
	Xor
	Lsh
	Rsh
	// These work on the bits of a number that has a size.
	URsh // to the right, with zeros coming in
	RoL
	RoR
	RcL // through the carry
	RcR

	// Functions of one number.
	Percent
	Recip
	Sqr
	Sqrt
	Cube
	CubeRoot
	Fact
	Abs
	Floor
	Ceil
	Not
	Ln
	Log
	Pow10
	Pow2
	PowE
	Sin
	Cos
	Tan
	Asin
	Acos
	Atan
	Sinh
	Cosh
	Tanh
	Asinh
	Acosh
	Atanh
	DMS
	Degrees

	// Numbers of their own.
	Pi
	Euler
	Rand

	// The memory.
	MemClear
	MemRecall
	MemStore
	MemAdd
	MemSub

	// Settings.
	FE // numbers with an exponent
	Hex
	Dec
	Oct
	Bin
	Deg
	Rad
	Grad
	// The size of a whole number in the programmer mode.
	BitsAny // no size
	Bits8
	Bits16
	Bits32
	Bits64
	Bits128
)

func isDigit(c Cmd) bool  { return c >= Digit0 && c <= DigitF }
func isBinary(c Cmd) bool { return c >= Add && c <= RcR }
func isUnary(c Cmd) bool  { return c >= Percent && c <= Degrees }
func isMemory(c Cmd) bool { return c >= MemClear && c <= MemSub }
func isRadix(c Cmd) bool  { return c >= Hex && c <= Bin }
func isAngle(c Cmd) bool  { return c >= Deg && c <= Grad }
func isBits(c Cmd) bool   { return c >= BitsAny && c <= Bits128 }

// needsBits tells the operators that only a number with a size has.
func needsBits(c Cmd) bool { return c >= URsh && c <= RcR }

// BitsCmd returns the key for a size in bits; 0 is no size.
func BitsCmd(bits int) Cmd {
	for c := Bits8; c <= Bits128; c++ {
		if bitsOf[c] == bits {
			return c
		}
	}
	return BitsAny
}

var bitsOf = map[Cmd]int{BitsAny: 0, Bits8: 8, Bits16: 16, Bits32: 32, Bits64: 64, Bits128: 128}

// isSetting tells the keys that are not a step of the calculation.
func isSetting(c Cmd) bool {
	switch c {
	case FE, MemClear, MemStore, MemAdd, MemSub, Back, Exp:
		return true
	}
	return isRadix(c) || isAngle(c) || isBits(c)
}

// precedence orders the operators: a higher one is worked out first.
func precedence(c Cmd) int {
	switch c {
	case And:
		return 1
	case Add, Sub:
		return 2
	case Lsh, Rsh, URsh, RoL, RoR, RcL, RcR, Mod, Div, Mul:
		return 3
	case Pow, Root, LogBase:
		return 4
	}
	return 0 // Or, Xor
}

// binaryNames is how an operator is written in the expression.
var binaryNames = map[Cmd]string{
	Add: "+", Sub: "-", Mul: "×", Div: "÷", Mod: "Mod", Pow: "^", Root: "yroot",
	LogBase: "log base", And: "AND", Or: "OR", Xor: "XOR", Lsh: "Lsh", Rsh: "Rsh",
	URsh: ">>>", RoL: "RoL", RoR: "RoR", RcL: "RcL", RcR: "RcR",
}

// unaryNames is how a function is written in the expression: its name,
// with the number between brackets after it.
var unaryNames = map[Cmd]string{
	Recip: "1/", Sqr: "sqr", Sqrt: "√", Cube: "cube", CubeRoot: "cuberoot",
	Fact: "fact", Abs: "abs", Floor: "floor", Ceil: "ceil", Not: "NOT",
	Ln: "ln", Log: "log", Pow10: "10^", Pow2: "2^", PowE: "e^",
	Sin: "sin", Cos: "cos", Tan: "tan", Asin: "asin", Acos: "acos", Atan: "atan",
	Sinh: "sinh", Cosh: "cosh", Tanh: "tanh", Asinh: "asinh", Acosh: "acosh", Atanh: "atanh",
	DMS: "dms", Degrees: "degrees", Sign: "negate",
}

// The functions of an angle have the unit behind their name, as in MATLAB:
// sind(30) is the sine of 30 degrees, sin(1) of one radian and sing(50) of
// 50 gradians.
var angleMarks = map[num.Angle]string{num.Degrees: "d", num.Radians: "", num.Gradians: "g"}

func unaryName(c Cmd, angle num.Angle) string {
	if c >= Sin && c <= Atan {
		return unaryNames[c] + angleMarks[angle]
	}
	return unaryNames[c]
}

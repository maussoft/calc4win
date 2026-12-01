// Package num is the arithmetic of calc4win: numbers of any size, without
// machine words or floating point numbers of a fixed size anywhere.
//
// A Num is an exact fraction of two integers for as long as that is
// possible: what is typed, + - × ÷, powers with a whole exponent, roots that
// come out even and the bit operations. A result that has no exact form,
// like √2 or sin 1, is an approximation that is kept with more digits than
// are shown. No user interface, tested on any platform.
package num

import (
	"math/big"
)

// MaxBits is the size limit of an exact number: 4 million bits, which is a
// million hex digits or 1.26 million decimal digits. It keeps one operation
// well under a second. The denominator of a fraction has a smaller limit,
// see maxFracBits.
const MaxBits = 1 << 22

// maxExp is the largest binary exponent of an approximation, plus and minus.
const maxExp = 1 << 30

// guard is the number of bits that an approximation has more than are shown.
const guard = 64

// gcdLimit is the size in bits up to which the two halves of a fraction
// are reduced by their common divisor. Finding it takes the square of the
// size in time, which is seconds for two numbers at MaxBits.
const gcdLimit = 1 << 19

// Error is what a calculation can end in, as shown in the display.
type Error string

func (e Error) Error() string { return string(e) }

// The messages are those of the Windows Calculator.
const (
	ErrDivideByZero = Error("Cannot divide by zero")
	ErrUndefined    = Error("Result is undefined")
	ErrDomain       = Error("Invalid input")
	ErrOverflow     = Error("Overflow")
)

// Num is a number. It is a value: nothing changes a Num that exists.
type Num struct {
	q *big.Rat   // the exact value when f is nil; nil is zero
	f *big.Float // the approximation
}

var (
	ratZero = new(big.Rat)
	ratOne  = big.NewRat(1, 1)
	intOne  = big.NewInt(1)
)

// Int returns a whole number.
func Int(i int64) Num { return Num{q: new(big.Rat).SetInt64(i)} }

// Big returns a whole number of any size.
func Big(i *big.Int) Num { return Num{q: new(big.Rat).SetInt(i)} }

// Frac returns the fraction a/b; b is not zero.
func Frac(a, b int64) Num { return Num{q: big.NewRat(a, b)} }

func (a Num) rat() *big.Rat {
	if a.q == nil {
		return ratZero
	}
	return a.q
}

// Exact reports whether the number is a fraction and not an approximation.
func (a Num) Exact() bool { return a.f == nil }

// Sign returns -1, 0 or 1.
func (a Num) Sign() int {
	if a.f != nil {
		return a.f.Sign()
	}
	return a.rat().Sign()
}

// IsInt reports whether the number is whole.
func (a Num) IsInt() bool {
	if a.f != nil {
		return a.f.IsInt()
	}
	return a.rat().IsInt()
}

// BigInt returns the whole part of the number.
func (a Num) BigInt() *big.Int {
	if a.f != nil {
		i, _ := a.f.Int(nil)
		return i
	}
	q := a.rat()
	if q.IsInt() {
		return new(big.Int).Set(q.Num())
	}
	return new(big.Int).Quo(q.Num(), q.Denom())
}

// Ctx is how to calculate.
type Ctx struct {
	// Digits is the number of significant digits that is shown of a number
	// that does not end; approximations are kept with 19 digits more.
	Digits int
	// Integer is for whole numbers only, as in the programmer mode: a
	// division drops its remainder and nothing is ever approximated.
	Integer bool
	// Bits is the size of a whole number, see Sizes, or 0 for no size. It
	// counts with Integer only.
	Bits int
}

func (c *Ctx) digits() int {
	if c.Digits < 1 {
		return 32
	}
	return c.Digits
}

// prec is the size of an approximation in bits.
func (c *Ctx) prec() uint { return uint(c.digits()*3322/1000) + 1 + guard }

// catch turns the panic of a calculation into its error.
func catch(err *error) {
	switch r := recover().(type) {
	case nil:
	case Error:
		*err = r
	case big.ErrNaN:
		*err = ErrUndefined
	default:
		panic(r)
	}
}

// exact returns a fraction as a number. One that became too large to keep
// is approximated, or an overflow where that is not allowed.
func (c *Ctx) exact(r *big.Rat) Num {
	if r.Num().BitLen() > MaxBits || r.Denom().BitLen() > maxFracBits {
		if c.Integer {
			panic(ErrOverflow)
		}
		return c.approx(newf(c.prec()).SetRat(r))
	}
	return Num{q: r}
}

// approx returns an approximation as a number, rounded to the precision.
func (c *Ctx) approx(f *big.Float) Num {
	if f.IsInf() {
		panic(ErrOverflow)
	}
	if f.Sign() == 0 {
		return Num{}
	}
	if e := f.MantExp(nil); e > maxExp || e < -maxExp {
		panic(ErrOverflow)
	}
	if c.Integer {
		panic(ErrOverflow)
	}
	if f.Prec() != c.prec() {
		f = newf(c.prec()).Set(f)
	}
	return Num{f: f}
}

// float returns the number as a float of at least p bits. The result is
// shared with the number and must not be changed.
func float(a Num, p uint) *big.Float {
	if a.f != nil {
		return a.f
	}
	return newf(p).SetRat(a.rat())
}

func (c *Ctx) add(a, b Num) Num {
	if a.f == nil && b.f == nil {
		return c.exact(new(big.Rat).Add(a.rat(), b.rat()))
	}
	p := c.prec()
	x, y := float(a, p), float(b, p)
	z := newf(p).Add(x, y)
	// A sum that is tiny next to its terms is what their rounding left: zero.
	if z.Sign() != 0 && x.Sign() != 0 && y.Sign() != 0 {
		if z.MantExp(nil) < max(x.MantExp(nil), y.MantExp(nil))-int(p)+guard/2 {
			return Num{}
		}
	}
	return c.approx(z)
}

func (c *Ctx) mul(a, b Num) Num {
	if a.f == nil && b.f == nil {
		return c.exact(new(big.Rat).Mul(a.rat(), b.rat()))
	}
	p := c.prec()
	return c.approx(newf(p).Mul(float(a, p), float(b, p)))
}

func (c *Ctx) div(a, b Num) Num {
	if b.Sign() == 0 {
		if a.Sign() == 0 {
			panic(ErrUndefined)
		}
		panic(ErrDivideByZero)
	}
	if c.Integer {
		return Num{q: new(big.Rat).SetInt(new(big.Int).Quo(intOf(a), intOf(b)))}
	}
	p := c.prec()
	if a.f == nil && b.f == nil {
		x, y := a.rat(), b.rat()
		num := new(big.Int).Mul(x.Num(), y.Denom())
		den := new(big.Int).Mul(x.Denom(), y.Num())
		if min(num.BitLen(), den.BitLen()) > gcdLimit {
			// Two long numbers: an exact outcome only when it is whole.
			q, r := new(big.Int).QuoRem(num, den, new(big.Int))
			if r.Sign() == 0 {
				return c.exact(new(big.Rat).SetInt(q))
			}
			return c.approx(newf(p).Quo(newf(p).SetInt(num), newf(p).SetInt(den)))
		}
		return c.exact(new(big.Rat).SetFrac(num, den))
	}
	return c.approx(newf(p).Quo(float(a, p), float(b, p)))
}

// mod is the remainder of a division. For whole numbers it has the sign of
// a, as in C; otherwise the sign of b, as the Windows Calculator does.
func (c *Ctx) mod(a, b Num) Num {
	if b.Sign() == 0 {
		panic(ErrUndefined)
	}
	if c.Integer {
		return Num{q: new(big.Rat).SetInt(new(big.Int).Rem(intOf(a), intOf(b)))}
	}
	if a.f == nil && b.f == nil {
		return c.exact(ratMod(a.rat(), b.rat()))
	}
	p := c.prec()
	x, y := float(a, p), float(b, p)
	if x.Sign() == 0 {
		return Num{}
	}
	if x.MantExp(nil)-y.MantExp(nil) > int(p)-guard/2 {
		panic(ErrDomain) // the quotient has more digits than are known
	}
	xr, _ := x.Rat(nil)
	yr, _ := y.Rat(nil)
	return c.approx(newf(p).SetRat(ratMod(xr, yr)))
}

// ratMod returns a - b*floor(a/b).
func ratMod(a, b *big.Rat) *big.Rat {
	num := new(big.Int).Mul(a.Num(), b.Denom())
	den := new(big.Int).Mul(a.Denom(), b.Num())
	if den.Sign() < 0 {
		num.Neg(num)
		den.Neg(den)
	}
	q := new(big.Rat).SetInt(num.Div(num, den)) // Euclidean: floor for a positive divisor
	return q.Sub(a, q.Mul(b, q))
}

// Neg returns -a.
func Neg(a Num) Num {
	if a.f != nil {
		return Num{f: new(big.Float).Neg(a.f)}
	}
	if a.q == nil {
		return a
	}
	return Num{q: new(big.Rat).Neg(a.q)}
}

// Abs returns the number without its sign.
func Abs(a Num) Num {
	if a.Sign() < 0 {
		return Neg(a)
	}
	return a
}

// Cmp compares two numbers: -1, 0 or 1.
func Cmp(a, b Num) int {
	if a.f == nil && b.f == nil {
		return a.rat().Cmp(b.rat())
	}
	if sa, sb := a.Sign(), b.Sign(); sa != sb {
		if sa < sb {
			return -1
		}
		return 1
	}
	var p uint = guard
	for _, n := range []Num{a, b} {
		if n.f != nil {
			p = max(p, n.f.Prec()+guard)
		}
	}
	return float(a, p).Cmp(float(b, p))
}

// Trunc returns the whole part of a number: it rounds towards zero.
func Trunc(a Num) Num {
	if a.f != nil {
		if a.f.MantExp(nil) > int(a.f.Prec()) {
			return a // no digit after the point is known
		}
		i, _ := a.f.Int(nil)
		return Num{q: new(big.Rat).SetInt(i)}
	}
	q := a.rat()
	if q.IsInt() {
		return a
	}
	return Num{q: new(big.Rat).SetInt(new(big.Int).Quo(q.Num(), q.Denom()))}
}

// Whole returns the whole part of a number as an exact number. It reports
// false for an approximation that is too large to write out.
func Whole(a Num) (Num, bool) {
	if a.f == nil {
		return Trunc(a), true
	}
	if a.f.MantExp(nil) > MaxBits {
		return a, false
	}
	i, _ := a.f.Int(nil)
	return Num{q: new(big.Rat).SetInt(i)}, true
}

// Floor rounds down to a whole number.
func Floor(a Num) Num {
	t := Trunc(a)
	if t.f == nil && Cmp(a, t) < 0 {
		return Num{q: new(big.Rat).Sub(t.rat(), ratOne)}
	}
	return t
}

// Ceil rounds up to a whole number.
func Ceil(a Num) Num {
	t := Trunc(a)
	if t.f == nil && Cmp(a, t) > 0 {
		return Num{q: new(big.Rat).Add(t.rat(), ratOne)}
	}
	return t
}

// intOf returns the whole part of an exact number. The result is shared
// with the number and must not be changed.
func intOf(a Num) *big.Int {
	if a.f != nil {
		panic(ErrDomain)
	}
	q := a.rat()
	if q.IsInt() {
		return q.Num()
	}
	return new(big.Int).Quo(q.Num(), q.Denom())
}

func fromInt(i *big.Int) Num {
	if i.BitLen() > MaxBits {
		panic(ErrOverflow)
	}
	return Num{q: new(big.Rat).SetInt(i)}
}

// shift moves the bits of a by n places, to the left for a positive n. A
// negative number is taken as two's complement with ones without end in
// front: shifting right keeps its sign. With a size, what leaves on the
// left is gone.
func (c *Ctx) shift(a, n Num) Num {
	x, by := intOf(a), intOf(n)
	if x.Sign() == 0 || by.Sign() == 0 {
		return Num{q: new(big.Rat).SetInt(x)}
	}
	if by.Sign() > 0 {
		if w := c.width(); w > 0 {
			if by.Cmp(big.NewInt(int64(w))) >= 0 {
				return Num{}
			}
			return c.sizeOf(Big(new(big.Int).Lsh(x, uint(by.Int64()))))
		}
		if !by.IsInt64() || by.Int64() > MaxBits || x.BitLen()+int(by.Int64()) > MaxBits {
			panic(ErrOverflow)
		}
		return fromInt(new(big.Int).Lsh(x, uint(by.Int64())))
	}
	count := uint(x.BitLen() + 1) // enough to shift everything out
	if neg := new(big.Int).Neg(by); neg.IsInt64() && neg.Int64() < int64(count) {
		count = uint(neg.Int64())
	}
	return fromInt(new(big.Int).Rsh(x, count))
}

// ---- the operations, with their errors ----

// Add returns a + b.
func (c *Ctx) Add(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(c.add(c.sizeOf(a), c.sizeOf(b))), nil
}

// Sub returns a - b.
func (c *Ctx) Sub(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(c.add(c.sizeOf(a), Neg(c.sizeOf(b)))), nil
}

// Mul returns a × b.
func (c *Ctx) Mul(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(c.mul(c.sizeOf(a), c.sizeOf(b))), nil
}

// Div returns a ÷ b.
func (c *Ctx) Div(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(c.div(c.sizeOf(a), c.sizeOf(b))), nil
}

// Mod returns the remainder of a ÷ b.
func (c *Ctx) Mod(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(c.mod(c.sizeOf(a), c.sizeOf(b))), nil
}

// FracPart returns what follows the point: a minus its whole part.
func (c *Ctx) FracPart(a Num) (z Num, err error) {
	defer catch(&err)
	return c.add(a, Neg(Trunc(a))), nil
}

// And returns the bits that are set in both a and b.
func (c *Ctx) And(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(fromInt(new(big.Int).And(intOf(a), intOf(b)))), nil
}

// Or returns the bits that are set in a or in b.
func (c *Ctx) Or(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(fromInt(new(big.Int).Or(intOf(a), intOf(b)))), nil
}

// Xor returns the bits that are set in a or in b, and not in both.
func (c *Ctx) Xor(a, b Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(fromInt(new(big.Int).Xor(intOf(a), intOf(b)))), nil
}

// Not flips all bits of a, which is -a-1.
func (c *Ctx) Not(a Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(fromInt(new(big.Int).Not(intOf(a)))), nil
}

// Lsh shifts a to the left by n bits.
func (c *Ctx) Lsh(a, n Num) (z Num, err error) {
	defer catch(&err)
	return c.shift(c.sizeOf(a), c.sizeOf(n)), nil
}

// Rsh shifts a to the right by n bits and keeps its sign.
func (c *Ctx) Rsh(a, n Num) (z Num, err error) {
	defer catch(&err)
	return c.shift(c.sizeOf(a), Neg(Trunc(c.sizeOf(n)))), nil
}

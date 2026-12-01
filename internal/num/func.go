package num

// Powers, roots, logarithms, trigonometry and the factorial. A result is
// exact where it can be: 2^100, √(9/4), the cube root of -8, log 1000,
// sin 30° and 100! are fractions, √2 and sin 1 are approximations.

import (
	"crypto/rand"
	"math/big"
)

// Angle is the unit of an angle.
type Angle int

const (
	Degrees Angle = iota
	Radians
	Gradians
)

// maxFracBits is the size limit of the denominator of a fraction. It is
// smaller than MaxBits, because every operation on a fraction looks for the
// common divisor of its two halves.
const maxFracBits = 1 << 18

// maxExactFact is the largest n of which n! is worked out in full: it has
// 973,350 digits.
const maxExactFact = 200000

// floatNear returns the fraction q as a float with enough bits for its
// distance to at, which is small, to have p of them.
func floatNear(q, at *big.Rat, p uint) *big.Float {
	d := new(big.Rat).Sub(q, at)
	extra := 0
	if d.Sign() != 0 {
		if e := d.Num().BitLen() - d.Denom().BitLen(); e < 0 {
			extra = min(1-e, int(8*p)+4096)
		}
	}
	return newf(p + uint(extra)).SetRat(q)
}

// lnOf returns the natural logarithm of x, which is positive.
func lnOf(x Num, p uint) *big.Float {
	if x.f != nil {
		return lnFloat(x.f, p)
	}
	f := floatNear(x.rat(), ratOne, p)
	if f.Cmp(fint(p, 1)) == 0 && x.rat().Cmp(ratOne) != 0 {
		// Too near 1 for any precision: ln(1+d) is d.
		return newf(p).SetRat(new(big.Rat).Sub(x.rat(), ratOne))
	}
	return lnFloat(f, p)
}

// ---- powers and roots ----

func isOne(i *big.Int) bool { return i.IsInt64() && i.Int64() == 1 }

// unitPow returns x^n for an x of 1 or -1.
func unitPow(x, n *big.Int) *big.Int {
	if x.Sign() < 0 && n.Bit(0) == 1 {
		return big.NewInt(-1)
	}
	return big.NewInt(1)
}

// intPow returns x^n for whole numbers. With a negative n it is what is
// left of 1/x^-n without its fraction.
func intPow(x, n *big.Int) *big.Int {
	if x.CmpAbs(intOne) == 0 {
		return unitPow(x, n)
	}
	if n.Sign() < 0 {
		return new(big.Int)
	}
	if !n.IsInt64() || n.Int64() > MaxBits || int64(x.BitLen()-1)*n.Int64() > MaxBits {
		panic(ErrOverflow)
	}
	return new(big.Int).Exp(x, n, nil)
}

// ratPow returns x^n for a fraction and a whole n, when that fits.
func ratPow(x *big.Rat, n *big.Int) (*big.Rat, bool) {
	num, den := x.Num(), x.Denom()
	if isOne(den) && num.CmpAbs(intOne) == 0 {
		return new(big.Rat).SetInt(unitPow(num, n)), true
	}
	if !n.IsInt64() {
		return nil, false
	}
	e := n.Int64()
	if e < 0 {
		e = -e
		num, den = den, num
	}
	limit := int64(maxFracBits)
	if isOne(den) {
		limit = MaxBits
	}
	if e > MaxBits || int64(num.BitLen()-1)*e > limit || int64(den.BitLen()-1)*e > maxFracBits {
		return nil, false
	}
	exp := big.NewInt(e)
	a, b := new(big.Int).Exp(num, exp, nil), new(big.Int).Exp(den, exp, nil)
	if a.BitLen() > MaxBits {
		return nil, false
	}
	if b.Sign() < 0 { // the sign of an inverted negative number
		a.Neg(a)
		b.Neg(b)
	}
	return new(big.Rat).SetFrac(a, b), true
}

// The primes that maybePower looks at, and their product.
var (
	smallPrimes  = []uint64{3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41}
	primeProduct = new(big.Int).SetUint64(152125131763605)
)

// maybePower reports whether n can be the k-th power of a whole number. It
// looks at what is left of n after division by a few small primes, which a
// power cannot be just anything of. It is never wrong when it says no,
// which spares most long numbers the search for a root they do not have.
func maybePower(n *big.Int, k int) bool {
	if n.BitLen() < 1024 {
		return true
	}
	rest := new(big.Int).Rem(n, primeProduct).Uint64()
	for _, p := range smallPrimes {
		a, g, r := rest%p, uint64(k), p-1
		for r != 0 { // the common divisor of k and p-1
			g, r = r, g%r
		}
		if a == 0 || g == 1 {
			continue
		}
		// A k-th power to the power (p-1)/g is 1.
		pow := uint64(1)
		for e := (p - 1) / g; e > 0; e >>= 1 {
			if e&1 != 0 {
				pow = pow * a % p
			}
			a = a * a % p
		}
		if pow != 1 {
			return false
		}
	}
	return true
}

// iroot returns the k-th root of n, which is not negative, when it is a
// whole number.
func iroot(n *big.Int, k int) (*big.Int, bool) {
	if n.Sign() == 0 || isOne(n) {
		return new(big.Int).Set(n), true
	}
	if n.BitLen() <= k || !maybePower(n, k) {
		return nil, false
	}
	var x *big.Int
	if k == 2 {
		x = new(big.Int).Sqrt(n)
	} else {
		// Newton, from above the root downwards.
		x = new(big.Int).Lsh(intOne, uint((n.BitLen()+k-1)/k))
		k1, kk := big.NewInt(int64(k-1)), big.NewInt(int64(k))
		t := new(big.Int)
		for {
			t.Exp(x, k1, nil)
			t.Quo(n, t)
			t.Add(t, new(big.Int).Mul(x, k1))
			t.Quo(t, kk)
			if t.Cmp(x) >= 0 {
				break
			}
			x.Set(t)
		}
	}
	return x, new(big.Int).Exp(x, big.NewInt(int64(k)), nil).Cmp(n) == 0
}

// ratRoot returns x^y for a positive fraction x and a fraction y, when the
// root comes out even.
func ratRoot(x, y Num) (*big.Rat, bool) {
	if x.f != nil || y.f != nil {
		return nil, false
	}
	q := y.rat().Denom()
	if !q.IsInt64() || q.Int64() > 1024 {
		return nil, false
	}
	a, ok := iroot(x.rat().Num(), int(q.Int64()))
	if !ok {
		return nil, false
	}
	b, ok := iroot(x.rat().Denom(), int(q.Int64()))
	if !ok {
		return nil, false
	}
	return ratPow(new(big.Rat).SetFrac(a, b), y.rat().Num())
}

// powFloat returns x^y as e^(y ln x), for a positive x.
func powFloat(x, y Num, p uint) *big.Float {
	rough := lnOf(x, guard)
	if rough.Sign() == 0 {
		return fint(p, 1)
	}
	et := rough.MantExp(nil) + float(y, guard).MantExp(nil)
	if et > 34 {
		panic(ErrOverflow)
	}
	wp := p + 32 + uint(max(et, 0))
	t := newf(wp).Mul(float(y, wp), lnOf(x, wp))
	return expFloat(t, p+32)
}

func (c *Ctx) pow(x, y Num) Num {
	if y.Sign() == 0 {
		return Int(1)
	}
	if x.Sign() == 0 {
		if y.Sign() < 0 {
			panic(ErrDivideByZero)
		}
		return Num{}
	}
	if c.Integer {
		xi, yi := intOf(x), intOf(y)
		if w := c.width(); w > 0 && yi.Sign() > 0 {
			// Only the bits of the size count, so no power is too large.
			return c.sizeOf(Big(new(big.Int).Exp(unsigned(xi, w), yi, new(big.Int).Lsh(intOne, w))))
		}
		return fromInt(intPow(xi, yi))
	}
	p := c.prec()
	if y.IsInt() {
		// A whole exponent: exact for a fraction that stays small enough.
		var n *big.Int
		if y.f == nil {
			n = y.rat().Num()
		} else if y.f.MantExp(nil) <= 64 {
			n, _ = y.f.Int(nil)
		}
		if n != nil && x.f == nil {
			if r, ok := ratPow(x.rat(), n); ok {
				return c.exact(r)
			}
		}
		z := powFloat(Abs(x), y, p)
		if x.Sign() < 0 && n != nil && n.Bit(0) == 1 {
			z.Neg(z)
		}
		return c.approx(z)
	}
	neg := false
	if x.Sign() < 0 {
		// The root of a negative number exists when it is an odd one.
		if y.f != nil || y.rat().Denom().Bit(0) == 0 {
			panic(ErrDomain)
		}
		neg = y.rat().Num().Bit(0) == 1
		x = Neg(x)
	}
	var z Num
	if r, ok := ratRoot(x, y); ok {
		z = c.exact(r)
	} else if y.f == nil && y.rat().Cmp(big.NewRat(1, 2)) == 0 {
		z = c.approx(newf(p + 32).Sqrt(float(x, p+32)))
	} else {
		z = c.approx(powFloat(x, y, p))
	}
	if neg {
		z = Neg(z)
	}
	return z
}

// Pow returns x to the power y.
func (c *Ctx) Pow(x, y Num) (z Num, err error) {
	defer catch(&err)
	return c.sizeOf(c.pow(c.sizeOf(x), c.sizeOf(y))), nil
}

// Root returns the y-th root of x.
func (c *Ctx) Root(x, y Num) (z Num, err error) {
	defer catch(&err)
	return c.pow(x, c.div(Int(1), y)), nil
}

// Sqrt returns the square root of x.
func (c *Ctx) Sqrt(x Num) (z Num, err error) {
	defer catch(&err)
	return c.pow(x, Frac(1, 2)), nil
}

// ---- exponent and logarithms ----

// Exp returns e to the power x.
func (c *Ctx) Exp(x Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() == 0 {
		return Int(1), nil
	}
	p := c.prec()
	return c.approx(expFloat(float(x, p+guard), p+32)), nil
}

func (c *Ctx) ln(x Num) Num {
	if x.Sign() <= 0 {
		panic(ErrDomain)
	}
	if x.f == nil && x.rat().Cmp(ratOne) == 0 {
		return Num{}
	}
	return c.approx(lnOf(x, c.prec()+32))
}

// Ln returns the natural logarithm of x.
func (c *Ctx) Ln(x Num) (z Num, err error) {
	defer catch(&err)
	return c.ln(x), nil
}

// Log10 returns the logarithm of x with base 10.
func (c *Ctx) Log10(x Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() <= 0 {
		panic(ErrDomain)
	}
	if x.f == nil {
		// A power of ten is 2^k 5^k, or one divided by that.
		q, sign := x.rat(), int64(1)
		v := q.Num()
		if !isOne(q.Denom()) {
			v, sign = q.Denom(), -1
		}
		if isOne(q.Num()) || isOne(q.Denom()) {
			k := v.TrailingZeroBits()
			if new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(k)), nil).Cmp(new(big.Int).Rsh(v, k)) == 0 {
				return Int(sign * int64(k)), nil
			}
		}
	}
	p := c.prec() + 32
	return c.approx(newf(p).Quo(lnOf(x, p), ln10Float(p))), nil
}

// LogBase returns the logarithm of x with base y.
func (c *Ctx) LogBase(x, y Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() <= 0 || y.Sign() <= 0 {
		panic(ErrDomain)
	}
	lx, ly := lnOf(x, guard), lnOf(y, guard)
	if x.f == nil && y.f == nil && lx.Sign() != 0 && ly.Sign() != 0 {
		// A whole power of the base?
		t := newf(guard).Quo(lx, ly)
		if t.MantExp(nil) < 31 {
			if t.Sign() < 0 {
				t.Sub(t, half(guard))
			} else {
				t.Add(t, half(guard))
			}
			k, _ := t.Int(nil)
			if r, ok := ratPow(y.rat(), k); ok && r.Cmp(x.rat()) == 0 {
				return Big(k), nil
			}
		}
	}
	return c.div(c.ln(x), c.ln(y)), nil
}

// ---- trigonometry ----

func quarterTurn(unit Angle) int64 {
	if unit == Gradians {
		return 100
	}
	return 90
}

// roundRat returns the whole number nearest to q.
func roundRat(q *big.Rat) *big.Int {
	n := new(big.Int).Lsh(q.Num(), 1)
	n.Add(n, q.Denom())
	return n.Div(n, new(big.Int).Lsh(q.Denom(), 1))
}

// lost reports whether a remainder is what the rounding of an approximated
// x left, and stands for zero.
func lost(rem, x *big.Float, p uint) bool {
	return rem.Sign() == 0 || rem.MantExp(nil) < max(x.MantExp(nil), 0)-int(p)+guard/2
}

// sinCos returns the sine and the cosine of an angle. The angle is split
// in a number of quarter turns and a rest: the sine and cosine of the rest
// are worked out, and the quarter turns say where they go. diag is the
// tangent, 1 or -1, on a diagonal (45°), where it is exact, and 0 elsewhere.
func (c *Ctx) sinCos(x Num, unit Angle) (sin, cos Num, diag int) {
	if x.Sign() == 0 {
		return Num{}, Int(1), 0
	}
	p := c.prec()
	wp := p + 32
	var s, co Num
	var quad int
	if unit == Radians {
		var xf *big.Float
		ex := 0
		if x.f != nil {
			xf, ex = x.f, max(x.f.MantExp(nil), 0)
			if ex > int(p)-guard/2 {
				panic(ErrDomain) // no digit of the angle within a turn is known
			}
		} else if ex = max(x.rat().Num().BitLen()-x.rat().Denom().BitLen(), 0); ex > 1<<16 {
			panic(ErrDomain)
		}
		// An exact angle near a quarter turn is reduced again, with the
		// bits that the subtraction took.
		var r *big.Float
		var n *big.Int
		for extra, limit := 0, int(8*p)+4096; ; {
			rp := wp + uint(ex+extra)
			if x.f == nil {
				xf = newf(rp).SetRat(x.rat())
			}
			halfPi := scale(piFloat(rp), -1)
			t := newf(rp).Quo(xf, halfPi)
			if t.Sign() < 0 {
				t.Sub(t, half(rp))
			} else {
				t.Add(t, half(rp))
			}
			n, _ = t.Int(nil)
			r = newf(rp).Mul(newf(rp).SetInt(n), halfPi)
			r.Sub(newf(rp).Set(xf), r)
			taken := 2*extra + 64
			if r.Sign() != 0 {
				taken = -r.MantExp(nil)
			}
			if x.f != nil || taken <= extra+16 || extra >= limit {
				break
			}
			extra = min(taken, limit)
		}
		quad = int(new(big.Int).And(n, big.NewInt(3)).Int64())
		if x.f != nil && lost(r, xf, p) {
			s, co = Num{}, Int(1)
		} else {
			fs, fc := sinCosFloat(r, wp)
			s, co = c.approx(fs), c.approx(fc)
		}
	} else {
		var v *big.Rat
		if x.f != nil {
			if x.f.MantExp(nil) > int(p)-guard/2 {
				panic(ErrDomain)
			}
			v, _ = x.f.Rat(nil)
		} else {
			v = x.rat()
		}
		quarter := new(big.Rat).SetInt64(quarterTurn(unit))
		n := roundRat(new(big.Rat).Quo(v, quarter))
		rem := new(big.Rat).SetInt(n)
		rem.Sub(v, rem.Mul(rem, quarter))
		quad = int(new(big.Int).And(n, big.NewInt(3)).Int64())
		if x.f != nil && lost(newf(p).SetRat(rem), x.f, p) {
			rem.SetInt64(0)
		}
		// sin 30° is a half, tan 45° is one.
		third := new(big.Rat).Quo(new(big.Rat).Abs(rem), quarter)
		switch {
		case rem.Sign() == 0:
			s, co = Num{}, Int(1)
		default:
			r := newf(wp).SetRat(rem.Quo(rem, quarter))
			r.Mul(r, scale(piFloat(wp), -1))
			fs, fc := sinCosFloat(r, wp)
			s, co = c.approx(fs), c.approx(fc)
			if third.Cmp(big.NewRat(1, 3)) == 0 {
				s = Frac(int64(rem.Sign()), 2)
			} else if third.Cmp(big.NewRat(1, 2)) == 0 {
				diag = rem.Sign()
			}
		}
	}
	switch quad {
	case 1:
		s, co, diag = co, Neg(s), -diag
	case 2:
		s, co = Neg(s), Neg(co)
	case 3:
		s, co, diag = Neg(co), s, -diag
	}
	return s, co, diag
}

// Sin returns the sine of an angle.
func (c *Ctx) Sin(x Num, unit Angle) (z Num, err error) {
	defer catch(&err)
	z, _, _ = c.sinCos(x, unit)
	return z, nil
}

// Cos returns the cosine of an angle.
func (c *Ctx) Cos(x Num, unit Angle) (z Num, err error) {
	defer catch(&err)
	_, z, _ = c.sinCos(x, unit)
	return z, nil
}

// Tan returns the tangent of an angle.
func (c *Ctx) Tan(x Num, unit Angle) (z Num, err error) {
	defer catch(&err)
	s, co, diag := c.sinCos(x, unit)
	if co.Sign() == 0 {
		panic(ErrDomain)
	}
	if diag != 0 {
		return Int(int64(diag)), nil
	}
	return c.div(s, co), nil
}

// angle returns a number of radians in a unit.
func (c *Ctx) angle(r *big.Float, unit Angle) Num {
	if unit == Radians {
		return c.approx(r)
	}
	p := c.prec() + 32
	z := newf(p).Mul(r, fint(p, 2*quarterTurn(unit)))
	return c.approx(z.Quo(z, piFloat(p)))
}

// turn returns a fraction of a quarter turn in degrees or gradians.
func turn(num, den int64, unit Angle) Num {
	return Num{q: big.NewRat(num*quarterTurn(unit), den)}
}

// unitRange checks that x is between -1 and 1 and returns it with the bits
// that it needs near those.
func unitRange(x Num, p uint) *big.Float {
	if Cmp(Abs(x), Int(1)) > 0 {
		panic(ErrDomain)
	}
	if x.f != nil {
		return x.f
	}
	return floatNear(x.rat(), big.NewRat(int64(x.Sign()), 1), p)
}

func isFrac(x Num, num, den int64) bool {
	return x.f == nil && x.rat().Cmp(big.NewRat(num, den)) == 0
}

// Asin returns the angle of a sine.
func (c *Ctx) Asin(x Num, unit Angle) (z Num, err error) {
	defer catch(&err)
	f := unitRange(x, c.prec()+32)
	sign := int64(x.Sign())
	switch {
	case sign == 0:
		return Num{}, nil
	case unit != Radians && isFrac(Abs(x), 1, 1):
		return turn(sign, 1, unit), nil
	case unit != Radians && isFrac(Abs(x), 1, 2):
		return turn(sign, 3, unit), nil
	}
	return c.angle(asinFloat(f, c.prec()+32), unit), nil
}

// Acos returns the angle of a cosine.
func (c *Ctx) Acos(x Num, unit Angle) (z Num, err error) {
	defer catch(&err)
	f := unitRange(x, c.prec()+32)
	switch {
	case isFrac(x, 1, 1):
		return Num{}, nil
	case unit == Radians:
	case x.Sign() == 0:
		return turn(1, 1, unit), nil
	case isFrac(x, -1, 1):
		return turn(2, 1, unit), nil
	case isFrac(x, 1, 2):
		return turn(2, 3, unit), nil
	case isFrac(x, -1, 2):
		return turn(4, 3, unit), nil
	}
	return c.angle(acosFloat(f, c.prec()+32), unit), nil
}

// Atan returns the angle of a tangent.
func (c *Ctx) Atan(x Num, unit Angle) (z Num, err error) {
	defer catch(&err)
	switch {
	case x.Sign() == 0:
		return Num{}, nil
	case unit != Radians && isFrac(Abs(x), 1, 1):
		return turn(int64(x.Sign()), 2, unit), nil
	}
	p := c.prec() + 32
	return c.angle(atanFloat(float(x, p), p), unit), nil
}

// ---- hyperbolic functions ----

// Sinh returns the hyperbolic sine.
func (c *Ctx) Sinh(x Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() == 0 {
		return Num{}, nil
	}
	p := c.prec() + 32
	return c.approx(sinhFloat(float(x, p), p)), nil
}

// Cosh returns the hyperbolic cosine.
func (c *Ctx) Cosh(x Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() == 0 {
		return Int(1), nil
	}
	p := c.prec() + 32
	return c.approx(coshFloat(float(x, p), p)), nil
}

// Tanh returns the hyperbolic tangent.
func (c *Ctx) Tanh(x Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() == 0 {
		return Num{}, nil
	}
	p := c.prec() + 32
	f := float(x, p)
	if newf(p).Abs(f).Cmp(fint(p, int64(p))) > 0 {
		// Far out it is 1 or -1 in every digit.
		return c.approx(fint(p, int64(x.Sign()))), nil
	}
	s := sinhFloat(f, p)
	return c.approx(s.Quo(s, coshFloat(f, p))), nil
}

// Asinh returns the inverse of the hyperbolic sine.
func (c *Ctx) Asinh(x Num) (z Num, err error) {
	defer catch(&err)
	if x.Sign() == 0 {
		return Num{}, nil
	}
	p := c.prec() + 32
	return c.approx(asinhFloat(float(x, p), p)), nil
}

// Acosh returns the inverse of the hyperbolic cosine.
func (c *Ctx) Acosh(x Num) (z Num, err error) {
	defer catch(&err)
	switch Cmp(x, Int(1)) {
	case -1:
		panic(ErrDomain)
	case 0:
		return Num{}, nil
	}
	p := c.prec() + 32
	f := x.f
	if f == nil {
		f = floatNear(x.rat(), ratOne, p)
	}
	return c.approx(acoshFloat(f, p)), nil
}

// Atanh returns the inverse of the hyperbolic tangent.
func (c *Ctx) Atanh(x Num) (z Num, err error) {
	defer catch(&err)
	if Cmp(Abs(x), Int(1)) >= 0 {
		panic(ErrDomain)
	}
	if x.Sign() == 0 {
		return Num{}, nil
	}
	return c.approx(atanhFloat(unitRange(x, c.prec()+32), c.prec()+32)), nil
}

// ---- factorial, constants, random ----

// Fact returns x!. It is the product 1 × 2 × ... × x for a whole number
// and the gamma function of x+1 for other numbers.
func (c *Ctx) Fact(x Num) (z Num, err error) {
	defer catch(&err)
	if x.IsInt() {
		if x.Sign() < 0 {
			panic(ErrDomain)
		}
		if x.f == nil {
			if n := x.rat().Num(); n.IsInt64() && n.Int64() <= maxExactFact {
				return Num{q: new(big.Rat).SetInt(new(big.Int).MulRange(1, n.Int64()))}, nil
			}
		}
	}
	if c.Integer {
		panic(ErrOverflow)
	}
	p := c.prec() + 32
	f := float(x, p)
	return c.approx(gammaFloat(newf(max(p, f.Prec())+8).Add(f, fint(p, 1)), p)), nil
}

// Pi returns π.
func (c *Ctx) Pi() Num { return Num{f: piFloat(c.prec())} }

// E returns the base of the natural logarithm.
func (c *Ctx) E() Num { return Num{f: newf(c.prec()).Set(expFloat(fint(guard, 1), c.prec()+32))} }

// Rand returns a random number between 0 and 1, with as many digits as
// are shown.
func (c *Ctx) Rand() Num {
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(c.digits())), nil)
	n, err := rand.Int(rand.Reader, den)
	if err != nil {
		return Num{}
	}
	return Num{q: new(big.Rat).SetFrac(n, den)}
}

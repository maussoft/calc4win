package num

// The functions that have no exact result, on math/big floats of any
// precision. Each takes the precision p of its result in bits and works
// with some bits more. They panic with an Error where there is no result.

import (
	"math/big"
)

func newf(p uint) *big.Float { return new(big.Float).SetPrec(p) }

func fint(p uint, i int64) *big.Float { return newf(p).SetInt64(i) }

func half(p uint) *big.Float { return scale(fint(p, 1), -1) }

// isqrt returns the square root of a small number, rounded down.
func isqrt(n uint) uint {
	r := uint(0)
	for (r+1)*(r+1) <= n {
		r++
	}
	return r
}

// scale multiplies x by 2^n, in place.
func scale(x *big.Float, n int) *big.Float { return x.SetMantExp(x, n) }

// small reports whether a term no longer matters in a sum.
func small(term, sum *big.Float, p uint) bool {
	return term.Sign() == 0 || (sum.Sign() != 0 && term.MantExp(nil) < sum.MantExp(nil)-int(p)-2)
}

// ---- constants ----

// constant is a number that is computed once, as an integer scaled by
// 2^bits, and again when more bits are asked for.
type constant struct {
	bits uint
	v    *big.Int
	calc func(one *big.Int) *big.Int
}

func (k *constant) float(p uint) *big.Float {
	if k.bits < p+32 {
		k.bits = (p+32+255)/256*256 + 256
		k.v = k.calc(new(big.Int).Lsh(intOne, k.bits+32))
		k.v.Rsh(k.v, 32)
	}
	f := newf(p).SetInt(k.v)
	return scale(f, -int(k.bits))
}

// atanInv returns atan(1/n) or, with hyperbolic set, atanh(1/n), scaled
// by one.
func atanInv(n int64, one *big.Int, hyperbolic bool) *big.Int {
	x := new(big.Int).Quo(one, big.NewInt(n))
	sum := new(big.Int).Set(x)
	n2 := big.NewInt(n * n)
	t, d := new(big.Int), new(big.Int)
	for k := int64(3); ; k += 2 {
		x.Quo(x, n2)
		if x.Sign() == 0 {
			return sum
		}
		t.Quo(x, d.SetInt64(k))
		if k&2 != 0 && !hyperbolic {
			sum.Sub(sum, t)
		} else {
			sum.Add(sum, t)
		}
	}
}

var (
	// Machin: pi = 16 atan(1/5) - 4 atan(1/239).
	constPi = constant{calc: func(one *big.Int) *big.Int {
		a := atanInv(5, one, false)
		a.Lsh(a, 4)
		b := atanInv(239, one, false)
		return a.Sub(a, b.Lsh(b, 2))
	}}
	// ln 2 = 2 atanh(1/3).
	constLn2 = constant{calc: func(one *big.Int) *big.Int {
		a := atanInv(3, one, true)
		return a.Lsh(a, 1)
	}}
	// ln 10 = 3 ln 2 + 2 atanh(1/9).
	constLn10 = constant{calc: func(one *big.Int) *big.Int {
		a := atanInv(3, one, true)
		a.Mul(a, big.NewInt(6))
		b := atanInv(9, one, true)
		return a.Add(a, b.Lsh(b, 1))
	}}
)

func piFloat(p uint) *big.Float   { return constPi.float(p) }
func ln2Float(p uint) *big.Float  { return constLn2.float(p) }
func ln10Float(p uint) *big.Float { return constLn10.float(p) }

// ---- exp and ln ----

// expFloat returns e^x.
func expFloat(x *big.Float, p uint) *big.Float {
	if x.Sign() == 0 {
		return fint(p, 1)
	}
	ex := x.MantExp(nil)
	if ex > 32 {
		panic(ErrOverflow)
	}
	s := isqrt(p) + 1
	wp := p + 2*s + 32 + uint(max(ex, 0))
	// x = k ln 2 + r, with r small.
	ln2 := ln2Float(wp)
	t := newf(wp).Quo(x, ln2)
	if t.Sign() < 0 {
		t.Sub(t, half(wp))
	} else {
		t.Add(t, half(wp))
	}
	k, _ := t.Int(nil)
	if !k.IsInt64() || k.Int64() > maxExp || k.Int64() < -maxExp {
		panic(ErrOverflow)
	}
	r := newf(wp).Mul(newf(wp).SetInt(k), ln2)
	r.Sub(newf(wp).Set(x), r)
	// e^r = (e^(r/2^s))^(2^s), with a short Taylor series for the inner one.
	scale(r, -int(s))
	sum, term := fint(wp, 1), fint(wp, 1)
	d := newf(wp)
	for n := int64(1); ; n++ {
		term.Mul(term, r)
		term.Quo(term, d.SetInt64(n))
		if small(term, sum, wp) {
			break
		}
		sum.Add(sum, term)
	}
	for i := uint(0); i < s; i++ {
		sum.Mul(sum, sum)
	}
	return scale(sum, int(k.Int64()))
}

// lnFloat returns the natural logarithm of x, which is positive. It uses
// all bits of x when x has more than p of them, which is what a caller
// does for an x near 1.
func lnFloat(x *big.Float, p uint) *big.Float {
	p = max(p, x.Prec())
	s := isqrt(p)/2 + 2
	wp := p + s + 64
	// x = m 2^e, with m between 1/√2 and √2.
	m := new(big.Float)
	e := x.MantExp(m)
	m = newf(wp).Set(m)
	if m.Cmp(newf(wp).Quo(fint(wp, 181), fint(wp, 256))) < 0 { // 0.707
		scale(m, 1)
		e--
	}
	// ln m = 2^s ln(m^(1/2^s)), and the inner one is near 1.
	for i := uint(0); i < s; i++ {
		m.Sqrt(m)
	}
	// ln m = 2 atanh((m-1)/(m+1)).
	one := fint(wp, 1)
	z := newf(wp).Sub(m, one)
	z.Quo(z, newf(wp).Add(m, one))
	sum := newf(wp).Set(z)
	if z.Sign() != 0 {
		z2 := newf(wp).Mul(z, z)
		pow := newf(wp).Set(z)
		term, d := newf(wp), newf(wp)
		for n := int64(3); ; n += 2 {
			pow.Mul(pow, z2)
			term.Quo(pow, d.SetInt64(n))
			if small(term, sum, wp) {
				break
			}
			sum.Add(sum, term)
		}
	}
	scale(sum, int(s)+1)
	if e != 0 {
		sum.Add(sum, newf(wp).Mul(fint(wp, int64(e)), ln2Float(wp)))
	}
	return sum
}

// ---- trigonometry ----

// sinCosFloat returns the sine and the cosine of r, between -1 and 1.
func sinCosFloat(r *big.Float, p uint) (sin, cos *big.Float) {
	if r.Sign() == 0 {
		return newf(p), fint(p, 1)
	}
	s := isqrt(p)/2 + 2
	wp := p + 2*s + 32
	// Taylor series of r/2^s, then the double angle formulas s times.
	x := scale(newf(wp).Set(r), -int(s))
	x2 := newf(wp).Mul(x, x)
	sin = newf(wp).Set(x)
	cos = fint(wp, 1)
	term, d := newf(wp).Set(x), newf(wp)
	for n := int64(1); ; n++ {
		term.Mul(term, x2)
		term.Quo(term, d.SetInt64(2*n*(2*n+1)))
		term.Neg(term)
		if small(term, sin, wp) {
			break
		}
		sin.Add(sin, term)
	}
	term.SetInt64(1)
	for n := int64(1); ; n++ {
		term.Mul(term, x2)
		term.Quo(term, d.SetInt64((2*n-1)*2*n))
		term.Neg(term)
		if small(term, cos, wp) {
			break
		}
		cos.Add(cos, term)
	}
	one := fint(wp, 1)
	for i := uint(0); i < s; i++ {
		t := newf(wp).Mul(sin, cos)
		u := newf(wp).Mul(sin, sin)
		cos = newf(wp).Sub(one, scale(u, 1))
		sin = scale(t, 1)
	}
	return sin, cos
}

// atanFloat returns the arc tangent of x, in radians.
func atanFloat(x *big.Float, p uint) *big.Float {
	if x.Sign() == 0 {
		return newf(p)
	}
	s := isqrt(p)/2 + 2
	wp := p + 2*s + 32
	one := fint(wp, 1)
	a := newf(wp).Abs(x)
	inv := a.Cmp(one) > 0
	if inv { // atan x = pi/2 - atan(1/x)
		a.Quo(one, a)
	}
	// atan x = 2 atan(x / (1 + √(1+x²))), s times.
	t := newf(wp)
	for i := uint(0); i < s; i++ {
		t.Mul(a, a)
		t.Add(t, one)
		t.Sqrt(t)
		t.Add(t, one)
		a.Quo(a, t)
	}
	a2 := newf(wp).Mul(a, a)
	sum, pow := newf(wp).Set(a), newf(wp).Set(a)
	d := newf(wp)
	for n := int64(3); ; n += 2 {
		pow.Mul(pow, a2)
		pow.Neg(pow)
		t.Quo(pow, d.SetInt64(n))
		if small(t, sum, wp) {
			break
		}
		sum.Add(sum, t)
	}
	scale(sum, int(s))
	if inv {
		sum.Sub(scale(piFloat(wp), -1), sum)
	}
	if x.Sign() < 0 {
		sum.Neg(sum)
	}
	return sum
}

// asinFloat returns the arc sine of x, which is between -1 and 1.
func asinFloat(x *big.Float, p uint) *big.Float {
	wp := max(p, x.Prec()) + 32
	one := fint(wp, 1)
	t := newf(wp).Sub(one, x)
	t.Mul(t, newf(wp).Add(one, x))
	if t.Sign() == 0 { // x is 1 or -1
		r := scale(piFloat(wp), -1)
		if x.Sign() < 0 {
			r.Neg(r)
		}
		return r
	}
	t.Sqrt(t)
	return atanFloat(t.Quo(newf(wp).Set(x), t), wp)
}

// acosFloat returns the arc cosine of x, which is between -1 and 1.
func acosFloat(x *big.Float, p uint) *big.Float {
	wp := max(p, x.Prec()) + 32
	one := fint(wp, 1)
	den := newf(wp).Add(one, x)
	if den.Sign() == 0 { // x is -1
		return piFloat(wp)
	}
	t := newf(wp).Sub(one, x)
	t.Quo(t, den)
	t.Sqrt(t)
	return scale(atanFloat(t, wp), 1)
}

// ---- hyperbolic functions ----

// oddSeries returns x + c1 x³ + c2 x⁵ + ..., where next gives the factor
// between two terms for n = 1, 2, ... as a fraction. It is for an x near
// zero, where the formulas with e^x lose their digits.
func oddSeries(x *big.Float, p uint, next func(n int64) (num, den int64)) *big.Float {
	wp := p + 32
	x2 := newf(wp).Mul(x, x)
	sum, term := newf(wp).Set(x), newf(wp).Set(x)
	d := newf(wp)
	for n := int64(1); ; n++ {
		a, b := next(n)
		term.Mul(term, x2)
		term.Mul(term, d.SetInt64(a))
		term.Quo(term, d.SetInt64(b))
		if small(term, sum, wp) {
			return sum
		}
		sum.Add(sum, term)
	}
}

// tiny reports whether x is near enough to zero for a series.
func tiny(x *big.Float) bool { return x.MantExp(nil) < -8 }

func sinhFloat(x *big.Float, p uint) *big.Float {
	if x.Sign() == 0 {
		return newf(p)
	}
	if tiny(x) { // x + x³/3! + x⁵/5! + ...
		return oddSeries(x, p, func(n int64) (int64, int64) { return 1, 2 * n * (2*n + 1) })
	}
	wp := p + 48
	e := expFloat(x, wp)
	r := newf(wp).Quo(fint(wp, 1), e)
	return scale(r.Sub(e, r), -1)
}

func coshFloat(x *big.Float, p uint) *big.Float {
	wp := p + 32
	e := expFloat(x, wp)
	r := newf(wp).Quo(fint(wp, 1), e)
	return scale(r.Add(e, r), -1)
}

func asinhFloat(x *big.Float, p uint) *big.Float {
	if x.Sign() == 0 {
		return newf(p)
	}
	if tiny(x) { // x - x³/6 + 3x⁵/40 - ...
		return oddSeries(x, p, func(n int64) (int64, int64) { return -(2*n - 1) * (2*n - 1), 2 * n * (2*n + 1) })
	}
	// ln(|x| + √(x²+1)), with the sign of x.
	wp := p + 48
	a := newf(wp).Abs(x)
	t := newf(wp).Mul(a, a)
	t.Add(t, fint(wp, 1))
	t.Sqrt(t)
	r := lnFloat(t.Add(t, a), wp)
	if x.Sign() < 0 {
		r.Neg(r)
	}
	return r
}

// acoshFloat returns the inverse hyperbolic cosine of x, which is 1 or more.
func acoshFloat(x *big.Float, p uint) *big.Float {
	wp := max(p, x.Prec()) + 48
	one := fint(wp, 1)
	d := newf(wp).Sub(x, one)
	if d.Sign() == 0 {
		return newf(p)
	}
	// ln(x + √((x-1)(x+1))); near 1 the logarithm needs the bits that the
	// distance to 1 takes away.
	if e := d.MantExp(nil); e < 0 {
		wp += uint(-e)
		one, d = fint(wp, 1), newf(wp).Sub(x, one)
	}
	t := newf(wp).Mul(d, newf(wp).Add(x, one))
	t.Sqrt(t)
	return lnFloat(t.Add(t, x), wp)
}

// atanhFloat returns the inverse hyperbolic tangent of x, between -1 and 1.
func atanhFloat(x *big.Float, p uint) *big.Float {
	if x.Sign() == 0 {
		return newf(p)
	}
	if tiny(x) { // x + x³/3 + x⁵/5 + ...
		return oddSeries(x, p, func(n int64) (int64, int64) { return 2*n - 1, 2*n + 1 })
	}
	wp := max(p, x.Prec()) + 48
	one := fint(wp, 1)
	t := newf(wp).Add(one, x)
	t.Quo(t, newf(wp).Sub(one, x))
	return scale(lnFloat(t, wp), -1)
}

// ---- the gamma function ----

// bernoulli holds B2, B4, ... as fractions, as far as they were needed.
var bernoulli []*big.Rat

// bernoulliNumbers returns B2, B4, ..., B2n. They come from the tangent
// numbers, which need whole numbers only (Brent and Harvey, 2011).
func bernoulliNumbers(n int) []*big.Rat {
	if len(bernoulli) >= n {
		return bernoulli
	}
	t := make([]*big.Int, n+1)
	t[1] = big.NewInt(1)
	for k := 2; k <= n; k++ {
		t[k] = new(big.Int).Mul(t[k-1], big.NewInt(int64(k-1)))
	}
	a, b := new(big.Int), new(big.Int)
	for k := 2; k <= n; k++ {
		for j := k; j <= n; j++ {
			a.Mul(t[j-1], b.SetInt64(int64(j-k)))
			t[j].Mul(t[j], b.SetInt64(int64(j-k+2)))
			t[j].Add(t[j], a)
		}
	}
	// B2k = (-1)^(k-1) 2k Tk / (4^k (4^k - 1)).
	bernoulli = make([]*big.Rat, n)
	for k := 1; k <= n; k++ {
		num := new(big.Int).Mul(t[k], big.NewInt(int64(2*k)))
		if k%2 == 0 {
			num.Neg(num)
		}
		p4 := new(big.Int).Lsh(intOne, uint(2*k))
		den := new(big.Int).Sub(p4, intOne)
		bernoulli[k-1] = new(big.Rat).SetFrac(num, den.Mul(den, p4))
	}
	return bernoulli
}

// gammaFloat returns the gamma function of x, which is not zero or a
// negative whole number. A small x is moved up to where the series of
// Stirling works: gamma(x) = gamma(x+n) / (x (x+1) ... (x+n-1)).
func gammaFloat(x *big.Float, p uint) *big.Float {
	wp := max(p, x.Prec()) + 64
	if x.MantExp(nil) > 40 {
		panic(ErrOverflow)
	}
	zmin := fint(wp, int64(wp/4+16))
	z := newf(wp).Set(x)
	prod := fint(wp, 1)
	if z.Cmp(zmin) < 0 {
		steps, _ := newf(wp).Sub(zmin, z).Int(nil)
		if !steps.IsInt64() || steps.Int64() > 1<<20 {
			panic(ErrOverflow)
		}
		one := fint(wp, 1)
		for i := steps.Int64() + 1; i > 0; i-- {
			prod.Mul(prod, z)
			z.Add(z, one)
		}
	}
	// ln gamma(z) = (z - 1/2) ln z - z + ln(2 pi)/2 + sum of B2k / (2k (2k-1) z^(2k-1)).
	lnz := lnFloat(z, wp)
	sum := newf(wp).Sub(z, half(wp))
	sum.Mul(sum, lnz)
	sum.Sub(sum, z)
	sum.Add(sum, scale(lnFloat(scale(piFloat(wp), 1), wp), -1))
	zinv := newf(wp).Quo(fint(wp, 1), z)
	zinv2 := newf(wp).Mul(zinv, zinv)
	pow := newf(wp).Set(zinv)
	term := newf(wp)
	for k, b := range bernoulliNumbers(int(wp/6) + 16) {
		n := int64(k + 1)
		term.SetRat(b)
		term.Mul(term, pow)
		term.Quo(term, newf(wp).SetInt64(2*n*(2*n-1)))
		if small(term, sum, wp) {
			break
		}
		sum.Add(sum, term)
		pow.Mul(pow, zinv2)
	}
	g := expFloat(sum, wp)
	return g.Quo(g, prod)
}

// pow10Float returns 10^k.
func pow10Float(k int64, p uint) *big.Float {
	neg := k < 0
	if neg {
		k = -k
	}
	wp := p + 16
	r, b := fint(wp, 1), fint(wp, 10)
	for ; k > 0; k >>= 1 {
		if k&1 != 0 {
			r.Mul(r, b)
		}
		b.Mul(b, b)
	}
	if neg {
		r.Quo(fint(wp, 1), r)
	}
	return r
}

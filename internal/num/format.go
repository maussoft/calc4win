package num

// Numbers as text. A whole number is written out in full, whatever its
// size, and so is a fraction that ends, like 1/1024. A number that does
// not end, like 1/3 or √2, is rounded to the digits of the context.

import (
	"math/big"
	"strings"
)

// Text returns the number in a base (2, 8, 10 or 16), without grouping,
// with "-" for negative and "." as the decimal point. In base 10 sci
// asks for the form with an exponent, 1.5e+10. Other bases show the whole
// part only, and the bits of a number that has a size.
func (c *Ctx) Text(a Num, base int, sci bool) string {
	if base != 10 {
		i := a.BigInt()
		if w := c.width(); w > 0 {
			i = unsigned(i, w) // the bits: -1 is FF
		}
		return strings.ToUpper(i.Text(base))
	}
	a = c.Wrap(a)
	if a.Sign() == 0 {
		return "0"
	}
	digits := c.digits()
	neg := a.Sign() < 0
	if a.f == nil && !sci {
		q := a.rat()
		if q.IsInt() {
			return q.Num().String()
		}
		if mant, exp, ok := ending(q); ok {
			if exp < -digits-1 { // more zeros than digits: with an exponent
				return sciForm(neg, mant, exp)
			}
			return fixedForm(neg, mant, exp)
		}
	}
	mant, exp := c.round(a, digits)
	switch zeros := -exp - 1; {
	case sci || exp >= digits:
		return sciForm(neg, mant, exp)
	case exp >= 0 || zeros+len(mant) <= digits:
		return fixedForm(neg, mant, exp)
	case zeros <= 2 && digits > zeros:
		// 0.0333: a few zeros in front cost digits at the end.
		if m, e := c.round(a, digits-zeros); e == exp {
			return fixedForm(neg, m, e)
		}
		return fixedForm(neg, mant, exp)
	}
	return sciForm(neg, mant, exp)
}

// round returns the first digits of a number that is not zero, rounded
// and without zeros at the end, and the power of ten of the first digit.
func (c *Ctx) round(a Num, digits int) (mant string, exp int) {
	if a.f != nil {
		return roundFloat(a.f, digits)
	}
	return roundFrac(a.rat(), digits)
}

func fixedForm(neg bool, mant string, exp int) string {
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	switch {
	case exp < 0:
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", -exp-1))
		b.WriteString(mant)
	case len(mant) <= exp+1:
		b.WriteString(mant)
		b.WriteString(strings.Repeat("0", exp+1-len(mant)))
	default:
		b.WriteString(mant[:exp+1])
		b.WriteByte('.')
		b.WriteString(mant[exp+1:])
	}
	return b.String()
}

func sciForm(neg bool, mant string, exp int) string {
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString(mant[:1])
	if len(mant) > 1 {
		b.WriteByte('.')
		b.WriteString(mant[1:])
	}
	b.WriteByte('e')
	if exp < 0 {
		b.WriteByte('-')
		exp = -exp
	} else {
		b.WriteByte('+')
	}
	b.WriteString(big.NewInt(int64(exp)).String())
	return b.String()
}

var (
	intFive = big.NewInt(5)
	intTen  = big.NewInt(10)
	// 5^13, the largest power of five in 32 bits.
	fivePow13 = big.NewInt(1220703125)
)

func pow10(n int) *big.Int { return new(big.Int).Exp(intTen, big.NewInt(int64(n)), nil) }

// ending returns all digits of a fraction that ends in base 10, which is
// one with only factors 2 and 5 in its denominator.
func ending(q *big.Rat) (mant string, exp int, ok bool) {
	den := q.Denom()
	twos := int(den.TrailingZeroBits())
	rest := new(big.Int).Rsh(den, uint(twos))
	fives := 0
	if !isOne(rest) {
		// Most denominators fail this cheap test.
		m := new(big.Int)
		if rest.Cmp(fivePow13) >= 0 {
			if m.Rem(rest, fivePow13).Sign() != 0 {
				return "", 0, false
			}
		} else if m.Rem(fivePow13, rest).Sign() != 0 {
			return "", 0, false
		}
		// log2(5) is 2.3219...
		fives = int(int64(rest.BitLen()-1) * 1000000 / 2321929)
		p := new(big.Int).Exp(intFive, big.NewInt(int64(fives)), nil)
		for p.Cmp(rest) < 0 {
			p.Mul(p, intFive)
			fives++
		}
		if p.Cmp(rest) != 0 {
			return "", 0, false
		}
	}
	// The digits are the numerator times what the denominator lacks to be
	// a power of ten.
	places := max(twos, fives)
	s := new(big.Int).Abs(q.Num())
	s.Lsh(s, uint(places-twos))
	if places > fives {
		s.Mul(s, new(big.Int).Exp(intFive, big.NewInt(int64(places-fives)), nil))
	}
	mant = s.String()
	return mant, len(mant) - 1 - places, true
}

// log10of2 is the logarithm of 2 with base 10, times 10^9.
const log10of2 = 301029996

func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// digitsOf turns a rounded, scaled value into digits. It reports false
// when the value does not have exactly the wanted number of digits, with
// the correction for the power of ten.
func digitsOf(v *big.Int, digits int) (mant string, adjust int) {
	s := v.String()
	if len(s) != digits {
		return "", len(s) - digits
	}
	return strings.TrimRight(s, "0"), 0
}

func roundFrac(q *big.Rat, digits int) (string, int) {
	n, d := new(big.Int).Abs(q.Num()), q.Denom()
	exp := int(floorDiv(int64(n.BitLen()-d.BitLen()-1)*log10of2, 1000000000))
	v, t := new(big.Int), new(big.Int)
	for {
		// v = n 10^k / d, rounded half up.
		num, den := n, d
		if k := digits - 1 - exp; k >= 0 {
			num = t.Mul(n, pow10(k))
		} else {
			den = t.Mul(d, pow10(-k))
		}
		v.Lsh(num, 1)
		v.Add(v, den)
		v.Quo(v, new(big.Int).Lsh(den, 1))
		mant, adjust := digitsOf(v, digits)
		if adjust == 0 {
			return mant, exp
		}
		exp += adjust
	}
}

func roundFloat(f *big.Float, digits int) (string, int) {
	p := f.Prec() + guard
	a := newf(p).Abs(f)
	exp := int(floorDiv(int64(a.MantExp(nil)-1)*log10of2, 1000000000))
	for {
		t := newf(p).Mul(a, pow10Float(int64(digits-1-exp), p))
		v, _ := t.Add(t, half(p)).Int(nil)
		mant, adjust := digitsOf(v, digits)
		if adjust == 0 {
			return mant, exp
		}
		exp += adjust
	}
}

// Parse reads a number as Text writes it: digits of the base and, in base
// 10, a decimal point and an exponent.
func Parse(s string, base int) (z Num, err error) {
	defer catch(&err)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	exp := 0
	if base == 10 {
		if i := strings.IndexByte(s, 'e'); i >= 0 {
			e, ok := new(big.Int).SetString(strings.TrimPrefix(s[i+1:], "+"), 10)
			if !ok || !e.IsInt64() || e.Int64() > MaxExponent || e.Int64() < -MaxExponent {
				panic(ErrOverflow)
			}
			exp, s = int(e.Int64()), s[:i]
		}
		if i := strings.IndexByte(s, '.'); i >= 0 {
			exp -= len(s) - i - 1
			s = s[:i] + s[i+1:]
		}
	}
	if s == "" {
		s = "0"
	}
	i, ok := new(big.Int).SetString(s, base)
	if !ok {
		panic(ErrDomain)
	}
	if neg {
		i.Neg(i)
	}
	q := new(big.Rat).SetInt(i)
	switch {
	case exp > 0:
		q.SetInt(i.Mul(i, pow10(exp)))
	case exp < 0:
		q.SetFrac(i, pow10(-exp))
	}
	if q.Num().BitLen() > MaxBits || q.Denom().BitLen() > MaxBits {
		panic(ErrOverflow)
	}
	return Num{q: q}, nil
}

// MaxExponent is the largest exponent that can be typed, plus and minus.
const MaxExponent = 99999

// Head returns the first digits of the whole part of a number in a base,
// and whether there are more. It does not work out the other digits, so it
// is fast for a number of a million digits; in base 10 the last digit it
// gives of such a number may be rounded.
func (c *Ctx) Head(a Num, base, digits int) (head string, more bool) {
	i := a.BigInt()
	if w := c.width(); w > 0 {
		if base == 10 {
			i = signed(i, w)
		} else {
			i = unsigned(i, w)
		}
	}
	neg := i.Sign() < 0
	i.Abs(i)
	bits := map[int]int{2: 1, 8: 3, 16: 4}[base]
	var s string
	switch {
	case i.BitLen() <= 4*digits:
		s = strings.ToUpper(i.Text(base))
	case bits > 0:
		// The digits of a power of two are groups of bits.
		drop := (i.BitLen() - bits*digits) / bits * bits
		s = strings.ToUpper(i.Rsh(i, uint(drop)).Text(base))
		more = true
	default:
		s, _ = roundFloat(newf(uint(4*digits)+guard).SetInt(i), digits+2)
		more = true
	}
	if len(s) > digits {
		s, more = s[:digits], true
	}
	if neg {
		s = "-" + s
	}
	return s, more
}

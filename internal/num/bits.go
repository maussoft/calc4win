package num

// Whole numbers of a size. The programmer mode can give its numbers 8 to
// 128 bits, as a processor has them: two's complement, where the left bit
// is the sign and what does not fit is dropped. A number is kept with its
// sign, so 8 bits go from -128 to 127; the other bases show the bits, where
// -1 is FF. The shifts that bring in zeros and the rotations need a size to
// work in.

import "math/big"

// Sizes are the sizes in bits that a whole number can have.
var Sizes = []int{8, 16, 32, 64, 128}

// width returns the size of a whole number in bits, or 0 without one.
func (c *Ctx) width() uint {
	if c.Integer && c.Bits > 0 {
		return uint(c.Bits)
	}
	return 0
}

// sized returns the size, for what cannot do without one.
func (c *Ctx) sized() uint {
	w := c.width()
	if w == 0 {
		panic(ErrDomain)
	}
	return w
}

// inSize reports whether i is a number of w bits with a sign.
func inSize(i *big.Int, w uint) bool {
	n := uint(i.BitLen())
	return n < w || (n == w && i.Sign() < 0 && i.TrailingZeroBits() == w-1)
}

// unsigned returns the w bits of i as a number without a sign.
func unsigned(i *big.Int, w uint) *big.Int {
	mask := new(big.Int).Lsh(intOne, w)
	return mask.And(i, mask.Sub(mask, intOne))
}

// signed returns the w bits of i as a number with a sign. It is i itself
// when that fits.
func signed(i *big.Int, w uint) *big.Int {
	if inSize(i, w) {
		return i
	}
	z := unsigned(i, w)
	if z.Bit(int(w-1)) == 1 {
		z.Sub(z, new(big.Int).Lsh(intOne, w))
	}
	return z
}

// sizeOf returns a number as the context keeps it: with a size the bits of
// its whole part that fit, with the left one as the sign.
func (c *Ctx) sizeOf(a Num) Num {
	w := c.width()
	if w == 0 {
		return a
	}
	i := intOf(a)
	if a.rat().IsInt() && inSize(i, w) {
		return a
	}
	return Num{q: new(big.Rat).SetInt(signed(i, w))}
}

// Wrap returns an exact number as the context keeps it. Without a size
// that is the number itself; with one, 255 in 8 bits is -1.
func (c *Ctx) Wrap(a Num) Num {
	if a.f != nil {
		return a
	}
	return c.sizeOf(a)
}

// Fits reports whether a whole number that is typed in a base has a place
// in the size: in base 10 with its sign, in the other bases as the bits
// themselves.
func (c *Ctx) Fits(a Num, base int) bool {
	w := c.width()
	if w == 0 || a.f != nil {
		return true
	}
	i := intOf(a)
	if base == 10 {
		return inSize(i, w)
	}
	return i.Sign() >= 0 && uint(i.BitLen()) <= w
}

// places returns n as a number of places from 0 up to size, for a rotation
// that is back where it started after size places. A negative n counts
// the other way.
func places(n Num, size uint) uint {
	m := new(big.Int).Mod(intOf(n), big.NewInt(int64(size)))
	return uint(m.Int64())
}

// rotate turns the w bits of u by k places to the left; k is less than w.
func rotate(u *big.Int, w, k uint) *big.Int {
	if k == 0 {
		return u
	}
	hi := new(big.Int).Lsh(u, k)
	return unsigned(hi.Or(hi, new(big.Int).Rsh(u, w-k)), w)
}

// URsh shifts the bits of a to the right by n places and brings in zeros
// on the left, where Rsh keeps the sign.
func (c *Ctx) URsh(a, n Num) (z Num, err error) {
	defer catch(&err)
	w := c.sized()
	a, n = c.sizeOf(a), c.sizeOf(n)
	if n.Sign() <= 0 {
		return c.sizeOf(c.shift(a, Neg(n))), nil
	}
	by := intOf(n)
	if by.Cmp(big.NewInt(int64(w))) >= 0 {
		return Num{}, nil
	}
	u := unsigned(intOf(a), w)
	return c.sizeOf(Big(u.Rsh(u, uint(by.Int64())))), nil
}

// RoL turns the bits of a by n places to the left: what leaves on the left
// comes back on the right.
func (c *Ctx) RoL(a, n Num) (z Num, err error) {
	defer catch(&err)
	w := c.sized()
	return c.sizeOf(Big(rotate(unsigned(intOf(a), w), w, places(c.sizeOf(n), w)))), nil
}

// RoR turns the bits of a by n places to the right.
func (c *Ctx) RoR(a, n Num) (z Num, err error) {
	defer catch(&err)
	w := c.sized()
	return c.sizeOf(Big(rotate(unsigned(intOf(a), w), w, places(Neg(c.sizeOf(n)), w)))), nil
}

// RcL turns the bits of a by n places to the left through the carry, which
// is one more bit on the left. It returns the carry that is left.
func (c *Ctx) RcL(a, n Num, carry bool) (z Num, out bool, err error) {
	out = carry
	defer catch(&err)
	z, out = c.rotateCarry(a, c.sizeOf(n), carry)
	return z, out, nil
}

// RcR turns the bits of a by n places to the right through the carry.
func (c *Ctx) RcR(a, n Num, carry bool) (z Num, out bool, err error) {
	out = carry
	defer catch(&err)
	z, out = c.rotateCarry(a, Neg(c.sizeOf(n)), carry)
	return z, out, nil
}

func (c *Ctx) rotateCarry(a, n Num, carry bool) (Num, bool) {
	w := c.sized()
	u := unsigned(intOf(a), w)
	if carry {
		u.SetBit(u, int(w), 1)
	}
	u = rotate(u, w+1, places(n, w+1))
	return c.sizeOf(Big(u)), u.Bit(int(w)) == 1
}

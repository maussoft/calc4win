package calc

import "github.com/mevdschee/calc4win/internal/num"

// arith works out the operators and the functions. Direct and formula input
// share it.
type arith struct {
	ctx   num.Ctx
	angle num.Angle
	carry bool // the bit that RcL and RcR turn through
}

// operate returns x <op> y.
func (a *arith) operate(op Cmd, x, y num.Num) (z num.Num, err error) {
	c := &a.ctx
	switch op {
	case Add:
		z, err = c.Add(x, y)
	case Sub:
		z, err = c.Sub(x, y)
	case Mul:
		z, err = c.Mul(x, y)
	case Div:
		z, err = c.Div(x, y)
	case Mod:
		z, err = c.Mod(x, y)
	case Pow:
		z, err = c.Pow(x, y)
	case Root:
		z, err = c.Root(x, y)
	case LogBase:
		z, err = c.LogBase(x, y)
	case And:
		z, err = c.And(x, y)
	case Or:
		z, err = c.Or(x, y)
	case Xor:
		z, err = c.Xor(x, y)
	case Lsh:
		z, err = c.Lsh(x, y)
	case Rsh:
		z, err = c.Rsh(x, y)
	case URsh:
		z, err = c.URsh(x, y)
	case RoL:
		z, err = c.RoL(x, y)
	case RoR:
		z, err = c.RoR(x, y)
	case RcL:
		z, a.carry, err = c.RcL(x, y, a.carry)
	case RcR:
		z, a.carry, err = c.RcR(x, y, a.carry)
	default:
		return y, nil
	}
	return z, err
}

// apply returns the outcome of a function of one number.
func (a *arith) apply(c Cmd, x num.Num) (num.Num, error) {
	ctx := &a.ctx
	switch c {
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
		return ctx.Sin(x, a.angle)
	case Cos:
		return ctx.Cos(x, a.angle)
	case Tan:
		return ctx.Tan(x, a.angle)
	case Asin:
		return ctx.Asin(x, a.angle)
	case Acos:
		return ctx.Acos(x, a.angle)
	case Atan:
		return ctx.Atan(x, a.angle)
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
		return a.sexagesimal(x, 60, 100)
	case Degrees:
		return a.sexagesimal(x, 100, 60)
	}
	return x, nil
}

// sexagesimal changes between degrees with a fraction (from 60, to 100)
// and degrees.minutes-seconds, 12.3045 for 12° 30' 45" (from 100, to 60).
func (a *arith) sexagesimal(x num.Num, from, to int64) (z num.Num, err error) {
	ctx := &a.ctx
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

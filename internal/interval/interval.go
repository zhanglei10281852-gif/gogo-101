// Package interval implements interval arithmetic with outward rounding.
//
// The point of an interval is the guarantee it carries: if every input interval
// contains the real quantity it stands for, then the result contains the real
// answer. Floating point arithmetic does not respect that on its own, because the
// result of a rounded operation may fall just inside the true bound. Every
// operation here therefore pushes its computed bounds one step outwards, which
// costs an ulp of width and buys a claim that survives being checked.
package interval

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Interval is the closed set of reals between Lo and Hi.
type Interval struct {
	Lo float64
	Hi float64
}

// New returns [lo, hi]. A reversed pair is a mistake in the caller rather than an
// empty set, so it is reported.
func New(lo, hi float64) (Interval, error) {
	if math.IsNaN(lo) || math.IsNaN(hi) {
		return Interval{}, fmt.Errorf("an interval bound cannot be NaN")
	}
	if lo > hi {
		return Interval{}, fmt.Errorf("interval [%g, %g] is reversed", lo, hi)
	}
	return Interval{Lo: lo, Hi: hi}, nil
}

// MustNew is New for interval constants written in the source, where a reversed
// pair is a programming mistake with no sensible recovery.
func MustNew(lo, hi float64) Interval {
	out, err := New(lo, hi)
	if err != nil {
		panic(err)
	}
	return out
}

// Point returns the degenerate interval [x, x].
func Point(x float64) Interval {
	return Interval{Lo: x, Hi: x}
}

// Parse reads "lo:hi" or a single number standing for a point.
func Parse(text string) (Interval, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Interval{}, fmt.Errorf("an interval cannot be empty")
	}
	parts := strings.Split(trimmed, ":")
	switch len(parts) {
	case 1:
		value, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		if err != nil {
			return Interval{}, fmt.Errorf("%q is not a number", trimmed)
		}
		return Point(value), nil
	case 2:
		lo, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		if err != nil {
			return Interval{}, fmt.Errorf("%q has a bad lower bound", trimmed)
		}
		hi, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil {
			return Interval{}, fmt.Errorf("%q has a bad upper bound", trimmed)
		}
		return New(lo, hi)
	default:
		return Interval{}, fmt.Errorf("%q has more than one colon", trimmed)
	}
}

// outward returns the interval [lo, hi] pushed one representable step outwards on
// each side, which is how a rounded computation keeps its containment claim.
func outward(lo, hi float64) Interval {
	return Interval{
		Lo: math.Nextafter(lo, math.Inf(-1)),
		Hi: math.Nextafter(hi, math.Inf(1)),
	}
}

// Width is the length of the interval.
func (i Interval) Width() float64 { return i.Hi - i.Lo }

// Mid is a representative point of the interval. An unbounded interval has no
// finite midpoint, so a finite stand-in is returned instead of a NaN.
func (i Interval) Mid() float64 {
	switch {
	case math.IsInf(i.Lo, -1) && math.IsInf(i.Hi, 1):
		return 0
	case math.IsInf(i.Lo, -1):
		return i.Hi
	case math.IsInf(i.Hi, 1):
		return i.Lo
	default:
		return i.Lo + (i.Hi-i.Lo)/2
	}
}

// Rad is the radius of the interval.
func (i Interval) Rad() float64 { return i.Width() / 2 }

// IsPoint reports whether the interval holds a single value.
func (i Interval) IsPoint() bool { return i.Lo == i.Hi }

// Contains reports whether x lies in the interval.
func (i Interval) Contains(x float64) bool { return x >= i.Lo && x <= i.Hi }

// ContainsZero reports whether the interval straddles or touches zero, which is
// the question division and even powers both have to ask.
func (i Interval) ContainsZero() bool { return i.Lo <= 0 && i.Hi >= 0 }

// ContainsInterval reports whether the interval covers all of o.
func (i Interval) ContainsInterval(o Interval) bool {
	return o.Lo >= i.Lo && o.Hi <= i.Hi
}

// StrictlyContains reports whether o lies in the open interior of the interval,
// which is the containment an existence proof needs.
func (i Interval) StrictlyContains(o Interval) bool {
	return o.Lo > i.Lo && o.Hi < i.Hi
}

// Overlaps reports whether the two intervals share at least one point.
func (i Interval) Overlaps(o Interval) bool {
	return i.Lo <= o.Hi && o.Lo <= i.Hi
}

// Magnitude is the largest absolute value in the interval.
func (i Interval) Magnitude() float64 {
	return math.Max(math.Abs(i.Lo), math.Abs(i.Hi))
}

// Mignitude is the smallest absolute value in the interval, which is zero for an
// interval that straddles zero.
func (i Interval) Mignitude() float64 {
	if i.ContainsZero() {
		return 0
	}
	return math.Min(math.Abs(i.Lo), math.Abs(i.Hi))
}

// Neg returns the interval negated.
func (i Interval) Neg() Interval { return Interval{Lo: -i.Hi, Hi: -i.Lo} }

// Add returns the sum of the two intervals.
func (i Interval) Add(o Interval) Interval {
	return outward(i.Lo+o.Lo, i.Hi+o.Hi)
}

// Sub returns the difference of the two intervals.
func (i Interval) Sub(o Interval) Interval {
	return outward(i.Lo-o.Hi, i.Hi-o.Lo)
}

// Mul returns the product of the two intervals. All four corner products are
// needed because the sign of either factor may vary across its interval.
func (i Interval) Mul(o Interval) Interval {
	a := i.Lo * o.Lo
	b := i.Lo * o.Hi
	c := i.Hi * o.Lo
	d := i.Hi * o.Hi
	return outward(math.Min(math.Min(a, b), math.Min(c, d)),
		math.Max(math.Max(a, b), math.Max(c, d)))
}

// Scale returns the interval multiplied by a single number.
func (i Interval) Scale(factor float64) Interval {
	return i.Mul(Point(factor))
}

// Div returns the quotient of the two intervals. A divisor that contains zero has
// no bounded quotient, and returning a bounded interval anyway would break the
// containment guarantee every caller relies on, so it is an error.
func (i Interval) Div(o Interval) (Interval, error) {
	if o.ContainsZero() {
		return Interval{}, fmt.Errorf("cannot divide by [%g, %g] because it contains zero", o.Lo, o.Hi)
	}
	a := i.Lo / o.Lo
	b := i.Lo / o.Hi
	c := i.Hi / o.Lo
	d := i.Hi / o.Hi
	return outward(math.Min(math.Min(a, b), math.Min(c, d)),
		math.Max(math.Max(a, b), math.Max(c, d))), nil
}

// Abs returns the interval of absolute values.
func (i Interval) Abs() Interval {
	if i.ContainsZero() {
		return Interval{Lo: 0, Hi: i.Magnitude()}
	}
	return Interval{Lo: i.Mignitude(), Hi: i.Magnitude()}
}

// Sqrt returns the square root of a non-negative interval.
func (i Interval) Sqrt() (Interval, error) {
	if i.Lo < 0 {
		return Interval{}, fmt.Errorf("cannot take the square root of [%g, %g]", i.Lo, i.Hi)
	}
	return outward(math.Sqrt(i.Lo), math.Sqrt(i.Hi)), nil
}

// PowInt raises the interval to a non-negative integer power. An even power is the
// case worth stating: for an interval that straddles zero the smallest value the
// power can take is zero, not the power of the lower bound.
func (i Interval) PowInt(n int) (Interval, error) {
	if n < 0 {
		return Interval{}, fmt.Errorf("PowInt needs a non-negative exponent, got %d", n)
	}
	if n == 0 {
		return Point(1), nil
	}
	lo := math.Pow(i.Lo, float64(n))
	hi := math.Pow(i.Hi, float64(n))
	if n%2 != 0 {
		return outward(lo, hi), nil
	}
	switch {
	case i.Lo >= 0:
		return outward(lo, hi), nil
	case i.Hi <= 0:
		return outward(hi, lo), nil
	default:
		// Zero is attained exactly at zero, so the lower bound needs no widening;
		// only the rounded upper bound does.
		return Interval{Lo: 0, Hi: math.Nextafter(math.Max(lo, hi), math.Inf(1))}, nil
	}
}

// Hull returns the smallest interval covering both arguments.
func Hull(a, b Interval) Interval {
	return Interval{Lo: math.Min(a.Lo, b.Lo), Hi: math.Max(a.Hi, b.Hi)}
}

// Intersect returns the common part of two intervals, reporting whether there is
// one at all.
func Intersect(a, b Interval) (Interval, bool) {
	lo := math.Max(a.Lo, b.Lo)
	hi := math.Min(a.Hi, b.Hi)
	if lo > hi {
		return Interval{}, false
	}
	return Interval{Lo: lo, Hi: hi}, true
}

// Bisect splits the interval at its midpoint.
func (i Interval) Bisect() (Interval, Interval) {
	mid := i.Mid()
	return Interval{Lo: i.Lo, Hi: mid}, Interval{Lo: mid, Hi: i.Hi}
}

// String renders the interval.
func (i Interval) String() string {
	return fmt.Sprintf("[%g, %g]", i.Lo, i.Hi)
}

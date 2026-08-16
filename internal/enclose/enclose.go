// Package enclose turns a bracket around a root into a proof about that root.
//
// The interval Newton step is the ordinary Newton step with the derivative replaced
// by its range over the whole bracket. Two things follow that plain Newton cannot
// offer. If the step lands strictly inside the bracket, the bracket holds exactly
// one root and the iteration is guaranteed to converge to it. If the step misses the
// bracket entirely, the bracket holds no root at all. Both answers are conclusions,
// not observations about where the iterates went.
package enclose

import (
	"fmt"
	"math"

	"Certus/internal/dual"
	"Certus/internal/interval"
	"Certus/internal/sturm"
)

// DefaultTolerance is the width at which refinement stops.
const DefaultTolerance = 1e-12

// Result is the outcome of refining one bracket.
type Result struct {
	// Bracket is the interval the refinement started from.
	Bracket interval.Interval
	// Enclosure is the interval it ended with.
	Enclosure interval.Interval
	// Residual is the range of the polynomial over the enclosure.
	Residual interval.Interval
	// Iterations is how many steps were taken.
	Iterations int
	// Verified records that a step landed strictly inside its bracket, which proves
	// that the enclosure holds exactly one root.
	Verified bool
	// Empty records that a step missed its bracket, which proves that the bracket
	// holds no root at all.
	Empty bool
}

// Describe renders the result for a report.
func (r *Result) Describe() string {
	switch {
	case r.Empty:
		return fmt.Sprintf("%s holds no root (%d step(s))", r.Bracket, r.Iterations)
	case r.Verified:
		return fmt.Sprintf("%s holds exactly one root, enclosed by %s of width %.3g (%d step(s))",
			r.Bracket, r.Enclosure, r.Enclosure.Width(), r.Iterations)
	default:
		return fmt.Sprintf("%s narrowed to %s of width %.3g without a proof (%d step(s))",
			r.Bracket, r.Enclosure, r.Enclosure.Width(), r.Iterations)
	}
}

// Refine narrows a bracket by interval Newton steps. It reports an error when the
// step is undefined, which happens exactly when the derivative takes the value zero
// somewhere in the bracket: an undefined step is not a narrower answer and must not
// be reported as one.
func Refine(p sturm.Poly, bracket interval.Interval, maxIterations int, tolerance float64) (*Result, error) {
	if maxIterations < 1 {
		return nil, fmt.Errorf("refinement needs 1 or more iterations, got %d", maxIterations)
	}
	if tolerance <= 0 {
		return nil, fmt.Errorf("refinement needs a positive tolerance, got %g", tolerance)
	}
	if bracket.Lo > bracket.Hi {
		return nil, fmt.Errorf("the bracket %s is reversed", bracket)
	}
	derivative := p.Derivative()
	current := bracket
	verified := false
	iteration := 0
	for iteration < maxIterations {
		iteration++
		slope := derivative.EvalInterval(current)
		middle := current.Mid()
		value := p.EvalInterval(interval.Point(middle))
		step, err := value.Div(slope)
		if err != nil {
			return nil, fmt.Errorf("the Newton step over %s is undefined: %w", current, err)
		}
		candidate := interval.Point(middle).Sub(step)
		next, ok := interval.Intersect(candidate, current)
		if !ok {
			return &Result{
				Bracket:    bracket,
				Enclosure:  current,
				Residual:   p.EvalInterval(current),
				Iterations: iteration,
				Empty:      true,
			}, nil
		}
		if current.StrictlyContains(candidate) {
			verified = true
		}
		narrowed := next.Width() < current.Width()
		current = next
		if !narrowed || current.Width() <= tolerance {
			break
		}
	}
	return &Result{
		Bracket:    bracket,
		Enclosure:  current,
		Residual:   p.EvalInterval(current),
		Iterations: iteration,
		Verified:   verified,
	}, nil
}

// Encloses reports whether the range of the polynomial over the interval contains
// zero, which is the necessary condition for a root to be there at all.
func Encloses(p sturm.Poly, x interval.Interval) bool {
	return p.EvalInterval(x).ContainsZero()
}

// Bisect narrows a bracket by halving, which needs only a sign change and is the
// fallback when the Newton step is undefined.
func Bisect(p sturm.Poly, bracket interval.Interval, iterations int) (interval.Interval, error) {
	if iterations < 1 {
		return interval.Interval{}, fmt.Errorf("bisection needs 1 or more iterations, got %d", iterations)
	}
	lo, hi := bracket.Lo, bracket.Hi
	low := p.Eval(lo)
	high := p.Eval(hi)
	if low == 0 {
		return interval.Point(lo), nil
	}
	if high == 0 {
		return interval.Point(hi), nil
	}
	if math.Signbit(low) == math.Signbit(high) {
		return interval.Interval{}, fmt.Errorf(
			"the polynomial has the same sign at both ends of %s, so bisection cannot start", bracket)
	}
	for step := 0; step < iterations; step++ {
		middle := lo + (hi-lo)/2
		if middle <= lo || middle >= hi {
			break
		}
		value := p.Eval(middle)
		if value == 0 {
			return interval.Point(middle), nil
		}
		if math.Signbit(value) == math.Signbit(low) {
			lo = middle
			low = value
			continue
		}
		hi = middle
		high = value
	}
	return interval.New(lo, hi)
}

// Polish runs a plain Newton iteration from a starting point, taking the derivative
// from the dual number arithmetic rather than from a second polynomial. It converges
// fast when it converges, and it proves nothing, which is why it only ever polishes
// an answer that interval arithmetic has already bracketed.
func Polish(p sturm.Poly, start float64, iterations int) (float64, error) {
	if iterations < 1 {
		return 0, fmt.Errorf("polishing needs 1 or more iterations, got %d", iterations)
	}
	x := start
	for step := 0; step < iterations; step++ {
		next, _, _, err := dual.NewtonStep(func(argument dual.Number) dual.Number {
			return p.EvalDual(argument)
		}, x)
		if err != nil {
			return x, fmt.Errorf("newton stalled after %d step(s): %w", step, err)
		}
		if next == x {
			return x, nil
		}
		x = next
	}
	return x, nil
}

// Overestimation compares the interval range of a polynomial with the range of its
// values on a sampled grid, which is how a reader sees the price interval arithmetic
// charges for its guarantee.
func Overestimation(p sturm.Poly, x interval.Interval, samples int) (enclosure, sampled interval.Interval, err error) {
	if samples < 2 {
		return interval.Interval{}, interval.Interval{}, fmt.Errorf("a sampled range needs 2 or more points, got %d", samples)
	}
	enclosure = p.EvalInterval(x)
	low := math.Inf(1)
	high := math.Inf(-1)
	step := x.Width() / float64(samples-1)
	for index := 0; index < samples; index++ {
		at := x.Lo + step*float64(index)
		if index == samples-1 {
			at = x.Hi
		}
		value := p.Eval(at)
		low = math.Min(low, value)
		high = math.Max(high, value)
	}
	sampled, err = interval.New(low, high)
	if err != nil {
		return interval.Interval{}, interval.Interval{}, err
	}
	return enclosure, sampled, nil
}

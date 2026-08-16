// Package cheb approximates a function by a Chebyshev series.
//
// A polynomial fitted through equally spaced points fights the function near the
// ends of the range and loses. Fitted through the Chebyshev points instead, the
// same degree behaves: the error spreads evenly across the whole interval and the
// coefficients fall away fast enough that a reader can see where to stop. What
// makes the series worth carrying is that the operations a caller wants next
// (evaluate, differentiate, integrate) are all recurrences on the coefficients.
package cheb

import (
	"fmt"
	"math"
	"strings"
)

// Series is a Chebyshev expansion on the closed interval [Lo, Hi].
//
// The convention is the usual one for these recurrences: the value at x is
// Coefficients[0]/2 plus the sum of Coefficients[j] times the jth Chebyshev
// polynomial of the mapped argument.
type Series struct {
	Coefficients []float64
	Lo           float64
	Hi           float64
}

// Nodes returns the Chebyshev points of the first kind mapped onto [lo, hi], in
// increasing order of the index rather than of the value.
func Nodes(count int, lo, hi float64) ([]float64, error) {
	if count < 1 {
		return nil, fmt.Errorf("a fit needs at least one node, got %d", count)
	}
	if !(hi > lo) {
		return nil, fmt.Errorf("the domain [%g, %g] is empty", lo, hi)
	}
	middle := (hi + lo) / 2
	halfWidth := (hi - lo) / 2
	out := make([]float64, count)
	for index := range out {
		angle := math.Pi * (float64(index) + 0.5) / float64(count)
		out[index] = middle + halfWidth*math.Cos(angle)
	}
	return out, nil
}

// Fit builds the series of the given degree that interpolates f at the Chebyshev
// points of the matching count.
func Fit(f func(float64) float64, degree int, lo, hi float64) (Series, error) {
	if degree < 0 {
		return Series{}, fmt.Errorf("a fit needs a degree of 0 or more, got %d", degree)
	}
	count := degree + 1
	nodes, err := Nodes(count, lo, hi)
	if err != nil {
		return Series{}, err
	}
	samples := make([]float64, count)
	for index, node := range nodes {
		samples[index] = f(node)
		if math.IsNaN(samples[index]) {
			return Series{}, fmt.Errorf("the function is not a number at %g", node)
		}
	}
	coefficients := make([]float64, count)
	factor := 2 / float64(count)
	for j := range coefficients {
		total := 0.0
		for k := 0; k < count; k++ {
			angle := math.Pi * float64(j) * (float64(k) + 0.5) / float64(count)
			total += samples[k] * math.Cos(angle)
		}
		coefficients[j] = factor * total
	}
	return Series{Coefficients: coefficients, Lo: lo, Hi: hi}, nil
}

// Degree is the highest Chebyshev polynomial the series carries.
func (s Series) Degree() int {
	if len(s.Coefficients) == 0 {
		return 0
	}
	return len(s.Coefficients) - 1
}

// Clone returns an independent copy of the series.
func (s Series) Clone() Series {
	out := s
	out.Coefficients = append([]float64(nil), s.Coefficients...)
	return out
}

// normalise maps x from the domain onto [-1, 1].
func (s Series) normalise(x float64) float64 {
	return (2*x - s.Lo - s.Hi) / (s.Hi - s.Lo)
}

// Contains reports whether x lies in the domain of the series.
func (s Series) Contains(x float64) bool { return x >= s.Lo && x <= s.Hi }

// Eval returns the value of the series at x by Clenshaw's recurrence, which walks
// the coefficients from the top down and never builds a Chebyshev polynomial.
func (s Series) Eval(x float64) float64 {
	if len(s.Coefficients) == 0 {
		return 0
	}
	y := s.normalise(x)
	current := 0.0
	previous := 0.0
	for j := len(s.Coefficients) - 1; j >= 1; j-- {
		saved := current
		current = 2*y*current - previous + s.Coefficients[j]
		previous = saved
	}
	return y*current - previous + 0.5*s.Coefficients[0]
}

// Derivative returns the series of the derivative. The recurrence runs downwards
// because each coefficient of the derivative depends on the one two places above
// it, and the whole result is scaled for the width of the domain.
func (s Series) Derivative() Series {
	count := len(s.Coefficients)
	out := Series{Lo: s.Lo, Hi: s.Hi}
	if count < 2 {
		out.Coefficients = []float64{0}
		return out
	}
	derived := make([]float64, count)
	derived[count-1] = 0
	derived[count-2] = 2 * float64(count-1) * s.Coefficients[count-1]
	for j := count - 3; j >= 0; j-- {
		derived[j] = derived[j+2] + 2*float64(j+1)*s.Coefficients[j+1]
	}
	scale := 2 / (s.Hi - s.Lo)
	for j := range derived {
		derived[j] *= scale
	}
	out.Coefficients = derived
	return out
}

// Integral returns the series of the antiderivative that is zero at the lower end
// of the domain.
func (s Series) Integral() Series {
	count := len(s.Coefficients)
	if count < 3 {
		count = 3
	}
	source := make([]float64, count)
	copy(source, s.Coefficients)
	integrated := make([]float64, count)
	constant := 0.25 * (s.Hi - s.Lo)
	total := 0.0
	sign := 1.0
	for j := 1; j < count-1; j++ {
		integrated[j] = constant * (source[j-1] - source[j+1]) / float64(j)
		total += sign * integrated[j]
		sign = -sign
	}
	integrated[count-1] = constant * source[count-2] / float64(count-1)
	total += sign * integrated[count-1]
	integrated[0] = 2 * total
	return Series{Coefficients: integrated, Lo: s.Lo, Hi: s.Hi}
}

// Truncate drops the trailing coefficients that are no larger than the tolerance,
// which is how a caller turns a generous fit into the shortest one that still
// holds. At least one coefficient is always kept.
func (s Series) Truncate(tolerance float64) Series {
	keep := len(s.Coefficients)
	for keep > 1 && math.Abs(s.Coefficients[keep-1]) <= tolerance {
		keep--
	}
	out := Series{Lo: s.Lo, Hi: s.Hi}
	out.Coefficients = append([]float64(nil), s.Coefficients[:keep]...)
	return out
}

// Tail returns the sum of the absolute values of the coefficients above the given
// index, which bounds how much the truncated series can be wrong by.
func (s Series) Tail(from int) float64 {
	total := 0.0
	for j := from; j < len(s.Coefficients); j++ {
		total += math.Abs(s.Coefficients[j])
	}
	return total
}

// Grid returns count evenly spaced points across the domain, ends included.
func (s Series) Grid(count int) ([]float64, error) {
	if count < 2 {
		return nil, fmt.Errorf("a grid needs at least two points, got %d", count)
	}
	out := make([]float64, count)
	step := (s.Hi - s.Lo) / float64(count-1)
	for index := range out {
		out[index] = s.Lo + step*float64(index)
	}
	out[count-1] = s.Hi
	return out, nil
}

// MaxError returns the largest difference between the series and f over an evenly
// spaced grid, together with the point where it happened.
func (s Series) MaxError(f func(float64) float64, samples int) (worst, at float64, err error) {
	grid, err := s.Grid(samples)
	if err != nil {
		return 0, 0, err
	}
	for _, x := range grid {
		difference := math.Abs(s.Eval(x) - f(x))
		if difference > worst {
			worst = difference
			at = x
		}
	}
	return worst, at, nil
}

// Describe renders the series for a report.
func (s Series) Describe() string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "degree %d on [%g, %g]", s.Degree(), s.Lo, s.Hi)
	if len(s.Coefficients) == 0 {
		return builder.String()
	}
	parts := make([]string, 0, len(s.Coefficients))
	for _, coefficient := range s.Coefficients {
		parts = append(parts, fmt.Sprintf("%.6g", coefficient))
	}
	fmt.Fprintf(&builder, ": %s", strings.Join(parts, " "))
	return builder.String()
}

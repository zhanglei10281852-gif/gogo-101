// Package lowdisc generates low discrepancy points for quasi Monte Carlo work.
//
// Random points clump: their integration error falls off like one over the square
// root of the count, and the constant is luck. A Halton sequence fills the cube on
// purpose instead, one radical inverse per coordinate, and the error falls off close
// to one over the count. The catch is the one every implementation has to respect:
// the bases of the coordinates must be pairwise coprime, or two coordinates walk in
// step and the pair fills a lattice of lines rather than a square.
package lowdisc

import (
	"fmt"
	"math"
	"sort"

	"Certus/internal/compensate"
)

// Primes returns the first count prime numbers.
func Primes(count int) ([]int, error) {
	if count < 1 {
		return nil, fmt.Errorf("a prime list needs a length of 1 or more, got %d", count)
	}
	out := make([]int, 0, count)
	for candidate := 2; len(out) < count; candidate++ {
		if isPrime(candidate) {
			out = append(out, candidate)
		}
	}
	return out, nil
}

// isPrime reports whether candidate is prime by trial division. The search runs
// while the square of the divisor is no larger than the candidate, because a
// composite number always has a divisor at or below its own square root: the equal
// case is the one that catches a perfect square.
func isPrime(candidate int) bool {
	if candidate < 2 {
		return false
	}
	for divisor := 2; divisor*divisor <= candidate; divisor++ {
		if candidate%divisor == 0 {
			return false
		}
	}
	return true
}

// gcd returns the greatest common divisor of two non-negative numbers.
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// RadicalInverse returns the digits of index written in the given base, reflected
// about the decimal point. This is the van der Corput sequence, and it is the whole
// of a Halton coordinate.
func RadicalInverse(index, base int) (float64, error) {
	if base < 2 {
		return 0, fmt.Errorf("a radical inverse needs a base of 2 or more, got %d", base)
	}
	if index < 0 {
		return 0, fmt.Errorf("a radical inverse needs a non-negative index, got %d", index)
	}
	result := 0.0
	fraction := 1 / float64(base)
	for remaining := index; remaining > 0; remaining /= base {
		result += float64(remaining%base) * fraction
		fraction /= float64(base)
	}
	return result, nil
}

// Sequence is a Halton sequence over a fixed list of bases.
type Sequence struct {
	bases []int
}

// NewSequence returns a sequence over the given bases, which are copied.
func NewSequence(bases []int) (*Sequence, error) {
	if len(bases) == 0 {
		return nil, fmt.Errorf("a sequence needs at least one base")
	}
	for index, base := range bases {
		if base < 2 {
			return nil, fmt.Errorf("base %d of the sequence is %d, which is below 2", index, base)
		}
	}
	out := &Sequence{bases: make([]int, len(bases))}
	copy(out.bases, bases)
	return out, nil
}

// NewHalton returns the standard Halton sequence of the given dimension, whose
// bases are the first primes.
func NewHalton(dimension int) (*Sequence, error) {
	if dimension < 1 {
		return nil, fmt.Errorf("a sequence needs a dimension of 1 or more, got %d", dimension)
	}
	bases, err := Primes(dimension)
	if err != nil {
		return nil, err
	}
	return NewSequence(bases)
}

// Dimension is how many coordinates a point has.
func (s *Sequence) Dimension() int { return len(s.bases) }

// Bases returns a copy of the bases.
func (s *Sequence) Bases() []int {
	return append([]int(nil), s.bases...)
}

// Coprime reports whether every pair of bases is coprime, which is the condition
// the sequence needs for its coordinates to be independent of each other.
func (s *Sequence) Coprime() bool {
	for i := 0; i < len(s.bases); i++ {
		for j := i + 1; j < len(s.bases); j++ {
			if gcd(s.bases[i], s.bases[j]) != 1 {
				return false
			}
		}
	}
	return true
}

// Point returns the point at the given index. Index zero is the origin, so a caller
// that wants points inside the cube starts at one.
func (s *Sequence) Point(index int) ([]float64, error) {
	if index < 0 {
		return nil, fmt.Errorf("a point index cannot be negative, got %d", index)
	}
	out := make([]float64, len(s.bases))
	for dimension, base := range s.bases {
		coordinate, err := RadicalInverse(index, base)
		if err != nil {
			return nil, err
		}
		out[dimension] = coordinate
	}
	return out, nil
}

// Points returns count points starting at the given index.
func (s *Sequence) Points(start, count int) ([][]float64, error) {
	if count < 1 {
		return nil, fmt.Errorf("a point block needs a count of 1 or more, got %d", count)
	}
	out := make([][]float64, 0, count)
	for offset := 0; offset < count; offset++ {
		point, err := s.Point(start + offset)
		if err != nil {
			return nil, err
		}
		out = append(out, point)
	}
	return out, nil
}

// Column returns one coordinate of a block of points.
func Column(points [][]float64, dimension int) ([]float64, error) {
	out := make([]float64, 0, len(points))
	for index, point := range points {
		if dimension < 0 || dimension >= len(point) {
			return nil, fmt.Errorf("point %d has %d coordinate(s), so there is no coordinate %d",
				index, len(point), dimension)
		}
		out = append(out, point[dimension])
	}
	return out, nil
}

// StarDiscrepancy returns the one dimensional star discrepancy of a point set: the
// largest gap between the fraction of points below a threshold and the threshold
// itself. Smaller is more evenly spread.
func StarDiscrepancy(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("the discrepancy of no points is undefined")
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	count := float64(len(sorted))
	worst := 0.0
	for index, value := range sorted {
		above := float64(index+1)/count - value
		below := value - float64(index)/count
		if above > worst {
			worst = above
		}
		if below > worst {
			worst = below
		}
	}
	return worst, nil
}

// Integrate estimates the integral of f over the unit cube by averaging it over the
// sequence, using a compensated sum so that a long run does not lose the tail.
func Integrate(f func([]float64) float64, sequence *Sequence, count int) (float64, error) {
	if count < 1 {
		return 0, fmt.Errorf("an estimate needs a count of 1 or more, got %d", count)
	}
	var total compensate.Accumulator
	for index := 1; index <= count; index++ {
		point, err := sequence.Point(index)
		if err != nil {
			return 0, err
		}
		value := f(point)
		if math.IsNaN(value) {
			return 0, fmt.Errorf("the integrand is not a number at point %d", index)
		}
		total.Add(value)
	}
	return total.Total() / float64(count), nil
}

// Describe renders the sequence for a report.
func (s *Sequence) Describe() string {
	return fmt.Sprintf("halton dimension %d bases %v pairwise coprime %t",
		s.Dimension(), s.bases, s.Coprime())
}

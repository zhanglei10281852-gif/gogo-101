// Package sturm isolates the real roots of a polynomial.
//
// Sturm's theorem answers a question that a root finder cannot answer on its own:
// how many distinct real roots lie in an interval. The answer is the drop in the
// number of sign variations of a chain of polynomials built by repeated remainders,
// and it is exact, which means a bisection driven by it produces intervals that
// each hold exactly one root. That is the difference between finding roots and
// knowing you found all of them.
package sturm

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"Certus/internal/dual"
	"Certus/internal/interval"
)

// Poly is a polynomial in the monomial basis, lowest power first.
type Poly []float64

// New returns a polynomial from its coefficients, lowest power first. The
// coefficients are copied, because a polynomial that shares storage with the
// caller's slice is a polynomial that changes shape behind their back.
func New(coefficients ...float64) Poly {
	out := make(Poly, len(coefficients))
	copy(out, coefficients)
	return out
}

// Parse reads a comma separated coefficient list, lowest power first.
func Parse(text string) (Poly, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("a polynomial needs at least one coefficient")
	}
	parts := strings.Split(trimmed, ",")
	out := make(Poly, 0, len(parts))
	for index, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return nil, fmt.Errorf("coefficient %d is not a number: %q", index, part)
		}
		out = append(out, value)
	}
	return out, nil
}

// IsZero reports whether every coefficient is zero.
func (p Poly) IsZero() bool {
	for _, coefficient := range p {
		if coefficient != 0 {
			return false
		}
	}
	return true
}

// Degree is the highest power with a non-zero coefficient, or -1 for the zero
// polynomial.
func (p Poly) Degree() int {
	for index := len(p) - 1; index >= 0; index-- {
		if p[index] != 0 {
			return index
		}
	}
	return -1
}

// Clone returns an independent copy.
func (p Poly) Clone() Poly {
	out := make(Poly, len(p))
	copy(out, p)
	return out
}

// Trim returns an independent copy without the trailing zero coefficients.
func (p Poly) Trim() Poly {
	degree := p.Degree()
	if degree < 0 {
		return Poly{0}
	}
	return p[:degree+1].Clone()
}

// MaxAbs is the largest absolute coefficient.
func (p Poly) MaxAbs() float64 {
	worst := 0.0
	for _, coefficient := range p {
		if magnitude := math.Abs(coefficient); magnitude > worst {
			worst = magnitude
		}
	}
	return worst
}

// normalised returns the polynomial divided by its largest coefficient, which keeps
// the remainders of a long chain in a workable range without changing any sign.
func (p Poly) normalised() Poly {
	scale := p.MaxAbs()
	if scale == 0 || scale == 1 {
		return p.Clone()
	}
	out := make(Poly, len(p))
	for index, coefficient := range p {
		out[index] = coefficient / scale
	}
	return out
}

// Eval returns the value at x by Horner's rule.
func (p Poly) Eval(x float64) float64 {
	total := 0.0
	for index := len(p) - 1; index >= 0; index-- {
		total = total*x + p[index]
	}
	return total
}

// EvalInterval returns an interval that contains every value the polynomial takes
// on the given interval. Horner's rule is used because it multiplies out fewer
// times than the expanded form, and every extra interval multiplication widens the
// result.
func (p Poly) EvalInterval(x interval.Interval) interval.Interval {
	total := interval.Point(0)
	for index := len(p) - 1; index >= 0; index-- {
		total = total.Mul(x).Add(interval.Point(p[index]))
	}
	return total
}

// EvalDual returns the value and the derivative at a dual number, which lets a
// caller drive a Newton iteration without writing the derivative out.
func (p Poly) EvalDual(x dual.Number) dual.Number {
	total := dual.Constant(0)
	for index := len(p) - 1; index >= 0; index-- {
		total = total.Mul(x).Shift(p[index])
	}
	return total
}

// Derivative returns the derivative polynomial. The result is an independent
// slice, because the callers of a Sturm chain take the derivative and then keep
// using the polynomial they took it from: the chain takes p.Derivative() while
// refinement still evaluates p for the Newton value and the residual. Sharing
// storage with p would overwrite its coefficients behind the caller's back.
func (p Poly) Derivative() Poly {
	if len(p) < 2 {
		return Poly{0}
	}
	out := make(Poly, len(p)-1)
	for index := 1; index < len(p); index++ {
		out[index-1] = p[index] * float64(index)
	}
	return out
}

// Neg returns the polynomial negated.
func (p Poly) Neg() Poly {
	out := make(Poly, len(p))
	for index, coefficient := range p {
		out[index] = -coefficient
	}
	return out
}

// Scale returns the polynomial multiplied by a number.
func (p Poly) Scale(factor float64) Poly {
	out := make(Poly, len(p))
	for index, coefficient := range p {
		out[index] = coefficient * factor
	}
	return out
}

// Add returns the sum of two polynomials.
func (p Poly) Add(q Poly) Poly {
	length := len(p)
	if len(q) > length {
		length = len(q)
	}
	out := make(Poly, length)
	for index := range out {
		if index < len(p) {
			out[index] += p[index]
		}
		if index < len(q) {
			out[index] += q[index]
		}
	}
	return out
}

// Sub returns the difference of two polynomials.
func (p Poly) Sub(q Poly) Poly { return p.Add(q.Neg()) }

// Mul returns the product of two polynomials.
func (p Poly) Mul(q Poly) Poly {
	if len(p) == 0 || len(q) == 0 {
		return Poly{0}
	}
	out := make(Poly, len(p)+len(q)-1)
	for i, left := range p {
		for j, right := range q {
			out[i+j] += left * right
		}
	}
	return out
}

// DivMod divides p by q and returns the quotient and the remainder.
func (p Poly) DivMod(q Poly) (Poly, Poly, error) {
	divisor := q.Trim()
	if divisor.IsZero() {
		return nil, nil, fmt.Errorf("cannot divide by the zero polynomial")
	}
	remainder := p.Trim()
	if remainder.Degree() < divisor.Degree() {
		return Poly{0}, remainder, nil
	}
	quotient := make(Poly, remainder.Degree()-divisor.Degree()+1)
	lead := divisor[divisor.Degree()]
	for remainder.Degree() >= divisor.Degree() {
		shift := remainder.Degree() - divisor.Degree()
		factor := remainder[remainder.Degree()] / lead
		quotient[shift] = factor
		for index := 0; index <= divisor.Degree(); index++ {
			remainder[index+shift] -= factor * divisor[index]
		}
		// The leading coefficient is now zero by construction; clearing it keeps a
		// rounding leftover from pretending the degree did not drop.
		remainder[shift+divisor.Degree()] = 0
		remainder = remainder.Trim()
	}
	return quotient.Trim(), remainder, nil
}

// SignChanges counts the sign changes in the coefficient list, which by Descartes'
// rule bounds the number of positive real roots.
func SignChanges(p Poly) int {
	changes := 0
	previous := 0.0
	for _, coefficient := range p {
		if coefficient == 0 {
			continue
		}
		if previous != 0 && math.Signbit(coefficient) != math.Signbit(previous) {
			changes++
		}
		previous = coefficient
	}
	return changes
}

// CauchyBound returns a radius that holds every real root of the polynomial.
func CauchyBound(p Poly) (float64, error) {
	trimmed := p.Trim()
	degree := trimmed.Degree()
	if degree < 1 {
		return 0, fmt.Errorf("a constant polynomial has no root bound")
	}
	lead := math.Abs(trimmed[degree])
	worst := 0.0
	for index := 0; index < degree; index++ {
		if ratio := math.Abs(trimmed[index]) / lead; ratio > worst {
			worst = ratio
		}
	}
	return 1 + worst, nil
}

// Chain returns the Sturm chain of a polynomial: the polynomial, its derivative,
// and the negated remainders that follow. The chain stops early when a remainder
// vanishes, which happens exactly when the polynomial has a repeated root; the
// counts below then report distinct roots of the squarefree part.
func Chain(p Poly) []Poly {
	first := p.Trim()
	if first.Degree() < 1 {
		return []Poly{first}
	}
	chain := []Poly{first, p.Derivative().Trim()}
	for {
		last := chain[len(chain)-1]
		if last.Degree() < 1 {
			break
		}
		_, remainder, err := chain[len(chain)-2].DivMod(last)
		if err != nil || remainder.IsZero() {
			break
		}
		chain = append(chain, remainder.Neg().normalised())
	}
	return chain
}

// Variations counts the sign variations of a chain at a point, skipping the
// elements that vanish there.
func Variations(chain []Poly, x float64) int {
	changes := 0
	previous := 0.0
	for _, element := range chain {
		value := element.Eval(x)
		if value == 0 {
			continue
		}
		if previous != 0 && math.Signbit(value) != math.Signbit(previous) {
			changes++
		}
		previous = value
	}
	return changes
}

// CountRoots returns how many distinct real roots lie in the half open interval
// (lo, hi].
func CountRoots(chain []Poly, lo, hi float64) int {
	return Variations(chain, lo) - Variations(chain, hi)
}

// Isolation is one bracket produced by isolation.
type Isolation struct {
	// Bracket holds the roots, counted over its half open form (Lo, Hi].
	Bracket interval.Interval
	// Count is how many distinct roots the chain finds in the bracket. It is 1 for
	// every bracket unless the depth limit stopped the search first.
	Count int
	// Depth is how many bisections it took to get here.
	Depth int
}

// Isolate splits (lo, hi] until every bracket holds exactly one distinct root and is
// no wider than the tolerance, or until the depth limit stops it. A root sitting
// exactly on lo is outside the half open interval and is not reported.
//
// The width matters as much as the count: a bracket that holds one root but spans a
// turning point of the polynomial is useless to the interval Newton step, because the
// derivative over such a bracket contains zero.
func Isolate(p Poly, lo, hi float64, maxDepth int, tolerance float64) ([]Isolation, error) {
	trimmed := p.Trim()
	if trimmed.Degree() < 1 {
		return nil, fmt.Errorf("a constant polynomial has no roots to isolate")
	}
	if !(hi > lo) {
		return nil, fmt.Errorf("the search range [%g, %g] is empty", lo, hi)
	}
	if maxDepth < 1 {
		return nil, fmt.Errorf("isolation needs a depth of 1 or more, got %d", maxDepth)
	}
	if tolerance <= 0 {
		return nil, fmt.Errorf("isolation needs a positive tolerance, got %g", tolerance)
	}
	chain := Chain(trimmed)
	out := []Isolation{}
	var walk func(a, b float64, depth int)
	walk = func(a, b float64, depth int) {
		count := CountRoots(chain, a, b)
		if count == 0 {
			return
		}
		middle := a + (b-a)/2
		narrow := b-a <= tolerance
		if (count == 1 && narrow) || depth >= maxDepth || middle <= a || middle >= b {
			out = append(out, Isolation{Bracket: interval.Interval{Lo: a, Hi: b}, Count: count, Depth: depth})
			return
		}
		walk(a, middle, depth+1)
		walk(middle, b, depth+1)
	}
	walk(lo, hi, 0)
	sort.Slice(out, func(i, j int) bool { return out[i].Bracket.Lo < out[j].Bracket.Lo })
	return out, nil
}

// String renders the polynomial in descending powers.
func (p Poly) String() string {
	degree := p.Degree()
	if degree < 0 {
		return "0"
	}
	parts := make([]string, 0, degree+1)
	for index := degree; index >= 0; index-- {
		coefficient := p[index]
		if coefficient == 0 {
			continue
		}
		switch index {
		case 0:
			parts = append(parts, fmt.Sprintf("%g", coefficient))
		case 1:
			parts = append(parts, fmt.Sprintf("%gx", coefficient))
		default:
			parts = append(parts, fmt.Sprintf("%gx^%d", coefficient, index))
		}
	}
	return strings.Join(parts, " + ")
}

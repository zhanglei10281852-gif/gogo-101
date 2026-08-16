package sturm

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"Certus/internal/dual"
	"Certus/internal/interval"
)

// close fails the test unless two numbers agree to the given tolerance.
func close(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %g, want %g within %g", label, got, want, tolerance)
	}
}

func TestNewCopiesTheCoefficients(t *testing.T) {
	buffer := []float64{1, 0, -1}
	p := New(buffer...)
	buffer[0] = 99
	if got := p.Eval(0); got != 1 {
		t.Fatalf("the polynomial followed the caller's slice: value at 0 = %g, want 1", got)
	}
}

func TestParse(t *testing.T) {
	p, err := Parse(" 1, -3 , 0,2 ")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !reflect.DeepEqual([]float64(p), []float64{1, -3, 0, 2}) {
		t.Fatalf("Parse = %v", p)
	}
	for _, text := range []string{"", "   ", "1,a", "1,,2"} {
		if _, err := Parse(text); err == nil {
			t.Fatalf("Parse(%q) = nil error, want a failure", text)
		}
	}
}

func TestDegreeIsZeroAndTrim(t *testing.T) {
	if got := New(1, 2, 0, 0).Degree(); got != 1 {
		t.Fatalf("Degree = %d, want 1", got)
	}
	if got := New(0, 0).Degree(); got != -1 {
		t.Fatalf("the degree of the zero polynomial = %d, want -1", got)
	}
	if !New(0, 0, 0).IsZero() {
		t.Fatalf("IsZero = false for the zero polynomial")
	}
	if New(0, 1).IsZero() {
		t.Fatalf("IsZero = true for x")
	}
	trimmed := New(1, 2, 0, 0).Trim()
	if !reflect.DeepEqual([]float64(trimmed), []float64{1, 2}) {
		t.Fatalf("Trim = %v, want [1 2]", trimmed)
	}
	if got := New(0, 0).Trim(); !reflect.DeepEqual([]float64(got), []float64{0}) {
		t.Fatalf("the trim of the zero polynomial = %v, want [0]", got)
	}
	original := New(1, 2, 0, 0)
	copied := original.Trim()
	copied[0] = 99
	if original[0] == 99 {
		t.Fatalf("Trim shares storage with the original")
	}
}

func TestCloneAndMaxAbs(t *testing.T) {
	p := New(1, -5, 2)
	clone := p.Clone()
	clone[1] = 0
	if p[1] != -5 {
		t.Fatalf("Clone shares storage with the original")
	}
	if got := p.MaxAbs(); got != 5 {
		t.Fatalf("MaxAbs = %g, want 5", got)
	}
	if got := New(0, 0).MaxAbs(); got != 0 {
		t.Fatalf("MaxAbs of the zero polynomial = %g, want 0", got)
	}
}

func TestEval(t *testing.T) {
	// 2x^3 - 3x + 1.
	p := New(1, -3, 0, 2)
	cases := map[float64]float64{0: 1, 1: 0, 2: 11, -1: 2}
	for at, want := range cases {
		if got := p.Eval(at); got != want {
			t.Fatalf("Eval at %g = %g, want %g", at, got, want)
		}
	}
	if got := New().Eval(3); got != 0 {
		t.Fatalf("the empty polynomial evaluates to %g, want 0", got)
	}
}

func TestEvalIntervalContainsEverySampledValue(t *testing.T) {
	p := New(1, -3, 0, 2)
	x := interval.MustNew(-1, 2)
	enclosure := p.EvalInterval(x)
	for step := 0; step <= 30; step++ {
		at := x.Lo + x.Width()*float64(step)/30
		if !enclosure.Contains(p.Eval(at)) {
			t.Fatalf("the enclosure %s does not contain the value %g at %g",
				enclosure, p.Eval(at), at)
		}
	}
	if got := New(0, 0, 1).EvalInterval(interval.MustNew(-2, 3)); got.Lo > 0 {
		t.Fatalf("the enclosure of x^2 over [-2, 3] is %s, which excludes zero", got)
	}
}

func TestEvalDualGivesTheValueAndTheSlope(t *testing.T) {
	p := New(1, -3, 0, 2)
	got := p.EvalDual(dual.Variable(2))
	close(t, got.Value, 11, 1e-13, "the value at 2")
	// The derivative is 6x^2 - 3, which is 21 at two.
	close(t, got.Deriv, 21, 1e-13, "the slope at 2")
}

func TestDerivative(t *testing.T) {
	got := New(1, -3, 0, 2).Derivative()
	if !reflect.DeepEqual([]float64(got), []float64{-3, 0, 6}) {
		t.Fatalf("Derivative = %v, want [-3 0 6]", got)
	}
	if flat := New(7).Derivative(); !reflect.DeepEqual([]float64(flat), []float64{0}) {
		t.Fatalf("the derivative of a constant = %v, want [0]", flat)
	}
}

func TestNegScaleAddSubAndMul(t *testing.T) {
	p := New(1, 2)
	q := New(0, -1, 3)
	if got := p.Neg(); !reflect.DeepEqual([]float64(got), []float64{-1, -2}) {
		t.Fatalf("Neg = %v", got)
	}
	if got := p.Scale(3); !reflect.DeepEqual([]float64(got), []float64{3, 6}) {
		t.Fatalf("Scale = %v", got)
	}
	if got := p.Add(q); !reflect.DeepEqual([]float64(got), []float64{1, 1, 3}) {
		t.Fatalf("Add = %v, want [1 1 3]", got)
	}
	if got := p.Sub(q); !reflect.DeepEqual([]float64(got), []float64{1, 3, -3}) {
		t.Fatalf("Sub = %v, want [1 3 -3]", got)
	}
	// (1 + 2x)(-x + 3x^2) = -x + 3x^2 - 2x^2 + 6x^3.
	if got := p.Mul(q); !reflect.DeepEqual([]float64(got), []float64{0, -1, 1, 6}) {
		t.Fatalf("Mul = %v, want [0 -1 1 6]", got)
	}
	if got := p.Mul(New()); !reflect.DeepEqual([]float64(got), []float64{0}) {
		t.Fatalf("multiplying by nothing = %v, want [0]", got)
	}
}

func TestDivMod(t *testing.T) {
	// x^3 - 2x = (x - 1)(x^2 + x - 1) - 1.
	quotient, remainder, err := New(0, -2, 0, 1).DivMod(New(-1, 1))
	if err != nil {
		t.Fatalf("DivMod: %v", err)
	}
	if !reflect.DeepEqual([]float64(quotient), []float64{-1, 1, 1}) {
		t.Fatalf("quotient = %v, want [-1 1 1]", quotient)
	}
	if !reflect.DeepEqual([]float64(remainder), []float64{-1}) {
		t.Fatalf("remainder = %v, want [-1]", remainder)
	}
	exact, rest, err := New(-1, 0, 1).DivMod(New(-1, 1))
	if err != nil {
		t.Fatalf("DivMod: %v", err)
	}
	if !reflect.DeepEqual([]float64(exact), []float64{1, 1}) {
		t.Fatalf("quotient = %v, want [1 1]", exact)
	}
	if !rest.IsZero() {
		t.Fatalf("remainder = %v, want zero", rest)
	}
	small, whole, err := New(1, 2).DivMod(New(0, 0, 1))
	if err != nil {
		t.Fatalf("DivMod: %v", err)
	}
	if !small.IsZero() {
		t.Fatalf("dividing by a higher degree gives the quotient %v, want zero", small)
	}
	if !reflect.DeepEqual([]float64(whole), []float64{1, 2}) {
		t.Fatalf("remainder = %v, want the whole polynomial", whole)
	}
	if _, _, err := New(1, 2).DivMod(New(0, 0)); err == nil {
		t.Fatalf("dividing by the zero polynomial must be reported")
	}
}

func TestSignChanges(t *testing.T) {
	cases := map[int]Poly{
		0: New(1, 2, 3),
		1: New(1, -2, -3),
		2: New(1, -2, 3),
		3: New(-1, 2, -3, 4),
	}
	for want, p := range cases {
		if got := SignChanges(p); got != want {
			t.Fatalf("SignChanges of %v = %d, want %d", p, got, want)
		}
	}
	if got := SignChanges(New(1, 0, 0, -1)); got != 1 {
		t.Fatalf("zero coefficients must be skipped, got %d", got)
	}
}

func TestCauchyBound(t *testing.T) {
	got, err := CauchyBound(New(0, -2, 0, 1))
	if err != nil {
		t.Fatalf("CauchyBound: %v", err)
	}
	if got != 3 {
		t.Fatalf("CauchyBound = %g, want 3", got)
	}
	// Every real root of x^3 - 2x is inside the bound.
	for _, root := range []float64{-math.Sqrt2, 0, math.Sqrt2} {
		if math.Abs(root) > got {
			t.Fatalf("the bound %g misses the root %g", got, root)
		}
	}
	if _, err := CauchyBound(New(5)); err == nil {
		t.Fatalf("the bound of a constant must be reported")
	}
}

func TestChainAndVariations(t *testing.T) {
	chain := Chain(New(0, -2, 0, 1))
	if len(chain) < 3 {
		t.Fatalf("the chain of x^3-2x has %d element(s), want 3 or more", len(chain))
	}
	if got := chain[0].Degree(); got != 3 {
		t.Fatalf("the first element has degree %d, want 3", got)
	}
	if got := chain[1].Degree(); got != 2 {
		t.Fatalf("the second element has degree %d, want 2", got)
	}
	// The drop in variations across the whole line is the number of distinct roots.
	if got := CountRoots(chain, -100, 100); got != 3 {
		t.Fatalf("CountRoots over the whole line = %d, want 3", got)
	}
	if got := Variations(chain, -100); got < Variations(chain, 100) {
		t.Fatalf("the variations must not rise from left to right")
	}
}

func TestChainOfALinearPolynomial(t *testing.T) {
	chain := Chain(New(-2, 1))
	if len(chain) != 2 {
		t.Fatalf("the chain of x-2 has %d element(s), want 2", len(chain))
	}
	if got := CountRoots(chain, 0, 5); got != 1 {
		t.Fatalf("CountRoots = %d, want 1", got)
	}
	if got := CountRoots(chain, 3, 5); got != 0 {
		t.Fatalf("CountRoots past the root = %d, want 0", got)
	}
}

func TestChainOfAConstant(t *testing.T) {
	chain := Chain(New(4))
	if len(chain) != 1 {
		t.Fatalf("the chain of a constant has %d element(s), want 1", len(chain))
	}
	if got := CountRoots(chain, -1, 1); got != 0 {
		t.Fatalf("CountRoots = %d, want 0", got)
	}
}

func TestCountRootsInHalfOpenRanges(t *testing.T) {
	// (x-1)(x-2)(x-3) = -6 + 11x - 6x^2 + x^3.
	chain := Chain(New(-6, 11, -6, 1))
	cases := []struct {
		lo, hi float64
		want   int
	}{
		{0, 4, 3},
		{0, 2, 2},
		{1, 4, 2},
		{2, 4, 1},
		{3, 4, 0},
		{1.5, 2.5, 1},
	}
	for _, item := range cases {
		if got := CountRoots(chain, item.lo, item.hi); got != item.want {
			t.Fatalf("CountRoots in (%g, %g] = %d, want %d", item.lo, item.hi, got, item.want)
		}
	}
}

func TestIsolate(t *testing.T) {
	brackets, err := Isolate(New(0, -2, 0, 1), -3, 3, 60, 1e-9)
	if err != nil {
		t.Fatalf("Isolate: %v", err)
	}
	if len(brackets) != 3 {
		t.Fatalf("brackets = %d, want 3", len(brackets))
	}
	roots := []float64{-math.Sqrt2, 0, math.Sqrt2}
	for index, bracket := range brackets {
		if bracket.Count != 1 {
			t.Fatalf("bracket %d holds %d roots, want 1", index, bracket.Count)
		}
		if bracket.Bracket.Width() > 1e-9 {
			t.Fatalf("bracket %d is %g wide, want no more than 1e-9", index, bracket.Bracket.Width())
		}
		if !bracket.Bracket.Contains(roots[index]) {
			t.Fatalf("bracket %d is %s, which does not contain the root %g",
				index, bracket.Bracket, roots[index])
		}
		if bracket.Depth < 1 {
			t.Fatalf("bracket %d reports depth %d", index, bracket.Depth)
		}
	}
	// The brackets come back in increasing order.
	for index := 1; index < len(brackets); index++ {
		if brackets[index].Bracket.Lo <= brackets[index-1].Bracket.Lo {
			t.Fatalf("bracket %d starts before bracket %d", index, index-1)
		}
	}
}

func TestIsolateFindsNothingWhereThereIsNothing(t *testing.T) {
	brackets, err := Isolate(New(1, 0, 1), -5, 5, 40, 1e-9)
	if err != nil {
		t.Fatalf("Isolate: %v", err)
	}
	if len(brackets) != 0 {
		t.Fatalf("x^2+1 has no real roots, got %d bracket(s)", len(brackets))
	}
}

func TestIsolateStopsAtTheDepthLimit(t *testing.T) {
	brackets, err := Isolate(New(0, -2, 0, 1), -3, 3, 1, 1e-9)
	if err != nil {
		t.Fatalf("Isolate: %v", err)
	}
	if len(brackets) == 0 {
		t.Fatalf("a depth limited search still reports what it found")
	}
	total := 0
	for _, bracket := range brackets {
		total += bracket.Count
	}
	if total != 3 {
		t.Fatalf("the depth limited brackets hold %d roots in total, want 3", total)
	}
}

func TestIsolateRejectsBadArguments(t *testing.T) {
	cases := []struct {
		label          string
		p              Poly
		lo, hi         float64
		depth          int
		tolerance      float64
		wantAnyFailure bool
	}{
		{"constant", New(5), -1, 1, 10, 1e-9, true},
		{"empty range", New(0, 1), 1, 1, 10, 1e-9, true},
		{"reversed range", New(0, 1), 2, 1, 10, 1e-9, true},
		{"no depth", New(0, 1), -1, 1, 0, 1e-9, true},
		{"no tolerance", New(0, 1), -1, 1, 10, 0, true},
	}
	for _, item := range cases {
		_, err := Isolate(item.p, item.lo, item.hi, item.depth, item.tolerance)
		if item.wantAnyFailure && err == nil {
			t.Fatalf("%s: Isolate = nil error, want a failure", item.label)
		}
	}
}

func TestString(t *testing.T) {
	cases := map[string]Poly{
		"2x^3 + -3x + 1": New(1, -3, 0, 2),
		"1x + -2":        New(-2, 1),
		"5":              New(5),
		"0":              New(0, 0),
	}
	for want, p := range cases {
		if got := p.String(); got != want {
			t.Fatalf("String = %q, want %q", got, want)
		}
	}
	if got := fmt.Sprintf("%v", New(1, 1).String()); got == "" {
		t.Fatalf("String must not be empty")
	}
}

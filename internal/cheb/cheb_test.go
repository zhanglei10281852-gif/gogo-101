package cheb

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// close fails the test unless two numbers agree to the given tolerance.
func close(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %g, want %g within %g", label, got, want, tolerance)
	}
}

func TestNodes(t *testing.T) {
	nodes, err := Nodes(4, -1, 1)
	if err != nil {
		t.Fatalf("Nodes: %v", err)
	}
	if len(nodes) != 4 {
		t.Fatalf("nodes = %d, want 4", len(nodes))
	}
	for index, node := range nodes {
		if node < -1 || node > 1 {
			t.Fatalf("node %d = %g is outside the domain", index, node)
		}
	}
	// The nodes come from a cosine, so they run downwards in the index.
	for index := 1; index < len(nodes); index++ {
		if nodes[index] >= nodes[index-1] {
			t.Fatalf("node %d = %g is not below node %d = %g",
				index, nodes[index], index-1, nodes[index-1])
		}
	}
	close(t, nodes[0]+nodes[3], 0, 1e-15, "the outer nodes summed")
	shifted, err := Nodes(5, 2, 6)
	if err != nil {
		t.Fatalf("Nodes: %v", err)
	}
	for _, node := range shifted {
		if node < 2 || node > 6 {
			t.Fatalf("node %g is outside [2, 6]", node)
		}
	}
	if _, err := Nodes(0, -1, 1); err == nil {
		t.Fatalf("a node count of zero must be reported")
	}
	if _, err := Nodes(4, 1, 1); err == nil {
		t.Fatalf("an empty domain must be reported")
	}
}

func TestFitReproducesAPolynomialExactly(t *testing.T) {
	f := func(x float64) float64 { return 3*x*x - 2*x + 1 }
	series, err := Fit(f, 2, -1, 1)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	if series.Degree() != 2 {
		t.Fatalf("Degree = %d, want 2", series.Degree())
	}
	for _, at := range []float64{-1, -0.4, 0, 0.25, 1} {
		close(t, series.Eval(at), f(at), 1e-13, fmt.Sprintf("the series at %g", at))
	}
}

func TestFitOnAShiftedDomain(t *testing.T) {
	f := func(x float64) float64 { return math.Sin(x) }
	series, err := Fit(f, 20, 0, math.Pi)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	worst, at, err := series.MaxError(f, 201)
	if err != nil {
		t.Fatalf("MaxError: %v", err)
	}
	if worst > 1e-12 {
		t.Fatalf("the degree 20 fit of sin on [0, pi] is off by %g at %g", worst, at)
	}
	if series.Lo != 0 || series.Hi != math.Pi {
		t.Fatalf("the domain was not carried: [%g, %g]", series.Lo, series.Hi)
	}
	if !series.Contains(1) || series.Contains(-1) {
		t.Fatalf("Contains disagrees with the domain")
	}
}

func TestFitRejectsBadArguments(t *testing.T) {
	f := func(x float64) float64 { return x }
	if _, err := Fit(f, -1, -1, 1); err == nil {
		t.Fatalf("a negative degree must be reported")
	}
	if _, err := Fit(f, 4, 1, -1); err == nil {
		t.Fatalf("a reversed domain must be reported")
	}
	if _, err := Fit(func(float64) float64 { return math.NaN() }, 4, -1, 1); err == nil {
		t.Fatalf("a function that is not a number must be reported")
	}
}

func TestEvalOfAnEmptySeries(t *testing.T) {
	if got := (Series{Lo: -1, Hi: 1}).Eval(0.5); got != 0 {
		t.Fatalf("Eval = %g, want 0", got)
	}
	if got := (Series{Lo: -1, Hi: 1}).Degree(); got != 0 {
		t.Fatalf("Degree = %d, want 0", got)
	}
}

func TestEvalOfASingleCoefficient(t *testing.T) {
	series := Series{Coefficients: []float64{4}, Lo: -1, Hi: 1}
	// The convention halves the leading coefficient.
	for _, at := range []float64{-1, 0, 0.7, 1} {
		close(t, series.Eval(at), 2, 1e-15, fmt.Sprintf("the constant series at %g", at))
	}
}

func TestCloneIsIndependent(t *testing.T) {
	series, err := Fit(math.Sin, 6, -1, 1)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	clone := series.Clone()
	clone.Coefficients[0] = 99
	if series.Coefficients[0] == 99 {
		t.Fatalf("Clone shares its coefficients with the original")
	}
	if clone.Lo != series.Lo || clone.Hi != series.Hi {
		t.Fatalf("Clone lost the domain")
	}
}

func TestDerivativeOfASinFit(t *testing.T) {
	series, err := Fit(math.Sin, 20, 0, math.Pi)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	derivative := series.Derivative()
	worst, at, err := derivative.MaxError(math.Cos, 201)
	if err != nil {
		t.Fatalf("MaxError: %v", err)
	}
	if worst > 1e-10 {
		t.Fatalf("the derivative of the sin fit is off by %g at %g", worst, at)
	}
	if derivative.Lo != series.Lo || derivative.Hi != series.Hi {
		t.Fatalf("the derivative lost the domain")
	}
}

func TestDerivativeOfALowDegreeSeries(t *testing.T) {
	// The derivative of 3x^2-2x+1 is 6x-2, exactly.
	series, err := Fit(func(x float64) float64 { return 3*x*x - 2*x + 1 }, 2, -1, 1)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	derivative := series.Derivative()
	for _, at := range []float64{-1, -0.25, 0, 0.5, 1} {
		close(t, derivative.Eval(at), 6*at-2, 1e-12, fmt.Sprintf("the derivative at %g", at))
	}
}

func TestDerivativeOfAConstantSeries(t *testing.T) {
	series := Series{Coefficients: []float64{4}, Lo: -1, Hi: 1}
	derivative := series.Derivative()
	if got := derivative.Eval(0.3); got != 0 {
		t.Fatalf("the derivative of a constant = %g, want 0", got)
	}
}

func TestIntegralIsZeroAtTheLowerEnd(t *testing.T) {
	series, err := Fit(math.Cos, 20, 0, 2)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	integral := series.Integral()
	close(t, integral.Eval(0), 0, 1e-13, "the integral at the lower end")
	// The integral of cos from 0 is sin.
	for _, at := range []float64{0.5, 1, 1.7, 2} {
		close(t, integral.Eval(at), math.Sin(at), 1e-12, fmt.Sprintf("the integral at %g", at))
	}
}

func TestIntegralOfTheDerivativeRecoversTheSeries(t *testing.T) {
	series, err := Fit(func(x float64) float64 { return math.Exp(-x) * math.Sin(3*x) }, 24, 0, 2)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	recovered := series.Derivative().Integral()
	for _, at := range []float64{0.25, 1, 2} {
		close(t, recovered.Eval(at), series.Eval(at)-series.Eval(0), 1e-11,
			fmt.Sprintf("the integral of the derivative at %g", at))
	}
}

func TestIntegralOfAShortSeries(t *testing.T) {
	// A series with fewer than three coefficients has to be padded before the
	// recurrence can run at all.
	series := Series{Coefficients: []float64{4}, Lo: 0, Hi: 2}
	integral := series.Integral()
	close(t, integral.Eval(0), 0, 1e-15, "the integral of a constant at the lower end")
	close(t, integral.Eval(2), 4, 1e-14, "the integral of the constant 2 across [0, 2]")
}

func TestTruncate(t *testing.T) {
	series, err := Fit(math.Sin, 24, 0, math.Pi)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	shortened := series.Truncate(1e-10)
	if shortened.Degree() >= series.Degree() {
		t.Fatalf("Truncate kept degree %d of %d", shortened.Degree(), series.Degree())
	}
	worst, _, err := shortened.MaxError(math.Sin, 201)
	if err != nil {
		t.Fatalf("MaxError: %v", err)
	}
	if worst > 1e-9 {
		t.Fatalf("the truncated series is off by %g, which is more than the tolerance allows", worst)
	}
	shortened.Coefficients[0] = 99
	if series.Coefficients[0] == 99 {
		t.Fatalf("Truncate shares its coefficients with the original")
	}
	kept := series.Truncate(0)
	if kept.Degree() != series.Degree() {
		t.Fatalf("a tolerance of zero kept degree %d of %d", kept.Degree(), series.Degree())
	}
	flat := Series{Coefficients: []float64{0, 0, 0}, Lo: -1, Hi: 1}
	if got := len(flat.Truncate(1).Coefficients); got != 1 {
		t.Fatalf("Truncate kept %d coefficient(s), want at least one", got)
	}
}

func TestTail(t *testing.T) {
	series := Series{Coefficients: []float64{1, -2, 3, -4}, Lo: -1, Hi: 1}
	close(t, series.Tail(2), 7, 1e-15, "the tail above index 2")
	close(t, series.Tail(0), 10, 1e-15, "the tail of the whole series")
	if got := series.Tail(9); got != 0 {
		t.Fatalf("the tail past the end = %g, want 0", got)
	}
}

func TestGrid(t *testing.T) {
	series := Series{Coefficients: []float64{0}, Lo: 2, Hi: 6}
	grid, err := series.Grid(5)
	if err != nil {
		t.Fatalf("Grid: %v", err)
	}
	if len(grid) != 5 {
		t.Fatalf("grid = %d points, want 5", len(grid))
	}
	if grid[0] != 2 || grid[4] != 6 {
		t.Fatalf("the grid runs from %g to %g, want 2 to 6", grid[0], grid[4])
	}
	close(t, grid[2], 4, 1e-15, "the middle grid point")
	if _, err := series.Grid(1); err == nil {
		t.Fatalf("a grid of one point must be reported")
	}
}

func TestMaxErrorReportsWhereItHappened(t *testing.T) {
	series, err := Fit(func(x float64) float64 { return 1 / (1 + 25*x*x) }, 8, -1, 1)
	if err != nil {
		t.Fatalf("Fit: %v", err)
	}
	worst, at, err := series.MaxError(func(x float64) float64 { return 1 / (1 + 25*x*x) }, 201)
	if err != nil {
		t.Fatalf("MaxError: %v", err)
	}
	if worst <= 0 {
		t.Fatalf("a degree 8 fit of the Runge function is not exact, got an error of %g", worst)
	}
	if at < -1 || at > 1 {
		t.Fatalf("the worst point %g is outside the domain", at)
	}
	if _, _, err := series.MaxError(math.Sin, 1); err == nil {
		t.Fatalf("a sample count of one must be reported")
	}
}

func TestDescribe(t *testing.T) {
	series := Series{Coefficients: []float64{1, -0.5}, Lo: -1, Hi: 2}
	got := series.Describe()
	for _, fragment := range []string{"degree 1", "[-1, 2]", "1 -0.5"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
	empty := (Series{Lo: 0, Hi: 1}).Describe()
	if !strings.Contains(empty, "degree 0") {
		t.Fatalf("Describe of an empty series = %q", empty)
	}
}

package interval

import (
	"math"
	"testing"
)

// contains fails the test unless the interval covers the value.
func contains(t *testing.T, got Interval, want float64, label string) {
	t.Helper()
	if !got.Contains(want) {
		t.Fatalf("%s = %s, which does not contain %g", label, got, want)
	}
}

// narrow fails the test unless the interval is at most the given width.
func narrow(t *testing.T, got Interval, width float64, label string) {
	t.Helper()
	if got.Width() > width {
		t.Fatalf("%s = %s, whose width %g is more than %g", label, got, got.Width(), width)
	}
}

func TestNew(t *testing.T) {
	got, err := New(-1, 2)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got.Lo != -1 || got.Hi != 2 {
		t.Fatalf("New = %s, want [-1, 2]", got)
	}
	if _, err := New(2, 1); err == nil {
		t.Fatalf("a reversed pair must be reported")
	}
	if _, err := New(math.NaN(), 1); err == nil {
		t.Fatalf("a NaN lower bound must be reported")
	}
	if _, err := New(0, math.NaN()); err == nil {
		t.Fatalf("a NaN upper bound must be reported")
	}
}

func TestMustNewPanicsOnAReversedPair(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatalf("MustNew must panic on a reversed pair")
		}
	}()
	MustNew(1, 0)
}

func TestPoint(t *testing.T) {
	got := Point(2.5)
	if got.Lo != 2.5 || got.Hi != 2.5 {
		t.Fatalf("Point = %s", got)
	}
	if !got.IsPoint() {
		t.Fatalf("IsPoint = false, want true")
	}
	if got.Width() != 0 {
		t.Fatalf("Width = %g, want 0", got.Width())
	}
}

func TestParse(t *testing.T) {
	cases := map[string]Interval{
		"3":        {Lo: 3, Hi: 3},
		" -2 : 4 ": {Lo: -2, Hi: 4},
		"0:0":      {Lo: 0, Hi: 0},
		"-1.5:2e1": {Lo: -1.5, Hi: 20},
	}
	for text, want := range cases {
		got, err := Parse(text)
		if err != nil {
			t.Fatalf("Parse(%q): %v", text, err)
		}
		if got != want {
			t.Fatalf("Parse(%q) = %s, want %s", text, got, want)
		}
	}
	for _, text := range []string{"", "  ", "a", "1:b", "b:1", "1:2:3", "2:1"} {
		if _, err := Parse(text); err == nil {
			t.Fatalf("Parse(%q) = nil error, want a failure", text)
		}
	}
}

func TestMidRadAndWidth(t *testing.T) {
	x := MustNew(-1, 3)
	if got := x.Width(); got != 4 {
		t.Fatalf("Width = %g, want 4", got)
	}
	if got := x.Mid(); got != 1 {
		t.Fatalf("Mid = %g, want 1", got)
	}
	if got := x.Rad(); got != 2 {
		t.Fatalf("Rad = %g, want 2", got)
	}
}

func TestMidOfAnUnboundedInterval(t *testing.T) {
	cases := map[Interval]float64{
		{Lo: math.Inf(-1), Hi: math.Inf(1)}: 0,
		{Lo: math.Inf(-1), Hi: 5}:           5,
		{Lo: -5, Hi: math.Inf(1)}:           -5,
	}
	for x, want := range cases {
		if got := x.Mid(); got != want {
			t.Fatalf("Mid of %s = %g, want %g", x, got, want)
		}
	}
}

func TestContainment(t *testing.T) {
	x := MustNew(-1, 2)
	for value, want := range map[float64]bool{-2: false, -1: true, 0: true, 2: true, 3: false} {
		if got := x.Contains(value); got != want {
			t.Fatalf("[-1, 2] contains %g = %t, want %t", value, got, want)
		}
	}
	if !x.ContainsZero() {
		t.Fatalf("ContainsZero = false, want true")
	}
	if MustNew(1, 2).ContainsZero() {
		t.Fatalf("ContainsZero = true for [1, 2]")
	}
	if !MustNew(-3, 0).ContainsZero() {
		t.Fatalf("ContainsZero = false for [-3, 0], which touches zero")
	}
	if !x.ContainsInterval(MustNew(0, 2)) {
		t.Fatalf("[-1, 2] must contain [0, 2]")
	}
	if x.ContainsInterval(MustNew(0, 3)) {
		t.Fatalf("[-1, 2] must not contain [0, 3]")
	}
	if !x.StrictlyContains(MustNew(0, 1)) {
		t.Fatalf("[-1, 2] must strictly contain [0, 1]")
	}
	if x.StrictlyContains(MustNew(-1, 1)) {
		t.Fatalf("a shared endpoint is not strict containment")
	}
	if !x.Overlaps(MustNew(2, 5)) {
		t.Fatalf("touching intervals overlap")
	}
	if x.Overlaps(MustNew(3, 5)) {
		t.Fatalf("[-1, 2] and [3, 5] do not overlap")
	}
}

func TestMagnitudeAndMignitude(t *testing.T) {
	cases := []struct {
		x                   Interval
		magnitude, mignitud float64
	}{
		{MustNew(1, 3), 3, 1},
		{MustNew(-4, -2), 4, 2},
		{MustNew(-4, 2), 4, 0},
		{Point(0), 0, 0},
	}
	for _, item := range cases {
		if got := item.x.Magnitude(); got != item.magnitude {
			t.Fatalf("Magnitude of %s = %g, want %g", item.x, got, item.magnitude)
		}
		if got := item.x.Mignitude(); got != item.mignitud {
			t.Fatalf("Mignitude of %s = %g, want %g", item.x, got, item.mignitud)
		}
	}
}

func TestNegAndScale(t *testing.T) {
	x := MustNew(-1, 3)
	if got := x.Neg(); got.Lo != -3 || got.Hi != 1 {
		t.Fatalf("Neg = %s, want [-3, 1]", got)
	}
	scaled := x.Scale(-2)
	contains(t, scaled, -6, "[-1, 3] scaled by -2")
	contains(t, scaled, 2, "[-1, 3] scaled by -2")
	narrow(t, scaled, 8+1e-12, "[-1, 3] scaled by -2")
}

func TestAddAndSub(t *testing.T) {
	sum := MustNew(1, 2).Add(MustNew(3, 4))
	contains(t, sum, 4, "[1, 2] + [3, 4]")
	contains(t, sum, 6, "[1, 2] + [3, 4]")
	narrow(t, sum, 2+1e-12, "[1, 2] + [3, 4]")

	difference := MustNew(1, 2).Sub(MustNew(3, 4))
	contains(t, difference, -3, "[1, 2] - [3, 4]")
	contains(t, difference, -1, "[1, 2] - [3, 4]")
	narrow(t, difference, 2+1e-12, "[1, 2] - [3, 4]")
}

func TestMulUsesEveryCorner(t *testing.T) {
	product := MustNew(-2, 3).Mul(MustNew(-1, 4))
	for _, value := range []float64{-8, -3, 2, 12, 0} {
		contains(t, product, value, "[-2, 3] * [-1, 4]")
	}
	narrow(t, product, 20+1e-12, "[-2, 3] * [-1, 4]")

	negative := MustNew(-3, -2).Mul(MustNew(-5, -4))
	contains(t, negative, 8, "[-3, -2] * [-5, -4]")
	contains(t, negative, 15, "[-3, -2] * [-5, -4]")
	if negative.Lo < 0 {
		t.Fatalf("the product of two negative intervals is positive, got %s", negative)
	}
}

func TestDivAwayFromZero(t *testing.T) {
	quotient, err := MustNew(1, 2).Div(MustNew(2, 4))
	if err != nil {
		t.Fatalf("Div: %v", err)
	}
	contains(t, quotient, 0.25, "[1, 2] / [2, 4]")
	contains(t, quotient, 1, "[1, 2] / [2, 4]")
	narrow(t, quotient, 0.75+1e-12, "[1, 2] / [2, 4]")

	crossing, err := MustNew(-6, 4).Div(MustNew(-4, -2))
	if err != nil {
		t.Fatalf("Div: %v", err)
	}
	for _, value := range []float64{-2, 3, 1.5, 0} {
		contains(t, crossing, value, "[-6, 4] / [-4, -2]")
	}
}

func TestAbs(t *testing.T) {
	cases := []struct {
		x    Interval
		want Interval
	}{
		{MustNew(2, 5), MustNew(2, 5)},
		{MustNew(-5, -2), MustNew(2, 5)},
		{MustNew(-5, 2), MustNew(0, 5)},
	}
	for _, item := range cases {
		if got := item.x.Abs(); got != item.want {
			t.Fatalf("Abs of %s = %s, want %s", item.x, got, item.want)
		}
	}
}

func TestSqrt(t *testing.T) {
	root, err := MustNew(4, 9).Sqrt()
	if err != nil {
		t.Fatalf("Sqrt: %v", err)
	}
	contains(t, root, 2, "sqrt [4, 9]")
	contains(t, root, 3, "sqrt [4, 9]")
	narrow(t, root, 1+1e-12, "sqrt [4, 9]")
	if _, err := MustNew(-1, 4).Sqrt(); err == nil {
		t.Fatalf("the square root of a negative interval must be reported")
	}
}

func TestPowInt(t *testing.T) {
	x := MustNew(-2, 3)
	if got, err := x.PowInt(0); err != nil || got != Point(1) {
		t.Fatalf("PowInt(0) = %s, %v, want [1, 1]", got, err)
	}
	first, err := x.PowInt(1)
	if err != nil {
		t.Fatalf("PowInt(1): %v", err)
	}
	contains(t, first, -2, "[-2, 3]^1")
	contains(t, first, 3, "[-2, 3]^1")

	squared, err := x.PowInt(2)
	if err != nil {
		t.Fatalf("PowInt(2): %v", err)
	}
	if squared.Lo != 0 {
		t.Fatalf("an even power of an interval that straddles zero starts at zero, got %s", squared)
	}
	contains(t, squared, 9, "[-2, 3]^2")
	contains(t, squared, 4, "[-2, 3]^2")

	cubed, err := x.PowInt(3)
	if err != nil {
		t.Fatalf("PowInt(3): %v", err)
	}
	contains(t, cubed, -8, "[-2, 3]^3")
	contains(t, cubed, 27, "[-2, 3]^3")

	negative, err := MustNew(-3, -2).PowInt(2)
	if err != nil {
		t.Fatalf("PowInt(2): %v", err)
	}
	contains(t, negative, 4, "[-3, -2]^2")
	contains(t, negative, 9, "[-3, -2]^2")
	if negative.Contains(0) {
		t.Fatalf("the square of [-3, -2] does not contain zero, got %s", negative)
	}

	if _, err := x.PowInt(-1); err == nil {
		t.Fatalf("a negative exponent must be reported")
	}
}

func TestHullAndIntersect(t *testing.T) {
	if got := Hull(MustNew(-1, 1), MustNew(2, 5)); got != (Interval{Lo: -1, Hi: 5}) {
		t.Fatalf("Hull = %s, want [-1, 5]", got)
	}
	common, ok := Intersect(MustNew(-1, 3), MustNew(2, 5))
	if !ok {
		t.Fatalf("Intersect reported no overlap for [-1, 3] and [2, 5]")
	}
	if common != (Interval{Lo: 2, Hi: 3}) {
		t.Fatalf("Intersect = %s, want [2, 3]", common)
	}
	if _, ok := Intersect(MustNew(-1, 0), MustNew(1, 2)); ok {
		t.Fatalf("Intersect reported an overlap for [-1, 0] and [1, 2]")
	}
	touching, ok := Intersect(MustNew(-1, 1), MustNew(1, 2))
	if !ok || touching != Point(1) {
		t.Fatalf("touching intervals intersect in a point, got %s, %t", touching, ok)
	}
}

func TestBisect(t *testing.T) {
	left, right := MustNew(-1, 3).Bisect()
	if left.Lo != -1 || left.Hi != 1 || right.Lo != 1 || right.Hi != 3 {
		t.Fatalf("Bisect = %s and %s, want [-1, 1] and [1, 3]", left, right)
	}
	if Hull(left, right) != MustNew(-1, 3) {
		t.Fatalf("the halves must cover the whole")
	}
}

func TestString(t *testing.T) {
	if got, want := MustNew(-1.5, 2).String(), "[-1.5, 2]"; got != want {
		t.Fatalf("String = %q, want %q", got, want)
	}
}

func TestOutwardRoundingKeepsTheTrueValueInside(t *testing.T) {
	// One tenth is not representable, so the sum of ten of them is not one. The
	// interval sum has to contain one anyway.
	tenth := Point(0.1)
	total := Point(0)
	for count := 0; count < 10; count++ {
		total = total.Add(tenth)
	}
	contains(t, total, 1, "ten tenths")
	if total.Width() > 1e-14 {
		t.Fatalf("ten additions widened the interval to %g, which is more than expected", total.Width())
	}
}

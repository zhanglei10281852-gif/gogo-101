package lowdisc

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

func TestRadicalInverseBaseTwo(t *testing.T) {
	cases := map[int]float64{0: 0, 1: 0.5, 2: 0.25, 3: 0.75, 4: 0.125, 5: 0.625, 6: 0.375, 7: 0.875}
	for index, want := range cases {
		got, err := RadicalInverse(index, 2)
		if err != nil {
			t.Fatalf("RadicalInverse(%d, 2): %v", index, err)
		}
		close(t, got, want, 1e-15, fmt.Sprintf("the base 2 inverse of %d", index))
	}
}

func TestRadicalInverseBaseThree(t *testing.T) {
	cases := map[int]float64{1: 1.0 / 3, 2: 2.0 / 3, 3: 1.0 / 9, 4: 4.0 / 9, 9: 1.0 / 27}
	for index, want := range cases {
		got, err := RadicalInverse(index, 3)
		if err != nil {
			t.Fatalf("RadicalInverse(%d, 3): %v", index, err)
		}
		close(t, got, want, 1e-15, fmt.Sprintf("the base 3 inverse of %d", index))
	}
}

func TestRadicalInverseStaysInsideTheUnitInterval(t *testing.T) {
	for index := 0; index < 500; index++ {
		got, err := RadicalInverse(index, 5)
		if err != nil {
			t.Fatalf("RadicalInverse: %v", err)
		}
		if got < 0 || got >= 1 {
			t.Fatalf("the base 5 inverse of %d = %g, which is outside [0, 1)", index, got)
		}
	}
}

func TestRadicalInverseRejectsBadArguments(t *testing.T) {
	if _, err := RadicalInverse(3, 1); err == nil {
		t.Fatalf("a base below two must be reported")
	}
	if _, err := RadicalInverse(3, 0); err == nil {
		t.Fatalf("a base of zero must be reported")
	}
	if _, err := RadicalInverse(-1, 2); err == nil {
		t.Fatalf("a negative index must be reported")
	}
}

func TestNewSequenceCopiesTheBases(t *testing.T) {
	bases := []int{2, 3, 5}
	sequence, err := NewSequence(bases)
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	bases[0] = 99
	if got := sequence.Bases(); got[0] != 2 {
		t.Fatalf("the sequence followed the caller's slice: bases = %v", got)
	}
	if got := sequence.Dimension(); got != 3 {
		t.Fatalf("Dimension = %d, want 3", got)
	}
	returned := sequence.Bases()
	returned[1] = 99
	if sequence.Bases()[1] != 3 {
		t.Fatalf("Bases handed out its own storage")
	}
}

func TestNewSequenceRejectsBadBases(t *testing.T) {
	if _, err := NewSequence(nil); err == nil {
		t.Fatalf("a sequence with no bases must be reported")
	}
	if _, err := NewSequence([]int{2, 1}); err == nil {
		t.Fatalf("a base below two must be reported")
	}
	if _, err := NewSequence([]int{0}); err == nil {
		t.Fatalf("a base of zero must be reported")
	}
}

func TestCoprime(t *testing.T) {
	cases := []struct {
		bases []int
		want  bool
	}{
		{[]int{2, 3, 5}, true},
		{[]int{2}, true},
		{[]int{2, 4}, false},
		{[]int{6, 10}, false},
		{[]int{3, 5, 9}, false},
		{[]int{4, 9, 25}, true},
	}
	for _, item := range cases {
		sequence, err := NewSequence(item.bases)
		if err != nil {
			t.Fatalf("NewSequence(%v): %v", item.bases, err)
		}
		if got := sequence.Coprime(); got != item.want {
			t.Fatalf("Coprime of %v = %t, want %t", item.bases, got, item.want)
		}
	}
}

func TestNewHalton(t *testing.T) {
	sequence, err := NewHalton(2)
	if err != nil {
		t.Fatalf("NewHalton: %v", err)
	}
	if got := sequence.Bases(); got[0] != 2 || got[1] != 3 {
		t.Fatalf("the first two bases are %v, want [2 3]", got)
	}
	if !sequence.Coprime() {
		t.Fatalf("the first two primes are coprime")
	}
	if _, err := NewHalton(0); err == nil {
		t.Fatalf("a dimension of zero must be reported")
	}
	if _, err := NewHalton(-3); err == nil {
		t.Fatalf("a negative dimension must be reported")
	}
}

func TestPoint(t *testing.T) {
	sequence, err := NewSequence([]int{2, 3})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	origin, err := sequence.Point(0)
	if err != nil {
		t.Fatalf("Point: %v", err)
	}
	if origin[0] != 0 || origin[1] != 0 {
		t.Fatalf("point 0 = %v, want the origin", origin)
	}
	first, err := sequence.Point(1)
	if err != nil {
		t.Fatalf("Point: %v", err)
	}
	close(t, first[0], 0.5, 1e-15, "the first point in x")
	close(t, first[1], 1.0/3, 1e-15, "the first point in y")
	if _, err := sequence.Point(-1); err == nil {
		t.Fatalf("a negative index must be reported")
	}
}

func TestPointsAreIndependent(t *testing.T) {
	sequence, err := NewSequence([]int{2, 3})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	points, err := sequence.Points(1, 4)
	if err != nil {
		t.Fatalf("Points: %v", err)
	}
	if len(points) != 4 {
		t.Fatalf("points = %d, want 4", len(points))
	}
	close(t, points[0][0], 0.5, 1e-15, "the first point in x")
	close(t, points[3][0], 0.125, 1e-15, "the fourth point in x")
	points[0][0] = 99
	if points[1][0] == 99 {
		t.Fatalf("the points share their storage")
	}
	if _, err := sequence.Points(1, 0); err == nil {
		t.Fatalf("a count of zero must be reported")
	}
	if _, err := sequence.Points(-1, 3); err == nil {
		t.Fatalf("a negative start must be reported")
	}
}

func TestColumn(t *testing.T) {
	points := [][]float64{{0.5, 0.25}, {0.75, 0.5}}
	got, err := Column(points, 1)
	if err != nil {
		t.Fatalf("Column: %v", err)
	}
	if len(got) != 2 || got[0] != 0.25 || got[1] != 0.5 {
		t.Fatalf("Column = %v", got)
	}
	if _, err := Column(points, 2); err == nil {
		t.Fatalf("a coordinate past the end must be reported")
	}
	if _, err := Column(points, -1); err == nil {
		t.Fatalf("a negative coordinate must be reported")
	}
}

func TestStarDiscrepancy(t *testing.T) {
	got, err := StarDiscrepancy([]float64{0.25, 0.5, 0.75})
	if err != nil {
		t.Fatalf("StarDiscrepancy: %v", err)
	}
	close(t, got, 0.25, 1e-15, "the discrepancy of three spaced points")
	clumped, err := StarDiscrepancy([]float64{0.9, 0.91, 0.92})
	if err != nil {
		t.Fatalf("StarDiscrepancy: %v", err)
	}
	if clumped <= got {
		t.Fatalf("clumped points have discrepancy %g, which is not worse than %g", clumped, got)
	}
	if _, err := StarDiscrepancy(nil); err == nil {
		t.Fatalf("the discrepancy of no points must be reported")
	}
	values := []float64{0.75, 0.25, 0.5}
	if _, err := StarDiscrepancy(values); err != nil {
		t.Fatalf("StarDiscrepancy: %v", err)
	}
	if values[0] != 0.75 {
		t.Fatalf("StarDiscrepancy sorted the caller's slice: %v", values)
	}
}

func TestHaltonBeatsAClumpedSet(t *testing.T) {
	sequence, err := NewSequence([]int{2})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	points, err := sequence.Points(1, 512)
	if err != nil {
		t.Fatalf("Points: %v", err)
	}
	column, err := Column(points, 0)
	if err != nil {
		t.Fatalf("Column: %v", err)
	}
	got, err := StarDiscrepancy(column)
	if err != nil {
		t.Fatalf("StarDiscrepancy: %v", err)
	}
	if got > 5e-3 {
		t.Fatalf("the discrepancy of 512 base 2 points is %g, which is worse than expected", got)
	}
}

func TestIntegrateOneDimension(t *testing.T) {
	sequence, err := NewSequence([]int{2})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	got, err := Integrate(func(point []float64) float64 { return point[0] }, sequence, 512)
	if err != nil {
		t.Fatalf("Integrate: %v", err)
	}
	close(t, got, 0.5, 5e-3, "the estimate of x over the unit interval")
}

func TestIntegrateTwoDimensions(t *testing.T) {
	sequence, err := NewSequence([]int{2, 3})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	got, err := Integrate(func(point []float64) float64 { return point[0] * point[1] }, sequence, 1024)
	if err != nil {
		t.Fatalf("Integrate: %v", err)
	}
	close(t, got, 0.25, 5e-3, "the estimate of x y over the unit square")
	squares, err := Integrate(func(point []float64) float64 {
		return point[0]*point[0] + point[1]*point[1]
	}, sequence, 1024)
	if err != nil {
		t.Fatalf("Integrate: %v", err)
	}
	close(t, squares, 2.0/3, 5e-3, "the estimate of the squared coordinates")
}

func TestIntegrateRejectsBadArguments(t *testing.T) {
	sequence, err := NewSequence([]int{2})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	if _, err := Integrate(func([]float64) float64 { return 1 }, sequence, 0); err == nil {
		t.Fatalf("a count of zero must be reported")
	}
	if _, err := Integrate(func([]float64) float64 { return math.NaN() }, sequence, 4); err == nil {
		t.Fatalf("an integrand that is not a number must be reported")
	}
}

func TestDescribe(t *testing.T) {
	sequence, err := NewSequence([]int{2, 3})
	if err != nil {
		t.Fatalf("NewSequence: %v", err)
	}
	got := sequence.Describe()
	for _, fragment := range []string{"dimension 2", "[2 3]", "coprime true"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
}

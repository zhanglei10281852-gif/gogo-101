package compensate

import (
	"math"
	"testing"
)

// close fails the test unless two numbers agree to the given tolerance.
func close(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %g, want %g within %g", label, got, want, tolerance)
	}
}

func TestTwoSumRecoversTheRoundingError(t *testing.T) {
	sum, err := TwoSum(1, 1e-20)
	if sum != 1 {
		t.Fatalf("sum = %g, want 1", sum)
	}
	if err != 1e-20 {
		t.Fatalf("error = %g, want 1e-20", err)
	}
	sum, err = TwoSum(1e16, 1)
	if sum != 1e16 {
		t.Fatalf("sum = %g, want 1e16", sum)
	}
	if err != 1 {
		t.Fatalf("error = %g, want 1", err)
	}
	// The smaller argument first is the case the ordering inside has to handle.
	sum, err = TwoSum(1, 1e16)
	if sum != 1e16 || err != 1 {
		t.Fatalf("TwoSum(1, 1e16) = %g, %g, want 1e16 and 1", sum, err)
	}
	sum, err = TwoSum(3, 4)
	if sum != 7 || err != 0 {
		t.Fatalf("an exact sum has no error term, got %g and %g", sum, err)
	}
}

func TestTwoProductRecoversTheRoundingError(t *testing.T) {
	// The factors go through variables so that the comparison uses the same runtime
	// rounding the function did, rather than the compiler's exact constant product.
	left, right := 0.1, 0.2
	product, err := TwoProduct(left, right)
	if product != left*right {
		t.Fatalf("product = %g, want the rounded product %g", product, left*right)
	}
	if err == 0 {
		t.Fatalf("the product of two tenths does not fit, so the error term must not be zero")
	}
	if math.Abs(err) > 1e-17 {
		t.Fatalf("error = %g, which is far larger than one ulp of the product", err)
	}
	product, err = TwoProduct(3, 4)
	if product != 12 || err != 0 {
		t.Fatalf("an exact product has no error term, got %g and %g", product, err)
	}
}

func TestNaiveLosesTheSmallTerms(t *testing.T) {
	values := make([]float64, 0, 10001)
	values = append(values, 1e10)
	for count := 0; count < 10000; count++ {
		values = append(values, 1e-6)
	}
	exact := 1e10 + 0.01
	if got := math.Abs(Naive(values) - exact); got < 1e-6 {
		t.Fatalf("the naive sum was accurate to %g, so this list does not show the problem", got)
	}
	close(t, Kahan(values), exact, 1e-6, "Kahan of a large value and many small ones")
}

func TestKahanOnABenignList(t *testing.T) {
	values := []float64{0.1, 0.2, 0.3, 0.4}
	close(t, Kahan(values), 1, 1e-16, "Kahan of four tenths")
	if got := Kahan(nil); got != 0 {
		t.Fatalf("Kahan of nothing = %g, want 0", got)
	}
}

func TestSumOfExactValues(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}
	if got := Sum(values); got != 15 {
		t.Fatalf("Sum = %g, want 15", got)
	}
	if got := Neumaier(values); got != 15 {
		t.Fatalf("Neumaier = %g, want 15", got)
	}
	if got := Sum(nil); got != 0 {
		t.Fatalf("Sum of nothing = %g, want 0", got)
	}
}

func TestSumOfManyTenths(t *testing.T) {
	values := make([]float64, 1000)
	for index := range values {
		values[index] = 0.1
	}
	close(t, Sum(values), 100, 1e-13, "compensated sum of a thousand tenths")
}

func TestDot(t *testing.T) {
	got, err := Dot([]float64{1, 2, 3}, []float64{4, 5, 6})
	if err != nil {
		t.Fatalf("Dot: %v", err)
	}
	if got != 32 {
		t.Fatalf("Dot = %g, want 32", got)
	}
	if _, err := Dot([]float64{1, 2}, []float64{1}); err == nil {
		t.Fatalf("a length mismatch must be reported")
	}
	empty, err := Dot(nil, nil)
	if err != nil {
		t.Fatalf("Dot: %v", err)
	}
	if empty != 0 {
		t.Fatalf("the inner product of nothing = %g, want 0", empty)
	}
}

func TestDotKeepsTheSmallTerms(t *testing.T) {
	// Without compensation the tenths are lost against the large pair.
	a := []float64{1e16, 0.1, 0.1, 0.1, -1e16}
	b := []float64{1, 1, 1, 1, 1}
	got, err := Dot(a, b)
	if err != nil {
		t.Fatalf("Dot: %v", err)
	}
	close(t, got, 0.3, 1e-15, "compensated inner product")
}

func TestMean(t *testing.T) {
	got, err := Mean([]float64{2, 4, 4, 4, 5, 5, 7, 9})
	if err != nil {
		t.Fatalf("Mean: %v", err)
	}
	if got != 5 {
		t.Fatalf("Mean = %g, want 5", got)
	}
	if _, err := Mean(nil); err == nil {
		t.Fatalf("the mean of no values must be reported")
	}
}

func TestVarianceAndStdDev(t *testing.T) {
	values := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	variance, err := Variance(values)
	if err != nil {
		t.Fatalf("Variance: %v", err)
	}
	close(t, variance, 32.0/7, 1e-13, "sample variance")
	deviation, err := StdDev(values)
	if err != nil {
		t.Fatalf("StdDev: %v", err)
	}
	close(t, deviation, math.Sqrt(32.0/7), 1e-13, "sample standard deviation")
	if _, err := Variance([]float64{1}); err == nil {
		t.Fatalf("the variance of one value must be reported")
	}
	if _, err := StdDev(nil); err == nil {
		t.Fatalf("the deviation of no values must be reported")
	}
}

func TestVarianceIsStableAgainstALargeOffset(t *testing.T) {
	// Welford's recurrence has to survive an offset that swamps the spread.
	values := []float64{1e9 + 4, 1e9 + 7, 1e9 + 13, 1e9 + 16}
	variance, err := Variance(values)
	if err != nil {
		t.Fatalf("Variance: %v", err)
	}
	close(t, variance, 30, 1e-6, "variance around a large offset")
}

func TestAccumulator(t *testing.T) {
	var accumulator Accumulator
	accumulator.AddAll([]float64{1, 1e16, -1e16, 1})
	if got := accumulator.Count(); got != 4 {
		t.Fatalf("Count = %d, want 4", got)
	}
	if got := accumulator.Total(); got != 2 {
		t.Fatalf("Total = %g, want 2", got)
	}
	if accumulator.Compensation() == 0 {
		t.Fatalf("the compensation term must not be zero on a cancelling list")
	}
	accumulator.Reset()
	if accumulator.Count() != 0 || accumulator.Total() != 0 || accumulator.Compensation() != 0 {
		t.Fatalf("Reset left something behind: %d, %g, %g",
			accumulator.Count(), accumulator.Total(), accumulator.Compensation())
	}
	accumulator.Add(2.5)
	accumulator.Add(-0.5)
	if got := accumulator.Total(); got != 2 {
		t.Fatalf("Total after two adds = %g, want 2", got)
	}
}

func TestRelativeError(t *testing.T) {
	close(t, RelativeError(1.01, 1), 0.01, 1e-15, "relative error")
	close(t, RelativeError(0.5, 0), 0.5, 1e-15, "relative error against zero")
	if got := RelativeError(3, 3); got != 0 {
		t.Fatalf("RelativeError of equal values = %g, want 0", got)
	}
}

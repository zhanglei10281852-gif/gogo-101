// Package compensate adds floating point numbers without losing the small ones.
//
// A plain running sum throws away every addend that is small compared with the
// total so far, and a long sum of mixed magnitudes can end up wrong in its leading
// digits. The fix is to keep the rounding error of each addition and feed it back
// in. Kahan's version does that for the usual case; Neumaier's version also covers
// the case where the addend is the larger of the two, which is exactly the case
// Kahan drops.
package compensate

import (
	"fmt"
	"math"
)

// TwoSum returns the sum of a and b together with the error that rounding lost, so
// that a + b is exactly sum + err.
func TwoSum(a, b float64) (sum, err float64) {
	sum = a + b
	// The order matters: the larger term has to be subtracted first for the
	// recovered error to be exact.
	if math.Abs(a) >= math.Abs(b) {
		err = (a - sum) + b
		return sum, err
	}
	err = (b - sum) + a
	return sum, err
}

// TwoProduct returns the product of a and b together with the error that rounding
// lost, using a fused multiply-add so that the error is exact.
func TwoProduct(a, b float64) (prod, err float64) {
	prod = a * b
	err = math.FMA(a, b, -prod)
	return prod, err
}

// Naive adds the values in order with no compensation, which is what the
// compensated results are compared against.
func Naive(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total
}

// Kahan adds the values keeping one compensation term.
func Kahan(values []float64) float64 {
	total := 0.0
	compensation := 0.0
	for _, value := range values {
		adjusted := value - compensation
		next := total + adjusted
		compensation = (next - total) - adjusted
		total = next
	}
	return total
}

// Neumaier adds the values keeping a compensation term that also survives an
// addend larger than the running total.
func Neumaier(values []float64) float64 {
	total := 0.0
	compensation := 0.0
	for _, value := range values {
		next := total + value
		if math.Abs(total) >= math.Abs(value) {
			compensation += (total - next) + value
		} else {
			compensation += (value - next) + total
		}
		total = next
	}
	return total + compensation
}

// Sum is the compensated sum a caller should reach for by default.
func Sum(values []float64) float64 { return Neumaier(values) }

// Dot returns the compensated inner product of two vectors of the same length.
func Dot(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("cannot take the inner product of %d and %d value(s)", len(a), len(b))
	}
	total := 0.0
	compensation := 0.0
	for index := range a {
		product, productError := TwoProduct(a[index], b[index])
		next, roundError := TwoSum(total, product)
		total = next
		compensation += roundError + productError
	}
	return total + compensation, nil
}

// Mean returns the compensated arithmetic mean.
func Mean(values []float64) (float64, error) {
	if len(values) == 0 {
		return 0, fmt.Errorf("the mean of no values is undefined")
	}
	return Sum(values) / float64(len(values)), nil
}

// Variance returns the sample variance by Welford's recurrence, which needs no
// second pass and never subtracts two large nearly equal numbers.
func Variance(values []float64) (float64, error) {
	if len(values) < 2 {
		return 0, fmt.Errorf("the sample variance needs at least two values, got %d", len(values))
	}
	mean := 0.0
	moment := 0.0
	count := 0.0
	for _, value := range values {
		count++
		delta := value - mean
		mean += delta / count
		moment += delta * (value - mean)
	}
	return moment / (count - 1), nil
}

// StdDev returns the sample standard deviation.
func StdDev(values []float64) (float64, error) {
	variance, err := Variance(values)
	if err != nil {
		return 0, err
	}
	return math.Sqrt(variance), nil
}

// Accumulator is a compensated sum a caller can feed one value at a time.
type Accumulator struct {
	total        float64
	compensation float64
	count        int
}

// Add feeds one value into the accumulator.
func (a *Accumulator) Add(value float64) {
	next := a.total + value
	if math.Abs(a.total) >= math.Abs(value) {
		a.compensation += (a.total - next) + value
	} else {
		a.compensation += (value - next) + a.total
	}
	a.total = next
	a.count++
}

// AddAll feeds a whole slice into the accumulator.
func (a *Accumulator) AddAll(values []float64) {
	for _, value := range values {
		a.Add(value)
	}
}

// Total returns the compensated sum so far.
func (a *Accumulator) Total() float64 { return a.total + a.compensation }

// Count returns how many values were added.
func (a *Accumulator) Count() int { return a.count }

// Compensation returns the error term the accumulator is holding, which is the
// number that tells a reader whether compensation mattered at all.
func (a *Accumulator) Compensation() float64 { return a.compensation }

// Reset empties the accumulator.
func (a *Accumulator) Reset() {
	a.total = 0
	a.compensation = 0
	a.count = 0
}

// RelativeError returns the relative error of an approximation against a reference,
// or the absolute error when the reference is zero.
func RelativeError(approximate, reference float64) float64 {
	if reference == 0 {
		return math.Abs(approximate)
	}
	return math.Abs(approximate-reference) / math.Abs(reference)
}

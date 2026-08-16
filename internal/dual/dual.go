// Package dual implements forward mode automatic differentiation.
//
// A dual number carries a value and the derivative of that value with respect to
// one input. Every operation applies the chain rule to both halves at once, so a
// function written once in terms of these numbers yields its derivative exactly:
// no step size, no cancellation, no second evaluation. The cost is that one pass
// gives the derivative along one direction, which is why a gradient seeds one
// coordinate at a time.
package dual

import (
	"fmt"
	"math"
)

// Number is a value paired with its derivative.
type Number struct {
	Value float64
	Deriv float64
}

// Constant returns a number that does not vary with the input.
func Constant(value float64) Number { return Number{Value: value} }

// Variable returns the input itself, whose derivative with respect to itself is 1.
func Variable(value float64) Number { return Number{Value: value, Deriv: 1} }

// IsFinite reports whether both halves are finite, which is how a caller notices
// that a chain ran into a pole rather than silently reporting a NaN.
func (a Number) IsFinite() bool {
	return !math.IsNaN(a.Value) && !math.IsInf(a.Value, 0) &&
		!math.IsNaN(a.Deriv) && !math.IsInf(a.Deriv, 0)
}

// Add returns a + b.
func (a Number) Add(b Number) Number {
	return Number{Value: a.Value + b.Value, Deriv: a.Deriv + b.Deriv}
}

// Sub returns a - b.
func (a Number) Sub(b Number) Number {
	return Number{Value: a.Value - b.Value, Deriv: a.Deriv - b.Deriv}
}

// Mul returns a * b by the product rule.
func (a Number) Mul(b Number) Number {
	return Number{
		Value: a.Value * b.Value,
		Deriv: a.Deriv*b.Value + a.Value*b.Deriv,
	}
}

// Div returns a / b by the quotient rule.
func (a Number) Div(b Number) Number {
	return Number{
		Value: a.Value / b.Value,
		Deriv: (a.Deriv*b.Value - a.Value*b.Deriv) / (b.Value * b.Value),
	}
}

// Neg returns -a.
func (a Number) Neg() Number {
	return Number{Value: -a.Value, Deriv: -a.Deriv}
}

// Scale returns a multiplied by a plain number.
func (a Number) Scale(factor float64) Number {
	return Number{Value: a.Value * factor, Deriv: a.Deriv * factor}
}

// Shift returns a plus a plain number, which leaves the derivative alone.
func (a Number) Shift(offset float64) Number {
	return Number{Value: a.Value + offset, Deriv: a.Deriv}
}

// PowInt raises a to an integer power.
func (a Number) PowInt(n int) Number {
	switch {
	case n == 0:
		return Constant(1)
	case n > 0:
		return Number{
			Value: math.Pow(a.Value, float64(n)),
			Deriv: float64(n) * math.Pow(a.Value, float64(n-1)) * a.Deriv,
		}
	default:
		return Constant(1).Div(a.PowInt(-n))
	}
}

// Sin returns sin(a).
func (a Number) Sin() Number {
	return Number{Value: math.Sin(a.Value), Deriv: math.Cos(a.Value) * a.Deriv}
}

// Cos returns cos(a).
func (a Number) Cos() Number {
	return Number{Value: math.Cos(a.Value), Deriv: -math.Sin(a.Value) * a.Deriv}
}

// Exp returns e to the a.
func (a Number) Exp() Number {
	value := math.Exp(a.Value)
	return Number{Value: value, Deriv: value * a.Deriv}
}

// Log returns the natural logarithm of a.
func (a Number) Log() Number {
	return Number{Value: math.Log(a.Value), Deriv: a.Deriv / a.Value}
}

// Sqrt returns the square root of a.
func (a Number) Sqrt() Number {
	value := math.Sqrt(a.Value)
	return Number{Value: value, Deriv: a.Deriv / (2 * value)}
}

// Tanh returns the hyperbolic tangent of a.
func (a Number) Tanh() Number {
	value := math.Tanh(a.Value)
	return Number{Value: value, Deriv: (1 - value*value) * a.Deriv}
}

// String renders the number as a value and a slope.
func (a Number) String() string {
	return fmt.Sprintf("%g (slope %g)", a.Value, a.Deriv)
}

// Derivative evaluates the derivative of a one argument function at x.
func Derivative(f func(Number) Number, x float64) float64 {
	return f(Variable(x)).Deriv
}

// Value evaluates a one argument function at x without its derivative.
func Value(f func(Number) Number, x float64) float64 {
	return f(Constant(x)).Value
}

// Gradient evaluates the gradient of a function of several arguments, seeding one
// coordinate per pass. The input slice is never modified.
func Gradient(f func([]Number) Number, at []float64) []float64 {
	out := make([]float64, len(at))
	point := make([]Number, len(at))
	for seed := range at {
		for index, value := range at {
			if index == seed {
				point[index] = Variable(value)
				continue
			}
			point[index] = Constant(value)
		}
		out[seed] = f(point).Deriv
	}
	return out
}

// DirectionalDerivative evaluates the derivative along a direction in one pass, by
// seeding every coordinate with its component of the direction.
func DirectionalDerivative(f func([]Number) Number, at, direction []float64) (float64, error) {
	if len(at) != len(direction) {
		return 0, fmt.Errorf("the point has %d coordinate(s) and the direction has %d", len(at), len(direction))
	}
	point := make([]Number, len(at))
	for index, value := range at {
		point[index] = Number{Value: value, Deriv: direction[index]}
	}
	return f(point).Deriv, nil
}

// NewtonStep returns one Newton step for f from x, together with the value and the
// slope it used, which is what makes a stalled iteration explainable.
func NewtonStep(f func(Number) Number, x float64) (next, value, slope float64, err error) {
	result := f(Variable(x))
	if result.Deriv == 0 {
		return 0, result.Value, 0, fmt.Errorf("the slope at %g is zero", x)
	}
	return x - result.Value/result.Deriv, result.Value, result.Deriv, nil
}

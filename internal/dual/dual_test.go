package dual

import (
	"math"
	"reflect"
	"testing"
)

// close fails the test unless two numbers agree to the given tolerance.
func close(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %g, want %g within %g", label, got, want, tolerance)
	}
}

func TestConstantAndVariable(t *testing.T) {
	if got := Constant(3); got.Value != 3 || got.Deriv != 0 {
		t.Fatalf("Constant = %s, want a slope of 0", got)
	}
	if got := Variable(3); got.Value != 3 || got.Deriv != 1 {
		t.Fatalf("Variable = %s, want a slope of 1", got)
	}
}

func TestArithmetic(t *testing.T) {
	a := Number{Value: 2, Deriv: 3}
	b := Number{Value: 5, Deriv: -1}
	if got := a.Add(b); got.Value != 7 || got.Deriv != 2 {
		t.Fatalf("Add = %s, want 7 with slope 2", got)
	}
	if got := a.Sub(b); got.Value != -3 || got.Deriv != 4 {
		t.Fatalf("Sub = %s, want -3 with slope 4", got)
	}
	// The product rule: 3*5 + 2*(-1).
	if got := a.Mul(b); got.Value != 10 || got.Deriv != 13 {
		t.Fatalf("Mul = %s, want 10 with slope 13", got)
	}
	// The quotient rule: (3*5 - 2*(-1))/25.
	quotient := a.Div(b)
	close(t, quotient.Value, 0.4, 1e-15, "Div value")
	close(t, quotient.Deriv, 17.0/25, 1e-15, "Div slope")
	if got := a.Neg(); got.Value != -2 || got.Deriv != -3 {
		t.Fatalf("Neg = %s", got)
	}
	if got := a.Scale(4); got.Value != 8 || got.Deriv != 12 {
		t.Fatalf("Scale = %s", got)
	}
	if got := a.Shift(4); got.Value != 6 || got.Deriv != 3 {
		t.Fatalf("Shift must leave the slope alone, got %s", got)
	}
}

func TestPowInt(t *testing.T) {
	x := Variable(2)
	if got := x.PowInt(0); got.Value != 1 || got.Deriv != 0 {
		t.Fatalf("PowInt(0) = %s, want 1 with slope 0", got)
	}
	if got := x.PowInt(3); got.Value != 8 || got.Deriv != 12 {
		t.Fatalf("PowInt(3) = %s, want 8 with slope 12", got)
	}
	inverse := x.PowInt(-2)
	close(t, inverse.Value, 0.25, 1e-15, "PowInt(-2) value")
	close(t, inverse.Deriv, -2*math.Pow(2, -3), 1e-15, "PowInt(-2) slope")
}

func TestElementaryFunctions(t *testing.T) {
	at := 0.7
	cases := []struct {
		label string
		got   Number
		value float64
		slope float64
	}{
		{"sin", Variable(at).Sin(), math.Sin(at), math.Cos(at)},
		{"cos", Variable(at).Cos(), math.Cos(at), -math.Sin(at)},
		{"exp", Variable(at).Exp(), math.Exp(at), math.Exp(at)},
		{"log", Variable(at).Log(), math.Log(at), 1 / at},
		{"sqrt", Variable(at).Sqrt(), math.Sqrt(at), 1 / (2 * math.Sqrt(at))},
		{"tanh", Variable(at).Tanh(), math.Tanh(at), 1 - math.Tanh(at)*math.Tanh(at)},
	}
	for _, item := range cases {
		close(t, item.got.Value, item.value, 1e-15, item.label+" value")
		close(t, item.got.Deriv, item.slope, 1e-15, item.label+" slope")
	}
}

func TestChainRuleThroughAComposite(t *testing.T) {
	// d/dx sin(x) e^x = e^x (sin x + cos x).
	at := 0.7
	slope := Derivative(func(x Number) Number { return x.Sin().Mul(x.Exp()) }, at)
	close(t, slope, math.Exp(at)*(math.Sin(at)+math.Cos(at)), 1e-14, "derivative of sin x e^x")
	value := Value(func(x Number) Number { return x.Sin().Mul(x.Exp()) }, at)
	close(t, value, math.Sin(at)*math.Exp(at), 1e-15, "value of sin x e^x")
}

func TestDerivativeMatchesACentralDifference(t *testing.T) {
	f := func(x Number) Number { return x.PowInt(3).Sub(x.Scale(2)).Add(Constant(1)) }
	at := 1.3
	exact := Derivative(f, at)
	step := 1e-6
	difference := (Value(f, at+step) - Value(f, at-step)) / (2 * step)
	close(t, exact, 3*at*at-2, 1e-13, "exact derivative")
	close(t, difference, exact, 1e-8, "central difference")
}

func TestIsFinite(t *testing.T) {
	if !Variable(2).Sqrt().IsFinite() {
		t.Fatalf("the square root of 2 is finite")
	}
	if Variable(0).Log().IsFinite() {
		t.Fatalf("the logarithm of zero is not finite")
	}
	if Constant(1).Div(Constant(0)).IsFinite() {
		t.Fatalf("a division by zero is not finite")
	}
}

func TestGradient(t *testing.T) {
	// f(a, b) = a^2 b + sin b.
	f := func(point []Number) Number {
		return point[0].PowInt(2).Mul(point[1]).Add(point[1].Sin())
	}
	at := []float64{3, 0.5}
	got := Gradient(f, at)
	want := []float64{2 * 3 * 0.5, 9 + math.Cos(0.5)}
	if len(got) != 2 {
		t.Fatalf("Gradient = %v, want two components", got)
	}
	close(t, got[0], want[0], 1e-14, "gradient component 0")
	close(t, got[1], want[1], 1e-14, "gradient component 1")
	if !reflect.DeepEqual(at, []float64{3, 0.5}) {
		t.Fatalf("Gradient modified its input: %v", at)
	}
}

func TestDirectionalDerivative(t *testing.T) {
	f := func(point []Number) Number {
		return point[0].PowInt(2).Mul(point[1]).Add(point[1].Sin())
	}
	at := []float64{3, 0.5}
	direction := []float64{1, 2}
	got, err := DirectionalDerivative(f, at, direction)
	if err != nil {
		t.Fatalf("DirectionalDerivative: %v", err)
	}
	gradient := Gradient(f, at)
	close(t, got, gradient[0]*1+gradient[1]*2, 1e-13, "directional derivative")
	if _, err := DirectionalDerivative(f, at, []float64{1}); err == nil {
		t.Fatalf("a direction of the wrong length must be reported")
	}
}

func TestNewtonStep(t *testing.T) {
	f := func(x Number) Number { return x.PowInt(2).Sub(Constant(2)) }
	next, value, slope, err := NewtonStep(f, 1)
	if err != nil {
		t.Fatalf("NewtonStep: %v", err)
	}
	close(t, value, -1, 1e-15, "value at 1")
	close(t, slope, 2, 1e-15, "slope at 1")
	close(t, next, 1.5, 1e-15, "next point")
	for round := 0; round < 5; round++ {
		next, _, _, err = NewtonStep(f, next)
		if err != nil {
			t.Fatalf("NewtonStep: %v", err)
		}
	}
	close(t, next, math.Sqrt2, 1e-15, "converged point")
	if _, _, _, err := NewtonStep(f, 0); err == nil {
		t.Fatalf("a zero slope must be reported")
	}
}

func TestString(t *testing.T) {
	if got, want := (Number{Value: 1.5, Deriv: -2}).String(), "1.5 (slope -2)"; got != want {
		t.Fatalf("String = %q, want %q", got, want)
	}
}

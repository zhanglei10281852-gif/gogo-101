package sturm

import (
	"reflect"
	"testing"
)

// TestDerivativeLeavesThePolynomialAlone takes a derivative and then keeps using the
// polynomial it came from, which is what every caller of a Sturm chain does.
func TestDerivativeLeavesThePolynomialAlone(t *testing.T) {
	p := New(1, -3, 0, 2)
	before := p.Eval(2)
	if before != 11 {
		t.Fatalf("the value at 2 before differentiating = %g, want 11", before)
	}
	derivative := p.Derivative()
	if !reflect.DeepEqual([]float64(derivative), []float64{-3, 0, 6}) {
		t.Fatalf("Derivative = %v, want [-3 0 6]", derivative)
	}
	if !reflect.DeepEqual([]float64(p), []float64{1, -3, 0, 2}) {
		t.Fatalf("the polynomial changed to %v, want [1 -3 0 2]", []float64(p))
	}
	if after := p.Eval(2); after != before {
		t.Fatalf("the value at 2 after differentiating = %g, want %g", after, before)
	}
}

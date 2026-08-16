package enclose

import (
	"math"
	"strings"
	"testing"

	"Certus/internal/interval"
	"Certus/internal/sturm"
)

// close fails the test unless two numbers agree to the given tolerance.
func close(t *testing.T, got, want, tolerance float64, label string) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %g, want %g within %g", label, got, want, tolerance)
	}
}

// cubic is x^3 - 2x, whose real roots are minus root two, zero and root two.
func cubic() sturm.Poly { return sturm.New(0, -2, 0, 1) }

func TestRefineProvesASimpleRoot(t *testing.T) {
	result, err := Refine(cubic(), interval.MustNew(1.41, 1.42), 60, DefaultTolerance)
	if err != nil {
		t.Fatalf("Refine: %v", err)
	}
	if !result.Verified {
		t.Fatalf("a bracket where the slope keeps its sign must be verified, got %s", result.Describe())
	}
	if result.Empty {
		t.Fatalf("the bracket holds a root, so it is not empty")
	}
	if !result.Enclosure.Contains(math.Sqrt2) {
		t.Fatalf("the enclosure %s does not contain root two", result.Enclosure)
	}
	if result.Enclosure.Width() > 1e-12 {
		t.Fatalf("the enclosure is %g wide, want no more than 1e-12", result.Enclosure.Width())
	}
	if !result.Residual.ContainsZero() {
		t.Fatalf("the residual %s over the enclosure must contain zero", result.Residual)
	}
	if result.Iterations < 1 {
		t.Fatalf("Iterations = %d, want at least 1", result.Iterations)
	}
	if result.Bracket != interval.MustNew(1.41, 1.42) {
		t.Fatalf("the bracket was not carried through: %s", result.Bracket)
	}
}

func TestRefineProvesThatABracketHoldsNoRoot(t *testing.T) {
	// Over [2, 3] the slope of the cubic stays positive and the value never reaches
	// zero, so the Newton step walks out of the bracket.
	result, err := Refine(cubic(), interval.MustNew(2, 3), 60, DefaultTolerance)
	if err != nil {
		t.Fatalf("Refine: %v", err)
	}
	if !result.Empty {
		t.Fatalf("[2, 3] holds no root of the cubic, got %s", result.Describe())
	}
	if result.Verified {
		t.Fatalf("an empty bracket cannot also hold exactly one root")
	}
}

func TestRefineOnAPointBracket(t *testing.T) {
	result, err := Refine(cubic(), interval.Point(math.Sqrt2), 10, DefaultTolerance)
	if err != nil {
		t.Fatalf("Refine: %v", err)
	}
	if result.Enclosure.Width() != 0 {
		t.Fatalf("a point bracket stays a point, got %s", result.Enclosure)
	}
	// The residual is the value at the nearest representable number to root two,
	// which is close to zero but has no reason to be zero.
	close(t, result.Residual.Mid(), 0, 1e-14, "the residual at root two")
}

func TestRefineRejectsBadArguments(t *testing.T) {
	if _, err := Refine(cubic(), interval.MustNew(1, 2), 0, DefaultTolerance); err == nil {
		t.Fatalf("an iteration count of zero must be reported")
	}
	if _, err := Refine(cubic(), interval.MustNew(1, 2), 10, 0); err == nil {
		t.Fatalf("a tolerance of zero must be reported")
	}
	if _, err := Refine(cubic(), interval.Interval{Lo: 2, Hi: 1}, 10, DefaultTolerance); err == nil {
		t.Fatalf("a reversed bracket must be reported")
	}
}

func TestEncloses(t *testing.T) {
	if !Encloses(cubic(), interval.MustNew(1.41, 1.42)) {
		t.Fatalf("the range of the cubic over a bracket around root two contains zero")
	}
	if Encloses(sturm.New(1, 0, 1), interval.MustNew(1, 2)) {
		t.Fatalf("x^2+1 is never zero on [1, 2]")
	}
}

func TestBisect(t *testing.T) {
	got, err := Bisect(cubic(), interval.MustNew(1, 2), 60)
	if err != nil {
		t.Fatalf("Bisect: %v", err)
	}
	if !got.Contains(math.Sqrt2) {
		t.Fatalf("the bisected bracket %s does not contain root two", got)
	}
	if got.Width() > 1e-12 {
		t.Fatalf("the bracket is %g wide after 60 halvings", got.Width())
	}
}

func TestBisectOnARootAtAnEnd(t *testing.T) {
	got, err := Bisect(cubic(), interval.MustNew(0, 1), 20)
	if err != nil {
		t.Fatalf("Bisect: %v", err)
	}
	if !got.IsPoint() || got.Lo != 0 {
		t.Fatalf("a root sitting on the lower end is returned as a point, got %s", got)
	}
}

func TestBisectNeedsASignChange(t *testing.T) {
	if _, err := Bisect(cubic(), interval.MustNew(2, 3), 20); err == nil {
		t.Fatalf("a bracket without a sign change must be reported")
	}
	if _, err := Bisect(cubic(), interval.MustNew(1, 2), 0); err == nil {
		t.Fatalf("an iteration count of zero must be reported")
	}
}

func TestPolish(t *testing.T) {
	got, err := Polish(cubic(), 1.5, 20)
	if err != nil {
		t.Fatalf("Polish: %v", err)
	}
	close(t, got, math.Sqrt2, 1e-14, "the polished root")
	if _, err := Polish(cubic(), 1.5, 0); err == nil {
		t.Fatalf("an iteration count of zero must be reported")
	}
}

func TestPolishReportsAStall(t *testing.T) {
	// The slope of x^2 is zero at the origin, so Newton cannot move.
	if _, err := Polish(sturm.New(0, 0, 1), 0, 5); err == nil {
		t.Fatalf("a zero slope must be reported")
	}
}

func TestOverestimation(t *testing.T) {
	enclosure, sampled, err := Overestimation(cubic(), interval.MustNew(-1, 1), 201)
	if err != nil {
		t.Fatalf("Overestimation: %v", err)
	}
	if !enclosure.ContainsInterval(sampled) {
		t.Fatalf("the enclosure %s does not cover the sampled range %s", enclosure, sampled)
	}
	if enclosure.Width() < sampled.Width() {
		t.Fatalf("the enclosure is narrower than the values it must cover")
	}
	if _, _, err := Overestimation(cubic(), interval.MustNew(-1, 1), 1); err == nil {
		t.Fatalf("a sample count of one must be reported")
	}
}

func TestDescribe(t *testing.T) {
	bracket := interval.MustNew(1, 2)
	cases := []struct {
		result   *Result
		fragment string
	}{
		{&Result{Bracket: bracket, Enclosure: bracket, Empty: true, Iterations: 3}, "holds no root"},
		{&Result{Bracket: bracket, Enclosure: interval.Point(1.5), Verified: true, Iterations: 4}, "exactly one root"},
		{&Result{Bracket: bracket, Enclosure: bracket, Iterations: 5}, "without a proof"},
	}
	for _, item := range cases {
		if got := item.result.Describe(); !strings.Contains(got, item.fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, item.fragment)
		}
	}
}

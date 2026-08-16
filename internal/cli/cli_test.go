package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run executes one invocation and returns the exit code with both streams.
func run(args []string, stdin string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := Run(args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// wants fails the test unless the text holds every fragment.
func wants(t *testing.T, text string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(text, fragment) {
			t.Fatalf("output is missing %q:\n%s", fragment, text)
		}
	}
}

func TestRunWithoutArgumentsPrintsUsage(t *testing.T) {
	code, stdout, stderr := run(nil, "")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want nothing", stdout)
	}
	wants(t, stderr, "usage: certus <command>")
}

func TestRunHelp(t *testing.T) {
	for _, argument := range []string{"help", "--help", "-h"} {
		code, stdout, _ := run([]string{argument}, "")
		if code != ExitOK {
			t.Fatalf("%s: code = %d, want %d", argument, code, ExitOK)
		}
		wants(t, stdout,
			"usage: certus <command>",
			"study tool only",
			"exit codes: 0 produced an answer, 1 could not run, 2 ran and found nothing",
			"enclose", "grad", "sum", "cheb", "roots", "quasi", "report",
			"functions: damped, exp, gauss, logistic, runge, sin",
			"integrands: pairwise, product, quadratic, sum")
	}
}

func TestRunVersion(t *testing.T) {
	for _, argument := range []string{"version", "--version", "-v"} {
		code, stdout, _ := run([]string{argument}, "")
		if code != ExitOK {
			t.Fatalf("%s: code = %d, want %d", argument, code, ExitOK)
		}
		wants(t, stdout, Version)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	code, _, stderr := run([]string{"encolse"}, "")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, `unknown command "encolse"`, "usage: certus <command>")
}

func TestSubcommandHelpFlag(t *testing.T) {
	code, stdout, _ := run([]string{"roots", "-h"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, want %d", code, ExitOK)
	}
	wants(t, stdout, "roots - isolate the real roots of a polynomial", "-verify", "-depth")
}

func TestSubcommandRejectsAnUnknownFlag(t *testing.T) {
	code, _, stderr := run([]string{"roots", "-nope"}, "")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "flag provided but not defined")
}

func TestEnclose(t *testing.T) {
	code, stdout, stderr := run([]string{"enclose", "-p", "0,-2,0,1", "-x", "1:2"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "polynomial", "enclosure", "sampled range", "overestimation factor", "contains zero")
}

func TestEncloseProvesThatAnIntervalHoldsNoRoot(t *testing.T) {
	code, stdout, stderr := run([]string{"enclose", "-p", "1,0,1", "-x", "1:2"}, "")
	if code != ExitEmpty {
		t.Fatalf("code = %d, want %d, stderr = %q", code, ExitEmpty, stderr)
	}
	wants(t, stdout, "holds no root")
}

func TestEncloseRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"enclose", "-p", "a,b"},
		{"enclose", "-p", "0,1", "-x", "2:1"},
		{"enclose", "-p", "0,1", "-x", "nonsense"},
		{"enclose", "-p", "0,1", "-samples", "1"},
	} {
		code, _, stderr := run(args, "")
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestGradOnACatalogueFunction(t *testing.T) {
	code, stdout, stderr := run([]string{"grad", "-f", "logistic", "-x", "0.5"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "logistic", "value", "derivative", "0.235004", "central difference", "finite")
}

func TestGradOnAPolynomial(t *testing.T) {
	code, stdout, stderr := run([]string{"grad", "-p", "1,-3,0,2", "-x", "2"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	// The value is 11 and the slope is 21.
	wants(t, stdout, "11", "21")
}

func TestGradNeedsExactlyOneSubject(t *testing.T) {
	for _, args := range [][]string{
		{"grad"},
		{"grad", "-f", "sin", "-p", "0,1"},
		{"grad", "-f", "nope"},
	} {
		code, _, stderr := run(args, "")
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestSum(t *testing.T) {
	code, stdout, stderr := run([]string{"sum"}, "1 2 3 4\n5\n")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "count", "5", "naive", "kahan", "neumaier", "accumulator", "mean", "3")
}

func TestSumAcceptsTrailingCommas(t *testing.T) {
	code, stdout, stderr := run([]string{"sum"}, "1, 2, 3,\n")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "count", "3")
}

func TestSumWithoutInput(t *testing.T) {
	code, stdout, _ := run([]string{"sum"}, "   \n")
	if code != ExitEmpty {
		t.Fatalf("code = %d, want %d", code, ExitEmpty)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want nothing", stdout)
	}
}

func TestSumReadsANamedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "values.txt")
	if err := os.WriteFile(path, []byte("1\n2\n3\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	code, stdout, stderr := run([]string{"sum", path}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "count", "3", "neumaier", "6")
	code, stdout, stderr = run([]string{"sum", "-"}, "4 5\n")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "9")
}

func TestSumRejectsBadFileArguments(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.txt")
	code, _, stderr := run([]string{"sum", missing}, "")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "open")
	code, _, stderr = run([]string{"sum", "a.txt", "b.txt"}, "")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "at most one input file")
}

func TestSumRejectsANonNumber(t *testing.T) {
	code, _, stderr := run([]string{"sum"}, "1 2 three\n")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "three")
}

func TestCheb(t *testing.T) {
	code, stdout, stderr := run([]string{"cheb", "-f", "sin", "-lo", "0", "-hi", "3.141592653589793",
		"-degree", "20"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "sin = sin x", "max error", "truncated degree",
		"derivative max error", "integral of derivative gap", "coefficients:")
}

func TestChebRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"cheb", "-f", "nope"},
		{"cheb", "-f", "sin", "-lo", "1", "-hi", "0"},
		{"cheb", "-f", "sin", "-degree", "-1"},
		{"cheb", "-f", "sin", "-samples", "1"},
	} {
		code, _, stderr := run(args, "")
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestRoots(t *testing.T) {
	code, stdout, stderr := run([]string{"roots", "-p", "0,-2,0,1"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "polynomial: 1x^3 + -2x", "range: (-3, 3]", "distinct roots found: 3",
		"bracket", "roots", "depth", "width")
}

func TestRootsVerifiesSimpleRoots(t *testing.T) {
	code, stdout, stderr := run([]string{"roots", "-p", "0,-2,0,1", "-verify"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "verified", "enclosure", "residual", "yes")
	if strings.Count(stdout, "yes") < 2 {
		t.Fatalf("two of the three roots of the cubic are provable, got:\n%s", stdout)
	}
}

func TestRootsOnAPolynomialWithoutRealRoots(t *testing.T) {
	code, stdout, stderr := run([]string{"roots", "-p", "1,0,1", "-lo", "-5", "-hi", "5"}, "")
	if code != ExitEmpty {
		t.Fatalf("code = %d, want %d, stderr = %q", code, ExitEmpty, stderr)
	}
	wants(t, stdout, "distinct roots found: 0", "no root of")
}

func TestRootsRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"roots", "-p", "nonsense"},
		{"roots", "-p", "5"},
		{"roots", "-p", "0,1", "-lo", "2", "-hi", "1"},
		{"roots", "-p", "0,1", "-lo", "-1", "-hi", "1", "-depth", "0"},
		{"roots", "-p", "0,1", "-lo", "-1", "-hi", "1", "-width", "0"},
	} {
		code, _, stderr := run(args, "")
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestQuasi(t *testing.T) {
	code, stdout, stderr := run([]string{"quasi", "-dim", "2", "-count", "512",
		"-integrand", "product", "-points", "3"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "halton dimension 2", "bases [2 3]", "pairwise coprime true",
		"product", "index", "x1", "x2", "estimate", "exact", "absolute error",
		"star discrepancy x1", "star discrepancy x2")
}

func TestQuasiOneDimension(t *testing.T) {
	code, stdout, stderr := run([]string{"quasi", "-dim", "1", "-count", "256", "-integrand", "sum"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "bases", "2", "estimate", "0.5")
}

func TestQuasiRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"quasi", "-integrand", "nope"},
		{"quasi", "-dim", "0"},
		{"quasi", "-count", "0"},
	} {
		code, _, stderr := run(args, "")
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestReportCoversEveryPackage(t *testing.T) {
	code, stdout, stderr := run([]string{"report"}, "")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "interval", "dual", "compensate", "cheb", "sturm", "enclose", "lowdisc",
		"package", "check", "value")
}

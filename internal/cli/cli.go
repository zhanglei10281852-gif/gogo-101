// Package cli is the Certus command surface.
//
// Exit codes are part of the contract: 0 means the command ran and produced its
// answer, 1 means it could not run, and 2 means it ran and its answer was that there
// is nothing there. The last one matters in this subject more than most: proving that
// an interval holds no root is a result, not a failure, and a script has to be able
// to tell it apart from a crash.
package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"Certus/internal/cheb"
	"Certus/internal/compensate"
	"Certus/internal/dual"
	"Certus/internal/enclose"
	"Certus/internal/interval"
	"Certus/internal/lowdisc"
	"Certus/internal/report"
	"Certus/internal/sturm"
)

// Version identifies the build.
const Version = "certus 1.0.0"

// Exit codes.
const (
	ExitOK    = 0
	ExitError = 1
	ExitEmpty = 2
)

// command is one subcommand.
type command struct {
	name    string
	summary string
	run     func(args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)
}

// commands returns the subcommand table.
func commands() map[string]command {
	out := map[string]command{}
	for _, item := range []command{
		{"enclose", "bound a polynomial over an interval", runEnclose},
		{"grad", "differentiate a function by forward mode arithmetic", runGrad},
		{"sum", "add a list of numbers without losing the small ones", runSum},
		{"cheb", "fit a Chebyshev series and check it", runCheb},
		{"roots", "isolate the real roots of a polynomial", runRoots},
		{"quasi", "generate low discrepancy points and integrate with them", runQuasi},
		{"report", "run one check per package and print the numbers", runReport},
	} {
		out[item.name] = item
	}
	return out
}

// Run dispatches one invocation.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return ExitError
	}
	switch args[0] {
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, Version)
		fmt.Fprintln(stdout, "study tool only: a teaching implementation of rigorous numerics")
		return ExitOK
	case "help", "--help", "-h":
		usage(stdout)
		return ExitOK
	}
	chosen, known := commands()[args[0]]
	if !known {
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		usage(stderr)
		return ExitError
	}
	code, err := chosen.run(args[1:], stdin, stdout, stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	return code
}

// newFlags returns a flag set that reports its failures to stderr instead of
// exiting the process.
func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	set := flag.NewFlagSet(name, flag.ContinueOnError)
	set.SetOutput(stderr)
	return set
}

// parse reads the flags of one subcommand. A request for help is a successful run
// rather than a failure, and a bad flag reports itself once instead of once per
// layer, which is why neither case is left to the flag package's own exit.
func parse(set *flag.FlagSet, args []string, stdout, stderr io.Writer) (int, bool) {
	set.SetOutput(io.Discard)
	err := set.Parse(args)
	switch {
	case err == nil:
		return ExitOK, true
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(stdout, "%s - %s\n\n", set.Name(), commands()[set.Name()].summary)
		set.SetOutput(stdout)
		set.PrintDefaults()
		return ExitOK, false
	default:
		fmt.Fprintln(stderr, err)
		set.SetOutput(stderr)
		set.PrintDefaults()
		return ExitError, false
	}
}

// usage prints the command surface.
func usage(writer io.Writer) {
	fmt.Fprintln(writer, Version)
	fmt.Fprintln(writer, "study tool only: a teaching implementation of rigorous numerics")
	fmt.Fprintln(writer, "")
	fmt.Fprintln(writer, "usage: certus <command> [flags]")
	fmt.Fprintln(writer, "")
	table := report.Table{Gap: 2}
	names := make([]string, 0, len(commands()))
	for name := range commands() {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		table.AddRow("  "+name, commands()[name].summary)
	}
	fmt.Fprint(writer, table.Render())
	fmt.Fprintln(writer, "")
	fmt.Fprintln(writer, "exit codes: 0 produced an answer, 1 could not run, 2 ran and found nothing")
	fmt.Fprintln(writer, "functions: "+strings.Join(functionNames(), ", "))
	fmt.Fprintln(writer, "integrands: "+strings.Join(integrandNames(), ", "))
}

// function is a named scalar function, written once in dual arithmetic so that its
// value and its derivative come from the same source.
type function struct {
	summary string
	dual    func(dual.Number) dual.Number
}

// at returns the value at x.
func (f function) at(x float64) float64 { return f.dual(dual.Constant(x)).Value }

// slope returns the derivative at x.
func (f function) slope(x float64) float64 { return f.dual(dual.Variable(x)).Deriv }

// functions returns the named function catalogue.
func functions() map[string]function {
	return map[string]function{
		"sin": {"sin x", func(x dual.Number) dual.Number { return x.Sin() }},
		"exp": {"e to the x", func(x dual.Number) dual.Number { return x.Exp() }},
		"logistic": {"1/(1+e^-x)", func(x dual.Number) dual.Number {
			return dual.Constant(1).Div(dual.Constant(1).Add(x.Neg().Exp()))
		}},
		"gauss": {"e^(-x^2)", func(x dual.Number) dual.Number {
			return x.PowInt(2).Neg().Exp()
		}},
		"runge": {"1/(1+25x^2)", func(x dual.Number) dual.Number {
			return dual.Constant(1).Div(x.PowInt(2).Scale(25).Shift(1))
		}},
		"damped": {"e^-x sin 3x", func(x dual.Number) dual.Number {
			return x.Neg().Exp().Mul(x.Scale(3).Sin())
		}},
	}
}

// functionNames returns the catalogue names in order.
func functionNames() []string {
	out := make([]string, 0, len(functions()))
	for name := range functions() {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// integrand is a named function on the unit cube with a known integral.
type integrand struct {
	summary string
	f       func([]float64) float64
	exact   func(dimension int) float64
}

// integrands returns the integrand catalogue.
func integrands() map[string]integrand {
	return map[string]integrand{
		"product": {"the product of the coordinates",
			func(point []float64) float64 {
				total := 1.0
				for _, value := range point {
					total *= value
				}
				return total
			},
			func(dimension int) float64 { return math.Pow(0.5, float64(dimension)) }},
		"sum": {"the sum of the coordinates",
			func(point []float64) float64 {
				total := 0.0
				for _, value := range point {
					total += value
				}
				return total
			},
			func(dimension int) float64 { return float64(dimension) / 2 }},
		"quadratic": {"the sum of the squared coordinates",
			func(point []float64) float64 {
				total := 0.0
				for _, value := range point {
					total += value * value
				}
				return total
			},
			func(dimension int) float64 { return float64(dimension) / 3 }},
		"pairwise": {"the first coordinate times the last",
			func(point []float64) float64 {
				if len(point) < 2 {
					return point[0] * point[0]
				}
				return point[0] * point[len(point)-1]
			},
			func(dimension int) float64 {
				if dimension < 2 {
					return 1.0 / 3
				}
				return 0.25
			}},
	}
}

// integrandNames returns the integrand names in order.
func integrandNames() []string {
	out := make([]string, 0, len(integrands()))
	for name := range integrands() {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// runEnclose bounds a polynomial over an interval.
func runEnclose(args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("enclose", stderr)
	coefficients := set.String("p", "0,0,1", "polynomial coefficients, lowest power first")
	at := set.String("x", "-1:1", "interval to bound over, written lo:hi")
	samples := set.Int("samples", 51, "how many points to sample the true range at")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	polynomial, err := sturm.Parse(*coefficients)
	if err != nil {
		return ExitError, err
	}
	x, err := interval.Parse(*at)
	if err != nil {
		return ExitError, err
	}
	enclosure, sampled, err := enclose.Overestimation(polynomial, x, *samples)
	if err != nil {
		return ExitError, err
	}
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("polynomial", polynomial.String())
	table.AddRow("interval", x.String())
	table.AddRow("enclosure", enclosure.String())
	table.AddRow("enclosure width", report.Float(enclosure.Width()))
	table.AddRow("sampled range", sampled.String())
	table.AddRow("sampled width", report.Float(sampled.Width()))
	if sampled.Width() > 0 {
		table.AddRow("overestimation factor", report.Float(enclosure.Width()/sampled.Width()))
	}
	table.AddRow("contains zero", report.Bool(enclosure.ContainsZero()))
	fmt.Fprint(stdout, table.Render())
	if !enclosure.ContainsZero() {
		fmt.Fprintf(stdout, "\nproved: %s holds no root of %s\n", x, polynomial)
		return ExitEmpty, nil
	}
	return ExitOK, nil
}

// runGrad differentiates a catalogue function or a polynomial.
func runGrad(args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("grad", stderr)
	name := set.String("f", "", "catalogue function to differentiate")
	coefficients := set.String("p", "", "polynomial to differentiate instead")
	at := set.Float64("x", 1, "point to differentiate at")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	if (*name == "") == (*coefficients == "") {
		return ExitError, fmt.Errorf("give exactly one of -f and -p")
	}
	var chain func(dual.Number) dual.Number
	label := *name
	if *coefficients != "" {
		polynomial, err := sturm.Parse(*coefficients)
		if err != nil {
			return ExitError, err
		}
		label = polynomial.String()
		chain = polynomial.EvalDual
	} else {
		chosen, known := functions()[*name]
		if !known {
			return ExitError, fmt.Errorf("unknown function %q; the catalogue is %s",
				*name, strings.Join(functionNames(), ", "))
		}
		chain = chosen.dual
	}
	result := chain(dual.Variable(*at))
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("expression", label)
	table.AddRow("at", report.Float(*at))
	table.AddRow("value", report.Float(result.Value))
	table.AddRow("derivative", report.Float(result.Deriv))
	table.AddRow("finite", report.Bool(result.IsFinite()))
	if next, _, _, err := dual.NewtonStep(chain, *at); err == nil {
		table.AddRow("newton step to", report.Float(next))
	} else {
		table.AddRow("newton step to", "undefined")
	}
	step := 1e-6
	difference := (chain(dual.Constant(*at+step)).Value - chain(dual.Constant(*at-step)).Value) / (2 * step)
	table.AddRow("central difference", report.Float(difference))
	table.AddRow("difference gap", report.Sci(math.Abs(difference-result.Deriv)))
	fmt.Fprint(stdout, table.Render())
	return ExitOK, nil
}

// runSum adds the numbers on standard input several ways.
func runSum(args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("sum", stderr)
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	source := stdin
	switch set.NArg() {
	case 0:
	case 1:
		if name := set.Arg(0); name != "-" {
			file, err := os.Open(name)
			if err != nil {
				// The error from os.Open already names the file and the operation.
				return ExitError, err
			}
			defer file.Close()
			source = file
		}
	default:
		return ExitError, fmt.Errorf("expected at most one input file, got %d", set.NArg())
	}
	values, err := readNumbers(source)
	if err != nil {
		return ExitError, err
	}
	if len(values) == 0 {
		return ExitEmpty, nil
	}
	var accumulator compensate.Accumulator
	accumulator.AddAll(values)
	naive := compensate.Naive(values)
	compensated := compensate.Sum(values)
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("count", strconv.Itoa(len(values)))
	table.AddRow("naive", report.Float(naive))
	table.AddRow("kahan", report.Float(compensate.Kahan(values)))
	table.AddRow("neumaier", report.Float(compensated))
	table.AddRow("accumulator", report.Float(accumulator.Total()))
	table.AddRow("compensation", report.Sci(accumulator.Compensation()))
	table.AddRow("naive relative error", report.Sci(compensate.RelativeError(naive, compensated)))
	if product, err := compensate.Dot(values, values); err == nil {
		table.AddRow("dot with itself", report.Float(product))
	}
	if mean, err := compensate.Mean(values); err == nil {
		table.AddRow("mean", report.Float(mean))
	}
	if deviation, err := compensate.StdDev(values); err == nil {
		table.AddRow("standard deviation", report.Float(deviation))
	}
	fmt.Fprint(stdout, table.Render())
	return ExitOK, nil
}

// readNumbers reads whitespace separated numbers from a stream.
func readNumbers(stdin io.Reader) ([]float64, error) {
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 64*1024), 4<<20)
	scanner.Split(bufio.ScanWords)
	out := []float64{}
	for scanner.Scan() {
		token := strings.TrimSuffix(scanner.Text(), ",")
		if token == "" {
			continue
		}
		value, err := strconv.ParseFloat(token, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", token)
		}
		out = append(out, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	return out, nil
}

// runCheb fits a Chebyshev series and checks it against the function it came from.
func runCheb(args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("cheb", stderr)
	name := set.String("f", "runge", "catalogue function to fit")
	lo := set.Float64("lo", -1, "lower end of the domain")
	hi := set.Float64("hi", 1, "upper end of the domain")
	degree := set.Int("degree", 24, "degree of the fit")
	samples := set.Int("samples", 201, "how many points to measure the error at")
	tolerance := set.Float64("tol", 1e-10, "coefficient size to truncate at")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	chosen, known := functions()[*name]
	if !known {
		return ExitError, fmt.Errorf("unknown function %q; the catalogue is %s",
			*name, strings.Join(functionNames(), ", "))
	}
	series, err := cheb.Fit(chosen.at, *degree, *lo, *hi)
	if err != nil {
		return ExitError, err
	}
	worst, at, err := series.MaxError(chosen.at, *samples)
	if err != nil {
		return ExitError, err
	}
	shortened := series.Truncate(*tolerance)
	shortWorst, _, err := shortened.MaxError(chosen.at, *samples)
	if err != nil {
		return ExitError, err
	}
	derivative := series.Derivative()
	slopeWorst, slopeAt, err := derivative.MaxError(chosen.slope, *samples)
	if err != nil {
		return ExitError, err
	}
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("function", *name+" = "+chosen.summary)
	table.AddRow("domain", fmt.Sprintf("[%g, %g]", *lo, *hi))
	table.AddRow("degree", strconv.Itoa(series.Degree()))
	table.AddRow("max error", report.Sci(worst))
	table.AddRow("worst point", report.Float(at))
	table.AddRow("coefficient tail", report.Sci(series.Tail(series.Degree())))
	table.AddRow("truncated degree", strconv.Itoa(shortened.Degree()))
	table.AddRow("truncated max error", report.Sci(shortWorst))
	table.AddRow("derivative max error", report.Sci(slopeWorst))
	table.AddRow("derivative worst point", report.Float(slopeAt))
	integral := derivative.Integral()
	recovered := integral.Eval(*hi) - (series.Eval(*hi) - series.Eval(*lo))
	table.AddRow("integral of derivative gap", report.Sci(math.Abs(recovered)))
	fmt.Fprint(stdout, table.Render())
	fmt.Fprintf(stdout, "\ncoefficients: %s\n", series.Describe())
	return ExitOK, nil
}

// runRoots isolates the real roots of a polynomial and can refine each bracket.
func runRoots(args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("roots", stderr)
	coefficients := set.String("p", "0,-2,0,1", "polynomial coefficients, lowest power first")
	lo := set.Float64("lo", 0, "lower end of the search range")
	hi := set.Float64("hi", 0, "upper end of the search range, or 0 with -lo 0 for the Cauchy bound")
	depth := set.Int("depth", 60, "how many bisections isolation may use")
	width := set.Float64("width", 1e-9, "bracket width isolation stops at")
	verify := set.Bool("verify", false, "refine every bracket by interval Newton steps")
	iterations := set.Int("iterations", 60, "how many refinement steps to allow")
	tolerance := set.Float64("tol", enclose.DefaultTolerance, "width to refine to")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	polynomial, err := sturm.Parse(*coefficients)
	if err != nil {
		return ExitError, err
	}
	low, high := *lo, *hi
	if low == 0 && high == 0 {
		bound, err := sturm.CauchyBound(polynomial)
		if err != nil {
			return ExitError, err
		}
		low, high = -bound, bound
	}
	brackets, err := sturm.Isolate(polynomial, low, high, *depth, *width)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "polynomial: %s\n", polynomial.String())
	fmt.Fprintf(stdout, "range: (%g, %g]\n", low, high)
	fmt.Fprintf(stdout, "distinct roots found: %d\n\n", len(brackets))
	if len(brackets) == 0 {
		fmt.Fprintf(stdout, "proved: no root of %s lies in (%g, %g]\n", polynomial, low, high)
		return ExitEmpty, nil
	}
	table := report.Table{
		Header: []string{"bracket", "roots", "depth", "width"},
		Alignments: []report.Alignment{
			report.AlignLeft, report.AlignRight, report.AlignRight, report.AlignRight,
		},
	}
	if *verify {
		table.Header = append(table.Header, "verified", "steps", "enclosure", "residual")
		table.Alignments = append(table.Alignments,
			report.AlignRight, report.AlignRight, report.AlignLeft, report.AlignLeft)
	}
	for _, bracket := range brackets {
		row := []string{
			bracket.Bracket.String(),
			strconv.Itoa(bracket.Count),
			strconv.Itoa(bracket.Depth),
			report.Sci(bracket.Bracket.Width()),
		}
		if *verify {
			result, err := enclose.Refine(polynomial, bracket.Bracket, *iterations, *tolerance)
			if err != nil {
				row = append(row, "no", "-", "-", err.Error())
			} else {
				row = append(row,
					report.Bool(result.Verified),
					strconv.Itoa(result.Iterations),
					result.Enclosure.String(),
					result.Residual.String())
			}
		}
		table.AddRow(row...)
	}
	fmt.Fprint(stdout, table.Render())
	return ExitOK, nil
}

// runQuasi generates low discrepancy points and integrates with them.
func runQuasi(args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("quasi", stderr)
	dimension := set.Int("dim", 2, "how many coordinates a point has")
	count := set.Int("count", 1024, "how many points to use")
	name := set.String("integrand", "product", "catalogue integrand to estimate")
	show := set.Int("points", 0, "print this many points before the estimate")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	chosen, known := integrands()[*name]
	if !known {
		return ExitError, fmt.Errorf("unknown integrand %q; the catalogue is %s",
			*name, strings.Join(integrandNames(), ", "))
	}
	sequence, err := lowdisc.NewHalton(*dimension)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "sequence: %s\n", sequence.Describe())
	fmt.Fprintf(stdout, "integrand: %s = %s\n\n", *name, chosen.summary)
	if *show > 0 {
		points, err := sequence.Points(1, *show)
		if err != nil {
			return ExitError, err
		}
		block := report.Table{Header: []string{"index"}}
		for axis := 0; axis < *dimension; axis++ {
			block.Header = append(block.Header, fmt.Sprintf("x%d", axis+1))
			block.Alignments = append(block.Alignments, report.AlignRight)
		}
		block.Alignments = append([]report.Alignment{report.AlignRight}, block.Alignments...)
		for offset, point := range points {
			row := []string{strconv.Itoa(offset + 1)}
			for _, value := range point {
				row = append(row, report.Float(value))
			}
			block.AddRow(row...)
		}
		fmt.Fprint(stdout, block.Render())
		fmt.Fprintln(stdout, "")
	}
	estimate, err := lowdisc.Integrate(chosen.f, sequence, *count)
	if err != nil {
		return ExitError, err
	}
	exact := chosen.exact(*dimension)
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("points", strconv.Itoa(*count))
	table.AddRow("bases", report.Ints(sequence.Bases()))
	table.AddRow("pairwise coprime", report.Bool(sequence.Coprime()))
	table.AddRow("estimate", report.Float(estimate))
	table.AddRow("exact", report.Float(exact))
	table.AddRow("absolute error", report.Sci(math.Abs(estimate-exact)))
	table.AddRow("relative error", report.Sci(compensate.RelativeError(estimate, exact)))
	points, err := sequence.Points(1, *count)
	if err != nil {
		return ExitError, err
	}
	for axis := 0; axis < *dimension; axis++ {
		column, err := lowdisc.Column(points, axis)
		if err != nil {
			return ExitError, err
		}
		discrepancy, err := lowdisc.StarDiscrepancy(column)
		if err != nil {
			return ExitError, err
		}
		table.AddRow(fmt.Sprintf("star discrepancy x%d", axis+1), report.Sci(discrepancy))
	}
	fmt.Fprint(stdout, table.Render())
	return ExitOK, nil
}

// runReport runs one check per package and prints the numbers side by side.
func runReport(args []string, _ io.Reader, stdout, stderr io.Writer) (int, error) {
	set := newFlags("report", stderr)
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	table := report.Table{
		Header:     []string{"package", "check", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignLeft, report.AlignRight},
	}

	x := interval.MustNew(-2, 3)
	squared, err := x.PowInt(2)
	if err != nil {
		return ExitError, err
	}
	table.AddRow("interval", "[-2, 3] squared", squared.String())
	table.AddRow("interval", "square contains zero", report.Bool(squared.Contains(0)))
	if _, err := x.Div(interval.MustNew(-1, 1)); err != nil {
		table.AddRow("interval", "division by [-1, 1]", "refused")
	} else {
		table.AddRow("interval", "division by [-1, 1]", "allowed")
	}

	slope := dual.Derivative(func(argument dual.Number) dual.Number {
		return argument.Sin().Mul(argument.Exp())
	}, 0.7)
	table.AddRow("dual", "d/dx sin x e^x at 0.7", report.Float(slope))

	hard := []float64{1, 1e16, -1e16, 1}
	table.AddRow("compensate", "naive sum of a cancelling list", report.Float(compensate.Naive(hard)))
	table.AddRow("compensate", "compensated sum of the same list", report.Float(compensate.Sum(hard)))

	runge := func(value float64) float64 { return 1 / (1 + 25*value*value) }
	series, err := cheb.Fit(runge, 32, -1, 1)
	if err != nil {
		return ExitError, err
	}
	worst, _, err := series.MaxError(runge, 201)
	if err != nil {
		return ExitError, err
	}
	table.AddRow("cheb", "degree 32 fit of the Runge function", report.Sci(worst))

	polynomial := sturm.New(0, -2, 0, 1)
	brackets, err := sturm.Isolate(polynomial, -3, 3, 60, 1e-9)
	if err != nil {
		return ExitError, err
	}
	table.AddRow("sturm", "distinct roots of x^3-2x in (-3, 3]", strconv.Itoa(len(brackets)))

	if len(brackets) > 0 {
		result, err := enclose.Refine(polynomial, brackets[len(brackets)-1].Bracket, 60, enclose.DefaultTolerance)
		if err != nil {
			table.AddRow("enclose", "refinement of the largest root", err.Error())
		} else {
			table.AddRow("enclose", "largest root verified", report.Bool(result.Verified))
			table.AddRow("enclose", "largest root enclosure width", report.Sci(result.Enclosure.Width()))
		}
	}

	sequence, err := lowdisc.NewHalton(2)
	if err != nil {
		return ExitError, err
	}
	estimate, err := lowdisc.Integrate(func(point []float64) float64 { return point[0] * point[1] },
		sequence, 4096)
	if err != nil {
		return ExitError, err
	}
	table.AddRow("lowdisc", "4096 point estimate of x y over the square", report.Float(estimate))
	table.AddRow("lowdisc", "error against one quarter", report.Sci(math.Abs(estimate-0.25)))

	fmt.Fprint(stdout, table.Render())
	return ExitOK, nil
}

# Certus

Certus is a small toolkit for rigorous numerics: arithmetic that carries its own
error bars, derivatives that are exact rather than estimated, sums that do not lose
their small terms, and root finding that can say how many roots there are rather
than how many it happened to find. It is written in Go with the standard library
only, builds offline, and runs as a single static binary.

This is an independent study project. It is not affiliated with, sponsored by, or
endorsed by any company, product, or organisation, and it is not a port of any
particular existing library. It exists to make the difference between a number and a
claim about a number explicit and testable.

Nothing here is a substitute for a verified numerical library. The example data are
invented and the tolerances are chosen to be readable, not to certify anything.

## Quick start

```
go build -o certus ./cmd/certus

./certus help
./certus report
./certus roots -p 0,-2,0,1 -verify
./certus sum examples/cancelling.txt
```

Or with Docker, which builds and tests offline and produces a `scratch` image:

```
docker build -t certus .
docker run --rm --network none certus report
docker run --rm --network none certus sum /examples/many-small.txt
```

## Commands

| command   | what it does                                                         |
| --------- | -------------------------------------------------------------------- |
| `enclose` | bound a polynomial over an interval and compare with sampling        |
| `grad`    | differentiate a function or polynomial by forward mode arithmetic    |
| `sum`     | add a list of numbers naively and with compensation, side by side    |
| `cheb`    | fit a Chebyshev series and check it, its derivative and its integral |
| `roots`   | isolate the real roots of a polynomial, optionally proving each one  |
| `quasi`   | generate Halton points, integrate with them, measure their spread    |
| `report`  | run one check per package and print the numbers                      |
| `version` | print the version                                                    |
| `help`    | print the command surface                                            |

`sum` reads a named file, or standard input when given `-` or nothing.

## Exit codes

| code | meaning                                |
| ---- | -------------------------------------- |
| `0`  | the command ran and produced an answer |
| `1`  | the command could not run              |
| `2`  | the command ran and found nothing      |

The third code carries real information in this subject. `roots -p 1,0,1` proves
that `x^2+1` has no real root in the range, and `enclose` proves that a particular
interval holds none. Neither is a failure, and a script has to be able to tell them
apart from a crash.

## What each package is for

| package               | what lives there                                                                                      |
| --------------------- | ----------------------------------------------------------------------------------------------------- |
| `internal/interval`   | interval arithmetic with outward rounding, including the division and even power cases that need care |
| `internal/dual`       | forward mode automatic differentiation, gradients and Newton steps                                    |
| `internal/compensate` | two-sum, two-product, Kahan and Neumaier summation, compensated inner products, Welford variance      |
| `internal/cheb`       | Chebyshev fitting, Clenshaw evaluation, coefficient recurrences for the derivative and the integral   |
| `internal/sturm`      | polynomial algebra, Sturm chains, sign variation counting, root isolation                             |
| `internal/lowdisc`    | radical inverses, Halton sequences, star discrepancy, quasi Monte Carlo averaging                     |
| `internal/enclose`    | interval Newton refinement, bisection, plain Newton polishing, overestimation measurement             |
| `internal/report`     | aligned tables and fixed digit number formatting                                                      |
| `internal/cli`        | the command surface, the function catalogue and the exit codes                                        |

## The ideas worth knowing before reading the code

**Outward rounding.** Every interval operation pushes its computed bounds one
representable step outwards. A single IEEE operation is within half an ulp of the
exact result, so one ulp of widening keeps the true value inside. The price is that
`[0.1, 0.1] + [0.1, 0.1]` is not a point any more, and ten of those additions give an
interval of width about 1e-16 that contains 1 exactly as it should.

**The dependency problem.** Interval arithmetic bounds an expression, not a
function. `enclose -p -6,11,-6,1 -x 0:4` returns a width of 96 where the true range
of the values is 12, because each occurrence of x is treated as if it varied
independently. Horner's rule is used everywhere for exactly this reason: fewer
multiplications, less widening.

**Why division by an interval containing zero is an error.** The quotient of
`[1, 2]` by `[-1, 1]` is not an interval at all: it is everything outside `(-1, 1)`.
Returning some bounded interval instead would hand back a claim that is simply
false, which is why the operation refuses.

**Sturm counting.** The number of distinct real roots in a half open interval is the
drop in the number of sign variations of the Sturm chain across it. That makes
isolation exhaustive: `roots` reports every root or proves there are none. The chain
stops early for a polynomial with a repeated root, and the counts then describe the
squarefree part, which is why a double root is reported once and refined poorly.

**Interval Newton.** Replacing the derivative with its range over a bracket turns
the Newton step into a proof. If the step lands strictly inside the bracket, the
bracket holds exactly one root; if it misses the bracket, the bracket holds none. A
bracket wide enough to contain a turning point has a derivative range that contains
zero, so no step is defined at all: isolation therefore narrows brackets before
refinement is attempted, and `roots -width 1 -verify` shows what happens when it does
not.

**Coprime bases.** A Halton coordinate is the radical inverse of the index in one
base. Two coordinates whose bases share a factor walk in step and their pair fills a
family of lines instead of the square, so the bases must be pairwise coprime. That
is why they are the primes, and why `quasi` prints whether the condition holds.

## Tests

```
go vet ./...
go test ./...
```

Every package has its own tests: containment properties for the interval arithmetic,
analytic derivatives for the dual numbers, cancelling lists for the summation,
known functions for the Chebyshev fits, known root sets for the isolation, known
integrals for the quasi Monte Carlo, and the exit code of every command.

## Repository layout

```
cmd/certus/         the entry point
internal/           the packages listed above
examples/           invented number lists for the sum command
Dockerfile          offline multi-stage build, scratch final image
RELEASE_REPORT.md   what was verified for this release
```

No license is granted or implied by this repository.

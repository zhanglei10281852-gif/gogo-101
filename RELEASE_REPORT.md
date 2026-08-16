# Certus release report

This report records what was checked for this release. Every result below was
produced by running the command shown, on `linux/amd64` for the container checks and
on the development host for the Go toolchain checks.

## Size

Effective lines are counted after removing blank lines and lines that are only
comments.

| part                              | effective lines |
| --------------------------------- | --------------- |
| production Go (`cmd`, `internal`) | 2009            |
| tests (`*_test.go`)               | 2098            |

Per file:

| file                                | production | tests |
| ----------------------------------- | ---------- | ----- |
| `cmd/certus/main.go`                | 8          | –     |
| `internal/cheb/cheb.go`             | 180        | 270   |
| `internal/cli/cli.go`               | 625        | 269   |
| `internal/compensate/compensate.go` | 128        | 187   |
| `internal/dual/dual.go`             | 117        | 161   |
| `internal/enclose/enclose.go`       | 161        | 158   |
| `internal/interval/interval.go`     | 178        | 314   |
| `internal/lowdisc/lowdisc.go`       | 172        | 286   |
| `internal/report/report.go`         | 135        | 92    |
| `internal/sturm/sturm.go`           | 305        | 361   |

## Toolchain checks

| check                    | result                                                   |
| ------------------------ | -------------------------------------------------------- |
| `gofmt -l internal cmd`  | no output                                                |
| `go vet ./...`           | no findings                                              |
| `go test ./... -count=1` | ok for all nine packages, `cmd/certus` has no test files |

What the packages cover:

- `interval`: construction and its rejections, parsing, width, midpoint including the
  unbounded cases, every containment predicate, magnitude and mignitude, addition,
  subtraction, all four corners of a multiplication, division away from zero, absolute
  value, square root and its rejection, integer powers with the even straddling case
  and the negative exponent rejection, hull, intersection including the touching and
  disjoint cases, bisection, and the containment of one exact value through a chain of
  ten roundings.
- `dual`: constants and variables, the arithmetic rules, integer powers including a
  negative one, six elementary functions against their analytic derivatives, the chain
  rule through a composite, agreement with a central difference, finiteness after a
  pole, gradients with the input left untouched, directional derivatives and the
  length mismatch, and Newton steps including a zero slope.
- `compensate`: exact recovery of the rounding error of a sum and of a product in both
  argument orders, a list where the naive sum is provably wrong, Kahan on that list and
  on a benign one, compensated sums of exact and of repeated inexact values, inner
  products with the length mismatch and with terms that a naive loop would lose, the
  mean, Welford variance against a hand computed value and around a large offset, the
  streaming accumulator including its reset, and relative error.
- `cheb`: node placement, ordering, symmetry and rejections; exact reproduction of a
  quadratic; a degree 20 fit of sin on `[0, pi]`; the fit rejections; evaluation of
  empty and constant series; clone independence; the derivative of a fitted series
  against cos and of a quadratic against its exact slope; the integral being zero at
  the lower end and matching sin; the integral of the derivative recovering the series;
  the padding path for a short series; truncation with its independence and its floor
  of one coefficient; the tail bound; grids; the worst error and where it happened.
- `sturm`: coefficient copying, parsing and its rejections, degree and trimming
  including the zero polynomial, cloning, Horner evaluation, interval evaluation
  against 31 sampled values, dual evaluation, the derivative, the ring operations,
  division with an exact and an inexact remainder and the zero divisor rejection,
  Descartes sign changes, the Cauchy bound against the known roots, the chain of a
  cubic, of a linear polynomial and of a constant, sign variation counts over six half
  open ranges, isolation of a cubic with the roots checked inside their brackets, a
  polynomial with no real roots, the depth limited case, five argument rejections, and
  rendering.
- `lowdisc`: radical inverses in base two and three against hand computed values, the
  unit interval bound over 500 indices, the argument rejections, base copying in both
  directions, the base rejections, coprimality over six base sets, the first two Halton
  bases, points including the origin and the negative index, independence of the
  points in a block, columns and their rejections, star discrepancy against a hand
  computed value and against a clumped set with the caller's slice left unsorted, the
  discrepancy of 512 base two points, one and two dimensional integration against
  known integrals, and the integrand rejections.
- `enclose`: refinement proving a simple root with its enclosure containing root two
  and its residual containing zero, refinement proving that a bracket holds no root,
  refinement of a point bracket, three argument rejections, the range test, bisection
  with a root inside and with a root on the end and its two rejections, polishing to
  root two and its stall on a zero slope, overestimation covering the sampled range,
  and the three shapes of the description.
- `cli`: usage, version, an unknown command, per command help, an unknown flag,
  `enclose` including its proof that an interval holds no root and four rejections,
  `grad` on a catalogue function and on a polynomial and three rejections, `sum` from
  standard input, from a named file, from `-`, with trailing commas, with no input,
  with a missing file, with two files and with a non number, `cheb` and four
  rejections, `roots` plain, verifying, on a polynomial without real roots and five
  rejections, `quasi` in one and two dimensions and three rejections, and `report`.

## Container checks

| check                                                                       | result                                                                                                 |
| --------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| `docker build -t certus:verify .`                                           | succeeded; the builder stage ran `go vet ./...` and `go test ./...` with `GOPROXY=off` and both passed |
| `docker run --rm --network none certus:verify version`                      | printed the version and the study tool notice                                                          |
| `docker run --rm --network none certus:verify report`                       | printed all twelve rows, matching the host run                                                         |
| `docker run --rm --network none certus:verify sum /examples/cancelling.txt` | naive 1, compensated 2, compensation 1                                                                 |
| `docker run --rm --network none certus:verify sum /examples/many-small.txt` | 10001 values, naive relative error 9.073e-13                                                           |
| `docker run --rm --network none certus:verify sum /examples/mixed.txt`      | 15 values, total 37.375, compensation 7e-9                                                             |

The final image is `scratch` and contains only the binary and `examples/`.

## Command smoke tests

The exit code column is the observed code.

| command                                              | observed result                                                                     | exit |
| ---------------------------------------------------- | ----------------------------------------------------------------------------------- | ---- |
| `version`                                            | version line plus the study tool notice                                             | 0    |
| `help`                                               | the command table, the exit codes, the two catalogues                               | 0    |
| `report`                                             | one to three rows per package, twelve rows in total                                 | 0    |
| `enclose -p 0,-2,0,1 -x 1:2`                         | enclosure `[-2, 4]` against a sampled range of `[-1, 4]`, overestimation factor 1.2 | 0    |
| `enclose -p -6,11,-6,1 -x 0:4`                       | enclosure width 96 against a sampled width of 12, factor 8                          | 0    |
| `enclose -p 1,0,1 -x 1:2`                            | the enclosure excludes zero, so the interval is proved free of roots                | 2    |
| `grad -f logistic -x 0.5`                            | value 0.622459, derivative 0.235004, central difference gap 1.07e-11                | 0    |
| `grad -p 1,-3,0,2 -x 2`                              | value 11, derivative 21, Newton step to 1.47619                                     | 0    |
| `grad -f gauss -x 0`                                 | derivative 0 and the Newton step reported as undefined                              | 0    |
| `sum examples/cancelling.txt`                        | naive 1, Kahan 1, Neumaier 2, accumulator 2                                         | 0    |
| `sum examples/many-small.txt`                        | 10001 values, naive relative error 9.073e-13                                        | 0    |
| `sum examples/mixed.txt`                             | 15 values, total 37.375                                                             | 0    |
| `sum` with only spaces on standard input             | no output                                                                           | 2    |
| `cheb -f sin -lo 0 -hi 3.141592653589793 -degree 20` | max error 2.331e-15, truncated to degree 12, derivative error 1.747e-13             | 0    |
| `cheb -f damped -lo 0 -hi 2 -degree 24`              | max error 1.388e-15, truncated to degree 14, derivative error 2.349e-13             | 0    |
| `cheb -f gauss -degree 16 -tol 1e-12`                | max error 2.504e-11, derivative error 7.256e-09                                     | 0    |
| `cheb -f runge -degree 24`                           | max error 6.938e-03, derivative error 1.671 at the endpoint                         | 0    |
| `roots -p 0,-2,0,1`                                  | three brackets of width 7e-10, one per root                                         | 0    |
| `roots -p 0,-2,0,1 -verify`                          | the two outer roots verified with enclosures of width 1.1e-15                       | 0    |
| `roots -p -6,11,-6,1 -verify`                        | the roots at 1 and 2 verified, the root at 3 not                                    | 0    |
| `roots -p 1,-2,1 -lo 0 -hi 2 -verify`                | one bracket, refined but not verified                                               | 0    |
| `roots -p 0,-2,0,1 -width 1 -verify`                 | two brackets report the Newton step as undefined                                    | 0    |
| `roots -p 1,0,1 -lo -5 -hi 5`                        | no roots found, and that is proved rather than assumed                              | 2    |
| `quasi -dim 1 -count 512 -integrand product`         | estimate 0.499025 against 0.5, discrepancy 1.953e-03                                | 0    |
| `quasi -dim 2 -count 1024 -integrand product`        | estimate 0.248771 against 0.25                                                      | 0    |
| `quasi -dim 3 -count 1024 -integrand quadratic`      | estimate 0.996525 against 1, bases `2 3 5`, pairwise coprime                        | 0    |
| `quasi -dim 4 -count 2048 -integrand pairwise`       | estimate 0.249368 against 0.25, bases `2 3 5 7`                                     | 0    |
| `roots -h`                                           | the flag list on standard output                                                    | 0    |
| `roots -nope`                                        | `flag provided but not defined: -nope` and the flag list                            | 1    |
| `cheb -f nope`                                       | the unknown function and the catalogue                                              | 1    |
| `quasi -integrand nope`                              | the unknown integrand and the catalogue                                             | 1    |
| `sum` with `three` in the input                      | the offending token named                                                           | 1    |
| `encolse`                                            | `unknown command "encolse"` and the usage screen                                    | 1    |

## Known limitations

- The outward rounding step is one representable step on each computed bound. That is
  sound for a single IEEE operation, but it is not the same thing as directed rounding
  hardware, and a long chain widens faster than a directed rounding implementation
  would.
- A root sitting exactly on the upper end of its bracket cannot be verified, because
  the Newton image cannot land strictly inside a bracket whose boundary is the root.
  `roots -p -6,11,-6,1 -verify` shows this for the root at 3, and the root at zero of
  `x^3-2x` behaves the same way. The enclosure is still correct; only the proof is
  missing.
- A repeated root cannot be verified at all. The derivative vanishes at the root, so
  the derivative range over any bracket containing it contains zero, and the Sturm
  chain terminates early so the bracket converges beside the root rather than onto it.
  `roots -p 1,-2,1 -lo 0 -hi 2 -verify` shows both effects.
- Isolation counts distinct roots, not multiplicities. A cube of a linear factor is one
  root here.
- Differentiating a truncated Chebyshev series amplifies its error, worst at the ends
  of the domain: the degree 24 Runge fit is accurate to 7e-3 and its derivative only to
  1.7, while the well approximated `sin` and `damped` fits differentiate to 1e-13.
- `quasi` uses the plain Halton sequence with no scrambling, so the higher dimensions
  are visibly worse than the first: the discrepancy of the first coordinate at 1024
  points is 9.8e-04 and that of the third is 3.1e-03.
- `sum` accepts numbers only. There is no comment syntax, and `examples/polynomials.txt`
  is meant to be read by a person rather than passed to `sum`.
- Everything is float64. There is no extended precision fallback anywhere.

## Provenance

Certus was written from scratch for this repository. There is no upstream project and
no upstream fix commit behind any part of it, so any process that requires a real
upstream repair as evidence does not apply here and is left for human review.

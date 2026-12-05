Every invariant below is guarded by a test or a CI step, and CI checks this page against the code on every push with `bash .github/invariants.sh`. Only the **Guarded by** column counts. Each test named there must exist in exactly one package and is run, and the gate fails if it fails or skips; each `ci:NAME` must be a step in `.github/workflows/ci.yml`. Every `TestLaw_*`, `TestInv_*` and `Fuzz*` test must be listed, and no test file may have build tags, which would hide tests from CI. A mistake isn't fixed until it has a row on this page.

[[/images/invariant-loop.svg|alt=From a mistake to a codified invariant: mistake, named invariant, guard, CI gate]]

"Roadmap 12.1" is [heedle issue 28](https://github.com/heedle-ai/heedle/issues/28), which asked for this module and named its guards. "The first version" is commit `2b5af3e`, which froze the signatures with quick implementations; `reference_test.go` keeps them, and the fuzz tests hold today's code to them.

| ID | Invariant | Guarded by | Came from |
|---|---|---|---|
| SLEY-1 | `Distance` is a metric: zero only for equal strings, the same both ways round, and the triangle inequality holds | `TestLaw_DistanceIsAMetric` | Roadmap 12.1: the laws |
| SLEY-2 | For every cut-off, `within` says exactly whether the true distance is at most the cut-off, and `d` is the true distance when it is and the cut-off plus one when it isn't | `TestLaw_DistanceCutOffAgrees` | Roadmap 12.1: a caller asking "within 2?" never pays for more |
| SLEY-3 | The banded `Distance` answers as the whole table it replaced for every input, and as a breadth-first search over single edits on small strings | `FuzzDistance` | Roadmap 12.1: fuzzed against brute force; the first version filled the whole table whatever the cut-off |
| SLEY-4 | `Distance` never compares a string of more than `MaxDistanceRunes` runes, and refuses one too long in bytes before reading it | `TestInv_DistanceRefusesLongStrings` | Roadmap 12.1: a size bound; the first version turned a string of any length into runes before measuring it |
| SLEY-5 | With a cut-off, `Distance` fills only the band within the cut-off of the diagonal: the work follows the cut-off, not the product of the lengths | `TestInv_DistanceCutOffBoundsTheWork` | Roadmap 12.1: a work bound; the first version allocated 9 MiB to ask "within 2?" of two long strings |
| SLEY-6 | A negative cut-off gives 0 and false, and the largest cut-off there is doesn't overflow | `TestInv_DistanceEdgesOfTheCutOff` | The first version answered `max+1` for a string past the limit, which is the smallest int when `max` is the largest |
| SLEY-7 | Every runnable example's output is exactly as documented, and every Go snippet in the wiki or the README is quoted from an example or from the package's source | `ExampleDistance`, `TestInv_WikiQuotesTheExamples` | Docs must never claim untested behaviour |

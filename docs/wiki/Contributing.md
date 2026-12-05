## Ground rules

- **Standard library only.** sley has no dependencies and imports nothing of heedle-ai's. A change that adds one won't be merged.
- **The exported names are frozen.** Other modules build against the signatures and against which answer each function returns. `TestInv_ExportedNamesAreFrozen` lists them. Add a function only when another heedle-ai module calls it.
- **Every function is bounded.** A new one needs a limit in `sley.go` and a `TestInv_` test that it answers at the limit and refuses past it, before reading its input.
- **Laws first.** The laws in `laws_test.go` are the specification. A change that breaks one is wrong, not the test.
- **To change an implementation,** keep the one it replaces in `reference_test.go` and hold the new one to it in the function's `Fuzz` test, for every input. Fuzz it for a minute. Keep any input that fails in `testdata/fuzz/`.
- **The same answer on every platform.** State the rule for ties in the doc comment. In floating-point code wrap every product in `float64()`, don't call `math.Log` or its like, and add in a fixed order: see [Rank](Rank#the-same-answer-on-every-platform).
- **Every exported function gets a runnable example** in `doc_examples_test.go` with an `// Output:` comment, and the wiki quotes it. `TestInv_WikiQuotesTheExamples` fails on a Go snippet that isn't a quote.
- **Update this wiki in the same change.** The pages live in `docs/wiki/` in this repo, and every push to `main` publishes them here. Don't edit pages on GitHub directly; the next sync overwrites them.
- Supported platforms are Linux (amd64, arm64) and macOS on Apple Silicon.
- **A mistake isn't fixed until it has a row on [Invariants](Invariants)** and a guard test that fails on the old code. CI checks the page against the tests in both directions.

## Before opening a pull request

```bash
gofmt -l .        # prints nothing
go vet ./...
go test -race ./...
bash .github/invariants.sh
```

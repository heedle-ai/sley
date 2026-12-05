# sley

heedle-ai's matching kernel: edit distance, the shortest edit script, alignment, fuzzy score and BM25 ranking, each bounded. Part of heedle-ai:
weft (algebra) → draft (language) → shuttle (execution) → bobbin (runtime) →
warp (object store) → drawdown (UI); reed gives browsing
agents a browser; pirn gives them Claude; loom runs them together. sley is
what pirn, draft, loom and drawdown call to compare text that isn't exactly
equal.

## The first rule: reuse, never rewrite

Build on battle-tested tools (Git, Temporal, the Go standard library and
other long-proven software) through their public interfaces. Add on top of
them; never fork, patch, mutate or reimplement them. Prefer the real tool to
a reimplementation of it (for example the `git` CLI over a Go port of Git).
If a task seems to need a rewrite, stop and ask the owner first, explaining
why the existing tool can't do it.

## Rules for every change

1. **Keep the wiki current.** Any change that affects how a developer
   installs, builds, tests, uses or understands this repo updates
   `docs/wiki/` in the same commit or PR. That folder is the source of truth;
   `.github/workflows/wiki.yml` mirrors it to
   https://github.com/heedle-ai/sley/wiki on every push to `main`. Never edit
   the wiki on GitHub directly: the next sync overwrites it. Code, README and
   wiki must never disagree.
2. **Wiki quality bar.** Every command is copy-pasteable and has been run.
   Every code snippet compiles and is checked by a test; prefer quoting a
   Go `Example` test with an `// Output:` comment. State required versions.
   No placeholders, TODOs or "coming soon" on published pages. Mark design
   that isn't built yet as **Planned**, plainly.
3. **Platforms: Linux (amd64, arm64) and macOS on Apple Silicon only.** Don't
   write Windows instructions, scripts, CI jobs or path handling.
4. **Bare minimum.** Add only what the task needs. No speculative packages,
   dependencies or abstractions.
5. **Tests pass before commit:** `go vet ./...` and `go test -race ./...`.
6. **Codify every mistake.** A mistake isn't fixed until it has a row in
   `docs/wiki/Invariants.md` (ID, invariant, guard, where it came from) and
   a guard that fails on the old code: a test, a fuzz seed, or a CI step
   (`ci:NAME`). `bash .github/invariants.sh` checks the page against the
   code in both directions and runs in CI. Name guard tests `TestLaw_*` or
   `TestInv_*`; every `Fuzz*` test is a guard. Keep inputs that ever broke a
   fuzz test in `testdata/fuzz/`.
7. **Show, don't tell.** Explain structure with string diagrams: SVGs in
   `docs/wiki/images/` that work in light and dark mode, using `;` for
   "then" and `⊗` for "side by side". Program diagrams are never drawn by
   hand: put a generated Mermaid block straight after the program, and the
   `TestInv_WikiDiagramsMatchPlans` test keeps them identical.
8. **Get an independent review before significant pushes.** A fresh
   reviewer that hasn't seen the work tries to break it; every finding
   becomes an invariant row.

## Repo-specific

- **Why this is hand-written, given the first rule.** The standard library
  has none of these algorithms, each is about a hundred lines, and they
  run in the worker on text a page controls, so they must be bounded and
  free of dependencies. The owner agreed to this on 2026-12-05 (heedle
  issue 28). Git's own diff and grep stay the tools wherever a subprocess
  fits. `ln.go` is the one piece that restates the standard library: read
  its comment before touching it.
- **Standard library only.** sley has no dependencies and imports nothing
  of heedle-ai's; keep it that way.
- **The exported names are frozen.** Other modules build against the
  signatures, and against which script `Diff` returns, which matching
  `Align` returns, which positions `Score` returns and which bits `Rank`
  returns. `TestInv_ExportedNamesAreFrozen` lists them. Only what a
  consumer calls is added: `Assign` (minimum-cost matching) goes in only
  if roadmap 12.2 turns out to need it.
- **Every function is bounded** by the limits in `sley.go`, in time and in
  memory, and answers `ErrTooBig` (or "no match") rather than run on. Its
  input is often a hostile page's. A new function needs a `TestInv_` test
  at its limit.
- **The laws are the spec.** `laws_test.go` holds them. A change that
  breaks one is wrong, not the test.
- **Changing an implementation:** keep the one it replaces in
  `reference_test.go`, and hold the new one to it in the function's `Fuzz`
  test, for every input. `oracle_test.go` holds the brute-force versions.
  Fuzz each for a minute before pushing:
  `go test -run '^$' -fuzz FuzzDiff -fuzztime 60s`.
- **The same answer on every platform.** Ties are broken by a rule the doc
  comment states. In floating-point code wrap every product in
  `float64()`, never call `math.Log` or its like, and add in a fixed
  order; `docs/wiki/Rank.md` says why, and `TestInv_NoFusedMultiplyAdd`
  checks the compiled code.
- Every exported function has a runnable `Example` in
  `doc_examples_test.go`, and every Go snippet in the wiki is quoted from
  one or from the source (`TestInv_WikiQuotesTheExamples`).

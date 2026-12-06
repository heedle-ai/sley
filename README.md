# sley

heedle-ai's matching kernel: five classic algorithms for comparing text that isn't exactly equal, each bounded. Part of [heedle-ai](https://github.com/heedle-ai).

| Function | What it answers |
|---|---|
| `Distance` | How many single edits apart two strings are, swaps included, up to a cut-off |
| `Diff` | The shortest edit script between two lists of lines (Myers) |
| `Align` | The best in-order pairing of two lists, by scores the caller gives |
| `Score` | How well a typed pattern matches a string as a subsequence, and where |
| `Rank` | A small set of documents ordered by BM25 |

```go
fmt.Println(sley.Distance("brwose", "browse", 2)) // two letters swapped
fmt.Println(sley.Distance("brose", "browse", 2))  // one letter missing
fmt.Println(sley.Distance("ask", "browse", 2))    // too far: 3 is the cut-off plus one
// Output:
// 1 true
// 1 true
// 3 false
```

Every function has a size limit and answers "too big" rather than run on, because the text it is given is often a web page's. The same inputs give the same answer on Linux (amd64, arm64) and macOS on Apple Silicon, ties broken by a stated rule.

The laws each function keeps are property tests in `laws_test.go`, and each is fuzzed against a brute-force version of itself.

```bash
go test ./...
```

This module depends only on the Go standard library. The [wiki](https://github.com/heedle-ai/sley/wiki) explains each algorithm and its bounds; its source is `docs/wiki/`.

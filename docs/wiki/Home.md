**sley** is heedle-ai's matching kernel: five classic algorithms for comparing text that isn't exactly equal, in one small Go module with no dependencies outside the standard library. Each is bounded, tested against its laws, and fuzzed against a brute-force version of itself.

| Function | What it answers | Page |
|---|---|---|
| `Distance` | How many single edits apart two strings are, swaps included, up to a cut-off | [Distance](Distance) |
| `Diff` | The shortest edit script between two lists of lines | [Diff](Diff) |
| `Align` | The best in-order pairing of two lists, by scores the caller gives | [Align](Align) |
| `Score` | How well a typed pattern matches a string as a subsequence, and where | [Score](Score) |
| `Rank` | A small set of documents ordered by BM25 | [Rank](Rank) |

## Why these are hand-written

heedle-ai's first rule is to reuse proven tools and never rewrite them. These five are written here all the same, and the owner agreed to that on 2026-12-05 ([heedle issue 28](https://github.com/heedle-ai/heedle/issues/28)): the standard library has none of them, each is about a hundred lines, and they run in the worker on text a page controls, so they must be bounded and free of dependencies. Git's own diff and grep stay the tools wherever a subprocess fits: heedle's search finds with `git grep`.

Only what another heedle-ai module calls is here. Minimum-cost matching (`Assign`) is **Planned** only if replay turns out to need it.

## Every function is bounded

The inputs are often text a hostile web page controls, so every function has a size limit, does work its limit bounds, and answers "too big" (or "no match") rather than run on.

| Function | Limit | Past it |
|---|---|---|
| `Distance` | `MaxDistanceRunes`: 1024 runes a string | never within |
| `Diff` | `MaxCells`: 4,194,304 as the product of the two lengths, without the common start and end; and `MaxCells`/16, 262,144 lines, in the two lists together | `ErrTooBig` |
| `Align` | `MaxCells`: 4,194,304 as the product of the two lengths | `ErrTooBig` |
| `Score` | `MaxPattern`: 64 runes of pattern; `MaxText`: the first 1024 runes of text | no match |
| `Rank` | `MaxDocs`: 10,000 documents; `MaxRankBytes`: 16 MiB of query, IDs and text | `ErrTooBig` |

Each refusal happens before the input is read or anything is allocated. Each page says how much work is done within the limit.

## The same answer everywhere

The same inputs give the same answer on Linux (amd64 and arm64) and on macOS on Apple Silicon. Where several answers are as good, a stated rule picks one:

| Function | Of equal answers |
|---|---|
| `Diff` | The common start and end are kept; between them, the first script in the order keep, delete, insert |
| `Align` | Going backwards, leave out the first list's element before the second's; pair only when strictly better |
| `Score` | The match with the latest last rune, then the latest before it, and so on back |
| `Rank` | Equal scores by ID |

`Distance`, `Diff`, `Align` and `Score` only count. `Rank` computes with floating point, and [its page](Rank#the-same-answer-on-every-platform) says how its scores are kept the same to the last bit.

## Where sley fits in heedle-ai

| Repo | Role |
|---|---|
| [weft](https://github.com/heedle-ai/weft/wiki) | Composition algebra |
| [draft](https://github.com/heedle-ai/draft/wiki) | Language: s-expressions that compile to shuttle plans |
| [warp](https://github.com/heedle-ai/warp/wiki) | Content-addressed object store |
| [shuttle](https://github.com/heedle-ai/shuttle/wiki) | Durable execution on Temporal |
| [bobbin](https://github.com/heedle-ai/bobbin/wiki) | A fresh Podman container per agent step |
| [reed](https://github.com/heedle-ai/reed/wiki) | A fresh browser per browsing step, reaching only the hosts its program names |
| [pirn](https://github.com/heedle-ai/pirn/wiki) | Claude for agent steps: answers from the step's inputs, recorded with them |
| [drawdown](https://github.com/heedle-ai/drawdown/wiki) | Web UI: write, run and browse programs and records |
| [loom](https://github.com/heedle-ai/loom/wiki) | Runs them together: compile, execute, record |
| **sley** | Matching: distance, diff, alignment, fuzzy score, ranking (this repo) |

## Pages

- [Getting Started](Getting-Started): install Go, add sley, run the tests
- [Distance](Distance), [Diff](Diff), [Align](Align), [Score](Score), [Rank](Rank): each algorithm and its bounds
- [Invariants](Invariants): every guarantee, the test that guards it, and where it came from
- [Contributing](Contributing): conventions for changes

## Requirements

- Go **1.23** or later
- Linux (amd64 or arm64), or macOS on Apple Silicon

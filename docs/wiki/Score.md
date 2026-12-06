`Score` says how well a typed pattern matches a string, the way a fuzzy finder does: the pattern's runes have to appear in the string in order, not side by side, and the better they sit, the higher the score. It also says which runes of the string were matched, so a caller can highlight them.

```go
func Score(pattern, text string) (score int, positions []int)
```

```go
for _, pattern := range []string{"wd", "dig", "wdx"} {
	score, positions := sley.Score(pattern, "weekday-digest")
	fmt.Println(pattern, score, positions)
}
// Output:
// wd 41 [0 8]
// dig 80 [8 9 10]
// wdx 0 []
```

This is `ExampleScore` in `doc_examples_test.go`, so `go test` checks it.

## What it answers

- The score is 0 exactly when the pattern isn't a subsequence of the text, ignoring case. Then there are no positions.
- Otherwise the score is at least 1, and `positions` holds one index for each rune of the pattern, rising: the runes of the text that were matched. Indexes count runes, not bytes.
- Case is ignored when matching. The text's own capitals still mark word starts, as in `fooBar`.
- An empty pattern matches nothing.

## How a match is scored

[[/images/score-match.svg|alt=The text weekday-digest twice: for wd, w at 0 and d at 8 score 16 plus 8, and 16 plus 8 less 7 skipped, making 41; for dig, the run at 8, 9 and 10 scores 16 plus 8, then 16 plus 12 twice, making 80]]

The score is a sum over the matched runes:

| A matched rune | Scores |
|---|---|
| Any | 16 |
| The first, or one that doesn't follow straight on from the match before, at the start of a word | 8 more |
| One that doesn't follow straight on | 1 less for each rune skipped since the match before |
| One that follows straight on from the match before | 12 more |

A word starts at the start of the text, after any rune that isn't a letter or a digit, and at a capital that follows a small letter. Runes before the first match and after the last cost nothing. A match that would add up to less than 1 scores 1, so a match is never mistaken for none.

So a rune at the start of a word scores more than one inside it, an unbroken run scores more than scattered runes, and a gap costs.

## Which match

A pattern can often be found in a text in several ways. `Score` returns the best score any of them has. Of the ways with that score, the positions returned are the ones with the latest last rune; then, of those, the latest rune before it; and so on back to the first.

## How it works

Two tables, each with a row for every rune of the pattern and a column for every rune of the text. One holds the best score of matching the pattern so far with its last rune exactly here. The other holds the best score of matching it anywhere up to here, with the gap since counted. Each cell of the first is the better of two: carry on a run from the cell up and left, or start again from the second table's cell up and left. The best cell of the last row is the score, and walking back from it gives the positions.

## Bounds

| Bound | Value |
|---|---|
| Pattern | At most `MaxPattern` (64) runes. A longer one matches nothing, and one of more than 4 × 64 bytes is refused before it is read. |
| Text | Only the first `MaxText` (1024) runes are searched; what comes after matches nothing. They lie within the text's first 4 × 1024 bytes, and nothing past those is decoded. |
| Work | Two tables of at most 64 × 1024 cells of 4 bytes: 512 KiB. |

`TestInv_ScoreReadsOnlyItsLimits` holds a 64 MiB text to under 1 MiB of memory.

## Laws and guards

| What | Test |
|---|---|
| 0 exactly when the pattern isn't a subsequence; positions spell the pattern, rising; the pattern's case never matters | `TestLaw_ScoreIsZeroExactlyWhenNotASubsequence` |
| Word starts score more, runs score more, gaps cost | `TestLaw_ScoreRewardsWordStartsAndRuns` |
| The score and the positions are the first version's on every input, and on small ones those of trying every way the pattern can be found | `FuzzScore` |
| The limits, and reading nothing past them | `TestInv_ScoreReadsOnlyItsLimits` |

See [Invariants](Invariants) for where each came from.

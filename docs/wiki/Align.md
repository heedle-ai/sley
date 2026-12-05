`Align` pairs the elements of two lists, in order, so that the pairs' scores add up to as much as possible. The caller says how well any two elements match; `Align` decides which to pair. It is how a recorded page's outline is matched, line to line, against the page as it is now.

```go
func Align(n, m int, score func(i, j int) int) ([]Pair, error)
```

```go
type Pair struct{ A, B int }
```

`n` and `m` are the lists' lengths, and `score(i, j)` says how well element `i` of the first list matches element `j` of the second. A `Pair` is element `A` of the first with element `B` of the second.

```go
before := []string{"heading: Sign in", "textbox: Email", "textbox: Phone", "button: Send"}
after := []string{"heading: Sign in", "banner: Cookies", "textbox: Email address", "textbox: Phone", "button: Send"}

// 2 for the same line, 1 for the same kind of thing, 0 for anything else.
score := func(i, j int) int {
	kind, _, _ := strings.Cut(before[i], ":")
	switch {
	case before[i] == after[j]:
		return 2
	case strings.HasPrefix(after[j], kind+":"):
		return 1
	}
	return 0
}
pairs, err := sley.Align(len(before), len(after), score)
if err != nil {
	fmt.Println(err)
	return
}
for _, p := range pairs {
	fmt.Printf("%d %q is now %d %q\n", p.A, before[p.A], p.B, after[p.B])
}
// Output:
// 0 "heading: Sign in" is now 0 "heading: Sign in"
// 1 "textbox: Email" is now 2 "textbox: Email address"
// 2 "textbox: Phone" is now 3 "textbox: Phone"
// 3 "button: Send" is now 4 "button: Send"
```

This is `ExampleAlign` in `doc_examples_test.go`, so `go test` checks it.

[[/images/align-outlines.svg|alt=Four lines of a recorded page beside five lines of the page now: wires join heading to heading, Email to Email address, Phone to Phone and Send to Send without crossing, and the new cookie banner has no wire]]

## What it answers

- The pairs rise in both lists: wires never cross, and no element is in two pairs.
- Only pairs that score more than zero are returned. An element with no good match is left out, as the cookie banner is.
- No other pairing of that kind has a greater total.
- `score` is called at most once for each pair of elements, row by row. A score below zero counts as zero, and one above 1<<30 counts as 1<<30.
- When either list is empty there is nothing to pair: no pairs, and `score` isn't called.

## Which matching

Several matchings can have the same total. `Align` always returns the same one, fixed by this rule: going backwards from the ends of the two lists, leave out the first list's last element if the rest does as well without it; else leave out the second list's; and pair the two only when pairing is strictly better than either.

So an element is paired only when it has to be, and of two equally good partners in the second list, the earlier is chosen.

## How it works

It is the textbook table. The best total for the first i elements of one list and the first j of the other is the greatest of three: the best without element i, the best without element j, and the best without both plus the score of pairing them. Filling the table row by row gives the best total for the whole lists.

Only the row above is needed to fill a row, so `Align` keeps two rows of totals. What it keeps for every pair of elements is one byte: which of the three the best was. Walking those bytes back from the last pair of elements gives the matching.

## Bounds

| Bound | Value |
|---|---|
| Size | n × m is at most `MaxCells` (4,194,304): 2048 elements against 2048, or 64 against 65,536. Past that, or with a negative length, `Align` answers `ErrTooBig` before calling `score` or allocating anything. |
| Work | `score` is called exactly n × m times, and each call is followed by three comparisons. |
| Memory | One byte for each pair of elements and two rows of m + 1 totals: 4.2 MiB at the limit. |

`TestInv_AlignKeepsOneByteAPair` holds the memory at the limit under 5 MiB.

## Laws and guards

| What | Test |
|---|---|
| The pairs rise, each scores more than zero, and `score` is asked once | `TestLaw_AlignIsAMatching` |
| No matching totals more; the same total with the lists changed round; as many pairs as `Diff` keeps lines when equal lines score 1 | `TestLaw_AlignIsBest` |
| It is the matching the rule names: the one the tables it replaced returned, and the one the rule picks when every total is found by trying every matching | `FuzzAlign` |
| The size limit, refused before any work; empty lists | `TestInv_AlignAnswersTooBigPastMaxCells` |
| One byte a pair | `TestInv_AlignKeepsOneByteAPair` |

See [Invariants](Invariants) for where each came from.

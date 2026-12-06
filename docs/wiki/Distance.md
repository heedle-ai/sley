`Distance` counts the single edits that turn one string into another: inserting a rune, deleting one, substituting one, or swapping two neighbours. It stops counting at a cut-off the caller gives.

```go
func Distance(a, b string, max int) (d int, within bool)
```

```go
fmt.Println(sley.Distance("brwose", "browse", 2)) // two letters swapped
fmt.Println(sley.Distance("brose", "browse", 2))  // one letter missing
fmt.Println(sley.Distance("ask", "browse", 2))    // too far: 3 is the cut-off plus one
// Output:
// 1 true
// 1 true
// 3 false
```

This is `ExampleDistance` in `doc_examples_test.go`, so `go test` checks it.

## What it answers

- `within` says whether the distance is at most `max`. When it is, `d` is the distance.
- When it isn't, `d` is `max+1`, not the distance. A caller asking "within 2?" never pays for more than that.
- A negative `max` is never within, and `d` is then 0. When `max` is the largest `int`, `d` is `max` itself for a string past the size limit, since `max+1` doesn't exist.
- It counts runes, not bytes: `é` to `e` is 1.
- A byte that isn't valid UTF-8 counts as one rune of its own, equal to the same byte and to nothing else: `"\xff"` to `"\xfe"` is 1, and so is `"\xff"` to U+FFFD written out. So the distance is zero only when the two strings are the same bytes, whatever they hold.
- Case matters. Fold the strings first if it shouldn't.

## Which distance

The unrestricted Damerau-Levenshtein distance (Lowrance and Wagner, 1975), which is a metric on strings, valid UTF-8 or not: zero only for equal strings, the same both ways round, and never shorter by way of a third string.

That last law is why it isn't the cheaper "optimal string alignment" distance, which never edits a swapped pair again. There, `ca` to `abc` costs 3. Here it costs 2: swap, then insert the `b`. And since `ca` to `ac` is 1 and `ac` to `abc` is 1, a distance of 3 would break the triangle inequality, so "nearest command" could depend on the order the commands were compared in.

## How it works

[[/images/distance-band.svg|alt=The table for Distance of brwose and browse with a cut-off of 2: only the cells within two of the diagonal are filled, and the bottom right cell holds the answer, 1]]

Cell (i, j) of the table is the distance between the first i runes of `a` and the first j of `b`. Each cell is the least of four: the cell up and left (plus one if the two runes differ), the cell to the left plus one, the cell above plus one, and the swap. For the swap, the table remembers the last row each rune of `a` was seen in and the last column of this row where the runes matched; the cost is the cell before that pair, plus the runes deleted and inserted between the two, plus one.

A cell is never less than |i - j|, the runes that have to be inserted or deleted just to make the lengths agree. So a cell further than `max` from the diagonal holds more than `max`, and so does every path through it. `Distance` fills only the band of cells within `max` of the diagonal, and reads everything outside it as "far". A cell of the band then holds the true distance whenever that is at most `max`.

The least cell of a row never falls from one row to the next. So as soon as a whole row of the band is past `max`, `Distance` stops: the answer is past it too.

## Bounds

| Bound | Value |
|---|---|
| Size | Each string is at most `MaxDistanceRunes` (1024) runes, a byte that isn't valid UTF-8 counting as one. A longer one is never within, even of itself. |
| Unread | A string of more than 4 × 1024 bytes is longer than that whatever it holds, and is refused before it is decoded. |
| Work | At most 2 × `max` + 1 cells for each rune of `a`, and never more than 1025 × 1025 cells of 4 bytes. |
| Early stop | The first row of the band that is wholly past `max` ends the work. |

Asking "within 2?" of two strings at the size limit allocates about 100 KiB when every rune is different and under 32 KiB when the strings are far apart; the whole table would be 4 MiB. `TestInv_DistanceCutOffBoundsTheWork` holds it under 256 KiB.

## Laws and guards

| What | Test |
|---|---|
| It is a metric, on strings of runes and on strings of any bytes | `TestLaw_DistanceIsAMetric` |
| A byte that isn't valid UTF-8 is one rune, equal only to the same byte | `TestInv_DistanceTellsInvalidBytesApart` |
| The cut-off never changes the answer, only how much of it is given | `TestLaw_DistanceCutOffAgrees` |
| The band gives the whole table's answer, and a breadth-first search's on small strings | `FuzzDistance` |
| The size limit, and refusing unread | `TestInv_DistanceRefusesLongStrings` |
| The band bounds the work | `TestInv_DistanceCutOffBoundsTheWork` |
| Negative and largest cut-offs | `TestInv_DistanceEdgesOfTheCutOff` |

See [Invariants](Invariants) for where each came from.

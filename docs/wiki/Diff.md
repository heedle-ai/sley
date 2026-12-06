`Diff` is the shortest edit script between two lists of lines: which lines of the first to keep, which to delete, and which lines of the second to insert, so that the first becomes the second with as few deletions and insertions as possible.

```go
func Diff(a, b []string) ([]Edit, error)
```

```go
type Edit struct {
	Op   Op
	A, B int
}
```

`Op` is `Keep`, `Delete` or `Insert`. `A` is the line's index in the first list (-1 for an `Insert`) and `B` its index in the second (-1 for a `Delete`).

```go
before := []string{"heading", "email", "phone", "send"}
after := []string{"heading", "email", "banner", "phone", "submit"}

script, err := sley.Diff(before, after)
if err != nil {
	fmt.Println(err)
	return
}
for _, e := range script {
	switch e.Op {
	case sley.Keep:
		fmt.Println(" ", before[e.A])
	case sley.Delete:
		fmt.Println("-", before[e.A])
	case sley.Insert:
		fmt.Println("+", after[e.B])
	}
}
// Output:
//   heading
//   email
// + banner
//   phone
// - send
// + submit
```

This is `ExampleDiff` in `doc_examples_test.go`, so `go test` checks it.

## Which script

There is often more than one shortest script. `Diff` always returns the same one, fixed by this rule:

1. The lines both lists start with are kept.
2. Then, of what is left, the lines both end with are kept.
3. Between them, of all the shortest scripts, it is the first in the order `Keep`, `Delete`, `Insert`: at each step a line is kept if the two lists agree there, else deleted if some shortest script deletes it there, else the other list's line is inserted.

So where a line was replaced, the old line's deletion comes before the new line's insertion, as with `send` and `submit` above.

[[/images/diff-script.svg|alt=A grid with the first list's lines phone and send down the side and the second's banner, phone and submit across the top: the chosen path inserts banner, keeps phone, deletes send, then inserts submit; inserting submit first is as short but not chosen]]

Lines are compared exactly, byte for byte. Trim or fold them first if spaces or case shouldn't count.

## How it works

It is Myers's algorithm (1986), run from the ends of the lists.

Take the grid above: a step down deletes a line of the first list, a step right inserts a line of the second, and where two lines are equal a diagonal step keeps them for free. A script is a path from the top left to the bottom right, and the shortest script is the path with the fewest steps down and right.

Myers's observation is that only the furthest point reached on each diagonal matters. With 0 edits, start at the bottom right and slide up its diagonal while the lines are equal. With one more edit, each diagonal's furthest point comes from the furthest point of a neighbouring diagonal one edit earlier, then slides. When a furthest point reaches the top left, the number of edits used is the length of the shortest script. Lists that are nearly alike are done after a few rounds, having looked at a few diagonals.

`Diff` keeps every round. Then it walks forwards from the top left, and the rounds answer the one question the rule in "Which script" asks at each step: is deleting this line still on a shortest path? It is exactly when the point below is within one edit fewer of the end, which is one comparison against that round's furthest point.

Running Myers from the ends, and the walk from the start, is what makes the script the first in the order keep, delete, insert, rather than whichever shortest script a search happens to find.

## Bounds

| Bound | Value |
|---|---|
| Table | The two lists, without what they both start and end with, may have at most `MaxCells` (4,194,304) as the product of their lengths: 2048 lines against 2048, or 64 against 65,536. Past that `Diff` answers `ErrTooBig` before allocating anything. |
| Lines | The two lists together, with what they both start and end with, may hold at most `MaxCells`/16 (262,144) lines. Past that `Diff` answers `ErrTooBig` before reading a line. The script has a step for every line, so without this a long list against an empty one, or against itself, has no table to be refused by. |
| Work | For lists d edits apart, about (n + m) × d steps, and never more points than a table of (n+1) × (m+1) has cells: a round with d edits holds one point for each way to split them into at most n deletions and at most m insertions. |
| Memory | 4 bytes for each point kept, in blocks that are never copied; 4 bytes for each line; and the script, 24 bytes a step and at most a step for each line of both lists. Never more than 32 MiB, whatever `Diff` is given. |

Two lists of 2000 lines that differ in three allocate about 130 KiB: the script, one block of points and the index of rounds. A table of every pair of lines would be 16 MiB. `TestInv_DiffWorkFollowsTheChange` holds that under 512 KiB. At the table's limit, 2048 lines against 2048 with nothing in common, `Diff` allocates about 16 MiB, as the table would. The most any call allocates is about 24 MiB: 16 lines against 262,128 with nothing in common, which is at both limits at once (17 MiB of points, 6 MiB of script, 1 MiB for the index of rounds). 262,144 lines against none allocate about 8 MiB. `TestInv_DiffAllocatesUnderItsBound` measures these and holds every call under 32 MiB.

## Laws and guards

| What | Test |
|---|---|
| Applying the script to the first list gives the second | `TestLaw_DiffScriptTurnsAIntoB` |
| No script is shorter | `TestLaw_DiffIsShortest` |
| It is the script the rule names: the one the table it replaced returned, and the one that trying every script picks on small lists | `FuzzDiff` |
| The table's limit, refused before any work | `TestInv_DiffAnswersTooBigPastMaxCells` |
| The limit on all the lines, and what any call allocates | `TestInv_DiffAllocatesUnderItsBound` |
| The work follows the change | `TestInv_DiffWorkFollowsTheChange` |
| Each round holds exactly the furthest points | `TestInv_DiffLayersHoldTheFurthestPoints` |

See [Invariants](Invariants) for where each came from.

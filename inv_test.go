package sley

// The bounds: every function answers "too big" (or "no match") at its
// limit rather than run on, and does no more work than its limit allows.

import (
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// allocated is how many bytes f allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// TestInv_DistanceRefusesLongStrings: a string of MaxDistanceRunes runes is
// compared, whatever it holds; one rune more is never within, even of
// itself; and a string too long in bytes is refused before it is read.
func TestInv_DistanceRefusesLongStrings(t *testing.T) {
	// At the limit, and as different as two strings can be: the whole table.
	a, b := strings.Repeat("a", MaxDistanceRunes), strings.Repeat("b", MaxDistanceRunes)
	if d, within := Distance(a, b, MaxDistanceRunes); d != MaxDistanceRunes || !within {
		t.Errorf("at the limit: Distance = %d, %v; want %d, true", d, within, MaxDistanceRunes)
	}
	// The limit is in runes, not bytes.
	wide := strings.Repeat("𝄞", MaxDistanceRunes)
	if d, within := Distance(wide, wide, 0); d != 0 || !within {
		t.Errorf("%d four-byte runes: Distance = %d, %v; want 0, true", MaxDistanceRunes, d, within)
	}
	for _, over := range []string{a + "a", wide + "𝄞", strings.Repeat("é", MaxDistanceRunes+1)} {
		for _, other := range []string{over, "a", ""} {
			if d, within := Distance(over, other, 5); d != 6 || within {
				t.Errorf("one rune over the limit: Distance = %d, %v; want 6, false", d, within)
			}
			if d, within := Distance(other, over, 5); d != 6 || within {
				t.Errorf("one rune over the limit, second: Distance = %d, %v; want 6, false", d, within)
			}
		}
	}
	huge := strings.Repeat("a", 64<<20)
	if n := testing.AllocsPerRun(5, func() { Distance(huge, huge, 5) }); n != 0 {
		t.Errorf("a 64 MiB string cost %v allocations; it must be refused unread", n)
	}
}

// TestInv_DistanceCutOffBoundsTheWork: asking "within 2?" of two strings
// at the size limit fills a band five cells wide, not the table, whether
// the strings are near or far.
func TestInv_DistanceCutOffBoundsTheWork(t *testing.T) {
	distinct := make([]rune, MaxDistanceRunes) // every rune different: the most to remember
	for i := range distinct {
		distinct[i] = rune(0x4e00 + i)
	}
	swapped := append([]rune{}, distinct...)
	swapped[500], swapped[501] = swapped[501], swapped[500]
	a, near, far := string(distinct), string(swapped), strings.Repeat("b", MaxDistanceRunes)

	if d, within := Distance(a, near, 2); d != 1 || !within {
		t.Fatalf("Distance(a, near, 2) = %d, %v; want 1, true", d, within)
	}
	if d, within := Distance(a, far, 2); d != 3 || within {
		t.Fatalf("Distance(a, far, 2) = %d, %v; want 3, false", d, within)
	}
	const band = 256 << 10 // the table would be (1025*1025) cells of 4 bytes: 4 MiB
	if n := allocated(func() { Distance(a, near, 2) }); n > band {
		t.Errorf("within 2 of a near string allocated %d bytes; the band needs under %d", n, band)
	}
	if n := allocated(func() { Distance(a, far, 2) }); n > band {
		t.Errorf("within 2 of a far string allocated %d bytes; the band needs under %d", n, band)
	}
}

// TestInv_DistanceEdgesOfTheCutOff: a negative cut-off is never within and
// gives 0; the largest cut-off there is doesn't overflow to a negative
// distance (it did: the first version answered max+1 for a string past the
// limit, which for the largest int is the smallest).
func TestInv_DistanceEdgesOfTheCutOff(t *testing.T) {
	if d, within := Distance("a", "a", -1); d != 0 || within {
		t.Errorf("Distance(a, a, -1) = %d, %v; want 0, false", d, within)
	}
	if d, within := Distance("a", "b", math.MinInt); d != 0 || within {
		t.Errorf("Distance(a, b, MinInt) = %d, %v; want 0, false", d, within)
	}
	if d, within := Distance("abc", "abd", math.MaxInt); d != 1 || !within {
		t.Errorf("Distance(abc, abd, MaxInt) = %d, %v; want 1, true", d, within)
	}
	long := strings.Repeat("a", MaxDistanceRunes+1)
	if d, within := Distance(long, long, math.MaxInt); d != math.MaxInt || within {
		t.Errorf("Distance(long, long, MaxInt) = %d, %v; want %d, false", d, within, math.MaxInt)
	}
	if d, within := Distance(strings.Repeat("a", 5000), "a", math.MaxInt); d != math.MaxInt || within {
		t.Errorf("Distance(longer, a, MaxInt) = %d, %v; want %d, false", d, within, math.MaxInt)
	}
}

// numbered is n different lines, each starting with prefix.
func numbered(prefix string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = prefix + strconv.Itoa(i)
	}
	return out
}

// TestInv_DiffAnswersTooBigPastMaxCells: Diff answers at the limit, for
// lists with nothing in common, and answers ErrTooBig one line past it
// without starting. The limit is on what is left between the lines both
// lists start and end with.
func TestInv_DiffAnswersTooBigPastMaxCells(t *testing.T) {
	const side = 2048 // side*side is MaxCells
	if side*side != MaxCells {
		t.Fatalf("this test assumes MaxCells is %d squared", side)
	}
	a, b := numbered("a", side), numbered("b", side)
	script, err := Diff(a, b)
	if err != nil || len(script) != 2*side {
		t.Fatalf("at the limit: %d steps, %v; want %d, nil", len(script), err, 2*side)
	}
	for i, e := range script { // nothing to keep: every deletion, then every insertion
		want := Edit{Delete, i, -1}
		if i >= side {
			want = Edit{Insert, -1, i - side}
		}
		if e != want {
			t.Fatalf("at the limit: step %d is %v, want %v", i, e, want)
		}
	}
	tooBig := func(name string, a, b []string) {
		t.Helper()
		if script, err := Diff(a, b); err != ErrTooBig || script != nil {
			t.Errorf("%s: %d steps, %v; want none, ErrTooBig", name, len(script), err)
		}
		if n := testing.AllocsPerRun(5, func() { Diff(a, b) }); n != 0 {
			t.Errorf("%s: %v allocations before answering ErrTooBig; want none", name, n)
		}
	}
	tooBig("one line over", append(numbered("a", side), "a+"), b)
	tooBig("one line over, second list", a, append(numbered("b", side), "b+"))

	// A short list against a long one.
	short, long := numbered("a", 64), numbered("b", MaxCells/64)
	if script, err := Diff(short, long); err != nil || len(script) != len(short)+len(long) {
		t.Errorf("64 lines against %d: %d steps, %v", len(long), len(script), err)
	}
	if script, err := Diff(long, short); err != nil || len(script) != len(short)+len(long) {
		t.Errorf("%d lines against 64: %d steps, %v", len(long), len(script), err)
	}
	tooBig("short against long, one over", short, append(numbered("b", MaxCells/64), "b+"))

	// What both lists start and end with doesn't count.
	same := make([]string, 100000)
	for i := range same {
		same[i] = "same"
	}
	wrap := func(middle []string) []string {
		return append(append(append([]string{}, same...), middle...), same...)
	}
	script, err = Diff(wrap(a), wrap(b))
	if err != nil || len(script) != 2*len(same)+2*side {
		t.Errorf("at the limit between a common start and end: %d steps, %v", len(script), err)
	}
	tooBig("one over between a common start and end", wrap(append(numbered("a", side), "a+")), wrap(b))
}

// TestInv_DiffWorkFollowsTheChange: two lists of 2000 lines that differ in
// three, near the start, the middle and the end, cost about what the
// script itself takes, not the 16 MiB table of 2000 by 2000.
func TestInv_DiffWorkFollowsTheChange(t *testing.T) {
	a := numbered("line ", 2000)
	b := append([]string{}, a...)
	b[1], b[1000], b[1998] = "changed", "changed", "changed"
	var script []Edit
	var err error
	n := allocated(func() { script, err = Diff(a, b) })
	if err != nil || edits(script) != 6 {
		t.Fatalf("Diff: %d edits, %v; want 6, nil", edits(script), err)
	}
	const limit = 512 << 10
	if n > limit {
		t.Errorf("three changed lines in 2000 allocated %d bytes; want under %d", n, limit)
	}
}

// TestInv_DiffLayersHoldTheFurthestPoints: what Diff's walk reads is what
// it is said to be. Layer d of the layers Diff builds holds, for each of
// its diagonals, exactly the furthest point whose two tails are at most d
// edits apart, by the textbook table of every pair of tails; and the first
// layer left out is the number of edits between the lists.
func TestInv_DiffLayersHoldTheFurthestPoints(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	for round := 0; round < 2000; round++ {
		x, y := randLines(r, 12, 2+round%3), randLines(r, 12, 2+round%3)
		n, m := len(x), len(y)
		// apart[u][v]: the edits between the last u lines of x and the last v of y.
		apart := make([][]int, n+1)
		for u := range apart {
			apart[u] = make([]int, m+1)
			for v := range apart[u] {
				switch {
				case u == 0 || v == 0:
					apart[u][v] = u + v
				case x[n-u] == y[m-v]:
					apart[u][v] = apart[u-1][v-1]
				default:
					apart[u][v] = 1 + min(apart[u-1][v], apart[u][v-1])
				}
			}
		}
		layers, d := reaches(x, y)
		if d != apart[n][m] {
			t.Fatalf("reaches(%q, %q) stops at layer %d; the lists are %d edits apart", x, y, d, apart[n][m])
		}
		for e := 0; e < d; e++ {
			lo, hi := layers.span(e)
			for k := lo; k <= hi; k += 2 {
				want := -1
				for u := max(k, 0); u <= n && u-k <= m; u++ {
					if apart[u][u-k] <= e {
						want = u
					}
				}
				i := int(layers.start[e]) + (k-lo)/2
				if got := int(layers.far[i/reachBlock][i%reachBlock]); got != want {
					t.Fatalf("reaches(%q, %q): layer %d, diagonal %d holds %d; the furthest point within %d edits is %d", x, y, e, k, got, e, want)
				}
			}
		}
	}
}

// TestInv_AlignAnswersTooBigPastMaxCells: Align answers at the limit, asking
// for each score once; one element past it, or with a negative length, it
// answers ErrTooBig without asking for a score or allocating; and an empty
// list is no pairs at once, however long the other is said to be (the
// first version made two slices for every element of the first list
// whatever the second held: 224 MB for four million elements against
// none, and no bound at all on a longer one).
func TestInv_AlignAnswersTooBigPastMaxCells(t *testing.T) {
	const side = 2048
	if side*side != MaxCells {
		t.Fatalf("this test assumes MaxCells is %d squared", side)
	}
	asked := 0
	diagonal := func(i, j int) int {
		asked++
		if i == j {
			return 1
		}
		return 0
	}
	pairs, err := Align(side, side, diagonal)
	if err != nil || len(pairs) != side || asked != MaxCells {
		t.Fatalf("at the limit: %d pairs, %v, %d scores asked for; want %d, nil, %d", len(pairs), err, asked, side, MaxCells)
	}
	for i, p := range pairs {
		if p != (Pair{i, i}) {
			t.Fatalf("at the limit: pair %d is %v", i, p)
		}
	}
	never := func(i, j int) int {
		t.Errorf("score(%d, %d) was asked for", i, j)
		return 1
	}
	for _, c := range []struct {
		name string
		n, m int
		want error
	}{
		{"one over", side + 1, side, ErrTooBig},
		{"one over, second list", side, side + 1, ErrTooBig},
		{"short against long, one over", 64, MaxCells/64 + 1, ErrTooBig},
		{"the largest lists there are", math.MaxInt, math.MaxInt, ErrTooBig},
		{"a negative length", -1, 3, ErrTooBig},
		{"a negative length, second list", 3, -1, ErrTooBig},
		{"an empty first list", 0, math.MaxInt, nil},
		{"an empty second list", math.MaxInt, 0, nil},
		{"two empty lists", 0, 0, nil},
	} {
		if pairs, err := Align(c.n, c.m, never); err != c.want || pairs != nil {
			t.Errorf("%s: Align(%d, %d) = %v, %v; want none, %v", c.name, c.n, c.m, pairs, err, c.want)
		}
		if n := testing.AllocsPerRun(5, func() { Align(c.n, c.m, never) }); n != 0 {
			t.Errorf("%s: Align(%d, %d) cost %v allocations; want none", c.name, c.n, c.m, n)
		}
	}
	if pairs, err := Align(64, MaxCells/64, diagonal); err != nil || len(pairs) != 64 {
		t.Errorf("short against long: %d pairs, %v; want 64, nil", len(pairs), err)
	}
}

// TestInv_AlignKeepsOneByteAPair: at the limit Align allocates a byte for
// each pair of elements and two rows of totals, not a table of totals (the
// first version's tables took 52 MiB).
func TestInv_AlignKeepsOneByteAPair(t *testing.T) {
	const side = 2048
	n := allocated(func() {
		Align(side, side, func(i, j int) int { return (i + j) % 3 })
	})
	if limit := uint64(MaxCells + MaxCells/4); n > limit {
		t.Errorf("Align at the limit allocated %d bytes; want under %d", n, limit)
	}
}

// TestInv_WikiQuotesTheExamples: every Go snippet in the wiki and the
// README is, line for line, part of a runnable example in
// doc_examples_test.go or of the package's own source, so `go test`
// checks what the pages show and a signature can't drift.
func TestInv_WikiQuotesTheExamples(t *testing.T) {
	examples, err := os.ReadFile("doc_examples_test.go")
	if err != nil {
		t.Fatal(err)
	}
	// An example's body is indented once; a page quotes it flush left.
	quotable := []string{string(examples), strings.ReplaceAll("\n"+string(examples), "\n\t", "\n")}
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range sources {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		quotable = append(quotable, string(src))
	}
	pages, err := filepath.Glob("docs/wiki/*.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("README.md"); err == nil {
		pages = append(pages, "README.md")
	}
	snippet := regexp.MustCompile("(?s)```go\n(.*?)\n```")
	found := 0
	for _, page := range pages {
		text, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range snippet.FindAllStringSubmatch(string(text), -1) {
			found++
			quoted := false
			for _, q := range quotable {
				quoted = quoted || strings.Contains(q, m[1])
			}
			if !quoted {
				t.Errorf("%s has a Go snippet that is neither in doc_examples_test.go nor in the package's source:\n%s", page, m[1])
			}
		}
	}
	if found == 0 {
		t.Error("no Go snippet found in docs/wiki: the pages must quote the examples")
	}
}

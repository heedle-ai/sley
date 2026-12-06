package sley

// The bounds: every function answers "too big" (or "no match") at its
// limit rather than run on, and does no more work than its limit allows.

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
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

// TestInv_DistanceTellsInvalidBytesApart: a byte that isn't valid UTF-8 is
// one rune of its own, equal to the same byte and to nothing else, so
// Distance is zero only for strings that are the same bytes.
func TestInv_DistanceTellsInvalidBytesApart(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"\xff", "\xff", 0},
		{"\xff", "\xfe", 1},
		{"\xff", "\uFFFD", 1},       // not the rune it is usually read as
		{"a\xffb", "ab", 1},         // one rune, though no rune
		{"\xff\xfe", "\xfe\xff", 1}, // and it swaps like one
		{"\xc3", "é", 1},            // half an é is one rune, and so is é
		{"\xc3\xa9", "é", 0},        // both halves are é
	} {
		if d := distanceOf(t, c.a, c.b); d != c.want {
			t.Errorf("Distance(%q, %q) = %d, want %d", c.a, c.b, d, c.want)
		}
	}
	// Such bytes count one each against the size limit, as they always did.
	if _, within := Distance(strings.Repeat("\xff", MaxDistanceRunes), strings.Repeat("\xff", MaxDistanceRunes), 0); !within {
		t.Errorf("%d invalid bytes aren't within 0 of themselves", MaxDistanceRunes)
	}
	if _, within := Distance(strings.Repeat("\xff", MaxDistanceRunes+1), strings.Repeat("\xff", MaxDistanceRunes+1), 0); within {
		t.Errorf("%d invalid bytes are past the size limit, and must not be within", MaxDistanceRunes+1)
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
// lists start and end with. (The other limit, on all the lines together,
// is TestInv_DiffAllocatesUnderItsBound's.)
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
	same := make([]string, 50000)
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

// TestInv_DiffAllocatesUnderItsBound: no call to Diff allocates more than
// 32 MiB. The table is bounded by MaxCells, but the script has a step for
// every line whatever the table, so the two lists together are bounded
// too: at maxDiffLines Diff answers, for the shapes that cost most, and
// one line past it answers ErrTooBig without allocating, even where the
// table would be empty.
func TestInv_DiffAllocatesUnderItsBound(t *testing.T) {
	const limit = 32 << 20
	if maxDiffLines != MaxCells/16 {
		t.Fatalf("maxDiffLines is %d; the wiki says MaxCells/16, %d", maxDiffLines, MaxCells/16)
	}
	same := make([]string, maxDiffLines/2+1)
	for i := range same {
		same[i] = "same"
	}
	most := uint64(0)
	for _, c := range []struct {
		name string
		a, b []string
	}{
		{"all the lines against none", numbered("a", maxDiffLines), nil},
		{"none against all the lines", nil, numbered("b", maxDiffLines)},
		{"all the lines but one against one", numbered("a", maxDiffLines-1), []string{"b"}},
		{"a list against itself", same[:maxDiffLines/2], same[:maxDiffLines/2]},
		{"the widest table", numbered("a", 2048), numbered("b", 2048)},
		{"the longest table", numbered("a", 16), numbered("b", maxDiffLines-16)},
		{"the longest table, the other way", numbered("a", maxDiffLines-16), numbered("b", 16)},
		{"64 lines against 65,536", numbered("a", 64), numbered("b", MaxCells/64)},
	} {
		var script []Edit
		var err error
		n := allocated(func() { script, err = Diff(c.a, c.b) })
		if err != nil || len(script) == 0 {
			t.Errorf("%s: %d steps, %v; want an answer", c.name, len(script), err)
		}
		if n > limit {
			t.Errorf("%s: allocated %d bytes; want at most %d", c.name, n, limit)
		}
		most = max(most, n)
		t.Logf("%-36s %8d KiB", c.name, n>>10)
	}
	// The wiki's figure is the most any of these costs, to the next MiB.
	if most>>20 != 24 {
		t.Errorf("the most any shape allocated is %d MiB; Diff.md says about 24", most>>20)
	}
	for _, c := range []struct {
		name string
		a, b []string
	}{
		{"one line too many against none", numbered("a", maxDiffLines+1), nil},
		{"none against one line too many", nil, numbered("b", maxDiffLines+1)},
		{"one line too many between them", numbered("a", maxDiffLines), []string{"b"}},
		{"a list too long against itself", same, same},
	} {
		if script, err := Diff(c.a, c.b); err != ErrTooBig || script != nil {
			t.Errorf("%s: %d steps, %v; want none, ErrTooBig", c.name, len(script), err)
		}
		if n := testing.AllocsPerRun(5, func() { Diff(c.a, c.b) }); n != 0 {
			t.Errorf("%s: %v allocations before answering ErrTooBig; want none", c.name, n)
		}
	}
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

// TestInv_ScoreReadsOnlyItsLimits: a pattern of MaxPattern runes is
// matched and one rune more matches nothing; only the first MaxText runes
// of a text are searched; and neither a pattern too long in bytes nor the
// rest of a long text is ever read.
func TestInv_ScoreReadsOnlyItsLimits(t *testing.T) {
	// At both limits, with every rune the same: the most ways to match.
	pattern, text := strings.Repeat("a", MaxPattern), strings.Repeat("a", MaxText)
	score, positions := Score(pattern, text)
	if want := 16 + 8 + (MaxPattern-1)*(16+12); score != want || len(positions) != MaxPattern || positions[0] != 0 || positions[MaxPattern-1] != MaxPattern-1 {
		t.Errorf("at the limits: Score = %d, %v; want %d for the run at the start", score, positions, want)
	}
	if score, positions := Score(pattern+"a", text); score != 0 || positions != nil {
		t.Errorf("a pattern one rune over the limit: Score = %d, %v; want 0, none", score, positions)
	}
	// The limits are in runes, not bytes.
	if score, positions := Score(strings.Repeat("𝄞", MaxPattern), strings.Repeat("𝄞", MaxText)); score == 0 || len(positions) != MaxPattern {
		t.Errorf("%d four-byte runes: Score = %d, %v", MaxPattern, score, positions)
	}
	long := strings.Repeat("a", MaxText-1)
	if score, positions := Score("b", long+"b"); score == 0 || positions[0] != MaxText-1 {
		t.Errorf("the last rune within the limit: Score = %d, %v; want a match at %d", score, positions, MaxText-1)
	}
	if score, positions := Score("b", long+"ab"); score != 0 || positions != nil {
		t.Errorf("the first rune past the limit: Score = %d, %v; want 0, none", score, positions)
	}

	// Runes of every width either side of the limit, and bytes that are no
	// rune at all: the first MaxText runes are found by cutting the text's
	// bytes, and the cut must never change them.
	for _, c := range []struct{ pattern, text string }{
		{"b", strings.Repeat("𝄞", MaxText-1) + "b"},
		{"b", strings.Repeat("𝄞", MaxText) + "b"},
		{"𝄢", strings.Repeat("𝄞", MaxText-1) + "𝄢"}, // the last rune within the limit ends on the last byte read
		{"𝄢", strings.Repeat("𝄞", MaxText) + "𝄢"},
		{"𝄞", strings.Repeat("a", MaxText-1) + "𝄞"},
		{"𝄞", strings.Repeat("a", MaxText) + "𝄞"},
		{"é", strings.Repeat("a", utf8.UTFMax*MaxText-1) + "é"},
		{"é𝄞", strings.Repeat("é𝄞a", MaxText/3) + "é𝄞"},
		{"\xff", strings.Repeat("\xf0\x9d", MaxText/2-1) + "\xf0\x9d\x84"},
		{"ab", strings.Repeat("日", MaxText-2) + "a\xf0b" + strings.Repeat("ab", 2000)},
	} {
		score, positions := Score(c.pattern, c.text)
		if wantScore, want := refScore(c.pattern, c.text); score != wantScore || !slices.Equal(positions, want) {
			t.Errorf("Score(%q, a text of %d bytes) = %d, %v; reading the whole text gives %d, %v", c.pattern, len(c.text), score, positions, wantScore, want)
		}
	}

	huge := strings.Repeat("a", 64<<20)
	if n := testing.AllocsPerRun(5, func() { Score(huge, "a") }); n != 0 {
		t.Errorf("a 64 MiB pattern cost %v allocations; it must be refused unread", n)
	}
	const tables = 1 << 20 // two tables of MaxPattern by MaxText cells of 4 bytes are 512 KiB
	if n := allocated(func() { Score(pattern, huge) }); n > tables {
		t.Errorf("a 64 MiB text allocated %d bytes; only its first %d runes may be read, under %d bytes", n, MaxText, tables)
	}
}

// TestInv_RankAnswersTooBigPastItsLimits: Rank answers for MaxDocs
// documents and for MaxRankBytes of query, IDs and text together, and
// answers ErrTooBig for one document or one byte more, without reading
// any of it.
func TestInv_RankAnswersTooBigPastItsLimits(t *testing.T) {
	tooBig := func(name, query string, docs []Doc) {
		t.Helper()
		if hits, err := Rank(query, docs, 0); err != ErrTooBig || hits != nil {
			t.Errorf("%s: Rank = %d hits, %v; want none, ErrTooBig", name, len(hits), err)
		}
		if n := testing.AllocsPerRun(3, func() { Rank(query, docs, 0) }); n != 0 {
			t.Errorf("%s: %v allocations before answering ErrTooBig; want none", name, n)
		}
	}
	docs := make([]Doc, MaxDocs+1)
	for i := range docs {
		docs[i] = Doc{strconv.Itoa(i), "tiles in lisbon"}
	}
	if hits, err := Rank("tiles", docs[:MaxDocs], 0); err != nil || len(hits) != MaxDocs {
		t.Errorf("%d documents: %d hits, %v; want them all", MaxDocs, len(hits), err)
	}
	tooBig("one document over", "tiles", docs)

	// Exactly MaxRankBytes: a query, an ID and the rest in one text.
	query, id := "tiles lisbon", "the-id"
	text := strings.Repeat("tiles in lisbon ", MaxRankBytes/16)[:MaxRankBytes-len(query)-len(id)]
	if hits, err := Rank(query, []Doc{{id, text}}, 0); err != nil || len(hits) != 1 {
		t.Errorf("%d bytes in all: %d hits, %v; want 1, nil", MaxRankBytes, len(hits), err)
	}
	tooBig("one byte of text over", query, []Doc{{id, text + "x"}})
	tooBig("one byte of ID over", query, []Doc{{id + "x", text}})
	tooBig("one byte of query over", query+"x", []Doc{{id, text}})
	tooBig("one byte over, in a second document", query, []Doc{{id, text}, {"", "x"}})
	tooBig("a query too big on its own", strings.Repeat("a ", MaxRankBytes/2)+"a", nil)
	tooBig("IDs too big on their own", "a", []Doc{{strings.Repeat("i", MaxRankBytes), ""}, {"i", ""}})
}

// TestInv_RankWorkFollowsTheText: Rank reads each document once and keeps
// only counts. Sixteen megabytes of one-letter words, the most words a
// text can hold, cost a few kilobytes (the first version made a lower-case
// copy and slices of eight million words, allocating 960 MB). And ten
// thousand documents cost little more than one when the query is long and
// none holds a word of it (the first version asked every document about
// every word of the query, half a billion look-ups here: 3.7 s against
// 45 ms, and no limit on the query to stop it being longer).
func TestInv_RankWorkFollowsTheText(t *testing.T) {
	text := strings.Repeat("a b ", (MaxRankBytes-8)/4)
	var hits []Hit
	var err error
	n := allocated(func() { hits, err = Rank("b c", []Doc{{"one", text}}, 0) })
	if err != nil || len(hits) != 1 {
		t.Fatalf("Rank = %v, %v; want one hit", hits, err)
	}
	const limit = 64 << 10
	if n > limit {
		t.Errorf("a text of %d words allocated %d bytes; want under %d", len(text)/2, n, limit)
	}
	// The same of a query: a word said four million times is one word.
	query, half := strings.Repeat("b c ", MaxRankBytes/8), strings.Repeat("a b ", MaxRankBytes/8-2)
	n = allocated(func() { hits, err = Rank(query, []Doc{{"one", half}}, 0) })
	if err != nil || len(hits) != 1 {
		t.Fatalf("Rank = %v, %v; want one hit", hits, err)
	}
	if n > limit {
		t.Errorf("a query of %d words, two of them different, allocated %d bytes; want under %d", len(query)/2, n, limit)
	}

	var long strings.Builder // a query of 50,000 different words
	for i := 0; i < 50000; i++ {
		long.WriteString("q" + strconv.Itoa(i) + " ")
	}
	docs := make([]Doc, MaxDocs)
	for i := range docs {
		docs[i] = Doc{strconv.Itoa(i), "tiles in lisbon"}
	}
	least := func(docs []Doc) time.Duration { // the least of three: one slow run in three is the machine's doing
		best := time.Duration(math.MaxInt64)
		for range 3 {
			start := time.Now()
			if hits, err := Rank(long.String(), docs, 0); err != nil || hits != nil {
				t.Fatalf("Rank = %d hits, %v; want none", len(hits), err)
			}
			best = min(best, time.Since(start))
		}
		return best
	}
	one, all := least(docs[:1]), least(docs)
	if all > 5*one+250*time.Millisecond {
		t.Errorf("%d documents took %v and one took %v: the work must follow the text, not documents times query words", MaxDocs, all, one)
	}
}

// TestInv_RankIsTheSameOnEveryPlatform: these scores are the same bits on
// linux/amd64, linux/arm64 and darwin/arm64. The first corpus is the one
// that told the platforms apart: five documents that all hold the word,
// for which math.Log(1 + 0.5/5.5) ends ...21 on amd64 and ...20 on arm64,
// so the first version's scores differed in the last bit for four of the
// five.
func TestInv_RankIsTheSameOnEveryPlatform(t *testing.T) {
	type hit struct {
		id   string
		bits uint64
	}
	check := func(query string, docs []Doc, want []hit) {
		t.Helper()
		hits, err := Rank(query, docs, 0)
		if err != nil || len(hits) != len(want) {
			t.Fatalf("Rank(%q) = %v, %v; want %d hits", query, hits, err, len(want))
		}
		for i, h := range hits {
			if h.ID != want[i].id || math.Float64bits(h.Score) != want[i].bits {
				t.Errorf("Rank(%q) on %s/%s: hit %d is %s %#016x (%v); want %s %#016x", query, runtime.GOOS, runtime.GOARCH, i, h.ID, math.Float64bits(h.Score), h.Score, want[i].id, want[i].bits)
			}
		}
	}
	check("tiles", []Doc{{"a", "tiles"}, {"b", "tiles in lisbon"}, {"c", "more tiles"}, {"d", "tiles tiles"}, {"e", "the tiles of porto"}}, []hit{
		{"d", 0x3fc01130be2ae0c1},
		{"a", 0x3fbd41b0a2df4531},
		{"c", 0x3fb7e79fef398cd4},
		{"b", 0x3fb4354a8055995c},
		{"e", 0x3fb180708600fdf6},
	})
	check("Lisbon TILES tiles guide", []Doc{
		{"lisbon-tiles", "Tiles in Lisbon: the best azulejo museums"},
		{"porto-weather", "Weather in Porto this week"},
		{"lisbon-food", "Lisbon food guide, with a note on tiles and more tiles"},
		{"tile-making", "How tiles are made: clay, glaze, kiln. Tiles, tiles, tiles."},
		{"lisbon-trams", "Tram 28 crosses Lisbon from Martim Moniz to Campo de Ourique"},
		{"empty", ""},
		{"café", "Um café em Lisboa, perto dos azulejos (tiles) da estação"},
	}, []hit{
		{"lisbon-food", 0x4006b04ca90b0822},
		{"lisbon-tiles", 0x3ff750dc3386787c},
		{"tile-making", 0x3feda365ab4ed817},
		{"lisbon-trams", 0x3fe6874045c81e45},
		{"café", 0x3fe06bd401822b9e},
	})
}

// TestInv_LnIsTheSameOnEveryPlatform: the logarithm Rank uses gives these
// bits everywhere. The first table is by documents and documents holding
// the word, as Rank asks; the second by the number itself, with the
// square root of two, where the reduction changes over.
func TestInv_LnIsTheSameOnEveryPlatform(t *testing.T) {
	for _, c := range []struct {
		docs, holding int
		want          uint64
	}{
		{1, 0, 0x3ff62e42fefa39ef},
		{1, 1, 0x3fd269621134db92},
		{2, 1, 0x3fe62e42fefa39ef},
		{3, 1, 0x3fef62f40794a7ba},
		{5, 5, 0x3fb64660aa8ce621}, // ...20 by math.Log on arm64
		{7, 3, 0x3fea74269f84330e},
		{10, 2, 0x3ff7b4a6f68dfe5c},
		{12, 12, 0x3fa414bcc0a3665d},
		{50, 1, 0x400c35fc81b90df6},
		{100, 37, 0x3fefb47762c7d092},
		{1000, 17, 0x40102fabd33c45bf},
		{4096, 1, 0x401fa6723dab72b6},
		{9999, 5000, 0x3fe62d714a92072f},
		{10000, 0, 0x4023cea306eb7be0},
		{10000, 1, 0x40219c25b795db7f},
		{10000, 10000, 0x3f0a366214537e82},
	} {
		x := 1 + (float64(c.docs)-float64(c.holding)+0.5)/(float64(c.holding)+0.5)
		if got := math.Float64bits(ln(x)); got != c.want {
			t.Errorf("%s/%s: ln for %d of %d documents is %#016x; want %#016x", runtime.GOOS, runtime.GOARCH, c.holding, c.docs, got, c.want)
		}
	}
	for _, c := range []struct{ x, want uint64 }{
		{0x3ff0000000000000, 0x0000000000000000}, // 1
		{0x4000000000000000, 0x3fe62e42fefa39ef}, // 2
		{0x3ff6a09e667f3bcd, 0x3fd62e42fefa39f0}, // the square root of 2
		{0x3ff8000000000000, 0x3fd9f323ecbf984c}, // 1.5
		{0x4008000000000000, 0x3ff193ea7aad030a}, // 3
		{0x4010000000000000, 0x3ff62e42fefa39ef}, // 4
		{0x4090000000000000, 0x401bb9d3beb8c86b}, // 1024
		{0x40d3884000000000, 0x4023ce9c7952f6cc}, // 20001
		{0x41e6a09e667f3bcd, 0x4035d589f2fe5108}, // the square root of 2, times 2 to the 31: ...07 if the reduction changed over one number later
	} {
		if got := math.Float64bits(ln(math.Float64frombits(c.x))); got != c.want {
			t.Errorf("%s/%s: ln(%v) is %#016x; want %#016x", runtime.GOOS, runtime.GOARCH, math.Float64frombits(c.x), got, c.want)
		}
	}
}

// TestInv_LnAgreesWithMathLog: ln is the logarithm. Over the numbers Rank
// asks for (every count of holders for up to 200 documents, for MaxDocs,
// and for a spread between) it is within one unit in the last place of
// math.Log on every platform; and on amd64, where math.Log is assembly
// that rounds after every operation as ln does, it is math.Log to the bit.
// So on amd64 Rank's scores are those of the first version, which called
// math.Log. (Run once over all 50,015,000 such numbers: no difference on
// amd64; on arm64 601,947 differ, each by one unit.)
func TestInv_LnAgreesWithMathLog(t *testing.T) {
	checked := 0
	check := func(x float64) {
		got, want := math.Float64bits(ln(x)), math.Float64bits(math.Log(x))
		apart := max(got, want) - min(got, want)
		if apart > 1 || (runtime.GOARCH == "amd64" && apart != 0) {
			t.Fatalf("%s: ln(%v) = %#016x, math.Log gives %#016x", runtime.GOARCH, x, got, want)
		}
		checked++
	}
	for docs := 1; docs <= MaxDocs; docs++ {
		if docs > 200 && docs != MaxDocs && docs%97 != 0 {
			continue
		}
		for holding := 0; holding <= docs; holding++ {
			check(1 + (float64(docs)-float64(holding)+0.5)/(float64(holding)+0.5))
		}
	}
	for _, x := range []float64{1, 2, math.Sqrt2, 1.5, 3, 1024, 20001} {
		check(x)
	}
	if checked < 500000 {
		t.Errorf("only %d logarithms checked", checked)
	}
}

// TestInv_NoFusedMultiplyAdd: the compiler builds this package without a
// single fused multiply-add, for arm64 and for amd64 at the level that has
// them. A fused multiply-add rounds once where a multiplication and an
// addition round twice, so code with one gives other answers than code
// without. Every product in Rank and ln is wrapped in float64() to forbid
// it; this checks none was missed, and that none is added later.
func TestInv_NoFusedMultiplyAdd(t *testing.T) {
	fused := regexp.MustCompile(`\bV?FN?M(ADD|SUB)[0-9A-Z]*\b`)
	// What the compiler prints for math.Log on arm64, and for a*b+c on amd64 v3.
	for _, line := range []string{"FMADDD\tF7, F6, F5, F6", "FNMSUBD\tF1, F3, F5, F3", "VFMADD231SD\tX2, X1, X0"} {
		if !fused.MatchString(line) {
			t.Fatalf("the pattern doesn't know %q for a fused multiply-add", line)
		}
	}
	for _, target := range [][]string{{"GOARCH=arm64"}, {"GOARCH=amd64", "GOAMD64=v3"}} {
		build := exec.Command("go", "build", "-gcflags=-S", "-o", os.DevNull, ".")
		build.Env = append(append(os.Environ(), "GOOS=linux", "CGO_ENABLED=0", "GOFLAGS="), target...)
		listing, err := build.CombinedOutput()
		if err != nil {
			t.Fatalf("go build for %v: %v\n%s", target, err, listing)
		}
		for _, function := range []string{".ln STEXT", ".Rank STEXT"} {
			if !bytes.Contains(listing, []byte(function)) {
				t.Fatalf("go build -gcflags=-S for %v printed no listing of %q", target, function)
			}
		}
		for _, line := range strings.Split(string(listing), "\n") {
			if fused.MatchString(line) {
				t.Errorf("%v: a fused multiply-add: %s", target, strings.TrimSpace(line))
			}
		}
	}
}

// TestInv_StandardLibraryOnly: sley depends on nothing outside Go's
// standard library, tests included (asked of the toolchain with go list).
func TestInv_StandardLibraryOnly(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "./...").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Fields(string(out)) {
		// The package itself and its test variants ("…/sley […]", "…/sley_test", "…/sley.test").
		if p != "github.com/heedle-ai/sley" && !strings.HasPrefix(p, "github.com/heedle-ai/sley_test") && !strings.HasPrefix(p, "github.com/heedle-ai/sley.test") && !strings.HasPrefix(p, "[") {
			t.Errorf("non-standard dependency: %s", p)
		}
	}
}

// The signatures other modules build against. This doesn't compile if one
// changes.
var (
	_ func(a, b string, max int) (d int, within bool)          = Distance
	_ func(a, b []string) ([]Edit, error)                      = Diff
	_ func(n, m int, score func(i, j int) int) ([]Pair, error) = Align
	_ func(pattern, text string) (score int, positions []int)  = Score
	_ func(query string, docs []Doc, limit int) ([]Hit, error) = Rank
	_ error                                                    = ErrTooBig
	_                                                          = Edit{Op: Op(0), A: 0, B: 0}
	_                                                          = Pair{A: 0, B: 0}
	_                                                          = Doc{ID: "", Text: ""}
	_                                                          = Hit{ID: "", Score: 0.0}
)

// TestInv_ExportedNamesAreFrozen: the package exports exactly the names
// frozen in roadmap 12.1, with the limits and the Op values they had.
// Nothing is renamed or removed, and nothing is added unnoticed: Assign
// goes in only if roadmap 12.2 turns out to need it, and then here too.
func TestInv_ExportedNamesAreFrozen(t *testing.T) {
	want := strings.Fields("Align Delete Diff Distance Doc Edit ErrTooBig Hit Insert Keep MaxCells MaxDistanceRunes MaxDocs MaxPattern MaxRankBytes MaxText Op Pair Rank Score")
	pkgs, err := parser.ParseDir(token.NewFileSet(), ".", func(f fs.FileInfo) bool { return !strings.HasSuffix(f.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, file := range pkgs["sley"].Files {
		for name, object := range file.Scope.Objects {
			if ast.IsExported(name) && object.Kind != ast.Bad {
				got = append(got, name)
			}
		}
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv != nil && f.Name.IsExported() {
				got = append(got, "method "+f.Name.Name)
			}
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("the package exports %v; the frozen names are %v", got, want)
	}
	if Keep != 0 || Delete != 1 || Insert != 2 {
		t.Errorf("Keep, Delete, Insert = %d, %d, %d; frozen as 0, 1, 2", Keep, Delete, Insert)
	}
	if MaxDistanceRunes != 1024 || MaxCells != 4<<20 || MaxPattern != 64 || MaxText != 1024 || MaxDocs != 10000 || MaxRankBytes != 16<<20 {
		t.Error("a limit has changed; they are frozen with the signatures")
	}
	if ErrTooBig == nil || ErrTooBig.Error() != "sley: input too big" {
		t.Errorf("ErrTooBig = %v", ErrTooBig)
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

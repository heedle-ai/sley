package sley

// The laws each function must keep, as property tests: every law is tried
// on a few thousand inputs drawn from a fixed seed, so a failure repeats.
// They are the package's specification. A change that breaks one is wrong,
// not the test.

import (
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// Alphabets to draw from. Two or three letters make strings that are
// nearly alike, where ties, swaps and repeats live; the last has runes of
// one, two, three and four bytes.
var alphabets = [][]rune{
	[]rune("ab"),
	[]rune("abc"),
	[]rune("abcdefgh"),
	[]rune("aé日𝄞 -A"),
}

// byteAlphabets are for strings that needn't be UTF-8: letters, bytes that
// are never part of UTF-8, the two bytes of é and the three of U+FFFD, so a
// string may hold whole runes, halves of them, and the rune an invalid byte
// is usually read as.
var byteAlphabets = [][]rune{
	{'a', 0xff, 0xfe},
	{'a', 0xff, 0xc3, 0xa9, 0xef, 0xbf, 0xbd},
}

// bytesOf is the string whose bytes are s: each element of s is one byte.
func bytesOf(s []rune) string {
	out := make([]byte, len(s))
	for i, b := range s {
		out[i] = byte(b)
	}
	return string(out)
}

// distance is the true distance: Distance with a cut-off nothing reaches.
func distance(t *testing.T, a, b []rune) int {
	t.Helper()
	return distanceOf(t, string(a), string(b))
}

// distanceOf is distance for strings as they are, UTF-8 or not.
func distanceOf(t *testing.T, a, b string) int {
	t.Helper()
	d, within := Distance(a, b, MaxDistanceRunes)
	if !within {
		t.Fatalf("Distance(%q, %q, %d) isn't within", a, b, MaxDistanceRunes)
	}
	return d
}

// edited is s after up to n random single edits.
func edited(r *rand.Rand, alphabet, s []rune, n int) []rune {
	s = append([]rune{}, s...)
	for range r.Intn(n + 1) {
		i := r.Intn(len(s) + 1)
		switch op := r.Intn(4); {
		case op == 0 || len(s) == 0:
			s = append(s[:i], append([]rune{alphabet[r.Intn(len(alphabet))]}, s[i:]...)...)
		case op == 1 && i < len(s):
			s = append(s[:i], s[i+1:]...)
		case op == 2 && i < len(s):
			s[i] = alphabet[r.Intn(len(alphabet))]
		case i+1 < len(s):
			s[i], s[i+1] = s[i+1], s[i]
		}
	}
	return s
}

// TestLaw_DistanceIsAMetric: zero only for equal strings, symmetric, and
// the triangle inequality. The last is what tells this distance from the
// cheaper "optimal string alignment", which breaks it on ca, ac, abc. The
// law is over strings, byte for byte: it holds for strings that aren't
// UTF-8 as well, where a byte that is no rune is one rune of its own.
func TestLaw_DistanceIsAMetric(t *testing.T) {
	checkStrings := func(a, b, c string) {
		t.Helper()
		ab, ba, bc, ac := distanceOf(t, a, b), distanceOf(t, b, a), distanceOf(t, b, c), distanceOf(t, a, c)
		if (ab == 0) != (a == b) {
			t.Fatalf("Distance(%q, %q) = %d: zero must mean equal", a, b, ab)
		}
		if ab != ba {
			t.Fatalf("Distance(%q, %q) = %d, but %d the other way round", a, b, ab, ba)
		}
		if ac > ab+bc {
			t.Fatalf("triangle: Distance(%q, %q) = %d, more than %d by way of %q (%d + %d)", a, c, ac, ab+bc, b, ab, bc)
		}
	}
	check := func(a, b, c []rune) {
		t.Helper()
		checkStrings(string(a), string(b), string(c))
	}
	check([]rune("ca"), []rune("ac"), []rune("abc"))
	// Bytes that aren't UTF-8: each is one rune, equal only to itself.
	checkStrings("\xff", "\xfe", "\uFFFD")
	rb := rand.New(rand.NewSource(11))
	for n := 0; n < 4000; n++ {
		alphabet := byteAlphabets[n%len(byteAlphabets)]
		a := randRunes(rb, alphabet, 12)
		b, c := randRunes(rb, alphabet, 12), randRunes(rb, alphabet, 12)
		if n%2 == 0 {
			b = edited(rb, alphabet, a, 3)
			c = edited(rb, alphabet, b, 3)
		}
		checkStrings(bytesOf(a), bytesOf(b), bytesOf(c))
		checkStrings(bytesOf(a), bytesOf(a), bytesOf(b))
	}
	r := rand.New(rand.NewSource(1))
	for n := 0; n < 4000; n++ {
		alphabet := alphabets[n%len(alphabets)]
		a := randRunes(r, alphabet, 12)
		b, c := randRunes(r, alphabet, 12), randRunes(r, alphabet, 12)
		if n%2 == 0 { // near one another, as a misspelling is
			b = edited(r, alphabet, a, 3)
			c = edited(r, alphabet, b, 3)
		}
		check(a, b, c)
		check(a, a, b)
	}
}

// TestLaw_DistanceCutOffAgrees: for every cut-off, within says exactly
// whether the true distance is at most the cut-off, and d is the true
// distance when it is and the cut-off plus one when it isn't.
func TestLaw_DistanceCutOffAgrees(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for n := 0; n < 3000; n++ {
		alphabet := alphabets[n%len(alphabets)]
		a := randRunes(r, alphabet, 20)
		b := edited(r, alphabet, a, 6)
		if n%3 == 0 {
			b = randRunes(r, alphabet, 20)
		}
		full := distance(t, a, b)
		for cut := 0; cut <= full+2; cut++ {
			d, within := Distance(string(a), string(b), cut)
			if wantD, want := min(full, cut+1), full <= cut; d != wantD || within != want {
				t.Fatalf("Distance(%q, %q, %d) = %d, %v; the true distance is %d, so want %d, %v", string(a), string(b), cut, d, within, full, wantD, want)
			}
		}
	}
}

// replay applies a script to a, checking on the way that it is a script
// for a and b at all: every line of a kept or deleted, every line of b
// kept or inserted, each in order and once, and only equal lines kept.
func replay(t *testing.T, a, b []string, script []Edit) []string {
	t.Helper()
	var out []string
	i, j := 0, 0
	for n, e := range script {
		switch e.Op {
		case Keep:
			if e.A != i || e.B != j || i >= len(a) || j >= len(b) || a[i] != b[j] {
				t.Fatalf("step %d of %v keeps (%d, %d) at (%d, %d) of %q and %q", n, script, e.A, e.B, i, j, a, b)
			}
			out = append(out, a[i])
			i, j = i+1, j+1
		case Delete:
			if e.A != i || e.B != -1 || i >= len(a) {
				t.Fatalf("step %d of %v deletes (%d, %d) at (%d, %d) of %q and %q", n, script, e.A, e.B, i, j, a, b)
			}
			i++
		case Insert:
			if e.A != -1 || e.B != j || j >= len(b) {
				t.Fatalf("step %d of %v inserts (%d, %d) at (%d, %d) of %q and %q", n, script, e.A, e.B, i, j, a, b)
			}
			out = append(out, b[j])
			j++
		default:
			t.Fatalf("step %d of %v has Op %d", n, script, e.Op)
		}
	}
	if i != len(a) || j != len(b) {
		t.Fatalf("%v stops at (%d, %d) of %q and %q", script, i, j, a, b)
	}
	return out
}

// edits is how many deletions and insertions a script has.
func edits(script []Edit) (n int) {
	for _, e := range script {
		if e.Op != Keep {
			n++
		}
	}
	return n
}

// common is the length of the longest common subsequence of a and b, by
// the textbook table: nothing of Diff's.
func common(a, b []string) int {
	row := make([]int, len(b)+1)
	for i := range a {
		diagonal := 0
		for j := range b {
			above := row[j+1]
			if a[i] == b[j] {
				row[j+1] = diagonal + 1
			} else {
				row[j+1] = max(row[j+1], row[j])
			}
			diagonal = above
		}
	}
	return row[len(b)]
}

// diffLists is pairs of lists for Diff's laws: unrelated, one an edit of
// the other, and with a long stretch in common at either end.
func diffLists(r *rand.Rand, n int) (a, b []string) {
	k := 2 + n%4
	a, b = randLines(r, 30, k), randLines(r, 30, k)
	switch n % 3 {
	case 1:
		b = append([]string{}, a...)
		for range r.Intn(5) {
			i := r.Intn(len(b) + 1)
			if r.Intn(2) == 0 || i == len(b) {
				b = append(b[:i], append([]string{string(rune('a' + r.Intn(k)))}, b[i:]...)...)
			} else {
				b = append(b[:i], b[i+1:]...)
			}
		}
	case 2:
		head, tail := randLines(r, 10, k), randLines(r, 10, k)
		a = append(append(append([]string{}, head...), a...), tail...)
		b = append(append(append([]string{}, head...), b...), tail...)
	}
	return a, b
}

// TestLaw_DiffScriptTurnsAIntoB: applying Diff's script to the first list
// gives the second.
func TestLaw_DiffScriptTurnsAIntoB(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	for n := 0; n < 3000; n++ {
		a, b := diffLists(r, n)
		script, err := Diff(a, b)
		if err != nil {
			t.Fatalf("Diff(%q, %q): %v", a, b, err)
		}
		if got := replay(t, a, b, script); !slices.Equal(got, b) {
			t.Fatalf("Diff(%q, %q) = %v, which gives %q", a, b, script, got)
		}
	}
}

// TestLaw_DiffIsShortest: no script is shorter. Any script keeps a common
// subsequence and deletes or inserts every other line, so the shortest has
// len(a) + len(b) - 2*(the longest common subsequence) edits. The same
// number both ways round, and none between a list and itself.
func TestLaw_DiffIsShortest(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	for n := 0; n < 3000; n++ {
		a, b := diffLists(r, n)
		script, err := Diff(a, b)
		if err != nil {
			t.Fatalf("Diff(%q, %q): %v", a, b, err)
		}
		if got, want := edits(script), len(a)+len(b)-2*common(a, b); got != want {
			t.Fatalf("Diff(%q, %q) has %d edits; the shortest script has %d", a, b, got, want)
		}
		back, err := Diff(b, a)
		if err != nil || edits(back) != edits(script) {
			t.Fatalf("Diff(%q, %q) has %d edits, but %d the other way round (%v)", a, b, edits(script), edits(back), err)
		}
		same, err := Diff(a, a)
		if err != nil || edits(same) != 0 || len(same) != len(a) {
			t.Fatalf("Diff(%q, itself) = %v, %v", a, same, err)
		}
	}
}

// randScores is a table of n by m scores, mostly 0 to 3 so totals tie,
// with a few below zero.
func randScores(r *rand.Rand, n, m int) [][]int {
	s := make([][]int, n)
	for i := range s {
		s[i] = make([]int, m)
		for j := range s[i] {
			s[i][j] = r.Intn(5) - 1
		}
	}
	return s
}

// TestLaw_AlignIsAMatching: Align's pairs rise in both lists, so each
// element is in at most one pair; each pair scores more than zero; and
// score is asked about each pair of elements at most once.
func TestLaw_AlignIsAMatching(t *testing.T) {
	r := rand.New(rand.NewSource(6))
	for round := 0; round < 2000; round++ {
		n, m := r.Intn(14), r.Intn(14)
		s := randScores(r, n, m)
		asked := map[Pair]int{}
		pairs, err := Align(n, m, func(i, j int) int {
			asked[Pair{i, j}]++
			return s[i][j]
		})
		if err != nil {
			t.Fatalf("Align(%d, %d): %v", n, m, err)
		}
		for k, p := range pairs {
			if p.A < 0 || p.A >= n || p.B < 0 || p.B >= m || s[p.A][p.B] <= 0 {
				t.Fatalf("Align(%v) = %v: pair %v is out of range or scores nothing", s, pairs, p)
			}
			if k > 0 && (p.A <= pairs[k-1].A || p.B <= pairs[k-1].B) {
				t.Fatalf("Align(%v) = %v: pair %v doesn't rise from %v", s, pairs, p, pairs[k-1])
			}
		}
		for p, times := range asked {
			if times > 1 || p.A < 0 || p.A >= n || p.B < 0 || p.B >= m {
				t.Fatalf("Align(%d, %d) asked for the score of %v %d times", n, m, p, times)
			}
		}
	}
}

// TestLaw_AlignIsBest: no order-preserving matching has a greater total
// (by the textbook table of totals, kept whole); the total is the same
// with the two lists changed round; and when equal lines score 1 and
// others 0, Align pairs as many lines as Diff keeps.
func TestLaw_AlignIsBest(t *testing.T) {
	total := func(s [][]int, pairs []Pair) (sum int) {
		for _, p := range pairs {
			sum += s[p.A][p.B]
		}
		return sum
	}
	r := rand.New(rand.NewSource(7))
	for round := 0; round < 2000; round++ {
		n, m := r.Intn(14), r.Intn(14)
		s := randScores(r, n, m)
		best := make([][]int, n+1)
		best[0] = make([]int, m+1)
		for i := 0; i < n; i++ {
			best[i+1] = make([]int, m+1)
			for j := 0; j < m; j++ {
				best[i+1][j+1] = max(best[i][j+1], best[i+1][j], best[i][j]+max(s[i][j], 0))
			}
		}
		pairs, err := Align(n, m, func(i, j int) int { return s[i][j] })
		if err != nil || total(s, pairs) != best[n][m] {
			t.Fatalf("Align(%v) = %v, %v: a total of %d, but the best is %d", s, pairs, err, total(s, pairs), best[n][m])
		}
		turned, err := Align(m, n, func(j, i int) int { return s[i][j] })
		sum := 0
		for _, p := range turned {
			sum += s[p.B][p.A]
		}
		if err != nil || sum != best[n][m] {
			t.Fatalf("Align(%v) with the lists changed round = %v, %v: a total of %d, not %d", s, turned, err, sum, best[n][m])
		}

		a, b := diffLists(r, round)
		same, err := Align(len(a), len(b), func(i, j int) int {
			if a[i] == b[j] {
				return 1
			}
			return 0
		})
		script, diffErr := Diff(a, b)
		if err != nil || diffErr != nil || len(same) != len(script)-edits(script) {
			t.Fatalf("Align pairs %d lines of %q and %q (%v); Diff keeps %d (%v)", len(same), a, b, err, len(script)-edits(script), diffErr)
		}
	}
}

// scoreAlphabet has small letters, capitals, digits and gaps: what makes
// word starts and runs.
var scoreAlphabet = []rune("abcABC12-_ é")

// subsequence says whether p's runes are found, in order and ignoring case,
// among t's: the plain left-to-right scan.
func subsequence(p, t []rune) bool {
	i := 0
	for _, r := range t {
		if i < len(p) && unicode.ToLower(r) == unicode.ToLower(p[i]) {
			i++
		}
	}
	return i == len(p)
}

// TestLaw_ScoreIsZeroExactlyWhenNotASubsequence: the score is more than 0
// when the pattern is a subsequence of the text, ignoring case, and 0 when
// it isn't. When it is, positions are one for each rune of the pattern,
// rising, each on a rune of the text that matches; when it isn't, there
// are none. An empty pattern matches nothing.
func TestLaw_ScoreIsZeroExactlyWhenNotASubsequence(t *testing.T) {
	r := rand.New(rand.NewSource(8))
	for round := 0; round < 5000; round++ {
		text := randRunes(r, scoreAlphabet, 24)
		pattern := randRunes(r, scoreAlphabet, 4)
		if round%2 == 0 && len(text) > 0 { // drawn from the text, so it matches
			pattern = pattern[:0]
			for _, c := range text {
				if r.Intn(4) == 0 {
					pattern = append(pattern, c)
				}
			}
		}
		score, positions := Score(string(pattern), string(text))
		if want := len(pattern) > 0 && subsequence(pattern, text); (score > 0) != want || score < 0 {
			t.Fatalf("Score(%q, %q) = %d, but subsequence is %v", string(pattern), string(text), score, want)
		}
		if score == 0 {
			if positions != nil {
				t.Fatalf("Score(%q, %q) = 0 with positions %v", string(pattern), string(text), positions)
			}
			continue
		}
		if len(positions) != len(pattern) {
			t.Fatalf("Score(%q, %q): %d positions for %d runes", string(pattern), string(text), len(positions), len(pattern))
		}
		for i, at := range positions {
			if at < 0 || at >= len(text) || (i > 0 && at <= positions[i-1]) || unicode.ToLower(text[at]) != unicode.ToLower(pattern[i]) {
				t.Fatalf("Score(%q, %q): positions %v don't spell the pattern, rising", string(pattern), string(text), positions)
			}
		}
		// The pattern's case never matters.
		upper, _ := Score(strings.ToUpper(string(pattern)), string(text))
		lower, _ := Score(strings.ToLower(string(pattern)), string(text))
		if upper != score || lower != score {
			t.Fatalf("Score(%q, %q) = %d, but %d in capitals and %d in small letters", string(pattern), string(text), score, upper, lower)
		}
	}
}

// TestLaw_ScoreRewardsWordStartsAndRuns: a rune at the start of a word
// scores more than the same rune inside one; a pattern found as an
// unbroken run scores more than the same pattern with a letter between
// each rune; and the wider a gap, the lower the score.
func TestLaw_ScoreRewardsWordStartsAndRuns(t *testing.T) {
	score := func(pattern, text string) int {
		t.Helper()
		s, _ := Score(pattern, text)
		if s == 0 {
			t.Fatalf("Score(%q, %q) = 0", pattern, text)
		}
		return s
	}
	r := rand.New(rand.NewSource(9))
	letters := []rune("abcdefgh")
	for round := 0; round < 2000; round++ {
		pattern := randRunes(r, letters, 5)
		if len(pattern) == 0 {
			pattern = []rune{'a'}
		}
		c := string(pattern[:1])
		for _, start := range []string{c, "-" + c, "x " + c, "x" + strings.ToUpper(c), "1_" + c} {
			if at, inside := score(c, start), score(c, "z"+c); at <= inside {
				t.Fatalf("Score(%q, %q) = %d at the start of a word, no more than %d inside one", c, start, at, inside)
			}
		}
		if len(pattern) < 2 {
			continue
		}
		before := string(randRunes(r, []rune("xyz -"), 3))
		spread := strings.Join(strings.Split(string(pattern), ""), "z")
		if run, apart := score(string(pattern), before+string(pattern)), score(string(pattern), before+spread); run <= apart {
			t.Fatalf("Score(%q) = %d as a run in %q, no more than %d spread out in %q", string(pattern), run, before+string(pattern), apart, before+spread)
		}
		a, b := "a", "b"
		for gap := 1; gap < 30; gap++ {
			near, far := score(a+b, a+strings.Repeat("z", gap)+b), score(a+b, a+strings.Repeat("z", gap+1)+b)
			if far >= near {
				t.Fatalf("Score(ab) = %d over a gap of %d, but %d over a gap of %d", near, gap, far, gap+1)
			}
		}
	}
}

// rankWords is a small vocabulary, so that documents share words and
// scores tie.
var rankWords = strings.Fields("tiles lisbon porto azulejo tram museum guide week food clay Tiles LISBON café 28")

// randDocs is up to n documents of up to length words each, with IDs that
// now and then repeat.
func randDocs(r *rand.Rand, n, length int) []Doc {
	docs := make([]Doc, r.Intn(n+1))
	for i := range docs {
		words := make([]string, r.Intn(length+1))
		for j := range words {
			words[j] = rankWords[r.Intn(len(rankWords))]
		}
		docs[i] = Doc{"doc" + strconv.Itoa(r.Intn(2*n)), strings.Join(words, []string{" ", ", ", "\n", " - "}[r.Intn(4)])}
	}
	return docs
}

// TestLaw_RankIgnoresTheOrderOfDocuments: the hits, their order and their
// scores to the last bit are the same however the documents are shuffled.
// Nor does the order of the query's words matter, their case, or a word
// said twice.
func TestLaw_RankIgnoresTheOrderOfDocuments(t *testing.T) {
	r := rand.New(rand.NewSource(10))
	for round := 0; round < 1500; round++ {
		docs := randDocs(r, 12, 10)
		words := make([]string, 1+r.Intn(4))
		for i := range words {
			words[i] = rankWords[r.Intn(len(rankWords))]
		}
		query, limit := strings.Join(words, " "), r.Intn(6)-1
		want, err := Rank(query, docs, limit)
		if err != nil {
			t.Fatalf("Rank(%q, %q): %v", query, docs, err)
		}
		for range 4 {
			shuffled := slices.Clone(docs)
			r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			if got, err := Rank(query, shuffled, limit); err != nil || !sameHits(got, want) {
				t.Fatalf("Rank(%q, %q, %d) = %v, but %v, %v for the same documents as %q", query, docs, limit, want, got, err, shuffled)
			}
		}
		slices.Reverse(words)
		again := strings.ToUpper(strings.Join(words, ", ")) + " " + strings.ToLower(words[0])
		if got, err := Rank(again, docs, limit); err != nil || !sameHits(got, want) {
			t.Fatalf("Rank(%q, %q, %d) = %v, but %v, %v for the query %q", query, docs, limit, want, got, err, again)
		}
	}
}

// TestLaw_RankReturnsMatchesBestFirst: the hits are exactly the documents
// that hold a word of the query; every score is more than zero; the best
// comes first and equal scores go by ID; and a limit keeps the first so
// many of what no limit returns.
func TestLaw_RankReturnsMatchesBestFirst(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for round := 0; round < 1500; round++ {
		docs := randDocs(r, 12, 10)
		query := rankWords[r.Intn(len(rankWords))] + " " + rankWords[r.Intn(len(rankWords))]
		all, err := Rank(query, docs, 0)
		if err != nil {
			t.Fatalf("Rank(%q, %q): %v", query, docs, err)
		}
		holding := 0
		for _, d := range docs {
			for _, w := range strings.Fields(strings.ToLower(query)) {
				if slices.Contains(strings.FieldsFunc(strings.ToLower(d.Text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), w) {
					holding++
					break
				}
			}
		}
		if len(all) != holding {
			t.Fatalf("Rank(%q, %q) = %v: %d hits, but %d documents hold a word of the query", query, docs, all, len(all), holding)
		}
		for i, h := range all {
			if !(h.Score > 0) {
				t.Fatalf("Rank(%q, %q) = %v: hit %d scores %v", query, docs, all, i, h.Score)
			}
			if i > 0 && (h.Score > all[i-1].Score || (h.Score == all[i-1].Score && h.ID < all[i-1].ID)) {
				t.Fatalf("Rank(%q, %q) = %v: hit %d is out of order", query, docs, all, i)
			}
		}
		for _, limit := range []int{-1, 1, 2, len(all), len(all) + 1} {
			want := all
			if limit > 0 && limit < len(all) {
				want = all[:limit]
			}
			if got, err := Rank(query, docs, limit); err != nil || !sameHits(got, want) {
				t.Fatalf("Rank(%q, %q, %d) = %v, %v; want the first of %v", query, docs, limit, got, err, all)
			}
		}
	}
}

// TestLaw_RankFavoursRareWordsAndShortDocuments: what makes it BM25. Of
// two documents as long as each other, the one that says the word more
// often comes first. Of two that say it as often, the shorter comes
// first. And a word few documents hold counts for more than a word many
// hold.
func TestLaw_RankFavoursRareWordsAndShortDocuments(t *testing.T) {
	first := func(query string, docs ...Doc) string {
		t.Helper()
		hits, err := Rank(query, docs, 0)
		if err != nil || len(hits) == 0 {
			t.Fatalf("Rank(%q, %q) = %v, %v", query, docs, hits, err)
		}
		return hits[0].ID
	}
	r := rand.New(rand.NewSource(12))
	for round := 0; round < 500; round++ {
		length := 2 + r.Intn(20)
		few, many := 1+r.Intn(length-1), 0
		many = few + 1 + r.Intn(length-few)
		text := func(times, length int) string {
			return strings.Repeat("tiles ", times) + strings.Repeat("other ", length-times)
		}
		filler := Doc{"filler", strings.Repeat("other ", 1+r.Intn(30))}
		if got := first("tiles", Doc{"few", text(few, length)}, Doc{"many", text(many, length)}, filler); got != "many" {
			t.Fatalf("%d of %d words came before %d of %d", few, length, many, length)
		}
		if got := first("tiles", Doc{"long", text(few, length+1+r.Intn(10))}, Doc{"short", text(few, length)}, filler); got != "short" {
			t.Fatalf("%d in a longer document came before %d in one of %d words", few, few, length)
		}
		// "rare" is in one document, "common" in that one and several more.
		docs := []Doc{{"rare", "rare filler"}, {"common", "common filler"}}
		for i := range 2 + r.Intn(8) {
			docs = append(docs, Doc{"also" + strconv.Itoa(i), "common filler"})
		}
		if got := first("rare common", docs...); got != "rare" {
			t.Fatalf("a word in %d documents counted for more than a word in one", len(docs)-1)
		}
	}
}

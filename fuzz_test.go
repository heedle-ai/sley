package sley

// Every function is fuzzed two ways: against the implementation it
// replaced (reference_test.go), on whatever the fuzzer writes, and against
// a brute-force version (oracle_test.go), on that input made small. An
// input that ever breaks one of these is kept under testdata/fuzz/.

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"testing"
)

// FuzzDistance: the banded Distance gives the answer of the whole table it
// replaced for every pair of strings and every cut-off, and the answer of
// a breadth-first search over single edits on small ones.
func FuzzDistance(f *testing.F) {
	f.Add("brwose", "browse", 2)
	f.Add("ca", "abc", 3)
	f.Add("", "abc", 2)
	f.Add("é", "e", 1)
	f.Add("\xff", "\xfe", 0)
	f.Add("\xff", "\uFFFD", 1)     // a byte that isn't UTF-8 is not U+FFFD written out
	f.Add("a\xc3", "a\xc3\xa9", 2) // half an é, and the whole of it
	f.Add("abcdefgh", "badcfehg", 4)
	f.Add("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab", 1)
	f.Add("kitten", "sitting", -1)
	f.Add("abc", "abd", math.MaxInt)
	f.Fuzz(func(t *testing.T, a, b string, max int) {
		d, within := Distance(a, b, max)
		wantD, want := refDistance(a, b, max)
		if max == math.MaxInt && !want {
			wantD = max // the reference overflowed here: see TestInv_DistanceEdgesOfTheCutOff
		}
		if d != wantD || within != want {
			t.Fatalf("Distance(%q, %q, %d) = %d, %v; the reference says %d, %v", a, b, max, d, within, wantD, want)
		}

		sa, sb := small(a, 5, 3), small(b, 5, 3)
		full := bruteDistance(sa, sb)
		for cut := 0; cut <= 7; cut++ {
			d, within := Distance(string(sa), string(sb), cut)
			if wantD, want := min(full, cut+1), full <= cut; d != wantD || within != want {
				t.Fatalf("Distance(%q, %q, %d) = %d, %v; brute force finds %d, so want %d, %v", string(sa), string(sb), cut, d, within, full, wantD, want)
			}
		}
	})
}

// FuzzDiff: Myers's algorithm returns the very script the table it
// replaced returned, step for step, on lists of up to 300 lines, and the
// script that trying every script picks on lists of up to 6.
func FuzzDiff(f *testing.F) {
	f.Add("habct", "haxcdt")
	f.Add("", "")
	f.Add("abc", "")
	f.Add("", "abc")
	f.Add("abcabba", "cbabac") // Myers's own example
	f.Add("qcc", "c")          // the common end is kept before anything else
	f.Add("aaaaaaaa", "aaaa")
	f.Add("abababab", "babababa")
	f.Add("xaxbxcxd", "ayaybycyd")
	f.Fuzz(func(t *testing.T, sa, sb string) {
		for _, k := range []int{2, 3, 250} {
			a, b := lines(sa, 300, k), lines(sb, 300, k)
			got, err := Diff(a, b)
			want, wantErr := refDiff(a, b)
			if err != wantErr || !slices.Equal(got, want) {
				t.Fatalf("Diff(%q, %q) = %v, %v; the reference says %v, %v", a, b, got, err, want, wantErr)
			}
		}
		a, b := lines(sa, 6, 3), lines(sb, 6, 3)
		got, err := Diff(a, b)
		if want := bruteDiff(a, b); err != nil || !slices.Equal(got, want) {
			t.Fatalf("Diff(%q, %q) = %v, %v; trying every script gives %v", a, b, got, err, want)
		}
		if n, want := edits(got), len(a)+len(b)-2*bruteCommon(a, b); n != want {
			t.Fatalf("Diff(%q, %q) has %d edits; trying every common subsequence gives %d", a, b, n, want)
		}
	})
}

// FuzzAlign: Align with one byte for each pair of elements returns the very
// matching the whole table it replaced returned, on lists of up to 40
// elements, and on lists of up to 5 the matching its rule picks when every
// total is found by trying every matching.
func FuzzAlign(f *testing.F) {
	f.Add(4, 4, []byte{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}) // TestAlign's lists
	f.Add(3, 3, []byte{1})                                              // every pair ties
	f.Add(5, 4, []byte{3, 14, 15, 2, 0, 1, 1, 2, 3, 30, 31})            // scores below zero and too big
	f.Add(1, 2, []byte{15, 31})                                         // two scores past 1<<30 count the same
	f.Add(0, 7, []byte{1})
	f.Add(7, 0, []byte{1})
	f.Add(-1, 3, []byte{1})
	f.Add(3, -1, []byte{})
	f.Add(40, 40, []byte{0, 0, 1, 2, 0, 3, 1})
	f.Fuzz(func(t *testing.T, n, m int, data []byte) {
		n, m = min(n, 40), min(m, 40) // a negative length is left as it is: both refuse it
		score := scoresFrom(data, max(m, 1))
		got, err := Align(n, m, score)
		want, wantErr := refAlign(n, m, score)
		if err != wantErr || !slices.Equal(got, want) {
			t.Fatalf("Align(%d, %d, %v) = %v, %v; the reference says %v, %v", n, m, data, got, err, want, wantErr)
		}
		if n < 0 || m < 0 {
			return
		}
		n, m = min(n, 5), min(m, 5)
		score = scoresFrom(data, max(m, 1))
		got, err = Align(n, m, score)
		if want := bruteAlign(n, m, score); err != nil || !slices.Equal(got, want) {
			t.Fatalf("Align(%d, %d, %v) = %v, %v; trying every matching gives %v", n, m, data, got, err, want)
		}
		sum := int64(0)
		for _, p := range got {
			sum += clamped(score(p.A, p.B))
		}
		if best := bruteTotal(n, m, score); sum != best {
			t.Fatalf("Align(%d, %d, %v) = %v totals %d; the best matching totals %d", n, m, data, got, sum, best)
		}
	})
}

// FuzzScore: Score, reading only what its limits allow, gives the score and
// the positions of the first version on every pattern and text, and on
// small ones those of trying every way the pattern can be found.
func FuzzScore(f *testing.F) {
	f.Add("wd", "weekday-digest")
	f.Add("dig", "weekday-digest")
	f.Add("xyz", "weekday digest")
	f.Add("", "anything")
	f.Add("ab", "aXbab")
	f.Add("AB", "a-b_aB ab")
	f.Add("aa", "aaaa")
	f.Add("fb", "fooBar FB f_b")
	f.Add("é", "CAFÉ é")
	f.Add("\xff", "a\xfe")
	f.Add("ab", "a                                                  b")
	f.Fuzz(func(t *testing.T, pattern, text string) {
		score, positions := Score(pattern, text)
		wantScore, want := refScore(pattern, text)
		if score != wantScore || !slices.Equal(positions, want) || (positions == nil) != (want == nil) {
			t.Fatalf("Score(%q, %q) = %d, %v; the reference says %d, %v", pattern, text, score, positions, wantScore, want)
		}

		const letters = "abAB1- "
		for _, n := range []int{1, 2, 4} {
			pattern, text := folded(pattern, n, letters[:5]), folded(text, 10, letters)
			score, positions := Score(pattern, text)
			if wantScore, want := bruteScore(pattern, text); score != wantScore || !slices.Equal(positions, want) {
				t.Fatalf("Score(%q, %q) = %d, %v; trying every match gives %d, %v", pattern, text, score, positions, wantScore, want)
			}
		}
	})
}

// sameHits says whether two rankings are the same, score for score to the
// last bit.
func sameHits(a, b []Hit) bool {
	return slices.EqualFunc(a, b, func(x, y Hit) bool {
		return x.ID == y.ID && math.Float64bits(x.Score) == math.Float64bits(y.Score)
	})
}

// FuzzRank: Rank, reading each document once and keeping only its counts,
// gives the hits and scores of the first version to the last bit, and gives
// them again with the documents the other way round. On small inputs its
// scores are those of BM25 worked out the long way, and it returns the
// documents that hold a word of the query, best first, equal scores by ID.
func FuzzRank(f *testing.F) {
	f.Add("lisbon tiles", "Tiles in Lisbon: the best azulejo museums\nWeather in Porto this week\nLisbon food guide, with a note on tiles and more tiles", 0)
	f.Add("tiles", "tiles\ntiles in lisbon\nmore tiles\ntiles tiles\nthe tiles of porto", 0) // the scores math.Log gets differently on arm64
	f.Add("a b c d", "e a e b c\nc e d\nb d e c", 0)                                         // the order three words' scores are added in shows in the last bit
	f.Add("d c b a", "d b c e e d\nb a c e e d\na d a a\na b e a e\nb b b c a", 0)
	f.Add("a b", "a\nb\na b\nb a\na a b\n\nc", 3)
	f.Add("A", "a\na\na\na\na\na\na\na\na", 2)
	f.Add("", "a\nb", 0)
	f.Add("x", "", 0)
	f.Add("é É 1", "É1 é\ncafé 1 é\n\xff é", -1)
	f.Add("a a a b", "b b b a\na", 1)
	f.Fuzz(func(t *testing.T, query, corpus string, limit int) {
		for _, fold := range []bool{false, true} {
			query, corpus := query, corpus
			if fold { // a few words, so that documents share them and scores tie
				query, corpus = folded(query, 8, "ab C1 "), folded(corpus, 400, "ab C1 \n\n")
			}
			docs := docsFrom(corpus, 50, 7)
			got, err := Rank(query, docs, limit)
			want, wantErr := refRank(query, docs, limit, ln)
			if err != wantErr || !sameHits(got, want) {
				t.Fatalf("Rank(%q, %q, %d) = %v, %v; the reference says %v, %v", query, docs, limit, got, err, want, wantErr)
			}
			turned := slices.Clone(docs)
			slices.Reverse(turned)
			if back, err := Rank(query, turned, limit); err != nil || !sameHits(got, back) {
				t.Fatalf("Rank(%q, %q, %d) = %v, but %v, %v with the documents the other way round", query, docs, limit, got, back, err)
			}
		}

		query, corpus = folded(query, 6, "ab C1 "), folded(corpus, 60, "ab C1 \n\n")
		docs := docsFrom(corpus, 8, 3)
		got, err := Rank(query, docs, 0)
		if err != nil {
			t.Fatalf("Rank(%q, %q): %v", query, docs, err)
		}
		for i := 1; i < len(got); i++ {
			if got[i].Score > got[i-1].Score || (got[i].Score == got[i-1].Score && got[i].ID < got[i-1].ID) {
				t.Fatalf("Rank(%q, %q) = %v: hit %d is out of order", query, docs, got, i)
			}
		}
		byID := func(x, y Hit) int {
			if x.ID != y.ID {
				return strings.Compare(x.ID, y.ID)
			}
			return cmp.Compare(x.Score, y.Score)
		}
		want := bruteRank(query, docs)
		sorted := slices.Clone(got)
		slices.SortFunc(sorted, byID)
		slices.SortFunc(want, byID)
		if !slices.EqualFunc(sorted, want, func(x, y Hit) bool {
			return x.ID == y.ID && math.Abs(x.Score-y.Score) <= 1e-12*y.Score
		}) {
			t.Fatalf("Rank(%q, %q) = %v; BM25 the long way gives %v", query, docs, sorted, want)
		}
	})
}

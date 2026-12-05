package sley

// Every function is fuzzed two ways: against the implementation it
// replaced (reference_test.go), on whatever the fuzzer writes, and against
// a brute-force version (oracle_test.go), on that input made small. An
// input that ever breaks one of these is kept under testdata/fuzz/.

import (
	"math"
	"slices"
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

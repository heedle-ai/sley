package sley

// Every function is fuzzed two ways: against the implementation it
// replaced (reference_test.go), on whatever the fuzzer writes, and against
// a brute-force version (oracle_test.go), on that input made small. An
// input that ever breaks one of these is kept under testdata/fuzz/.

import (
	"math"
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

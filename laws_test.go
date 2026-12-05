package sley

// The laws each function must keep, as property tests: every law is tried
// on a few thousand inputs drawn from a fixed seed, so a failure repeats.
// They are the package's specification. A change that breaks one is wrong,
// not the test.

import (
	"math/rand"
	"testing"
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

// distance is the true distance: Distance with a cut-off nothing reaches.
func distance(t *testing.T, a, b []rune) int {
	t.Helper()
	d, within := Distance(string(a), string(b), MaxDistanceRunes)
	if !within {
		t.Fatalf("Distance(%q, %q, %d) isn't within", string(a), string(b), MaxDistanceRunes)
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
// cheaper "optimal string alignment", which breaks it on ca, ac, abc.
func TestLaw_DistanceIsAMetric(t *testing.T) {
	check := func(a, b, c []rune) {
		t.Helper()
		ab, ba, bc, ac := distance(t, a, b), distance(t, b, a), distance(t, b, c), distance(t, a, c)
		if (ab == 0) != (string(a) == string(b)) {
			t.Fatalf("Distance(%q, %q) = %d: zero must mean equal", string(a), string(b), ab)
		}
		if ab != ba {
			t.Fatalf("Distance(%q, %q) = %d, but %d the other way round", string(a), string(b), ab, ba)
		}
		if ac > ab+bc {
			t.Fatalf("triangle: Distance(%q, %q) = %d, more than %d by way of %q (%d + %d)", string(a), string(c), ac, ab+bc, string(b), ab, bc)
		}
	}
	check([]rune("ca"), []rune("ac"), []rune("abc"))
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

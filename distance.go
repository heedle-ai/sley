package sley

import "unicode/utf8"

// Distance is the Damerau-Levenshtein distance between a and b, in runes:
// the fewest insertions, deletions, substitutions and swaps of two
// neighbouring runes that turn a into b. It is a metric on strings, zero
// only for the same bytes: a byte that isn't valid UTF-8 counts as one rune
// of its own, equal to the same byte and to nothing else, not even to
// U+FFFD written out.
//
// within says whether the distance is at most max. When it isn't, d is
// max+1, not the true distance: a caller asking "within 2?" never pays for
// more. A negative max, or a string longer than MaxDistanceRunes, is never
// within. (For a negative max d is 0, and when max is the largest int d is
// max itself, since max+1 doesn't exist.)
//
// Only the cells within max of the table's diagonal are filled, so the
// work is at most 2*max+1 cells for each rune of a, and never more than
// (MaxDistanceRunes+1) squared.
func Distance(a, b string, max int) (d int, within bool) {
	if max < 0 {
		return 0, false
	}
	over := max + 1
	if over < 0 {
		over = max
	}
	// A rune is at most utf8.UTFMax bytes, so a string of more bytes than
	// this is too long whatever it holds, and is refused before it is read.
	if len(a) > utf8.UTFMax*MaxDistanceRunes || len(b) > utf8.UTFMax*MaxDistanceRunes {
		return over, false
	}
	ra, rb := runes(a), runes(b)
	if len(ra) > MaxDistanceRunes || len(rb) > MaxDistanceRunes {
		return over, false
	}
	if n := len(ra) - len(rb); n > max || -n > max {
		return over, false
	}
	if d = damerau(ra, rb, max); d > max {
		return over, false
	}
	return d, true
}

// runes is s as Distance compares it: its runes, and each byte that isn't
// valid UTF-8 as a number past the last rune, a different one for each
// byte. Two strings give the same runes only if they are the same bytes,
// which is what makes Distance zero only for equal strings.
func runes(s string) []rune {
	out := make([]rune, 0, utf8.RuneCountInString(s)) // which counts such a byte as one rune too
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			r = utf8.MaxRune + 1 + rune(s[i])
		}
		out = append(out, r)
		i += size
	}
	return out
}

// damerau is the unrestricted Damerau-Levenshtein distance between a and b
// (Lowrance and Wagner's table) when that is at most limit, and some
// number greater than limit when it isn't.
//
// Cell (i, j) of the table is the distance between a[:i] and b[:j], which
// is at least |i-j|. So a cell further than limit from the diagonal holds
// more than limit, and so does every path through it: only the band of
// cells within limit of the diagonal is filled, and a cell outside it
// reads as far. A cell of the band then holds the true distance whenever
// that is at most limit, and something greater than limit otherwise.
func damerau(a, b []rune, limit int) int {
	n, m := len(a), len(b)
	h := min(limit, max(n, m)) // the band reaches h cells each side of the diagonal
	far := n + m + 1           // more than any distance between a and b
	w := min(2*h+1, m+1)       // cells kept for each row
	cells := make([]int32, (n+1)*w)
	// Row i keeps columns first(i) to first(i)+w-1, which cover its band.
	first := func(i int) int { return min(max(i-h, 0), m+1-w) }
	at := func(i, j int) int {
		if j < i-h || j > i+h {
			return far
		}
		return int(cells[i*w+j-first(i)])
	}
	for j := 0; j <= min(h, m); j++ {
		cells[j] = int32(j)
	}
	last := map[rune]int{} // the last row each rune of a was seen in
	for i := 1; i <= n; i++ {
		least := far // the least cell of this row
		col := 0     // the last column of this row, before j, where the runes matched
		for j := max(i-h, 0); j <= min(i+h, m); j++ {
			v := i // column 0: delete all i runes
			if j > 0 {
				k, l := last[b[j-1]], col
				cost := 1
				if a[i-1] == b[j-1] {
					cost, col = 0, j
				}
				v = min(at(i-1, j-1)+cost, at(i, j-1)+1, at(i-1, j)+1)
				// A swap: a[k-1] and a[i-1] are b[j-1] and b[l-1]. Delete the
				// runes of a between them, swap, insert the runes of b between.
				if k > 0 && l > 0 {
					v = min(v, at(k-1, l-1)+(i-k-1)+1+(j-l-1))
				}
			}
			cells[i*w+j-first(i)] = int32(v)
			least = min(least, v)
		}
		// The least cell of a row never falls from one row to the next, so
		// once a whole row is past the limit the answer is too.
		if least > limit {
			return least
		}
		last[a[i-1]] = i
	}
	return at(n, m)
}

package sley

// Distance is the Damerau-Levenshtein distance between a and b, in runes:
// the fewest insertions, deletions, substitutions and swaps of two
// neighbouring runes that turn a into b. It is a metric.
//
// within says whether the distance is at most max. When it isn't, d is
// max+1, not the true distance: a caller asking "within 2?" never pays for
// more. A negative max, or a string longer than MaxDistanceRunes, is never
// within.
func Distance(a, b string, max int) (d int, within bool) {
	if max < 0 {
		return 0, false
	}
	ra, rb := []rune(a), []rune(b)
	if len(ra) > MaxDistanceRunes || len(rb) > MaxDistanceRunes {
		return max + 1, false
	}
	if n := len(ra) - len(rb); n > max || -n > max {
		return max + 1, false
	}
	if d = damerau(ra, rb); d > max {
		return max + 1, false
	}
	return d, true
}

// damerau is the unrestricted Damerau-Levenshtein distance (Lowrance and
// Wagner's table).
func damerau(a, b []rune) int {
	n, m := len(a), len(b)
	inf := n + m
	last := map[rune]int{} // the last row each rune of a was seen in
	d := make([][]int, n+2)
	for i := range d {
		d[i] = make([]int, m+2)
	}
	d[0][0] = inf
	for i := 0; i <= n; i++ {
		d[i+1][0], d[i+1][1] = inf, i
	}
	for j := 0; j <= m; j++ {
		d[0][j+1], d[1][j+1] = inf, j
	}
	for i := 1; i <= n; i++ {
		col := 0 // the last column of this row where the runes matched
		for j := 1; j <= m; j++ {
			k, l := last[b[j-1]], col
			cost := 1
			if a[i-1] == b[j-1] {
				cost, col = 0, j
			}
			d[i+1][j+1] = min(d[i][j]+cost, d[i+1][j]+1, d[i][j+1]+1, d[k][l]+(i-k-1)+1+(j-l-1))
		}
		last[a[i-1]] = i
	}
	return d[n+1][m+1]
}

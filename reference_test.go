package sley

// The implementations this module started from (commit 2b5af3e, the one
// that froze the signatures), kept word for word as references. Each
// function has since been rewritten to do less work, and the fuzz tests
// hold the rewrite to the reference: the same answer for every input.
// Don't improve these. They are only ever compared against.

// refDistance is Distance as first written: the whole table, no band.
func refDistance(a, b string, max int) (d int, within bool) {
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
	if d = refDamerau(ra, rb); d > max {
		return max + 1, false
	}
	return d, true
}

// refDamerau is the unrestricted Damerau-Levenshtein distance (Lowrance and
// Wagner's table).
func refDamerau(a, b []rune) int {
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

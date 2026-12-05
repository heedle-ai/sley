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

// refDiff is Diff as first written: the whole table of longest common
// subsequences, then a walk through it.
func refDiff(a, b []string) ([]Edit, error) {
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	x, y := a[pre:len(a)-suf], b[pre:len(b)-suf]
	n, m := len(x), len(y)
	if n > 0 && m > MaxCells/n {
		return nil, ErrTooBig
	}
	// lcs[i][j] is the longest common subsequence of x[i:] and y[j:].
	lcs := make([][]int32, n+1)
	for i := range lcs {
		lcs[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	out := make([]Edit, 0, len(a)+len(b))
	for i := 0; i < pre; i++ {
		out = append(out, Edit{Keep, i, i})
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && x[i] == y[j]:
			out = append(out, Edit{Keep, pre + i, pre + j})
			i, j = i+1, j+1
		case i < n && (j == m || lcs[i+1][j] >= lcs[i][j+1]):
			out = append(out, Edit{Delete, pre + i, -1})
			i++
		default:
			out = append(out, Edit{Insert, -1, pre + j})
			j++
		}
	}
	for k := 0; k < suf; k++ {
		out = append(out, Edit{Keep, len(a) - suf + k, len(b) - suf + k})
	}
	return out, nil
}

// refAlign is Align as first written: every score and every total kept in
// a table.
func refAlign(n, m int, score func(i, j int) int) ([]Pair, error) {
	if n < 0 || m < 0 || (n > 0 && m > MaxCells/n) {
		return nil, ErrTooBig
	}
	s := make([][]int32, n)
	best := make([][]int64, n+1) // best[i][j]: the best total for the first i and j elements
	best[0] = make([]int64, m+1)
	for i := 0; i < n; i++ {
		s[i] = make([]int32, m)
		best[i+1] = make([]int64, m+1)
		for j := 0; j < m; j++ {
			v := score(i, j)
			if v < 0 {
				v = 0
			}
			if v > 1<<30 {
				v = 1 << 30
			}
			s[i][j] = int32(v)
			best[i+1][j+1] = max(best[i][j+1], best[i+1][j], best[i][j]+int64(v))
		}
	}
	var out []Pair
	for i, j := n, m; i > 0 && j > 0; {
		switch {
		case best[i][j] == best[i-1][j]:
			i--
		case best[i][j] == best[i][j-1]:
			j--
		default:
			out = append(out, Pair{i - 1, j - 1})
			i, j = i-1, j-1
		}
	}
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return out, nil
}

package sley

// The implementations this module started from (commit 2b5af3e, the one
// that froze the signatures), kept word for word as references. Each
// function has since been rewritten to do less work, and the fuzz tests
// hold the rewrite to the reference: the same answer for every input.
// Don't improve these. They are only ever compared against.

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// refDistance is Distance as first written: the whole table, no band.
// One thing in it is not as first written: it read both strings with
// []rune, where every byte that isn't valid UTF-8 is U+FFFD, so "\xff" and
// "\xfe" were no edits apart (the review of roadmap 12, B4). refRunes is
// today's reading, written a second way.
func refDistance(a, b string, max int) (d int, within bool) {
	if max < 0 {
		return 0, false
	}
	ra, rb := refRunes(a), refRunes(b)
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

// refRunes is s in runes, with each byte that isn't valid UTF-8 as its own
// number past the last rune.
func refRunes(s string) []rune {
	var out []rune
	for i, r := range s {
		if r == unicode.ReplacementChar && !strings.HasPrefix(s[i:], "\uFFFD") {
			r = unicode.MaxRune + 1 + rune(s[i])
		}
		out = append(out, r)
	}
	return out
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

// refScore is Score as first written: the whole of text turned to runes
// before the first MaxText of them are kept.
func refScore(pattern, text string) (score int, positions []int) {
	p, t := []rune(strings.ToLower(pattern)), []rune(text)
	if len(p) == 0 || len(p) > MaxPattern {
		return 0, nil
	}
	if len(t) > MaxText {
		t = t[:MaxText]
	}
	low := make([]rune, len(t))
	for i, r := range t {
		low[i] = unicode.ToLower(r)
	}
	n, m := len(p), len(low)
	if n > m {
		return 0, nil
	}
	const (
		none      = math.MinInt32
		hit       = 16 // every matched rune
		wordStart = 8  // one at the start of a word
		run       = 12 // one straight after the last
		gap       = 1  // each rune skipped between two matches
	)
	bonus := func(j int) int32 {
		if j == 0 || !refIsWord(t[j-1]) || (unicode.IsLower(t[j-1]) && unicode.IsUpper(t[j])) {
			return hit + wordStart
		}
		return hit
	}
	// end[i][j]: the best score matching p[:i+1] with p[i] on t[j].
	// upTo[i][j]: the best score matching p[:i+1] within t[:j+1], gaps
	// after the last match counted up to j.
	end := make([][]int32, n)
	upTo := make([][]int32, n)
	for i := 0; i < n; i++ {
		end[i], upTo[i] = make([]int32, m), make([]int32, m)
		for j := 0; j < m; j++ {
			e := int32(none)
			if low[j] == p[i] {
				switch {
				case i == 0:
					e = bonus(j)
				case j > 0:
					if upTo[i-1][j-1] != none {
						e = upTo[i-1][j-1] + bonus(j)
					}
					if end[i-1][j-1] != none {
						e = max(e, end[i-1][j-1]+hit+run)
					}
				}
			}
			end[i][j] = e
			u := e
			if j > 0 && upTo[i][j-1] != none {
				u = max(u, upTo[i][j-1]-gap)
			}
			upTo[i][j] = u
		}
	}
	bestJ, best := -1, int32(none)
	for j := 0; j < m; j++ {
		if end[n-1][j] != none && end[n-1][j] >= best {
			bestJ, best = j, end[n-1][j]
		}
	}
	if bestJ < 0 {
		return 0, nil
	}
	positions = make([]int, n)
	for i, j := n-1, bestJ; i >= 0; i-- {
		positions[i] = j
		if i == 0 {
			break
		}
		// Which predecessor gave end[i][j]: the run, or the best before it.
		if end[i-1][j-1] != none && end[i][j] == end[i-1][j-1]+hit+run {
			j--
			continue
		}
		want := end[i][j] - bonus(j) // upTo[i-1][j-1]
		k := j - 1
		for ; k >= 0; k-- {
			if end[i-1][k] != none && end[i-1][k]-int32(j-1-k)*gap == want {
				break
			}
		}
		j = k
	}
	return int(max(best, 1)), positions
}

func refIsWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// refRank is Rank as first written, but for the logarithm, which it is
// handed. The first version called math.Log, whose answers differ between
// platforms; handed Rank's own ln it must agree with Rank everywhere, and
// handed math.Log it does so on amd64, where the two are bit for bit the
// same (TestInv_LnAgreesWithMathLog).
func refRank(query string, docs []Doc, limit int, log func(float64) float64) ([]Hit, error) {
	if len(docs) > MaxDocs {
		return nil, ErrTooBig
	}
	total := 0
	for _, d := range docs {
		if total += len(d.Text); total > MaxRankBytes {
			return nil, ErrTooBig
		}
	}
	terms := map[string]bool{}
	for _, w := range refWords(query) {
		terms[w] = true
	}
	if len(terms) == 0 || len(docs) == 0 {
		return nil, nil
	}
	const k1, b = 1.2, 0.75
	counts := make([]map[string]int, len(docs))
	lengths := make([]int, len(docs))
	holding := map[string]int{} // how many documents hold each term
	sum := 0
	for i, d := range docs {
		ws := refWords(d.Text)
		lengths[i] = len(ws)
		sum += len(ws)
		c := map[string]int{}
		for _, w := range ws {
			if terms[w] {
				c[w]++
			}
		}
		counts[i] = c
		for w := range c {
			holding[w]++
		}
	}
	avg := float64(sum) / float64(len(docs))
	if avg == 0 {
		return nil, nil
	}
	sorted := make([]string, 0, len(terms))
	for w := range terms {
		sorted = append(sorted, w)
	}
	sort.Strings(sorted) // a fixed order of addition, so a fixed sum
	var hits []Hit
	for i, d := range docs {
		var s float64
		for _, w := range sorted {
			f := float64(counts[i][w])
			if f == 0 {
				continue
			}
			nq := float64(holding[w])
			idf := log(1 + (float64(len(docs))-nq+0.5)/(nq+0.5))
			norm := float64(k1 * (1 - b + float64(b*float64(lengths[i])/avg)))
			s += float64(idf * float64(f*(k1+1)) / float64(f+norm))
		}
		if s > 0 {
			hits = append(hits, Hit{d.ID, s})
		}
	}
	sort.SliceStable(hits, func(x, y int) bool {
		if hits[x].Score != hits[y].Score {
			return hits[x].Score > hits[y].Score
		}
		return hits[x].ID < hits[y].ID
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

// refWords are text's runs of letters and digits, lower-cased.
func refWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !refIsWord(r) })
}

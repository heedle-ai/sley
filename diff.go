package sley

// Op is what an Edit does.
type Op uint8

const (
	Keep   Op = iota // the line is in both lists
	Delete           // the line is only in the first list
	Insert           // the line is only in the second list
)

// Edit is one step of an edit script. A is the line's index in the first
// list (-1 for an Insert) and B its index in the second (-1 for a Delete).
type Edit struct {
	Op   Op
	A, B int
}

// Diff is a shortest edit script turning a into b: every line of a is kept
// or deleted, every line of b kept or inserted, in order, with as few
// deletions and insertions as any script has. Where several are as short,
// a deletion comes before an insertion. It answers ErrTooBig when the
// lists, without what they both start and end with, would need a table of
// more than MaxCells.
func Diff(a, b []string) ([]Edit, error) {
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

// Pair is one match of an alignment: element A of the first list with
// element B of the second.
type Pair struct{ A, B int }

// Align is the order-preserving matching of greatest total score between a
// list of n elements and a list of m: pairs whose A and B both rise, each
// element in at most one pair, only pairs that score more than zero.
// score(i, j) says how well element i of the first list matches element j
// of the second; it is called at most once for each pair. Among matchings
// of the same total, the one found is fixed by this rule: going backwards
// from the ends, leave out the first list's element before the second's,
// and pair only when pairing is strictly better. It answers ErrTooBig when
// n times m is more than MaxCells.
func Align(n, m int, score func(i, j int) int) ([]Pair, error) {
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

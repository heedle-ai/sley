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
//
// The script is fixed by this rule. The lines both lists start with are
// kept, then of what is left the lines both end with. Between them, of all
// the shortest scripts, it is the first in the order Keep, Delete, Insert:
// at each step a line is kept if it can be, else deleted if a shortest
// script deletes it there, else the other list's line is inserted.
//
// It is Myers's algorithm, run from the ends of the lists: the work is
// about the lists' length times the number of deletions and insertions,
// so two lists that are nearly alike cost little, and it is never more
// than the table.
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
	r, d := reaches(x, y)
	out := make([]Edit, 0, pre+suf+(n+m+d)/2)
	for i := 0; i < pre; i++ {
		out = append(out, Edit{Keep, i, i})
	}
	// Walk forwards. What is left of x and y from (i, j) is always d edits
	// apart, and every deletion or insertion taken leaves d-1.
	for i, j := 0, 0; i < n || j < m; {
		switch {
		case i < n && j < m && x[i] == y[j]:
			out = append(out, Edit{Keep, pre + i, pre + j})
			i, j = i+1, j+1
		case i < n && (j == m || r.within(d-1, n-i-1, m-j)):
			out = append(out, Edit{Delete, pre + i, -1})
			i, d = i+1, d-1
		default:
			out = append(out, Edit{Insert, -1, pre + j})
			j, d = j+1, d-1
		}
	}
	for k := 0; k < suf; k++ {
		out = append(out, Edit{Keep, len(a) - suf + k, len(b) - suf + k})
	}
	return out, nil
}

// reach says how far from the ends of two lists x and y each number of
// edits reaches (Myers's furthest-reaching paths, run backwards).
//
// A point (u, v) is the last u lines of x and the last v of y, on diagonal
// k = u-v. Going up a diagonal the two tails only get further apart, so
// the points of a diagonal that are at most d edits apart are the ones up
// to some furthest u. Layer d holds that u for every diagonal d edits can
// end on.
type reach struct {
	n, m  int
	far   [][]int32 // every layer's furthest points, one layer after another, in blocks
	count int       // how many points far holds
	start []int32   // where layer d begins among them
}

// reachBlock is how many points a block of reach.far holds. Blocks are
// never copied, so the layers cost what they hold and no more.
const reachBlock = 1 << 14

// span is the diagonals of layer d: lo, lo+2, and so on up to hi. Of d
// edits ending on diagonal k, (d+k)/2 delete a line of x and (d-k)/2 insert
// a line of y, and there are only n and m lines to delete and insert: so
// all the layers together hold no more points than a table of n+1 by m+1
// has cells.
func (r *reach) span(d int) (lo, hi int) {
	return max(-d, d-2*r.m), min(d, 2*r.n-d)
}

// keep adds a layer after the layers it has.
func (r *reach) keep(layer []int32) {
	r.start = append(r.start, int32(r.count))
	for len(layer) > 0 {
		if r.count == len(r.far)*reachBlock {
			r.far = append(r.far, make([]int32, min(reachBlock, (r.n+1)*(r.m+1))))
		}
		c := copy(r.far[len(r.far)-1][r.count%reachBlock:], layer)
		layer, r.count = layer[c:], r.count+c
	}
}

// within says whether the last u lines of x and the last v of y are d
// edits apart, for tails known to be either d or d+2 apart.
func (r *reach) within(d, u, v int) bool {
	lo, hi := r.span(d)
	k := u - v
	if k < lo || k > hi {
		return false
	}
	i := int(r.start[d]) + (k-lo)/2
	return u <= int(r.far[i/reachBlock][i%reachBlock])
}

// reaches fills the layers up to, but not including, the first that
// reaches the whole of both lists, and says which that is: the number of
// edits between x and y.
func reaches(x, y []string) (r reach, d int) {
	n, m := len(x), len(y)
	r = reach{n: n, m: m, start: make([]int32, 0, n+m+1)} // there are at most n+m edits
	var layer, before []int32                             // layer d, and layer d-1 with its span
	beforeLo, beforeHi := 0, -1
	for d = 0; ; d++ {
		lo, hi := r.span(d)
		layer = layer[:0]
		for k := lo; k <= hi; k += 2 {
			u := 0 // layer 0 starts at the ends
			if d > 0 {
				u = -1
				// One more line of y, from the layer before: the same u, no
				// further than y goes.
				if k+1 <= beforeHi {
					u = min(int(before[(k+1-beforeLo)/2]), m+k)
				}
				// Or one more line of x: one further, no further than x goes.
				if k-1 >= beforeLo {
					u = max(u, min(int(before[(k-1-beforeLo)/2])+1, n))
				}
			}
			// Lines that are equal cost nothing: slide up the diagonal.
			v := u - k
			for u < n && v < m && x[n-1-u] == y[m-1-v] {
				u, v = u+1, v+1
			}
			if u == n && v == m {
				return r, d
			}
			layer = append(layer, int32(u))
		}
		r.keep(layer)
		layer, before, beforeLo, beforeHi = before, layer, lo, hi
	}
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

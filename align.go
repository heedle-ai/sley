package sley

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
//
// A score below zero counts as zero, and one above 1<<30 as 1<<30. A
// negative n or m is ErrTooBig too. When either list is empty there is
// nothing to pair, and score isn't called.
//
// It is the textbook table, kept small: two rows of totals, and one byte
// for each pair of elements to say how the best matching up to it ends.
func Align(n, m int, score func(i, j int) int) ([]Pair, error) {
	if n < 0 || m < 0 || (n > 0 && m > MaxCells/n) {
		return nil, ErrTooBig
	}
	if n == 0 || m == 0 {
		return nil, nil
	}
	// ends[i*m+j] says how the best matching of the first i+1 elements with
	// the first j+1 ends.
	const (
		withoutA uint8 = iota // as well without element i of the first list
		withoutB              // else, as well without element j of the second
		paired                // else, with the two paired
	)
	ends := make([]uint8, n*m)
	// above[j] and row[j] are the best totals for the first j elements of
	// the second list with the first i and the first i+1 of the first.
	above, row := make([]int64, m+1), make([]int64, m+1)
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			v := int64(min(max(score(i, j), 0), 1<<30))
			best := max(above[j+1], row[j], above[j]+v)
			row[j+1] = best
			switch best {
			case above[j+1]:
				ends[i*m+j] = withoutA
			case row[j]:
				ends[i*m+j] = withoutB
			default:
				ends[i*m+j] = paired
			}
		}
		above, row = row, above
	}
	var out []Pair
	for i, j := n-1, m-1; i >= 0 && j >= 0; {
		switch ends[i*m+j] {
		case withoutA:
			i--
		case withoutB:
			j--
		default:
			out = append(out, Pair{i, j})
			i, j = i-1, j-1
		}
	}
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return out, nil
}

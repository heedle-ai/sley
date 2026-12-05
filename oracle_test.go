package sley

// Brute-force versions: each is the function's definition, tried on every
// possibility, with none of the function's own reasoning. They are only
// usable on small inputs, which is where the fuzz tests use them.

import "math/rand"

// bruteDistance is Distance's definition, searched breadth first: the
// fewest single edits (insert a rune, delete one, substitute one, swap two
// neighbours) that turn a into b. It tries only runes of a and b, and no
// string more than one rune longer than the longer of the two.
func bruteDistance(a, b []rune) int {
	var alphabet []rune
	have := map[rune]bool{}
	for _, r := range append(append([]rune{}, a...), b...) {
		if !have[r] {
			have[r] = true
			alphabet = append(alphabet, r)
		}
	}
	longest := max(len(a), len(b)) + 1
	seen := map[string]bool{string(a): true}
	level := [][]rune{a}
	for d := 0; ; d++ {
		var next [][]rune
		visit := func(s []rune) {
			if !seen[string(s)] {
				seen[string(s)] = true
				next = append(next, s)
			}
		}
		for _, s := range level {
			if string(s) == string(b) {
				return d
			}
			for i := range s {
				visit(append(append([]rune{}, s[:i]...), s[i+1:]...)) // delete s[i]
				for _, r := range alphabet {
					t := append([]rune{}, s...)
					t[i] = r
					visit(t) // substitute s[i]
				}
				if i+1 < len(s) {
					t := append([]rune{}, s...)
					t[i], t[i+1] = t[i+1], t[i]
					visit(t) // swap s[i] and s[i+1]
				}
			}
			if len(s) < longest {
				for i := 0; i <= len(s); i++ {
					for _, r := range alphabet {
						visit(append(append(append([]rune{}, s[:i]...), r), s[i:]...)) // insert before s[i]
					}
				}
			}
		}
		level = next
	}
}

// small is the first n runes of s, each folded onto one of the first k
// letters. Fuzzed strings become small enough for brute force this way,
// and so alike that ties and swaps turn up all the time.
func small(s string, n, k int) []rune {
	out := []rune{}
	for _, r := range s {
		if len(out) == n {
			break
		}
		out = append(out, 'a'+r%rune(k))
	}
	return out
}

// randRunes is up to n runes drawn from alphabet.
func randRunes(r *rand.Rand, alphabet []rune, n int) []rune {
	out := make([]rune, r.Intn(n+1))
	for i := range out {
		out[i] = alphabet[r.Intn(len(alphabet))]
	}
	return out
}

package sley

// Brute-force versions: each is the function's definition, tried on every
// possibility, with none of the function's own reasoning. They are only
// usable on small inputs, which is where the fuzz tests use them.

import (
	"math"
	"math/rand"
	"strconv"
	"strings"
	"unicode"
)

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

// bruteDiff is Diff's definition, by trying every script. The lines both
// lists start with are kept, then the lines both end with. Between them it
// writes out every script there is (keep a line where the two agree,
// delete one, insert one) and takes the one with the fewest deletions and
// insertions; of those, the first in the order Keep, Delete, Insert.
func bruteDiff(a, b []string) []Edit {
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	var out []Edit
	for i := 0; i < pre; i++ {
		out = append(out, Edit{Keep, i, i})
	}
	var best []Edit
	found := false
	var try func(i, j int, script []Edit)
	try = func(i, j int, script []Edit) {
		if i == len(a)-suf && j == len(b)-suf {
			if !found || bruteBefore(script, best) {
				best, found = append([]Edit{}, script...), true
			}
			return
		}
		if i < len(a)-suf && j < len(b)-suf && a[i] == b[j] {
			try(i+1, j+1, append(script, Edit{Keep, i, j}))
		}
		if i < len(a)-suf {
			try(i+1, j, append(script, Edit{Delete, i, -1}))
		}
		if j < len(b)-suf {
			try(i, j+1, append(script, Edit{Insert, -1, j}))
		}
	}
	try(pre, pre, nil)
	out = append(out, best...)
	for k := 0; k < suf; k++ {
		out = append(out, Edit{Keep, len(a) - suf + k, len(b) - suf + k})
	}
	return out
}

// bruteBefore says whether script s is to be chosen over script t: fewer
// deletions and insertions, or as many and the smaller Op at the first
// step where they differ.
func bruteBefore(s, t []Edit) bool {
	edits := func(script []Edit) (n int) {
		for _, e := range script {
			if e.Op != Keep {
				n++
			}
		}
		return n
	}
	if es, et := edits(s), edits(t); es != et {
		return es < et
	}
	for i := range s {
		if s[i].Op != t[i].Op {
			return s[i].Op < t[i].Op
		}
	}
	return false
}

// bruteCommon is the length of the longest common subsequence of a and b,
// by trying every subsequence of a.
func bruteCommon(a, b []string) int {
	best := 0
	for pick := 0; pick < 1<<len(a); pick++ {
		n, j := 0, 0
		for i := range a {
			if pick>>i&1 == 0 {
				continue
			}
			for j < len(b) && b[j] != a[i] {
				j++
			}
			if j == len(b) {
				n = -1
				break
			}
			n, j = n+1, j+1
		}
		best = max(best, n)
	}
	return best
}

// lines makes a list of lines out of s for the tests: one line for each of
// its first n bytes, folded onto the first k letters.
func lines(s string, n, k int) []string {
	out := []string{}
	for i := 0; i < len(s) && i < n; i++ {
		out = append(out, string(rune('a'+s[i]%byte(k))))
	}
	return out
}

// randLines is up to n lines drawn from the first k letters.
func randLines(r *rand.Rand, n, k int) []string {
	out := make([]string, r.Intn(n+1))
	for i := range out {
		out[i] = string(rune('a' + r.Intn(k)))
	}
	return out
}

// clamped is a score as Align reads it: at least 0, at most 1<<30.
func clamped(v int) int64 { return int64(min(max(v, 0), 1<<30)) }

// bruteTotal is the greatest total of any order-preserving matching of the
// first n elements of one list with the first m of another, by trying
// every matching: every choice of a first pair, then every matching of
// what comes after it.
func bruteTotal(n, m int, score func(i, j int) int) int64 {
	var after func(i, j int) int64
	after = func(i, j int) int64 {
		best := int64(0)
		for a := i; a < n; a++ {
			for b := j; b < m; b++ {
				best = max(best, clamped(score(a, b))+after(a+1, b+1))
			}
		}
		return best
	}
	return after(0, 0)
}

// bruteAlign is Align's rule for which matching, with every total found by
// trying every matching: going backwards from the ends, leave out the
// first list's element if the rest does as well without it, else the
// second's, else pair the two.
func bruteAlign(n, m int, score func(i, j int) int) []Pair {
	var out []Pair
	for i, j := n, m; i > 0 && j > 0; {
		switch total := bruteTotal(i, j, score); total {
		case bruteTotal(i-1, j, score):
			i--
		case bruteTotal(i, j-1, score):
			j--
		default:
			out = append(out, Pair{i - 1, j - 1})
			i, j = i-1, j-1
		}
	}
	for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
		out[l], out[r] = out[r], out[l]
	}
	return out
}

// scoresFrom makes a score function out of bytes: mostly small numbers, so
// totals tie, with now and then a score below zero or far too big.
func scoresFrom(data []byte, m int) func(i, j int) int {
	return func(i, j int) int {
		if len(data) == 0 {
			return 0
		}
		switch b := data[(i*m+j)%len(data)]; {
		case b%16 == 14:
			return -int(b)
		case b%16 == 15:
			return 1<<30 + int(b)
		default:
			return int(b % 4)
		}
	}
}

// bruteScore is Score's definition, by trying every way pattern's runes can
// be found, in order, among the first MaxText runes of text. Each way is
// scored rune by rune as Score's comment says, and the best is taken; of
// equal bests, the one whose last rune is latest, then the one before it,
// and so on back.
func bruteScore(pattern, text string) (int, []int) {
	var p, t []rune
	for _, r := range pattern {
		p = append(p, unicode.ToLower(r))
	}
	for _, r := range text {
		if len(t) < MaxText {
			t = append(t, r)
		}
	}
	if len(p) == 0 || len(p) > MaxPattern {
		return 0, nil
	}
	wordStart := func(j int) bool {
		if j == 0 {
			return true
		}
		before := t[j-1]
		return !(unicode.IsLetter(before) || unicode.IsDigit(before)) || (unicode.IsLower(before) && unicode.IsUpper(t[j]))
	}
	value := func(at []int) (sum int) {
		for i, j := range at {
			switch {
			case i > 0 && j == at[i-1]+1:
				sum += 16 + 12
			case wordStart(j):
				sum += 16 + 8
			default:
				sum += 16
			}
			if i > 0 {
				sum -= j - at[i-1] - 1
			}
		}
		return sum
	}
	later := func(a, b []int) bool { // a's runes are later than b's, from the last back
		for i := len(a) - 1; i >= 0; i-- {
			if a[i] != b[i] {
				return a[i] > b[i]
			}
		}
		return false
	}
	var best []int
	bestValue := 0
	var try func(at []int)
	try = func(at []int) {
		if len(at) == len(p) {
			if v := value(at); best == nil || v > bestValue || (v == bestValue && later(at, best)) {
				best, bestValue = append([]int{}, at...), v
			}
			return
		}
		from := 0
		if len(at) > 0 {
			from = at[len(at)-1] + 1
		}
		for j := from; j < len(t); j++ {
			if unicode.ToLower(t[j]) == p[len(at)] {
				try(append(at, j))
			}
		}
	}
	try(nil)
	if best == nil {
		return 0, nil
	}
	return max(bestValue, 1), best
}

// folded is the first n runes of s, each folded onto one of the runes of
// onto: small letters, capitals, digits and gaps, so that fuzzed strings
// have word starts, runs and repeats.
func folded(s string, n int, onto string) string {
	out, runes := []rune{}, []rune(onto)
	for _, r := range s {
		if len(out) == n {
			break
		}
		if r < 0 {
			r = -r
		}
		out = append(out, runes[int(r)%len(runes)])
	}
	return string(out)
}

// bruteRank is BM25 as the textbooks give it, with nothing worked out in
// advance: for every document and every word of the query, it counts the
// word in the document, counts the documents that hold the word, and adds
//
//	log(1 + (N-n+0.5)/(n+0.5)) * f*(k1+1) / (f + k1*(1-b+b*length/average))
//
// with k1 1.2 and b 0.75. It uses math.Log and adds in the query's own
// order, so it agrees with Rank closely, not to the last bit. The hits are
// in the documents' order.
func bruteRank(query string, docs []Doc) []Hit {
	wordsOf := func(text string) (out []string) {
		var word []rune
		for _, r := range text + " " {
			if r = unicode.ToLower(r); unicode.IsLetter(r) || unicode.IsDigit(r) {
				word = append(word, r)
			} else if len(word) > 0 {
				out, word = append(out, string(word)), nil
			}
		}
		return out
	}
	count := func(word, text string) (f int) {
		for _, w := range wordsOf(text) {
			if w == word {
				f++
			}
		}
		return f
	}
	total := 0
	for _, d := range docs {
		total += len(wordsOf(d.Text))
	}
	var hits []Hit
	for _, d := range docs {
		score, asked := 0.0, map[string]bool{}
		for _, word := range wordsOf(query) {
			f := float64(count(word, d.Text))
			if asked[word] || f == 0 {
				continue
			}
			asked[word] = true
			n := 0.0
			for _, other := range docs {
				if count(word, other.Text) > 0 {
					n++
				}
			}
			length, average := float64(len(wordsOf(d.Text))), float64(total)/float64(len(docs))
			score += math.Log(1+(float64(len(docs))-n+0.5)/(n+0.5)) * f * 2.2 / (f + 1.2*(0.25+0.75*length/average))
		}
		if score > 0 {
			hits = append(hits, Hit{d.ID, score})
		}
	}
	return hits
}

// docsFrom makes documents out of a string: one for each line, up to n of
// them. A document's ID is its line number modulo ids, so IDs repeat.
func docsFrom(corpus string, n, ids int) []Doc {
	var docs []Doc
	for i, line := range strings.Split(corpus, "\n") {
		if i == n {
			break
		}
		docs = append(docs, Doc{strconv.Itoa(i % ids), line})
	}
	return docs
}

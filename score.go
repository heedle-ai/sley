package sley

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Score says how well pattern matches text as a subsequence, ignoring
// case: 0 when pattern isn't a subsequence of text, more than 0 when it is,
// and higher the better the match. A matched rune at the start of a word
// scores more than one inside it, an unbroken run more than scattered
// runes, and a gap costs. positions are the runes of text matched, by
// index, one for each rune of pattern, rising; among matches of the same
// score, the one found puts each rune as late as it can go.
//
// An empty pattern, one longer than MaxPattern runes, and anything past
// the first MaxText runes of text match nothing.
//
// The score is a sum over the matched runes. Each scores 16. The first,
// and any that doesn't follow straight on from the one before, scores 8
// more at the start of a word (the start of the text, after anything that
// isn't a letter or a digit, or a capital after a small letter) and loses 1
// for each rune skipped since the match before. One that follows straight
// on scores 12 more instead. A match never scores less than 1. Of the
// matches with the best score, the one found has the latest last rune,
// then the latest rune before it, and so on back.
func Score(pattern, text string) (score int, positions []int) {
	// A rune is at most utf8.UTFMax bytes, so a pattern of more bytes than
	// this is too long whatever it holds, and is refused before it is read.
	if len(pattern) > utf8.UTFMax*MaxPattern {
		return 0, nil
	}
	p := []rune(strings.ToLower(pattern))
	if len(p) == 0 || len(p) > MaxPattern {
		return 0, nil
	}
	// Only the first MaxText runes of text are read. They lie within its
	// first utf8.UTFMax*MaxText bytes, and nothing past those is decoded.
	t := []rune(text[:min(len(text), utf8.UTFMax*MaxText)])
	t = t[:min(len(t), MaxText)]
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
		if j == 0 || !isWord(t[j-1]) || (unicode.IsLower(t[j-1]) && unicode.IsUpper(t[j])) {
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

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// Doc is a document to rank: an ID the caller chooses and its text.
type Doc struct{ ID, Text string }

// Hit is a document that matched a query, and how well.
type Hit struct {
	ID    string
	Score float64
}

// Rank orders docs by how well they match query, by Okapi BM25 (k1 1.2,
// b 0.75) over lower-cased words (runs of letters and digits). Only
// documents holding at least one of the query's words are returned, best
// first, equal scores by ID, at most limit of them (all, if limit is 0 or
// less). The order documents are given in doesn't matter. It answers
// ErrTooBig for more than MaxDocs documents or more than MaxRankBytes of
// text.
func Rank(query string, docs []Doc, limit int) ([]Hit, error) {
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
	for _, w := range words(query) {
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
		ws := words(d.Text)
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
			idf := math.Log(1 + (float64(len(docs))-nq+0.5)/(nq+0.5))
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

// words are text's runs of letters and digits, lower-cased.
func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !isWord(r) })
}

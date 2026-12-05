package sley

import (
	"slices"
	"sort"
	"unicode"
	"unicode/utf8"
)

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
//
// The text counted against MaxRankBytes is everything Rank reads: the
// query, and every document's ID and text. A word counts once in the
// query however often the query repeats it, and the order of the query's
// words doesn't matter either.
//
// The same inputs give the same scores, bit for bit, on every platform:
// the words' scores are added in the words' sorted order, no product is
// fused into a sum, and the logarithm is this package's own (see ln).
func Rank(query string, docs []Doc, limit int) ([]Hit, error) {
	if len(docs) > MaxDocs {
		return nil, ErrTooBig
	}
	room := MaxRankBytes - len(query)
	for _, d := range docs {
		if room < 0 {
			break
		}
		if room -= len(d.ID); room >= 0 {
			room -= len(d.Text)
		}
	}
	if room < 0 {
		return nil, ErrTooBig
	}

	// The query's words, each once, in sorted order: the order their scores
	// are added in, whatever order the query has them in.
	var terms []string
	place := map[string]int{} // each term's place in terms
	eachWord(query, func(word []byte) {
		if _, ok := place[string(word)]; !ok {
			term := string(word)
			terms, place[term] = append(terms, term), 0
		}
	})
	if len(terms) == 0 || len(docs) == 0 {
		return nil, nil
	}
	sort.Strings(terms)
	for i, term := range terms {
		place[term] = i
	}

	// One pass over each document: its length in words, and how often it
	// has each term. Words that aren't in the query are counted and dropped.
	type count struct{ term, times int32 }
	counts := make([][]count, len(docs)) // each document's terms, in sorted order
	lengths := make([]int, len(docs))
	holding := make([]int, len(terms)) // how many documents hold each term
	times := make([]int32, len(terms)) // one document's count of each term
	var seen []int32                   // the terms one document has
	words := 0
	for i, d := range docs {
		seen = seen[:0]
		eachWord(d.Text, func(word []byte) {
			lengths[i]++
			if t, ok := place[string(word)]; ok {
				if times[t] == 0 {
					seen = append(seen, int32(t))
				}
				times[t]++
			}
		})
		words += lengths[i]
		slices.Sort(seen)
		counts[i] = make([]count, len(seen))
		for k, t := range seen {
			counts[i][k] = count{t, times[t]}
			times[t] = 0
			holding[t]++
		}
	}
	avg := float64(words) / float64(len(docs))
	if avg == 0 {
		return nil, nil
	}

	// Every product below is wrapped in float64(), which stops the compiler
	// fusing it into the sum or difference it feeds: a fused multiply-add
	// rounds once where two operations round twice, and only some
	// processors have one. TestInv_NoFusedMultiplyAdd checks the compiled
	// code.
	const k1, b = 1.2, 0.75
	idf := make([]float64, len(terms))
	for t, n := range holding {
		nq := float64(n)
		idf[t] = ln(1 + (float64(len(docs))-nq+0.5)/(nq+0.5))
	}
	var hits []Hit
	for i, d := range docs {
		norm := float64(k1 * (1 - b + float64(b*float64(lengths[i])/avg)))
		var s float64
		for _, c := range counts[i] {
			f := float64(c.times)
			s += float64(idf[c.term] * float64(f*(k1+1)) / float64(f+norm))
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

// eachWord calls f with each of text's words in turn: its runs of letters
// and digits, lower-cased. The word is f's only until f returns. Nothing
// is kept of text, however long it is, but the word being read.
func eachWord(text string, f func(word []byte)) {
	var word []byte
	for _, r := range text {
		if r = unicode.ToLower(r); isWord(r) {
			word = utf8.AppendRune(word, r)
			continue
		}
		if len(word) > 0 {
			f(word)
			word = word[:0]
		}
	}
	if len(word) > 0 {
		f(word)
	}
}

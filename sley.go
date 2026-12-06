// Package sley holds heedle-ai's matching algorithms: edit distance, the
// shortest edit script between two lists of lines, order-preserving
// alignment, fuzzy subsequence scoring and BM25 ranking (roadmap 12.1).
//
// It imports only the standard library, and every function is bounded: on
// input past its limits it answers ErrTooBig (or "no match") rather than
// run on, because the text it is given is often a page's.
//
// The signatures in this package are frozen (roadmap 12.1): 12.2 and 12.4
// build against them. Change what is inside them, never their shape.
package sley

import "errors"

// ErrTooBig: the input is past the function's limits.
var ErrTooBig = errors.New("sley: input too big")

// Limits. Every function's work is bounded by these.
const (
	// MaxDistanceRunes bounds each string Distance compares.
	MaxDistanceRunes = 1024
	// MaxCells bounds the table Diff and Align may fill: the product of
	// their two lengths (after Diff trims what both lists start and end
	// with). Diff's two lists together hold at most MaxCells/16 lines.
	MaxCells = 4 << 20
	// MaxPattern and MaxText bound Score's pattern and text, in runes.
	MaxPattern = 64
	MaxText    = 1024
	// MaxDocs and MaxRankBytes bound what Rank reads: how many documents,
	// and how many bytes of query, IDs and text together.
	MaxDocs      = 10000
	MaxRankBytes = 16 << 20
)

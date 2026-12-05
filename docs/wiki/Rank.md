`Rank` orders a small set of documents by how well each matches a query, by Okapi BM25: the measure search engines have used for thirty years, where a word counts for more the fewer documents hold it, and a document counts for more the more often it says the word for its length.

```go
func Rank(query string, docs []Doc, limit int) ([]Hit, error)
```

```go
type Doc struct{ ID, Text string }
```

```go
type Hit struct {
	ID    string
	Score float64
}
```

```go
docs := []sley.Doc{
	{ID: "lisbon-tiles", Text: "Tiles in Lisbon: the best azulejo museums"},
	{ID: "porto-weather", Text: "Weather in Porto this week"},
	{ID: "lisbon-food", Text: "Lisbon food guide, with a note on tiles"},
	{ID: "tile-making", Text: "How tiles are made: clay, glaze and a kiln"},
}
hits, err := sley.Rank("lisbon tiles", docs, 10)
if err != nil {
	fmt.Println(err)
	return
}
for _, h := range hits {
	fmt.Printf("%.3f %s\n", h.Score, h.ID)
}
// Output:
// 1.065 lisbon-tiles
// 1.007 lisbon-food
// 0.325 tile-making
```

This is `ExampleRank` in `doc_examples_test.go`, so `go test` checks it.

## What it answers

- A word is a run of letters and digits, lower-cased. Nothing is stemmed and no word is left out as too common: `tile` doesn't match `tiles`.
- Only documents holding at least one of the query's words are returned, each with a score above zero.
- The best comes first. Equal scores go by ID, the smaller first.
- At most `limit` hits are returned; all of them if `limit` is 0 or less.
- The order the documents are given in doesn't matter. Nor does the order of the query's words, their case, or a word said twice.
- IDs are the caller's and needn't be different: each document is its own hit.

## The score

For each of the query's words that a document holds, it scores

```text
ln(1 + (N - n + 0.5) / (n + 0.5))  *  f * (k1 + 1) / (f + k1 * (1 - b + b * length / average))
```

and a document's score is the sum over those words. N is the number of documents and n the number that hold the word; f is how often this document says it; `length` is the document's length in words and `average` the average over all the documents. k1 is 1.2 and b is 0.75, the usual values.

## How it works

[[/images/rank-steps.svg|alt=Four steps in a row: words, lower-cased runs of letters and digits; counts, one pass a document for its length and its query words; BM25, where rare words and short documents count for more; order, best first with equal scores by ID]]

The query's words are found first, each once, and sorted. Then each document is read once, a word at a time: every word adds one to the document's length, and a word that is in the query adds one to that word's count. Nothing else is kept of a text, so a document costs what its query words cost, however long it is. When every document has been read, the counts give n and the average, and each document's score is added up over the words it holds.

## The same answer on every platform

The same query and documents give the same hits, in the same order, with the same scores to the last bit, on Linux (amd64 and arm64) and on macOS on Apple Silicon. For the other functions of this package that is easy, since they only count. `Rank` computes with floating point, where it has to be arranged:

- **Counts are whole numbers.** Lengths, word counts and document counts are integers until the last step.
- **One order of addition.** A document's score is added up over its words in the words' sorted order, whatever order the query or the document has them in. Floating-point addition gives different last bits in different orders.
- **Only the four operations.** Addition, subtraction, multiplication and division of `float64` are rounded the same way on every platform Go runs on (IEEE 754).
- **No fused multiply-add.** The Go specification lets a compiler fuse `x*y + z` into one operation that rounds once instead of twice, and Go's compiler does so on arm64 but not on amd64 by default. The specification also says how to forbid it: an explicit conversion, `float64(x*y) + z`. Every product in `Rank` is written that way. `TestInv_NoFusedMultiplyAdd` compiles the package for arm64, and for amd64 at the level that has the instruction, and fails if the compiler emitted one.
- **Its own logarithm.** `math.Log` is documented as not guaranteeing "bit-identical results across architectures", and it doesn't give them: on amd64 it is assembly that rounds after every operation, and on arm64 it is Go code that the compiler builds with fused multiply-adds. Of the 50,015,000 numbers `Rank` can ask the logarithm of (up to 10,000 documents, any number of them holding the word), the two disagree in the last bit for 601,947, about one in 83. The first is five documents that all hold the word. So `Rank` uses `ln`, in `ln.go`: the same method as `math.Log`, operation for operation, with every product converted. Its answers are `math.Log`'s to the bit on amd64, and the same on arm64.
- **Ties by ID.** Scores that are equal are ordered by ID, so the order never depends on how the sort happened to go.

`TestInv_RankIsTheSameOnEveryPlatform` and `TestInv_LnIsTheSameOnEveryPlatform` hold fixed inputs to fixed bit patterns, and CI runs them on all three platforms.

One thing does vary, between Go releases and not between platforms: which runes are letters or digits, and what their lower case is, come from the Unicode tables of the Go release that built the program.

## Bounds

| Bound | Value |
|---|---|
| Documents | At most `MaxDocs` (10,000). |
| Bytes | At most `MaxRankBytes` (16 MiB) of query, IDs and text together. Past either limit `Rank` answers `ErrTooBig` before reading anything. |
| Work | One pass over the query and over each text, with one look-up for each word; then a sort of each document's query words, and of the hits. |
| Memory | The query's different words, and for each document a count for each of them it holds. |

A text of 16 MiB of one-letter words, the most words a text can hold, allocates about 5 KiB. `TestInv_RankWorkFollowsTheText` holds it under 64 KiB.

## Laws and guards

| What | Test |
|---|---|
| The order of the documents, and of the query's words, doesn't matter | `TestLaw_RankIgnoresTheOrderOfDocuments` |
| The hits are the documents that hold a word of the query, best first, equal scores by ID; a limit keeps the first | `TestLaw_RankReturnsMatchesBestFirst` |
| More often, shorter and rarer all rank higher | `TestLaw_RankFavoursRareWordsAndShortDocuments` |
| The first version's hits and scores to the last bit, and BM25 worked out the long way on small inputs | `FuzzRank` |
| The limits, refused before reading | `TestInv_RankAnswersTooBigPastItsLimits` |
| The work follows the text | `TestInv_RankWorkFollowsTheText` |
| The same bits on every platform | `TestInv_RankIsTheSameOnEveryPlatform`, `TestInv_LnIsTheSameOnEveryPlatform`, `TestInv_LnAgreesWithMathLog`, `TestInv_NoFusedMultiplyAdd` |

See [Invariants](Invariants) for where each came from.

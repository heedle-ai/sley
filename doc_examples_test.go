package sley_test

// Runnable examples. They appear on pkg.go.dev and are checked by `go test`:
// each // Output comment must match exactly. The wiki quotes these, and
// TestInv_WikiQuotesTheExamples keeps the two the same.

import (
	"fmt"

	"github.com/heedle-ai/sley"
)

func ExampleDistance() {
	fmt.Println(sley.Distance("brwose", "browse", 2)) // two letters swapped
	fmt.Println(sley.Distance("brose", "browse", 2))  // one letter missing
	fmt.Println(sley.Distance("ask", "browse", 2))    // too far: 3 is the cut-off plus one
	// Output:
	// 1 true
	// 1 true
	// 3 false
}

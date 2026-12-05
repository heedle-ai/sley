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

func ExampleDiff() {
	before := []string{"heading", "email", "phone", "send"}
	after := []string{"heading", "email", "banner", "phone", "submit"}

	script, err := sley.Diff(before, after)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, e := range script {
		switch e.Op {
		case sley.Keep:
			fmt.Println(" ", before[e.A])
		case sley.Delete:
			fmt.Println("-", before[e.A])
		case sley.Insert:
			fmt.Println("+", after[e.B])
		}
	}
	// Output:
	//   heading
	//   email
	// + banner
	//   phone
	// - send
	// + submit
}

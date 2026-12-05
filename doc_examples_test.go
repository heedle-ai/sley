package sley_test

// Runnable examples. They appear on pkg.go.dev and are checked by `go test`:
// each // Output comment must match exactly. The wiki quotes these, and
// TestInv_WikiQuotesTheExamples keeps the two the same.

import (
	"fmt"
	"strings"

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

func ExampleAlign() {
	before := []string{"heading: Sign in", "textbox: Email", "textbox: Phone", "button: Send"}
	after := []string{"heading: Sign in", "banner: Cookies", "textbox: Email address", "textbox: Phone", "button: Send"}

	// 2 for the same line, 1 for the same kind of thing, 0 for anything else.
	score := func(i, j int) int {
		kind, _, _ := strings.Cut(before[i], ":")
		switch {
		case before[i] == after[j]:
			return 2
		case strings.HasPrefix(after[j], kind+":"):
			return 1
		}
		return 0
	}
	pairs, err := sley.Align(len(before), len(after), score)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, p := range pairs {
		fmt.Printf("%d %q is now %d %q\n", p.A, before[p.A], p.B, after[p.B])
	}
	// Output:
	// 0 "heading: Sign in" is now 0 "heading: Sign in"
	// 1 "textbox: Email" is now 2 "textbox: Email address"
	// 2 "textbox: Phone" is now 3 "textbox: Phone"
	// 3 "button: Send" is now 4 "button: Send"
}

func ExampleScore() {
	for _, pattern := range []string{"wd", "dig", "wdx"} {
		score, positions := sley.Score(pattern, "weekday-digest")
		fmt.Println(pattern, score, positions)
	}
	// Output:
	// wd 41 [0 8]
	// dig 80 [8 9 10]
	// wdx 0 []
}

func ExampleRank() {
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
}

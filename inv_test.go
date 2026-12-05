package sley

// The bounds: every function answers "too big" (or "no match") at its
// limit rather than run on, and does no more work than its limit allows.

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// allocated is how many bytes f allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// TestInv_DistanceRefusesLongStrings: a string of MaxDistanceRunes runes is
// compared, whatever it holds; one rune more is never within, even of
// itself; and a string too long in bytes is refused before it is read.
func TestInv_DistanceRefusesLongStrings(t *testing.T) {
	// At the limit, and as different as two strings can be: the whole table.
	a, b := strings.Repeat("a", MaxDistanceRunes), strings.Repeat("b", MaxDistanceRunes)
	if d, within := Distance(a, b, MaxDistanceRunes); d != MaxDistanceRunes || !within {
		t.Errorf("at the limit: Distance = %d, %v; want %d, true", d, within, MaxDistanceRunes)
	}
	// The limit is in runes, not bytes.
	wide := strings.Repeat("𝄞", MaxDistanceRunes)
	if d, within := Distance(wide, wide, 0); d != 0 || !within {
		t.Errorf("%d four-byte runes: Distance = %d, %v; want 0, true", MaxDistanceRunes, d, within)
	}
	for _, over := range []string{a + "a", wide + "𝄞", strings.Repeat("é", MaxDistanceRunes+1)} {
		for _, other := range []string{over, "a", ""} {
			if d, within := Distance(over, other, 5); d != 6 || within {
				t.Errorf("one rune over the limit: Distance = %d, %v; want 6, false", d, within)
			}
			if d, within := Distance(other, over, 5); d != 6 || within {
				t.Errorf("one rune over the limit, second: Distance = %d, %v; want 6, false", d, within)
			}
		}
	}
	huge := strings.Repeat("a", 64<<20)
	if n := testing.AllocsPerRun(5, func() { Distance(huge, huge, 5) }); n != 0 {
		t.Errorf("a 64 MiB string cost %v allocations; it must be refused unread", n)
	}
}

// TestInv_DistanceCutOffBoundsTheWork: asking "within 2?" of two strings
// at the size limit fills a band five cells wide, not the table, whether
// the strings are near or far.
func TestInv_DistanceCutOffBoundsTheWork(t *testing.T) {
	distinct := make([]rune, MaxDistanceRunes) // every rune different: the most to remember
	for i := range distinct {
		distinct[i] = rune(0x4e00 + i)
	}
	swapped := append([]rune{}, distinct...)
	swapped[500], swapped[501] = swapped[501], swapped[500]
	a, near, far := string(distinct), string(swapped), strings.Repeat("b", MaxDistanceRunes)

	if d, within := Distance(a, near, 2); d != 1 || !within {
		t.Fatalf("Distance(a, near, 2) = %d, %v; want 1, true", d, within)
	}
	if d, within := Distance(a, far, 2); d != 3 || within {
		t.Fatalf("Distance(a, far, 2) = %d, %v; want 3, false", d, within)
	}
	const band = 256 << 10 // the table would be (1025*1025) cells of 4 bytes: 4 MiB
	if n := allocated(func() { Distance(a, near, 2) }); n > band {
		t.Errorf("within 2 of a near string allocated %d bytes; the band needs under %d", n, band)
	}
	if n := allocated(func() { Distance(a, far, 2) }); n > band {
		t.Errorf("within 2 of a far string allocated %d bytes; the band needs under %d", n, band)
	}
}

// TestInv_DistanceEdgesOfTheCutOff: a negative cut-off is never within and
// gives 0; the largest cut-off there is doesn't overflow to a negative
// distance (it did: the first version answered max+1 for a string past the
// limit, which for the largest int is the smallest).
func TestInv_DistanceEdgesOfTheCutOff(t *testing.T) {
	if d, within := Distance("a", "a", -1); d != 0 || within {
		t.Errorf("Distance(a, a, -1) = %d, %v; want 0, false", d, within)
	}
	if d, within := Distance("a", "b", math.MinInt); d != 0 || within {
		t.Errorf("Distance(a, b, MinInt) = %d, %v; want 0, false", d, within)
	}
	if d, within := Distance("abc", "abd", math.MaxInt); d != 1 || !within {
		t.Errorf("Distance(abc, abd, MaxInt) = %d, %v; want 1, true", d, within)
	}
	long := strings.Repeat("a", MaxDistanceRunes+1)
	if d, within := Distance(long, long, math.MaxInt); d != math.MaxInt || within {
		t.Errorf("Distance(long, long, MaxInt) = %d, %v; want %d, false", d, within, math.MaxInt)
	}
	if d, within := Distance(strings.Repeat("a", 5000), "a", math.MaxInt); d != math.MaxInt || within {
		t.Errorf("Distance(longer, a, MaxInt) = %d, %v; want %d, false", d, within, math.MaxInt)
	}
}

// TestInv_WikiQuotesTheExamples: every Go snippet in the wiki and the
// README is, line for line, part of a runnable example in
// doc_examples_test.go or of the package's own source, so `go test`
// checks what the pages show and a signature can't drift.
func TestInv_WikiQuotesTheExamples(t *testing.T) {
	examples, err := os.ReadFile("doc_examples_test.go")
	if err != nil {
		t.Fatal(err)
	}
	// An example's body is indented once; a page quotes it flush left.
	quotable := []string{string(examples), strings.ReplaceAll("\n"+string(examples), "\n\t", "\n")}
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range sources {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		quotable = append(quotable, string(src))
	}
	pages, err := filepath.Glob("docs/wiki/*.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("README.md"); err == nil {
		pages = append(pages, "README.md")
	}
	snippet := regexp.MustCompile("(?s)```go\n(.*?)\n```")
	found := 0
	for _, page := range pages {
		text, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range snippet.FindAllStringSubmatch(string(text), -1) {
			found++
			quoted := false
			for _, q := range quotable {
				quoted = quoted || strings.Contains(q, m[1])
			}
			if !quoted {
				t.Errorf("%s has a Go snippet that is neither in doc_examples_test.go nor in the package's source:\n%s", page, m[1])
			}
		}
	}
	if found == 0 {
		t.Error("no Go snippet found in docs/wiki: the pages must quote the examples")
	}
}

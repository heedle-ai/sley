package sley

import (
	"reflect"
	"testing"
)

// Smoke tests for the frozen signatures (roadmap 12.1). The laws, the
// brute-force fuzzing and the invariants page come with 12.1 itself.

func TestDistance(t *testing.T) {
	for _, c := range []struct {
		a, b   string
		max, d int
		within bool
	}{
		{"browse", "browse", 2, 0, true},
		{"brwose", "browse", 2, 1, true}, // one swap
		{"brose", "browse", 2, 1, true},
		{"ca", "abc", 3, 2, true}, // unrestricted: swap, then insert
		{"ask", "browse", 2, 3, false},
		{"é", "e", 1, 1, true},
		{"", "abc", 2, 3, false},
	} {
		if d, within := Distance(c.a, c.b, c.max); d != c.d || within != c.within {
			t.Errorf("Distance(%q, %q, %d) = %d, %v; want %d, %v", c.a, c.b, c.max, d, within, c.d, c.within)
		}
	}
}

func TestDiff(t *testing.T) {
	a := []string{"h", "a", "b", "c", "t"}
	b := []string{"h", "a", "x", "c", "d", "t"}
	got, err := Diff(a, b)
	if err != nil {
		t.Fatal(err)
	}
	want := []Edit{{Keep, 0, 0}, {Keep, 1, 1}, {Delete, 2, -1}, {Insert, -1, 2}, {Keep, 3, 3}, {Insert, -1, 4}, {Keep, 4, 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Diff = %v, want %v", got, want)
	}
}

func TestAlign(t *testing.T) {
	a, b := []string{"x", "email", "phone", "send"}, []string{"email", "banner", "phone", "send"}
	got, err := Align(len(a), len(b), func(i, j int) int {
		if a[i] == b[j] {
			return 1
		}
		return 0
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Pair{{1, 0}, {2, 2}, {3, 3}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Align = %v, want %v", got, want)
	}
}

func TestScore(t *testing.T) {
	if s, pos := Score("xyz", "weekday digest"); s != 0 || pos != nil {
		t.Errorf("no subsequence scored %d %v", s, pos)
	}
	s, pos := Score("wd", "weekday-digest")
	if s <= 0 || !reflect.DeepEqual(pos, []int{0, 8}) {
		t.Errorf("Score(wd) = %d %v, want word starts 0 and 8", s, pos)
	}
	if run, _ := Score("dig", "weekday-digest"); run <= s {
		t.Errorf("a run of three (%d) should beat two word starts (%d)", run, s)
	}
	start, _ := Score("d", "digest")
	inside, _ := Score("g", "digest")
	if start <= inside {
		t.Errorf("a word start (%d) should beat a rune inside a word (%d)", start, inside)
	}
}

func TestRank(t *testing.T) {
	docs := []Doc{
		{"a", "Tiles in Lisbon: the best azulejo museums"},
		{"b", "Weather in Porto this week"},
		{"c", "Lisbon food guide, with a note on tiles and more tiles"},
	}
	hits, err := Rank("lisbon tiles", docs, 0)
	if err != nil || len(hits) != 2 {
		t.Fatalf("Rank = %v, %v", hits, err)
	}
	if hits[0].Score < hits[1].Score {
		t.Errorf("hits out of order: %v", hits)
	}
	rev, _ := Rank("lisbon tiles", []Doc{docs[2], docs[1], docs[0]}, 0)
	if !reflect.DeepEqual(hits, rev) {
		t.Errorf("order of documents mattered: %v, %v", hits, rev)
	}
}

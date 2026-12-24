package main

import "testing"

func TestPackZeroBudgetSkipsEverything(t *testing.T) {
	snippets := []Snippet{
		{Source: "a.txt", Text: "one", Tokens: 1},
		{Source: "b.txt", Text: "two", Tokens: 1},
	}
	result := Pack(snippets, 0)
	if len(result.Snippets) != 0 {
		t.Fatalf("packed %d snippets, want 0", len(result.Snippets))
	}
	if result.Skipped != 2 {
		t.Fatalf("skipped %d snippets, want 2", result.Skipped)
	}
	if result.Used != 0 {
		t.Fatalf("used %d tokens, want 0", result.Used)
	}
}

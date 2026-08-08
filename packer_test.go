package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountTokens(t *testing.T) {
	if got := CountTokens("one two three"); got != 3 {
		t.Fatalf("CountTokens() = %d, want 3", got)
	}
}

func TestLoadSnippets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "runbook.txt")
	body := "first line\nsecond line\n\nthird block here\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	snippets, err := LoadSnippets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(snippets) != 2 {
		t.Fatalf("got %d snippets, want 2", len(snippets))
	}
	if snippets[0].Source != "runbook.txt" {
		t.Fatalf("source = %q, want runbook.txt", snippets[0].Source)
	}
	if snippets[0].Tokens != 4 {
		t.Fatalf("tokens = %d, want 4", snippets[0].Tokens)
	}
}

func TestPackHonorsBudget(t *testing.T) {
	snippets := []Snippet{
		{Source: "b.txt", Text: "three four five", Tokens: 3},
		{Source: "a.txt", Text: "one two", Tokens: 2},
	}
	result := Pack(snippets, 4)
	if len(result.Snippets) != 1 {
		t.Fatalf("packed %d snippets, want 1", len(result.Snippets))
	}
	if result.Snippets[0].Source != "a.txt" {
		t.Fatalf("packed %q, want a.txt", result.Snippets[0].Source)
	}
	if result.Used != 2 || result.Skipped != 1 {
		t.Fatalf("used=%d skipped=%d, want 2 and 1", result.Used, result.Skipped)
	}
}

func TestPackZeroBudget(t *testing.T) {
	snippets := []Snippet{{Source: "a.txt", Text: "one two", Tokens: 2}}
	result := Pack(snippets, 0)
	if len(result.Snippets) != 0 || result.Skipped != 1 {
		t.Fatalf("packed=%d skipped=%d, want 0 and 1", len(result.Snippets), result.Skipped)
	}
}

func TestRunPrintsContext(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cron.md")
	if err := os.WriteFile(path, []byte("one two\n\nthree four five\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	code := run([]string{"--budget", "4", dir}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run() = %d, stderr=%s", code, errOut.String())
	}
	text := out.String()
	if !strings.Contains(text, "Context budget: 4 tokens") {
		t.Fatalf("missing budget header: %s", text)
	}
	if !strings.Contains(text, "Skipped 1 snippet(s)") {
		t.Fatalf("missing skip note: %s", text)
	}
}

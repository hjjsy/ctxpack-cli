package main

import (
	"fmt"
	"sort"
	"strings"
)

type PackResult struct {
	Snippets []Snippet
	Used     int
	Skipped  int
}

func Pack(snippets []Snippet, budget int) PackResult {
	result := PackResult{}
	if budget <= 0 {
		result.Skipped = len(snippets)
		return result
	}

	ordered := append([]Snippet(nil), snippets...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Tokens == ordered[j].Tokens {
			return ordered[i].Source < ordered[j].Source
		}
		return ordered[i].Tokens < ordered[j].Tokens
	})

	for _, snippet := range ordered {
		if snippet.Tokens == 0 {
			result.Skipped++
			continue
		}
		if result.Used+snippet.Tokens > budget {
			result.Skipped++
			continue
		}
		result.Snippets = append(result.Snippets, snippet)
		result.Used += snippet.Tokens
	}
	return result
}

func RenderContext(result PackResult, budget int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Context budget: %d tokens\n", budget)
	fmt.Fprintf(&b, "Used: %d tokens across %d snippets\n\n", result.Used, len(result.Snippets))
	for i, snippet := range result.Snippets {
		fmt.Fprintf(&b, "[%d] %s (%d tokens)\n", i+1, snippet.Source, snippet.Tokens)
		b.WriteString(snippet.Text)
		b.WriteString("\n\n")
	}
	if result.Skipped > 0 {
		fmt.Fprintf(&b, "Skipped %d snippet(s) that did not fit.\n", result.Skipped)
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

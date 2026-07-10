package main

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Snippet struct {
	Source string
	Text   string
	Tokens int
}

func CountTokens(text string) int {
	return len(strings.Fields(text))
}

func LoadSnippets(root string) ([]Snippet, error) {
	var snippets []Snippet
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".txt" && ext != ".md" {
			return nil
		}
		found, err := scanFile(root, path)
		if err != nil {
			return err
		}
		snippets = append(snippets, found...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(snippets, func(i, j int) bool {
		if snippets[i].Source == snippets[j].Source {
			return snippets[i].Text < snippets[j].Text
		}
		return snippets[i].Source < snippets[j].Source
	})
	return snippets, nil
}

func scanFile(root, path string) ([]Snippet, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	rel, err := filepath.Rel(root, path)
	if err != nil {
		rel = filepath.Base(path)
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var blocks []Snippet
	var lines []string
	flush := func() {
		text := strings.TrimSpace(strings.Join(lines, "\n"))
		if text != "" {
			blocks = append(blocks, Snippet{
				Source: filepath.ToSlash(rel),
				Text:   text,
				Tokens: CountTokens(text),
			})
		}
		lines = lines[:0]
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	flush()
	return blocks, nil
}

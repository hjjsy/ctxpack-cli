package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func normalizeArgs(args []string) []string {
	var flags []string
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--budget" || arg == "-budget":
			flags = append(flags, arg)
			if i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		case strings.HasPrefix(arg, "--budget=") || strings.HasPrefix(arg, "-budget="):
			flags = append(flags, arg)
		case arg == "--stats" || arg == "-stats":
			flags = append(flags, arg)
		default:
			positional = append(positional, arg)
		}
	}
	return append(flags, positional...)
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	budget := fs.Int("budget", 2048, "token budget for the packed context")
	stats := fs.Bool("stats", false, "print packing stats to stderr")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: ctxpack [flags] <snippets-dir>")
		fmt.Fprintln(stderr, "flags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(normalizeArgs(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *budget < 0 {
		fmt.Fprintln(stderr, "budget must be zero or greater")
		return 2
	}

	snippets, err := LoadSnippets(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "load snippets: %v\n", err)
		return 1
	}
	if len(snippets) == 0 {
		fmt.Fprintln(stderr, "no snippets found")
		return 1
	}

	result := Pack(snippets, *budget)
	fmt.Fprint(stdout, RenderContext(result, *budget))
	if *stats {
		fmt.Fprintf(stderr, "loaded=%d packed=%d skipped=%d used=%d budget=%d\n",
			len(snippets), len(result.Snippets), result.Skipped, result.Used, *budget)
	}
	return 0
}

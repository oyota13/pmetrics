package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const version = "0.3.0"

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pmetrics:", err)
		os.Exit(1)
	}
}

// run parses flags, loads prompts and writes the report to stdout.
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	fs.SetOutput(stderr)
	top := fs.Int("top", 0, "keep only the N highest-ranked prompts")
	sortBy := fs.String("sort", "words", "rank by words, chars or repetition")
	format := fs.String("format", "table", "output format: table or csv")
	minWords := fs.Int("min-words", 0, "skip prompts with fewer words")
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Fprintln(stdout, version)
		return nil
	}
	if *top < 0 || *minWords < 0 {
		return fmt.Errorf("--top and --min-words must not be negative")
	}
	switch *sortBy {
	case "words", "chars", "repetition":
	default:
		return fmt.Errorf("unknown sort key %q", *sortBy)
	}
	switch *format {
	case "table", "csv":
	default:
		return fmt.Errorf("unknown format %q", *format)
	}
	root := fs.Arg(0)
	if root == "" {
		return fmt.Errorf("usage: pmetrics [flags] <dir|file>")
	}
	prompts, err := LoadPrompts(root)
	if err != nil {
		return err
	}
	if len(prompts) == 0 {
		return fmt.Errorf("no prompt files found in %s", root)
	}
	stats := make([]PromptStats, 0, len(prompts))
	for _, p := range prompts {
		s := Analyze(p.Name(), p.Text)
		if s.Words < *minWords {
			continue
		}
		stats = append(stats, s)
	}
	if len(stats) == 0 {
		return fmt.Errorf("no prompts matched the filters")
	}
	SortStats(stats, *sortBy)
	if *top > 0 && *top < len(stats) {
		stats = stats[:*top]
	}
	if *format == "csv" {
		return WriteCSV(stdout, stats)
	}
	if err := WriteTable(stdout, stats); err != nil {
		return err
	}
	words, chars, avg := Summary(stats)
	fmt.Fprintf(stdout, "\n%d prompts, %d words, %d chars, mean repetition %.2f\n", len(stats), words, chars, avg)
	return nil
}

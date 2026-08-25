package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"
)

// WriteTable renders stats as an aligned table.
func WriteTable(w io.Writer, stats []PromptStats) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROMPT\tWORDS\tCHARS\tLINES\tUNIQUE\tREPEAT\tTOP PAIR")
	for _, s := range stats {
		pair := "-"
		if s.TopPair != "" {
			pair = fmt.Sprintf("%s (%d)", s.TopPair, s.TopPairN)
		}
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%.2f\t%s\n", s.Name, s.Words, s.Chars, s.Lines, s.Unique, s.Repetition, pair)
	}
	return tw.Flush()
}

// WriteCSV renders the same stats as comma separated rows.
func WriteCSV(w io.Writer, stats []PromptStats) error {
	cw := csv.NewWriter(w)
	header := []string{"prompt", "words", "chars", "lines", "unique", "repetition", "top_pair", "top_pair_count"}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, s := range stats {
		row := []string{
			s.Name,
			strconv.Itoa(s.Words),
			strconv.Itoa(s.Chars),
			strconv.Itoa(s.Lines),
			strconv.Itoa(s.Unique),
			strconv.FormatFloat(s.Repetition, 'f', 4, 64),
			s.TopPair,
			strconv.Itoa(s.TopPairN),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// Summary aggregates a collection into totals plus mean repetition.
func Summary(stats []PromptStats) (words, chars int, avgRep float64) {
	if len(stats) == 0 {
		return 0, 0, 0
	}
	for _, s := range stats {
		words += s.Words
		chars += s.Chars
		avgRep += s.Repetition
	}
	return words, chars, avgRep / float64(len(stats))
}

package main

import (
	"sort"
	"strings"
	"unicode"
)

// PromptStats holds the length and repetition measurements for one prompt.
type PromptStats struct {
	Name       string
	Words      int
	Chars      int
	Lines      int
	Unique     int
	Repetition float64
	TopPair    string
	TopPairN   int
}

// Tokenize lowercases text and splits it on anything that is not a letter,
// a digit or an apostrophe.
func Tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	})
}

// Analyze measures a prompt's length and how much of it repeats itself.
func Analyze(name, text string) PromptStats {
	tokens := Tokenize(text)
	stats := PromptStats{
		Name:  name,
		Words: len(tokens),
		Chars: len([]rune(strings.TrimSpace(text))),
		Lines: countLines(text),
	}
	if stats.Words == 0 {
		return stats
	}
	seen := make(map[string]int, len(tokens))
	for _, tok := range tokens {
		seen[tok]++
	}
	stats.Unique = len(seen)
	stats.Repetition = 1 - float64(stats.Unique)/float64(stats.Words)
	stats.TopPair, stats.TopPairN = topBigram(tokens)
	return stats
}

func countLines(text string) int {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

// topBigram finds the most frequent adjacent token pair, breaking ties by the
// alphabetically smaller pair so runs stay reproducible.
func topBigram(tokens []string) (string, int) {
	if len(tokens) < 2 {
		return "", 0
	}
	counts := make(map[string]int, len(tokens)-1)
	for i := 1; i < len(tokens); i++ {
		counts[tokens[i-1]+" "+tokens[i]]++
	}
	best, bestN := "", 0
	for pair, n := range counts {
		if n > bestN || (n == bestN && pair < best) {
			best, bestN = pair, n
		}
	}
	return best, bestN
}

// SortStats orders stats by the requested field, highest first, then by name.
func SortStats(stats []PromptStats, field string) {
	sort.SliceStable(stats, func(i, j int) bool {
		a, b := stats[i], stats[j]
		switch field {
		case "repetition":
			if a.Repetition != b.Repetition {
				return a.Repetition > b.Repetition
			}
		case "chars":
			if a.Chars != b.Chars {
				return a.Chars > b.Chars
			}
		default:
			if a.Words != b.Words {
				return a.Words > b.Words
			}
		}
		return a.Name < b.Name
	})
}

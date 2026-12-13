package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	got := Tokenize("Summarize the user's notes, then the user's list.")
	want := []string{"summarize", "the", "user's", "notes", "then", "the", "user's", "list"}
	if len(got) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAnalyzeRepetition(t *testing.T) {
	stats := Analyze("dup.txt", "go fast go fast go fast")
	if stats.Words != 6 || stats.Unique != 2 {
		t.Fatalf("words=%d unique=%d", stats.Words, stats.Unique)
	}
	if stats.Repetition < 0.66 || stats.Repetition > 0.67 {
		t.Errorf("repetition = %.3f, want about 0.667", stats.Repetition)
	}
	if stats.TopPair != "go fast" || stats.TopPairN != 3 {
		t.Errorf("top pair = %q x%d", stats.TopPair, stats.TopPairN)
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	stats := Analyze("empty.txt", "  \n\n")
	if stats.Words != 0 || stats.Repetition != 0 || stats.Lines != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestSortStatsTieBreaksByName(t *testing.T) {
	stats := []PromptStats{{Name: "b", Words: 10}, {Name: "a", Words: 10}, {Name: "c", Words: 40}}
	SortStats(stats, "words")
	if stats[0].Name != "c" || stats[1].Name != "a" || stats[2].Name != "b" {
		t.Fatalf("unexpected order: %v", stats)
	}
}

func TestLoadPromptsSkipsUnknownAndEmpty(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.md", "first prompt")
	write("b.txt", "   \n")
	write("c.json", "{}")
	prompts, err := LoadPrompts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(prompts) != 1 || prompts[0].Name() != "a.md" {
		t.Fatalf("unexpected prompts: %v", prompts)
	}
}

func TestRunCSV(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "one.txt"), []byte("alpha beta alpha beta"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"--format", "csv", "--top", "1", dir}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[1], "one.txt,4,") {
		t.Fatalf("unexpected csv: %q", out.String())
	}
}

func TestRunMinWords(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "short.txt"), []byte("two words"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "long.txt"), []byte("one two three four five"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"--format", "csv", "--min-words", "3", dir}, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "short.txt") || !strings.Contains(out.String(), "long.txt") {
		t.Fatalf("filter failed: %q", out.String())
	}
}

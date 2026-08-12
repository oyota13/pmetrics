package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Prompt is one loaded prompt file.
type Prompt struct {
	Path string
	Text string
}

var promptExts = map[string]bool{".txt": true, ".md": true, ".prompt": true}

// LoadPrompts returns every readable prompt file under root. A single file is
// accepted as well, which keeps one-off checks quick.
func LoadPrompts(root string) ([]Prompt, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", root, err)
	}
	if !info.IsDir() {
		data, err := os.ReadFile(root)
		if err != nil {
			return nil, err
		}
		return []Prompt{{Path: root, Text: string(data)}}, nil
	}
	var prompts []Prompt
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !promptExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(data)) == "" {
			return nil
		}
		prompts = append(prompts, Prompt{Path: path, Text: string(data)})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(prompts, func(i, j int) bool { return prompts[i].Path < prompts[j].Path })
	return prompts, nil
}

// Name returns the base file name used in reports.
func (p Prompt) Name() string { return filepath.Base(p.Path) }

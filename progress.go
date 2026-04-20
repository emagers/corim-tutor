package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Progress struct {
	Done map[string]bool `json:"done"`
	path string
}

func progressPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".corim-tutor", "progress.json")
}

func LoadProgress() (*Progress, error) {
	p := &Progress{Done: map[string]bool{}, path: progressPath()}
	b, err := os.ReadFile(p.path)
	if err != nil {
		return p, nil
	}
	_ = json.Unmarshal(b, p)
	if p.Done == nil {
		p.Done = map[string]bool{}
	}
	return p, nil
}

func (p *Progress) Save() error {
	if err := os.MkdirAll(filepath.Dir(p.path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	return os.WriteFile(p.path, b, 0o644)
}

func (p *Progress) MarkDone(id string) { p.Done[id] = true }

func (p *Progress) DoneCount() int {
	n := 0
	for _, v := range p.Done {
		if v {
			n++
		}
	}
	return n
}

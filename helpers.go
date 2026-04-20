package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// readJSON reads path (file or dir+name) and unmarshals into v.
func readJSON(base, name string, v any) error {
	p := base
	st, err := os.Stat(base)
	if err == nil && st.IsDir() {
		p = filepath.Join(base, name)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("could not read %s: %w", p, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: invalid JSON: %w", p, err)
	}
	return nil
}

// readFile reads a file that may live in a directory.
func readFile(base, name string) ([]byte, string, error) {
	p := base
	st, err := os.Stat(base)
	if err == nil && st.IsDir() {
		p = filepath.Join(base, name)
	}
	b, err := os.ReadFile(p)
	return b, p, err
}

// addF appends a Finding.
func addF(r *CheckResult, ok bool, msg string) {
	r.Findings = append(r.Findings, Finding{Ok: ok, Msg: msg})
}

// allPass reports whether every finding in r.Findings is Ok.
func allPass(r *CheckResult) bool {
	if len(r.Findings) == 0 {
		return false
	}
	for _, f := range r.Findings {
		if !f.Ok {
			return false
		}
	}
	return true
}

// matchEq case-insensitive normalized equality.
func matchEq(got, want string) bool {
	return strings.EqualFold(strings.TrimSpace(got), strings.TrimSpace(want))
}

// QuizItem is one question in the JSON-array quiz format.
type QuizItem struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// checkQuiz reads questions.json (an array of QuizItem) from path and
// compares each item's Answer against the expected value for its ID.
func checkQuiz(path string, expected map[string]string, hints []string) CheckResult {
	r := CheckResult{}
	var items []QuizItem
	if err := readJSON(path, "questions.json", &items); err != nil {
		return CheckResult{Findings: []Finding{{Ok: false, Msg: err.Error()}}}
	}
	seen := map[string]bool{}
	for _, it := range items {
		want, ok := expected[it.ID]
		if !ok {
			continue
		}
		seen[it.ID] = true
		got := strings.TrimSpace(it.Answer)
		match := matchEq(got, want)
		msg := fmt.Sprintf("%s — %s", it.ID, trimForDisplay(it.Question))
		if match {
			msg += "  →  " + strQ(got)
		} else {
			msg += "  →  got " + strQ(got) + ", expected " + strQ(want)
		}
		addF(&r, match, msg)
	}
	missing := []string{}
	for id := range expected {
		if !seen[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	for _, id := range missing {
		addF(&r, false, "missing answer for "+id)
	}
	r.Pass = allPass(&r)
	if !r.Pass {
		r.Hints = hints
	}
	return r
}

// renderQuiz builds the JSON scaffold content from a list of QuizItems.
func renderQuiz(items []QuizItem) string {
	b, _ := json.MarshalIndent(items, "", "  ")
	return string(b) + "\n"
}

// anyToStr converts a JSON-decoded value to its display string.
func anyToStr(v interface{}) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		// JSON numbers decode as float64; print integers without decimals.
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%v", t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

// jsonUnmarshal is re-exported for lesson files that want permissive decoding.
func jsonUnmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }

func trimForDisplay(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 70 {
		s = s[:67] + "..."
	}
	return s
}

// runQuizItems performs the same scoring logic as checkQuiz but on a
// caller-supplied []QuizItem (so integer answers can be pre-stringified).
func runQuizItems(items []QuizItem, expected map[string]string, hints []string, r *CheckResult) CheckResult {
	seen := map[string]bool{}
	for _, it := range items {
		want, ok := expected[it.ID]
		if !ok {
			continue
		}
		seen[it.ID] = true
		got := strings.TrimSpace(it.Answer)
		match := matchEq(got, want)
		msg := fmt.Sprintf("%s — %s", it.ID, trimForDisplay(it.Question))
		if match {
			msg += "  →  " + strQ(got)
		} else {
			msg += "  →  got " + strQ(got) + ", expected " + strQ(want)
		}
		addF(r, match, msg)
	}
	missing := []string{}
	for id := range expected {
		if !seen[id] {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	for _, id := range missing {
		addF(r, false, "missing answer for "+id)
	}
	r.Pass = allPass(r)
	if !r.Pass {
		r.Hints = hints
	}
	return *r
}

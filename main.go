// corim-tutor — an interactive CLI to learn CoRIM (draft-ietf-rats-corim).
//
// Usage:
//
//	corim-tutor list
//	corim-tutor show <lesson-id>
//	corim-tutor scaffold <lesson-id> [--out dir]
//	corim-tutor check <lesson-id> <path>
//	corim-tutor progress
//	corim-tutor tooling
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		// No args = jump into the next uncompleted lesson.
		cmdNext()
		return
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	switch cmd {
	case "list":
		cmdList()
	case "next":
		cmdNext()
	case "show":
		if len(args) < 1 {
			die("show requires <lesson-id>")
		}
		cmdShow(args[0])
	case "scaffold":
		cmdScaffold(args)
	case "check":
		if len(args) < 1 {
			die("check requires <lesson-id> [path]")
		}
		path := ""
		if len(args) >= 2 {
			path = args[1]
		}
		cmdCheck(args[0], path)
	case "reset":
		cmdReset(args)
	case "progress":
		cmdProgress()
	case "tooling":
		cmdTooling()
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`corim-tutor — learn CoRIM hands-on

Quick start:
  corim-tutor                 Auto-pick your next lesson and drop you into it

Commands:
  list                        Show all lessons and your progress
  next                        Open the next uncompleted lesson (auto-scaffolds)
  show <id>                   Open a specific lesson (auto-scaffolds)
  check <id> [path]           Validate your submission. Path defaults to ./work/<id>
  scaffold <id> [--out dir]   (Re)write starter files; --force overwrites
  progress                    Summary of completed lessons
  reset [<id>|--all]          Clear progress for a lesson (or all)
  tooling                     Existing CoRIM tooling (cocli, Veraison, VSCode, CI/CD)
  help                        This message

Typical flow:
  corim-tutor                  # auto-scaffolds, shows concept + where to edit
  # edit the files it tells you about
  corim-tutor check 01-rats    # path defaults to ./work/01-rats
`)
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "error: "+msg)
	os.Exit(2)
}

func cmdList() {
	p, _ := LoadProgress()
	fmt.Println("CoRIM Tutor — Lessons")
	fmt.Println(strings.Repeat("─", 60))
	for _, l := range Lessons() {
		mark := "· "
		if p.Done[l.ID] {
			mark = "✓ "
		}
		fmt.Printf("%s%-26s %s\n", mark, l.ID, l.Title)
	}
	fmt.Println()
	fmt.Printf("Done: %d / %d\n", p.DoneCount(), len(Lessons()))
	fmt.Println("Start with:  corim-tutor show 01-rats")
}

func cmdShow(id string) {
	l := findLesson(id)
	dir := defaultWorkDir(l.ID)
	created, existing := ensureScaffold(l, dir, false)

	fmt.Printf("═══ %s — %s ═══\n\n", l.ID, l.Title)
	if l.Companion != "" {
		fmt.Println("COMPANION REFERENCE")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("Open this alongside the lesson for tables & worked examples:\n")
		fmt.Printf("  %s\n\n", l.Companion)
	}
	fmt.Println("CONCEPT")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println(strings.TrimSpace(l.Concept))
	fmt.Println()
	fmt.Println("EXERCISE")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println(strings.TrimSpace(l.Exercise))
	fmt.Println()
	fmt.Println("YOUR WORKSPACE")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("Directory: %s\n", dir)
	if len(created) > 0 {
		fmt.Println("Scaffolded (newly created):")
		for _, f := range created {
			fmt.Printf("  + %s\n", f)
		}
	}
	if len(existing) > 0 {
		fmt.Println("Already present (left untouched — use `scaffold --force` to reset):")
		for _, f := range existing {
			fmt.Printf("  · %s\n", f)
		}
	}
	fmt.Println()
	fmt.Println("NEXT")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("1. Edit the file(s) above.\n")
	fmt.Printf("2. Run:  corim-tutor check %s\n", l.ID)
}

func cmdNext() {
	p, _ := LoadProgress()
	for _, l := range Lessons() {
		if !p.Done[l.ID] {
			cmdShow(l.ID)
			return
		}
	}
	fmt.Println("🎓  You've completed every lesson! Run `corim-tutor list` to revisit,")
	fmt.Println("    or `corim-tutor reset --all` to start over.")
}

func cmdScaffold(args []string) {
	fs := flag.NewFlagSet("scaffold", flag.ExitOnError)
	out := fs.String("out", "", "output directory (default ./work/<id>)")
	force := fs.Bool("force", false, "overwrite files that already exist")
	var id string
	var rest []string
	for i := 0; i < len(args); i++ {
		if id == "" && !strings.HasPrefix(args[i], "-") {
			id = args[i]
			continue
		}
		rest = append(rest, args[i])
	}
	_ = fs.Parse(rest)
	if id == "" {
		die("scaffold requires <lesson-id>")
	}
	l := findLesson(id)
	dir := *out
	if dir == "" {
		dir = defaultWorkDir(l.ID)
	}
	created, existing := ensureScaffold(l, dir, *force)
	for _, f := range created {
		fmt.Printf("wrote %s\n", f)
	}
	for _, f := range existing {
		fmt.Printf("skip  %s (already exists; pass --force to overwrite)\n", f)
	}
	fmt.Printf("\nEdit the files, then run:  corim-tutor check %s %s\n", l.ID, dir)
}

// defaultWorkDir returns the canonical workspace for a lesson.
func defaultWorkDir(id string) string { return filepath.Join("work", id) }

// ensureScaffold writes any missing scaffold files for l into dir.
// Returns (created, existing) file paths.
func ensureScaffold(l Lesson, dir string, force bool) (created, existing []string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		die(err.Error())
	}
	for name, content := range l.Scaffold {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil && !force {
			existing = append(existing, p)
			continue
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			die(err.Error())
		}
		created = append(created, p)
	}
	return
}

func cmdCheck(id, path string) {
	l := findLesson(id)
	if path == "" {
		path = defaultWorkDir(l.ID)
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "No workspace at %s yet. Run:  corim-tutor show %s\n", path, l.ID)
		os.Exit(2)
	}
	res := l.Check(path)
	for _, f := range res.Findings {
		sym := "✗"
		if f.Ok {
			sym = "✓"
		}
		fmt.Printf("  %s %s\n", sym, f.Msg)
	}
	if len(res.Hints) > 0 {
		fmt.Println("\nHints:")
		for _, h := range res.Hints {
			fmt.Printf("  • %s\n", h)
		}
	}
	fmt.Println()
	if res.Pass {
		fmt.Printf("🎉  Lesson %s complete!\n", l.ID)
		p, _ := LoadProgress()
		p.MarkDone(l.ID)
		_ = p.Save()
		// suggest next
		next := nextLesson(l.ID)
		if next != "" {
			fmt.Printf("Next:  corim-tutor show %s\n", next)
		}
	} else {
		fmt.Printf("Not quite yet — fix the ✗ items and re-run.\n")
		os.Exit(1)
	}
}

func cmdProgress() {
	p, _ := LoadProgress()
	ids := make([]string, 0, len(p.Done))
	for id := range p.Done {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	fmt.Printf("Completed %d / %d lessons\n", p.DoneCount(), len(Lessons()))
	for _, id := range ids {
		fmt.Printf("  ✓ %s\n", id)
	}
}

func cmdReset(args []string) {
	p, _ := LoadProgress()
	if len(args) == 0 {
		die("reset requires <lesson-id> or --all")
	}
	if args[0] == "--all" || args[0] == "all" {
		p.Done = map[string]bool{}
		_ = p.Save()
		fmt.Println("All progress cleared.")
		return
	}
	id := args[0]
	_ = findLesson(id) // validates
	delete(p.Done, id)
	_ = p.Save()
	fmt.Printf("Cleared progress for %s.\n", id)
}

func findLesson(id string) Lesson {
	for _, l := range Lessons() {
		if l.ID == id {
			return l
		}
	}
	die(fmt.Sprintf("unknown lesson %q — try `corim-tutor list`", id))
	return Lesson{}
}

func nextLesson(id string) string {
	ls := Lessons()
	for i, l := range ls {
		if l.ID == id && i+1 < len(ls) {
			return ls[i+1].ID
		}
	}
	return ""
}

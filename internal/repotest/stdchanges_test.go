package repotest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStdChangesHeading: each std/changes/MODULE.md (decision 0276) opens
// with its one "# std/MODULE changes" heading on line 1, and its entries,
// newest first, follow it. Ten logs had the heading mid-file (sql.md at
// line 260), because new entries were put at the top of the file, above
// it (task #2051, 2026-12-12). A nested module's log is nested too
// (std/changes/term/vt.md, which pushq requires for std/term/vt), and the
// walk goes into folders: it globbed std/changes/*.md and never read
// term/vt.md (task #2325).
func TestStdChangesHeading(t *testing.T) {
	errs, n := changesHeadingErrs(filepath.Join(root, "std", "changes"))
	if n == 0 {
		t.Fatalf("no std/changes/*.md under %s", root)
	}
	for _, e := range errs {
		t.Error(e)
	}
}

// changesHeadingErrs walks dir and its folders: each .md file but
// README.md that breaks the rule, as "std/changes/PATH: why", and the
// number of logs read.
func changesHeadingErrs(dir string) ([]string, int) {
	var errs []string
	n := 0
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" || d.Name() == "README.md" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		n++
		rel, _ := filepath.Rel(dir, path)
		if msg := changesHeadingErr(string(b)); msg != "" {
			errs = append(errs, "std/changes/"+filepath.ToSlash(rel)+": "+msg)
		}
		return nil
	})
	if err != nil {
		errs = append(errs, err.Error())
	}
	return errs, n
}

// TestChangesHeadingErrsNested: a nested log with its heading mid-file is
// reported by its path (task #2325: the glob skipped folders).
func TestChangesHeadingErrsNested(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, text string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "## not a log\n")
	write("term.md", "# std/term changes\n\n## 2026-12-16: new: a\n")
	write("term/vt.md", "## 2026-12-16: new: a\n\n# std/term/vt changes\n")
	write("term/README.md", "## not a log\n")
	errs, n := changesHeadingErrs(dir)
	if n != 2 {
		t.Errorf("read %d logs, want 2 (term.md and term/vt.md; READMEs skipped)", n)
	}
	if len(errs) != 1 || !strings.HasPrefix(errs[0], "std/changes/term/vt.md: the heading # std/term/vt changes is on line 3") {
		t.Errorf("errors = %q, want one for std/changes/term/vt.md's heading on line 3", errs)
	}
}

// changesHeadingErr is why text breaks the rule, or "".
func changesHeadingErr(text string) string {
	lines := strings.Split(text, "\n")
	where := "a new entry goes right below the heading on line 1, above the newest one (decision 0276: newest first)"
	if !strings.HasPrefix(lines[0], "# ") {
		for i, l := range lines {
			if strings.HasPrefix(l, "# ") {
				return "the heading " + l + " is on line " + itoa(i+1) + ", not line 1: move it to the top; " + where
			}
		}
		return "no \"# std/MODULE changes\" heading on line 1; " + where
	}
	for i, l := range lines[1:] {
		if strings.HasPrefix(l, "# ") {
			return "a second heading on line " + itoa(i+2) + " (" + l + "); " + where
		}
	}
	return ""
}

func TestChangesHeadingErr(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"# std/x changes\n\n## 2026-12-12: fix: a\n", ""},
		{"## 2026-12-12: fix: a\n\n# std/x changes\n\n## 2026-12-11: fix: b\n", "the heading # std/x changes is on line 3, not line 1"},
		{"## 2026-12-12: fix: a\n", "no \"# std/MODULE changes\" heading on line 1"},
		{"# std/x changes\n\n# std/x changes\n", "a second heading on line 3"},
	} {
		got := changesHeadingErr(c.in)
		if c.want == "" && got != "" || c.want != "" && !strings.HasPrefix(got, c.want) {
			t.Errorf("changesHeadingErr(%q) = %q, want prefix %q", c.in, got, c.want)
		}
		if got != "" && !strings.Contains(got, "a new entry goes right below the heading") {
			t.Errorf("changesHeadingErr(%q) does not say where an entry goes: %q", c.in, got)
		}
	}
}

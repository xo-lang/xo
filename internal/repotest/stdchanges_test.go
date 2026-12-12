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
// it (task #2051, 2026-12-12).
func TestStdChangesHeading(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, "std", "changes", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no std/changes/*.md under %s (%v)", root, err)
	}
	for _, f := range files {
		if filepath.Base(f) == "README.md" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if msg := changesHeadingErr(string(b)); msg != "" {
			t.Errorf("std/changes/%s: %s", filepath.Base(f), msg)
		}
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

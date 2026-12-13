package repotest

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// agentsLog matches a job log path under the installed scripts'
// directory, ~/xo-lead/agents: a NAME-cmd.log or other *.log there, in a
// shell, Go, Python or TypeScript line.
var agentsLog = regexp.MustCompile("agents/[^ \"'`]*\\.log\\b|\"agents\", [^)]*\\.log|\"agents\", [a-zA-Z.]+\\+\"-cmd")

// TestAgentsDirScriptsOnly (task #2128, lead 2026-12-13): no script under
// scripts/lead names a log path in agents/. Job logs go to
// $LEAD/logs/YYYY-MM/ (heavyd's JobLog, `heavyd logpath`); agents/ had
// grown to 69,809 entries, 69,613 of them logs, and ls on it failed. A
// comment may still name the old place; tests are exempt (they build a
// lead directory of their own).
func TestAgentsDirScriptsOnly(t *testing.T) {
	dir := filepath.Join(root, "scripts", "lead")
	var bad []string
	filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		n := e.Name()
		switch filepath.Ext(n) {
		case ".sh", ".go", ".py", ".ts":
		default:
			return nil
		}
		if strings.Contains(n, "_test.") || n == "test-heavy.sh" {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		for ln := 1; sc.Scan(); ln++ {
			l := strings.TrimSpace(sc.Text())
			// a comment, or a fallback beside heavyd's lookup (an old
			// heavyd, or a test lead with no heavyd binary)
			if strings.HasPrefix(l, "#") || strings.HasPrefix(l, "//") || strings.Contains(l, "logpath") {
				continue
			}
			if m := agentsLog.FindString(l); m != "" {
				rel, _ := filepath.Rel(root, p)
				bad = append(bad, rel+":"+itoa(ln)+": "+m)
			}
		}
		return nil
	})
	for _, b := range bad {
		t.Errorf("%s: a log path in agents/; write it under $LEAD/logs/YYYY-MM (heavyd logpath -new NAME, or JobLog/NewJobLog in heavyd)", b)
	}
}

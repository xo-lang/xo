package repotest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// A script the docs or other scripts run directly (as a command, not
// through bash, sh or `.`) is tracked with mode 100755: 92e38dd9e3
// (#1654) dropped scripts/seed-cut.sh's executable bit and the lead's
// seed cut failed "permission denied" (lead, 2026-12-07).
//
// A use counts as direct when the path is at a command's position: the
// line's start, after ;, &&, ||, |, $(, then, do or else, after VAR=x
// assignments, exec, nohup, env, time or timeout N, or after
// `heavy.sh NAME`. Shell and YAML lines are read whole (comments
// skipped); Markdown is read in fenced blocks whole, and in indented
// blocks and inline code spans only where arguments follow the path (a
// bare `scripts/x.sh` in prose names the file, it does not run it).

var (
	execLead = `(?:^|;|&&|\|\||\||\$\(|^\(|\bthen\s|\bdo\s|\belse\s)\s*` +
		`(?:[A-Za-z_][A-Za-z0-9_]*=(?:[^$\s]\S*|\$[^(\s]\S*)?\s+)*` +
		`(?:(?:exec|nohup|env(?:\s+-u\s+\S+)*|time|timeout\s+\S+)\s+)*` +
		`(?:\S*heavy\.sh\s+\S+\s+)?`
	execPath   = `(?:"?\$\{?[A-Za-z_]+\}?"?/|\./)?(scripts/[\w./-]+\.sh)`
	execCmd    = regexp.MustCompile(execLead + execPath + `(?:\s|$|[;&|)"'])`)
	execCmdArg = regexp.MustCompile(execLead + execPath + `\s+[\w$"/-]`)
	execFence  = regexp.MustCompile("^\\s*```")
	execIndent = regexp.MustCompile(`^    +\S`)
	execList   = regexp.MustCompile(`^\s*(?:[-*]|\d+\.)\s`)
	execSpan   = regexp.MustCompile("`([^`]+)`")
	execPrompt = regexp.MustCompile(`^\s*\$\s+`)
	execPara   = regexp.MustCompile(`\n\s*\n`)
)

// directScriptUses returns the scripts/*.sh paths a file's text runs
// directly, each with the 1-based line of its first such use.
func directScriptUses(name, text string) map[string]int {
	got := map[string]int{}
	add := func(re *regexp.Regexp, line int, s string) {
		for _, m := range re.FindAllStringSubmatch(strings.TrimSpace(s), -1) {
			if _, ok := got[m[1]]; !ok {
				got[m[1]] = line
			}
		}
	}
	lines := strings.Split(text, "\n")
	if !strings.HasSuffix(name, ".md") {
		for i, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), "#") {
				continue
			}
			add(execCmd, i+1, l)
		}
		return got
	}
	fence := false
	for i, l := range lines {
		if execFence.MatchString(l) {
			fence = !fence
			continue
		}
		if fence {
			add(execCmd, i+1, execPrompt.ReplaceAllString(l, ""))
		} else if execIndent.MatchString(l) && !execList.MatchString(l) {
			add(execCmdArg, i+1, l)
		}
	}
	line := 1
	for _, para := range execPara.Split(text, -1) {
		for _, m := range execSpan.FindAllStringSubmatch(strings.ReplaceAll(para, "\n", " "), -1) {
			add(execCmdArg, line, m[1])
		}
		line += strings.Count(para, "\n") + 2
	}
	return got
}

func TestDirectScriptUses(t *testing.T) {
	cases := []struct {
		name, text string
		want       []string
	}{
		{"a.sh", "scripts/seed-cut.sh 0.1.0 n w\n", []string{"scripts/seed-cut.sh"}},
		{"a.sh", "x && \"$R\"/scripts/a.sh\n", []string{"scripts/a.sh"}},
		{"a.sh", "x && $R/scripts/a.sh go\n", []string{"scripts/a.sh"}},
		{"a.sh", "bash scripts/a.sh\n. scripts/b.sh\nsource scripts/c.sh\n# scripts/d.sh x\n", nil},
		{"a.sh", "s=$(. scripts/gatelib/gatelib.sh && f)\n", nil},
		{"a.sh", "HEAVY_CLASS=gate ~/a/heavy.sh cut scripts/seed-cut.sh 1 2 3\n", []string{"scripts/seed-cut.sh"}},
		{"a.sh", "echo \"(scripts/w.sh VERSION)\"\n", nil},
		{"a.md", "The cut (`scripts/seed-cut.sh`) runs.\n", nil},
		{"a.md", "Run `XO_SEED_TAG=v1 scripts/seed-cut.sh 0.1.0\nNOTES WORKDIR` now.\n", []string{"scripts/seed-cut.sh"}},
		{"a.md", "```sh\n$ scripts/a.sh\n```\n", []string{"scripts/a.sh"}},
		{"a.md", "      scripts/a.sh X.Y.0 notes w\n", []string{"scripts/a.sh"}},
		{"a.md", "    - scripts/a.sh x\n", nil},
	}
	for i, c := range cases {
		got := directScriptUses(c.name, c.text)
		var keys []string
		for k := range got {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if strings.Join(keys, ",") != strings.Join(c.want, ",") {
			t.Errorf("case %d (%q): got %v, want %v", i, c.text, keys, c.want)
		}
	}
}

func TestDirectScriptsExecutable(t *testing.T) {
	out, err := exec.Command("git", "-C", root, "ls-files", "-s", "--", "scripts").Output()
	if err != nil {
		t.Skipf("git ls-files: %v", err)
	}
	mode := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) == 4 && strings.HasSuffix(f[3], ".sh") {
			mode[f[3]] = f[0]
		}
	}
	files, err := exec.Command("git", "-C", root, "ls-files", "-z", "--", "*.md", "*.sh", "*.yml", "*.yaml").Output()
	if err != nil {
		t.Skipf("git ls-files: %v", err)
	}
	var bad []string
	seen := map[string]bool{}
	for _, name := range bytes.Split(files, []byte{0}) {
		n := string(name)
		if n == "" || n == "CHANGELOG.md" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, n))
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		for p, line := range directScriptUses(n, string(data)) {
			if mode[p] == "100644" && !seen[p] {
				seen[p] = true
				bad = append(bad, p+" (run directly at "+n+":"+strconv.Itoa(line)+")")
			}
		}
	}
	sort.Strings(bad)
	for _, b := range bad {
		t.Errorf("%s is not executable in git: git update-index --chmod=+x it", b)
	}
}

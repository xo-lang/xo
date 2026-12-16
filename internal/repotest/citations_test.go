package repotest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// citeSection is one numbered section of a spec file: its text, with its
// subsections.
type citeSection struct {
	num  string
	text string
}

var citeHeading = regexp.MustCompile(`^(#{2,4}) ([0-9]+(?:\.[0-9]+)*[a-z]?)[. ]`)

// specSections reads spec/NAME's numbered sections (## N., ### N.M,
// #### N.M.K); a section's text runs to the next heading of the same or
// a higher level.
func citeSections(t *testing.T, name string) map[string]citeSection {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "spec", name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	type open struct {
		num   string
		level int
		start int
	}
	out := map[string]citeSection{}
	var stack []open
	closeTo := func(level, end int) {
		for len(stack) > 0 && stack[len(stack)-1].level >= level {
			o := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			out[o.num] = citeSection{num: o.num, text: strings.Join(lines[o.start:end], "\n")}
		}
	}
	for i, line := range lines {
		if !strings.HasPrefix(line, "#") {
			continue
		}
		level := len(line) - len(strings.TrimLeft(line, "#"))
		if level < 2 {
			continue
		}
		m := citeHeading.FindStringSubmatch(line)
		closeTo(level, i)
		if m != nil {
			stack = append(stack, open{num: strings.TrimSuffix(m[2], "."), level: level, start: i})
		}
	}
	closeTo(0, len(lines))
	return out
}

var (
	// `core 3.5`, `core 3.5, 15`, `toolchain 10.6`, then what follows
	citeRe = regexp.MustCompile(`\b(core|toolchain) ([0-9]+(?:\.[0-9]+)?[a-z]?(?:, [0-9]+(?:\.[0-9]+)?[a-z]?)*)([^\n]{0,24})`)
	// `: Name` or ` (Name)` naming a production, or ` operators` /
	// ` precedence`
	citeNameRe = regexp.MustCompile(`^(?::\s*|\s*\()([A-Z][A-Za-z]+)\b`)
	citeOpsRe  = regexp.MustCompile(`^\s+(operators|precedence)\b`)
	productRe  = regexp.MustCompile(`(?m)^([A-Z][A-Za-z]*)\s+=\s`)
)

// TestSpecCitationsResolve checks every `core N` and `toolchain N` a
// compiler or std source file, spec/toolchain.md or spec/std.md cites:
// the section exists, a production it names (`core 2.4: FnSig`, `core
// 1.1 (File)`) is defined in it, and `core N operators` or `precedence`
// is the section with the operator precedence. Task #2377 moved the
// grammar from section 15 into the sections of its constructs (decision
// 0830); diagnostics that cite `core 15: FnSig` would point at a section
// that no longer has it.
func TestSpecCitationsResolve(t *testing.T) {
	core := citeSections(t, "core.md")
	toolchain := citeSections(t, "toolchain.md")
	known := map[string]bool{}
	for _, s := range core {
		for _, m := range productRe.FindAllStringSubmatch(s.text, -1) {
			known[m[1]] = true
		}
	}
	var files []string
	for _, dir := range []string{"compiler", "std"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(p, ".xo") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	files = append(files, filepath.Join(root, "spec", "toolchain.md"), filepath.Join(root, "spec", "std.md"))
	sort.Strings(files)
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(root, f)
		for i, line := range strings.Split(string(b), "\n") {
			for _, m := range citeRe.FindAllStringSubmatch(line, -1) {
				n++
				secs := core
				if m[1] == "toolchain" {
					secs = toolchain
				}
				var cited []citeSection
				for _, num := range strings.Split(m[2], ", ") {
					s, ok := secs[num]
					if !ok {
						t.Errorf("%s:%d cites %s %s, which spec/%s.md has no section for", rel, i+1, m[1], num, m[1])
						continue
					}
					cited = append(cited, s)
				}
				if m[1] != "core" || len(cited) == 0 {
					continue
				}
				if nm := citeNameRe.FindStringSubmatch(m[3]); nm != nil && known[nm[1]] {
					re := regexp.MustCompile(`(?m)^` + nm[1] + `\s+=\s`)
					found := false
					for _, s := range cited {
						found = found || re.MatchString(s.text)
					}
					if !found {
						t.Errorf("%s:%d cites %s %s: %s, which is defined elsewhere in spec/core.md", rel, i+1, m[1], m[2], nm[1])
					}
				}
				if citeOpsRe.MatchString(m[3]) {
					found := false
					for _, s := range cited {
						found = found || strings.Contains(s.text, "Operator precedence")
					}
					if !found {
						t.Errorf("%s:%d cites core %s for the operators, but the precedence is in another section", rel, i+1, m[2])
					}
				}
			}
		}
	}
	if n < 100 {
		t.Fatalf("only %d citations found; the pattern no longer matches the sources", n)
	}
}

var (
	grammarQuoted  = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)
	grammarComment = regexp.MustCompile(`//.*`)
	grammarName    = regexp.MustCompile(`\b[A-Z][A-Za-z]*\b`)
)

// TestSpecGrammarDefined checks spec/core.md's grammar blocks (fenced
// blocks whose first line defines a production): every non-terminal a
// production uses is defined, and each is defined once. Task #2377 found
// DocComment used by TopDecl, Field and Variant but defined nowhere.
func TestSpecGrammarDefined(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root, "spec", "core.md"))
	if err != nil {
		t.Fatal(err)
	}
	defined := map[string]int{}
	used := map[string]int{}
	var block []string
	in := false
	blocks := 0
	flush := func() {
		if len(block) == 0 || !productRe.MatchString(block[0]+"\n") {
			return
		}
		blocks++
		for _, line := range block {
			line = grammarComment.ReplaceAllString(grammarQuoted.ReplaceAllString(line, `""`), "")
			if m := productRe.FindStringSubmatch(line + "\n"); m != nil {
				defined[m[1]]++
				line = line[len(m[0]):]
			}
			for _, n := range grammarName.FindAllString(line, -1) {
				if _, ok := used[n]; !ok {
					used[n] = 0
				}
				used[n]++
			}
		}
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			if in {
				flush()
				block = nil
			}
			in = !in
			continue
		}
		if in {
			block = append(block, line)
		}
	}
	if blocks < 20 {
		t.Fatalf("only %d grammar blocks found in spec/core.md", blocks)
	}
	var names []string
	for n := range used {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if defined[n] == 0 {
			t.Errorf("spec/core.md's grammar uses %s, which no production defines", n)
		}
	}
	for n, c := range defined {
		if c > 1 {
			t.Errorf("spec/core.md defines %s %d times", n, c)
		}
	}
}

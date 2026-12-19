package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestDocStdList: `xo doc std` lists the std modules this xo ships, a
// line each with its summary (the AWS agent's feedback log, 2026-11-04:
// "does std have X" had no one command answer).
func TestDocStdList(t *testing.T) {
	t.Parallel()
	var out, errOut bytes.Buffer
	if code := run(t, []string{"doc", "std"}, &out, &errOut); code != 0 {
		t.Fatalf("xo doc std: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	got := out.String()
	for _, want := range []string{"std/jwt ", "JSON Web Tokens", "std/http ", "HTTP servers and clients", "modules in "} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "std/prelude") || strings.Contains(got, "Declaration file") {
		t.Errorf("the prelude or a boilerplate summary is listed:\n%s", got)
	}
	// a nested module (std/term/vt.xo) is listed too, and no file of
	// std/native: pkg.xolang.org renders the modules this list names, and
	// 0.64.1's std index had no std/term/vt (task #2382, 2026-12-17)
	var js bytes.Buffer
	if code := run(t, []string{"doc", "--json", "std"}, &js, &errOut); code != 0 {
		t.Fatalf("xo doc --json std: exit %d\n%s", code, errOut.String())
	}
	var mods []struct {
		Module string `json:"module"`
	}
	if err := json.Unmarshal(js.Bytes(), &mods); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, m := range mods {
		seen[m.Module] = true
		if strings.HasPrefix(m.Module, "std/native/") || strings.Contains(m.Module, "testdata") || strings.HasSuffix(m.Module, "_test") {
			t.Errorf("listed %s, not a std module", m.Module)
		}
	}
	for _, want := range []string{"std/term/vt", "std/term", "std/xml"} {
		if !seen[want] {
			t.Errorf("xo doc --json std does not list %s", want)
		}
	}
}

// TestDocStdNestedRule: a nested module is std/DIR/NAME.xo under its
// parent module std/DIR.xo (std/term/vt under std/term); a directory with
// no parent file (std/llrt's runtime files, any other) lists nothing
// (lead review of task #2382, 2026-12-17).
func TestDocStdNestedRule(t *testing.T) {
	std := filepath.Join(t.TempDir(), "std")
	for name, text := range map[string]string{
		"term.xo":     "// std/term: Terminal colors.\n",
		"term/vt.xo":  "// std/term/vt: A terminal emulator.\n",
		"llrt/rt.xo":  "// a runtime file\n",
		"orphan/x.xo": "// no std/orphan.xo\n",
		"prelude.xo":  "// the prelude\n",
	} {
		p := filepath.Join(std, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	setenv(t, "XO_STD", std)
	var out, errOut bytes.Buffer
	if code := run(t, []string{"doc", "--json", "std"}, &out, &errOut); code != 0 {
		t.Fatalf("xo doc --json std: exit %d\n%s", code, errOut.String())
	}
	var mods []struct {
		Module string `json:"module"`
	}
	if err := json.Unmarshal(out.Bytes(), &mods); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range mods {
		got = append(got, m.Module)
	}
	if strings.Join(got, " ") != "std/term std/term/vt" {
		t.Errorf("xo doc --json std listed %v, want [std/term std/term/vt]", got)
	}
}

// TestStdUseMatchesDocList (task #2403, decision 0833): a program's `use`
// resolves exactly the std modules `xo doc --json std` lists. Every listed
// module imports with no XO0601 or XO0612, and every other .xo file of
// std (implementation files, std/llrt's, testdata) is XO0612.
func TestStdUseMatchesDocList(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(t, []string{"doc", "--json", "std"}, &out, &errOut); code != 0 {
		t.Fatalf("xo doc --json std: exit %d\n%s", code, errOut.String())
	}
	var mods []struct {
		Module string `json:"module"`
	}
	if err := json.Unmarshal(out.Bytes(), &mods); err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, m := range mods {
		listed[m.Module] = true
	}
	std, _ := filepath.Abs(filepath.Join("..", "..", "std"))
	var others []string
	err := filepath.WalkDir(std, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".xo") || strings.HasSuffix(p, "_test.xo") {
			return err
		}
		rel, _ := filepath.Rel(std, p)
		m := "std/" + strings.TrimSuffix(filepath.ToSlash(rel), ".xo")
		if !listed[m] && m != "std/prelude" && m != "std/internal" {
			others = append(others, m)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) < 100 || len(others) < 100 {
		t.Fatalf("%d listed modules and %d other std files: the walk or the list is wrong", len(mods), len(others))
	}
	// codes of a program importing paths, one `use` a line (line i+1)
	check := func(paths []string) map[int][]string {
		dir := t.TempDir()
		var b strings.Builder
		for i, p := range paths {
			fmt.Fprintf(&b, "use %s as m%d\n", p, i)
		}
		b.WriteString("\nfn main(os: Os) {\n}\n")
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		chdir(t, dir)
		var o, e bytes.Buffer
		// --all: one XO0612 per unlisted use, far past check's 200 (#2506)
		run(t, []string{"check", "--json", "--all", "."}, &o, &e)
		var res struct {
			Diagnostics []struct {
				Code string `json:"code"`
				Span struct {
					File string `json:"file"`
					Line int    `json:"line"`
				} `json:"span"`
			} `json:"diagnostics"`
		}
		if err := json.Unmarshal(o.Bytes(), &res); err != nil {
			t.Fatalf("xo check --json: %v\n%s\n%s", err, o.String(), e.String())
		}
		codes := map[int][]string{}
		for _, d := range res.Diagnostics {
			if d.Span.File == "main.xo" {
				codes[d.Span.Line] = append(codes[d.Span.Line], d.Code)
			}
		}
		return codes
	}
	var pub []string
	for _, m := range mods {
		pub = append(pub, m.Module)
	}
	got := check(pub)
	for i, p := range pub {
		for _, c := range got[i+1] {
			if c == "XO0601" || c == "XO0612" {
				t.Errorf("use %s (listed by xo doc std): %s", p, c)
			}
		}
	}
	got = check(others)
	for i, p := range others {
		if !slices.Contains(got[i+1], "XO0612") {
			t.Errorf("use %s (not listed by xo doc std): codes %v, want XO0612", p, got[i+1])
		}
	}
}

// TestDocStdSummaries: every std module's summary is the whole first
// sentence of what its header says the module is for: none empty, cut
// ("..."), boilerplate ("Pure.", "Notes for this file"), a reference
// alone ("see spec/std.md 4") or a decision citation (pkg.xolang.org and
// xolang.dev show these lines).
func TestDocStdSummaries(t *testing.T) {
	t.Parallel()
	var out, errOut bytes.Buffer
	if code := run(t, []string{"doc", "--json", "std"}, &out, &errOut); code != 0 {
		t.Fatalf("xo doc --json std: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	var rows []struct{ Module, Summary string }
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatalf("xo doc --json std: %v\n%s", err, out.String())
	}
	if len(rows) < 50 {
		t.Fatalf("only %d modules", len(rows))
	}
	for _, r := range rows {
		s := r.Summary
		bad := s == "" || strings.HasSuffix(s, "...") || strings.HasPrefix(s, "see ") ||
			strings.Contains(s, "Pure.") || strings.Contains(s, "Notes for this file") ||
			strings.Contains(s, "Declaration file") || strings.Contains(s, "(decision") ||
			strings.HasPrefix(s, "std/")
		if bad {
			t.Errorf("%s: summary %q", r.Module, s)
		}
	}
}

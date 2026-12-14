package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestReleaseOwn: the default release bar (task #793, owner 2026-11-23 ask
// #335 answer C). A fixture git repo: commit c1 (tagged v0.1.0) and c2.
// Between them zzcode's code changed, zztest changed only its _test.xo file
// and a comment, and zzuser (whose closure holds std/zzcode.xo) changed
// nothing. Every module's evidence is at c1 with an old source: hash, except
// zzafter's at c2. At staleBar 0 (any counted line). The tag v0.1.0 on c1
// changes nothing: decision 0820 dropped 0760's minor rule.
func TestReleaseOwn(t *testing.T) {
	saveRepo, saveCl := repo, closureFiles
	defer func() { repo, closureFiles = saveRepo, saveCl }()
	anyLine(t)
	repo = t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, text string) {
		p := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mods := []string{"zzafter", "zzcode", "zztest", "zzuser"}
	run("init", "-q", "-b", "main")
	for _, m := range mods {
		write("std/"+m+".xo", "// "+m+"\npub fn f() Int {\n  1 // one\n}\n")
	}
	write("std/zztest_test.xo", "test \"a\" {}\n")
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	run("tag", "v0.1.0")
	c1 := run("rev-parse", "--short=9", "HEAD")
	write("std/zzcode.xo", "// zzcode\npub fn f() Int {\n  2 // one\n}\n")
	write("std/zztest.xo", "// zztest, now with a longer doc comment\npub fn f() Int {\n  1   // uno\n}\n\n")
	write("std/zztest_test.xo", "test \"a\" {}\ntest \"b\" {}\n")
	run("commit", "-q", "-am", "c2")
	c2 := run("rev-parse", "--short=9", "HEAD")

	closureFiles = func(m string) (string, []string) {
		files := []string{"std/" + m + ".xo"}
		if m == "zzuser" {
			files = append(files, "std/zzcode.xo")
		}
		return "cur-" + m, files
	}
	for _, m := range mods {
		at := c1
		if m == "zzafter" {
			at = c2
		}
		for _, k := range []string{"race", "stress", "fuzz", "perf", "interop", "scaling"} {
			meas := "1 case"
			if k == "perf" {
				meas = "4 cases of 1 twin directories, worst Xo / Go 0.990 over the cases above 5 ms (Proven at or under 1.05), 3m0s"
			}
			write("std/evidence/"+m+"/"+k+".md", "kind: "+k+"\nmodule: "+m+"\nresult: pass\nsource: old\ncommit: "+at+"\ndate: 2026-11-23\nmeasure: "+meas+"\n\ntext\n")
		}
	}

	short, n := releaseOwn(mods)
	if n != 2 || short["zzcode"] == nil || short["zzuser"] == nil {
		t.Fatalf("releaseOwn = %d short %q, want zzcode (own code changed) and zzuser (uses zzcode)", n, short)
	}
	if w := short["zzcode"][0]; !strings.Contains(w, "executed code changed since "+c1+": 2 lines, over 0 (std/zzcode.xo 2; rerun)") {
		t.Errorf("zzcode: %q, want executed code changed since %s: 2 lines", w, c1)
	}
	if w := strings.Join(short["zzuser"], "; "); w != "uses modules short of Proven: zzcode" {
		t.Errorf("zzuser: %q, want only its used module zzcode", w)
	}

	// zztest's evidence is in v0.1.0, an earlier minor's tag: no rerun
	// (decision 0820)
	if n := releaseOwnCheck([]string{"zzafter", "zztest"}); n != 0 {
		t.Errorf("releaseOwnCheck = %d short, want 0 (a test-only and comment-only edit, evidence in v0.1.0)", n)
	}
	// task #1620: evidence naming a commit this clone lacks is an ERROR
	// reason, not "own code changed"
	for _, k := range []string{"race", "stress", "fuzz", "perf", "interop", "scaling"} {
		p := filepath.Join(repo, "std/evidence/zzafter/"+k+".md")
		b, _ := os.ReadFile(p)
		os.WriteFile(p, []byte(strings.Replace(string(b), "commit: "+c2, "commit: deadbeef1", 1)), 0o644)
	}
	short, _ = releaseOwn([]string{"zzafter"})
	if got := strings.Join(short["zzafter"], "; "); !strings.Contains(got, "ERROR commit deadbeef1 is not in this clone") || strings.Contains(got, "own code changed") {
		t.Errorf("zzafter with a missing commit: %q, want the ERROR reason only", got)
	}
	// decision 0813 (owner, 2026-12-11): a passing stress row never goes
	// stale. zzcode's other kinds rerun at c2; its stress row stays at c1,
	// before its own code changed, inside v0.1.0, and then names a commit
	// the clone lacks: zzcode is Proven each time
	for _, k := range []string{"race", "fuzz", "perf", "interop", "scaling"} {
		p := filepath.Join(repo, "std/evidence/zzcode/"+k+".md")
		b, _ := os.ReadFile(p)
		os.WriteFile(p, []byte(strings.Replace(string(b), "commit: "+c1, "commit: "+c2, 1)), 0o644)
	}
	if short, n := releaseOwn([]string{"zzcode"}); n != 0 {
		t.Errorf("zzcode with only its stress row old: %d short %q, want Proven", n, short)
	}
	p := filepath.Join(repo, "std/evidence/zzcode/stress.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "commit: "+c1, "commit: deadbeef2", 1)), 0o644)
	if short, n := releaseOwn([]string{"zzcode"}); n != 0 {
		t.Errorf("zzcode's stress row with a missing commit: %d short %q, want Proven", n, short)
	}
	// a failed stress row still counts against the module
	os.WriteFile(p, []byte(strings.Replace(string(b), "result: pass", "result: fail", 1)), 0o644)
	if short, n := releaseOwn([]string{"zzcode"}); n != 1 || !strings.Contains(strings.Join(short["zzcode"], "; "), "stress.md result \"fail\"") {
		t.Errorf("zzcode with a failed stress row: %d short %q, want the failed result", n, short)
	}
}

func TestStripComments(t *testing.T) {
	for _, c := range []struct{ a, b string }{
		{"x := 1 // one\n", "x := 1\n\n// doc\n"},
		{"s := \"a // b\"\n", "s := \"a // b\"   \n"},
		{"s := `a // b` // c\n", "s := `a // b`\n"},
		{"s := \"a\\\"//\" // c\n", "s := \"a\\\"//\"\n"},
	} {
		if stripComments(c.a) != stripComments(c.b) {
			t.Errorf("stripComments(%q) = %q, stripComments(%q) = %q, want equal", c.a, stripComments(c.a), c.b, stripComments(c.b))
		}
	}
	if stripComments("s := \"a // b\"\n") == stripComments("s := \"a \"\n") {
		t.Error("a // inside a string was taken as a comment")
	}
}

// TestOwnerOfHeader: a std/native file that is no module's own file
// belongs to the std module its `// owner: M` first line names (decision
// 0765 step 4a, task #829: gif, mail, otp and otlp were charged with a used
// module's llrt code); `// owner: rt`, an unknown owner or no header is
// nobody's, so it counts as own code.
func TestOwnerOfHeader(t *testing.T) {
	saveRepo := repo
	defer func() { repo = saveRepo }()
	repo = t.TempDir()
	for rel, text := range map[string]string{
		"std/native/llrt/tlsio.xo":   "// owner: tls\npub fn f() {}\n",
		"std/native/llrt/netconn.xo": "// owner: rt\npub fn f() {}\n",
		"std/native/llrt/odd.xo":     "// owner: nosuch\n",
		"std/native/llrt/bare.xo":    "pub fn f() {}\n",
		"std/native/rthttp.xo":       "// owner: http\n",
		"std/other/tlsx.xo":          "// owner: tls\n",
	} {
		p := filepath.Join(repo, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mods := map[string]bool{"tls": true, "http": true, "gif": true}
	for _, c := range []struct{ p, want string }{
		{"std/tls.xo", "tls"},
		{"std/native/gif_native.xo", "gif"},
		{"std/native/llrt/tlsio.xo", "tls"},
		{"std/native/llrt/netconn.xo", ""},
		{"std/native/llrt/odd.xo", ""},
		{"std/native/llrt/bare.xo", ""},
		{"std/native/llrt/missing.xo", ""},
		{"std/native/rthttp.xo", "http"},
		{"std/other/tlsx.xo", ""},
	} {
		if got := ownerOf(c.p, mods); got != c.want {
			t.Errorf("ownerOf(%s) = %q, want %q", c.p, got, c.want)
		}
	}
}

// TestKindStale: decision 0789's -stale keys (task #874). Between c1 and c2
// only a shared `// owner: rt` file changed (as llrt/bigmod.xo in 7739e399aa,
// which marked 68 interop and scaling rows stale with no module changed).
// rt keeps today's rule; api ignores rt files for the 0769 kinds; reach
// counts an rt file only when the evidence's reach: header lists it, and a
// row without the header keeps rt. Decision 0813's kinds count own code
// only (stress nothing). At staleBar 0: which code decision 0820 counts.
func TestKindStale(t *testing.T) {
	saveRepo, saveKey := repo, staleKey
	defer func() { repo, staleKey = saveRepo, saveKey }()
	anyLine(t)
	repo = t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(rel, text string) {
		p := filepath.Join(repo, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "main")
	write("std/m.xo", "pub fn f() -> Int { 1 }\n")
	write("std/native/llrt/hot.xo", "// owner: rt\npub fn h() -> Int { 3 }\n")
	write("std/native/llrt/cold.xo", "// owner: rt\npub fn c() -> Int { 5 }\n")
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	c1 := run("rev-parse", "HEAD")
	write("std/native/llrt/hot.xo", "// owner: rt\npub fn h() -> Int { 4 }\n")
	run("commit", "-q", "-am", "c2")
	own := []string{"std/m.xo", "std/native/llrt/hot.xo", "std/native/llrt/cold.xo"}
	mods := map[string]bool{"m": true}
	hdr := func(reach string) map[string]string {
		h := map[string]string{"commit": c1}
		if reach != "-" {
			h["reach"] = reach
		}
		return h
	}
	for _, c := range []struct {
		key, kind, reach string
		want             bool
	}{
		{"rt", "gotests", "-", true},
		{"rt", "scaling", "std/native/llrt/cold.xo", false}, // 0813: own lines only
		{"api", "gotests", "-", false},
		{"api", "scaling", "-", false},
		{"api", "invariants", "-", false},
		{"api", "race", "-", false},
		{"api", "fuzz", "-", false},
		{"reach", "scaling", "std/native/llrt/hot.xo", false}, // 0813
		{"reach", "scaling", "std/native/llrt/cold.xo", false},
		{"reach", "gotests", "std/native/llrt/cold.xo, std/native/llrt/hot.xo", true},
		{"reach", "gotests", "std/native/llrt/cold.xo", false},
		{"reach", "gotests", "", false}, // reaches no rt file
		{"reach", "gotests", "-", true}, // no reach: header: rt
		{"reach", "stress", "std/native/llrt/hot.xo", false},
		{"reach", "race", "std/native/llrt/hot.xo", false}, // 0813: runtime alone
		{"reach", "fuzz", "-", false},                      // 0813: own lines only
		// xw #858 (task #2052): interop on its own files only, never rt files
		{"rt", "interop", "-", false},
		{"reach", "interop", "std/native/llrt/cold.xo, std/native/llrt/hot.xo", false},
	} {
		staleKey = c.key
		if got := kindStale("m", c.kind, hdr(c.reach), own, mods); got != c.want {
			t.Errorf("-stale=%s %s reach %q: kindStale = %v, want %v", c.key, c.kind, c.reach, got, c.want)
		}
	}
}

// TestStaleLines0820 (decision 0820, owner 2026-12-14, xw #885, task
// #2190): a row goes stale only when the code its run executed changed by
// more than 40 lines since its commit (added plus deleted, cumulative, one
// diff from the row's commit): 40 keeps it and 41 makes it stale, for every
// kind but stress; 100 lines of comments keep it; with an own-scoped ran:
// header, 100 changed lines in functions the runs never executed keep it.
func TestStaleLines0820(t *testing.T) {
	saveRepo, saveKey := repo, staleKey
	defer func() { repo, staleKey = saveRepo, saveKey }()
	repo = t.TempDir()
	staleKey = "reach"
	if staleBar != 40 || depthLines != 40 {
		t.Fatalf("staleBar %d, depthLines %d: want 40, one constant", staleBar, depthLines)
	}
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	// n one-line functions f0.., then comment lines, then g with body g
	src := func(n, comments int, g string) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "pub fn f%d() -> Int { %d }\n", i, i)
		}
		for i := 0; i < comments; i++ {
			fmt.Fprintf(&b, "// note %d\n", i)
		}
		b.WriteString("pub fn g() -> Int {\n" + g + "}\n")
		return b.String()
	}
	p := filepath.Join(repo, "std/m.xo")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(src(0, 0, "  0\n")), 0o644)
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	c1 := run("rev-parse", "HEAD")
	step := func(text string) {
		os.WriteFile(p, []byte(text), 0o644)
		run("commit", "-q", "-am", "c")
	}
	own := []string{"std/m.xo"}
	mods := map[string]bool{"m": true}
	kinds := []string{"race", "fuzz", "scaling", "perf", "interop", "gotests", "review", "invariants"}
	check := func(what string, hdr map[string]string, want bool) {
		t.Helper()
		h := map[string]string{"commit": c1}
		for k, v := range hdr {
			h[k] = v
		}
		for _, k := range kinds {
			if got := kindStale("m", k, h, own, mods); got != want {
				t.Errorf("%s: %s stale %v, want %v (%s)", what, k, got, want, staleReason("m", k, h, own, mods))
			}
		}
		if kindStale("m", "stress", h, own, mods) {
			t.Errorf("%s: stress stale, want kept (decision 0813)", what)
		}
	}
	step(src(20, 0, "  0\n")) // 20 lines
	step(src(40, 0, "  0\n")) // 40 since c1, cumulative
	check("40 lines", nil, false)
	step(src(41, 0, "  0\n"))
	check("41 lines", nil, true)
	if w := staleReason("m", "fuzz", map[string]string{"commit": c1}, own, mods); w != "executed code changed since "+c1+": 41 lines, over 40 (std/m.xo 41; rerun)" {
		t.Errorf("the report: %q, want the line count", w)
	}

	run("reset", "-q", "--hard", c1)
	step(src(0, 100, "  0\n"))
	check("100 comment lines", nil, false)

	// own-scoped: the runs executed g only
	scoped := map[string]string{"ran": "std/m.xo: g", "ran-scope": "rt, own"}
	run("reset", "-q", "--hard", c1)
	step(src(100, 0, "  0\n"))
	check("100 lines in functions the runs never executed", scoped, false)
	run("reset", "-q", "--hard", c1)
	step(src(0, 0, strings.Repeat("  1\n", 41)))
	check("41 lines in g, which the runs executed", scoped, true)
}

// TestKindStaleInterop: an interop row goes stale on the module's own
// source files only (decision 0813's addendum, owner 2026-12-12, xw #858,
// task #2052): a change to shared runtime it reaches (an `// owner: rt`
// llrt file, as d560f0e8d's tlsio staled 15 rows) or to another module
// whose name starts with its own (sqlite for sql) leaves it fresh; its
// std/M.xo, its std/native/llrt/M*.xo and an llrt file whose header names
// it stale it; a comment alone does not. At staleBar 0 (which code
// decision 0820 counts).
func TestKindStaleInterop(t *testing.T) {
	saveRepo, saveKey := repo, staleKey
	defer func() { repo, staleKey = saveRepo, saveKey }()
	anyLine(t)
	repo = t.TempDir()
	staleKey = "reach"
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	files := map[string]string{
		"std/sql.xo":                 "pub fn a() -> Int { 0 }\n",
		"std/sqlite.xo":              "pub fn b() -> Int { 0 }\n",
		"std/native/llrt/tlsio.xo":   "// owner: rt\nfn c() -> Int { 0 }\n",
		"std/native/llrt/pg.xo":      "// owner: sql\nfn d() -> Int { 0 }\n",
		"std/native/llrt/sqlwire.xo": "fn e() -> Int { 0 }\n",
		"std/sql_test.xo":            "test \"t\" {}\n",
	}
	for f, body := range files {
		p := filepath.Join(repo, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
	}
	run("init", "-q", "-b", "main")
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	base := run("rev-parse", "HEAD")
	own := []string{"std/sql.xo", "std/native/llrt/tlsio.xo", "std/native/llrt/pg.xo", "std/native/llrt/sqlwire.xo"}
	mods := map[string]bool{"sql": true, "sqlite": true}
	if got := strings.Join(interopFiles("sql", own, mods), " "); got != "std/native/llrt/pg.xo std/native/llrt/sqlwire.xo std/sql.xo" {
		t.Errorf("interopFiles(sql) = %s", got)
	}
	edit := func(f, add string) {
		p := filepath.Join(repo, f)
		b, _ := os.ReadFile(p)
		os.WriteFile(p, append(b, add...), 0o644)
		run("commit", "-q", "-am", "edit "+f)
	}
	fresh := func(why string) {
		t.Helper()
		if kindStale("sql", "interop", map[string]string{"commit": base}, own, mods) {
			t.Errorf("after %s: stale, want fresh", why)
		}
	}
	stale := func(why string) {
		t.Helper()
		if !kindStale("sql", "interop", map[string]string{"commit": base}, own, mods) {
			t.Errorf("after %s: fresh, want stale", why)
		}
	}
	edit("std/native/llrt/tlsio.xo", "fn c2() -> Int { 1 }\n")
	fresh("shared runtime (owner: rt) code")
	edit("std/sqlite.xo", "pub fn b2() -> Int { 1 }\n")
	fresh("another module's code (sqlite)")
	edit("std/sql_test.xo", "test \"u\" {}\n")
	fresh("its test file")
	edit("std/sql.xo", "// a comment\n")
	fresh("a comment in its own file")
	for _, f := range []string{"std/sql.xo", "std/native/llrt/sqlwire.xo", "std/native/llrt/pg.xo"} {
		run("reset", "-q", "--hard", base)
		edit("std/native/llrt/tlsio.xo", "fn c3() -> Int { 1 }\n")
		edit(f, "fn z() -> Int { 2 }\n")
		stale(f + "'s code")
	}
	if !kindStale("sql", "interop", map[string]string{}, own, mods) {
		t.Error("a row without a commit: fresh, want stale")
	}
}

// TestReadHdrKeys (task #2190): readHdr reads the whole header block,
// through keys with a hyphen or a space (ran-scope:, race runtime:), to the
// blank line; `[a-z]+` stopped at ran-scope:, so no row's 0807 scope was
// read and std/evidence/debug/race.md (ran-scope: rt, own) counted all its
// own code.
func TestReadHdrKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "race.md")
	os.WriteFile(p, []byte("kind: race\nran: std/m.xo: f\nran-scope: rt, own\nrace runtime: xo's\ngo: go1.26.11\nmeasure: 3 cases\n\nbody: not a header\n"), 0o644)
	hdr, ok := readHdr(p)
	if !ok {
		t.Fatal("readHdr: not ok")
	}
	for k, v := range map[string]string{"kind": "race", "ran-scope": "rt, own", "race runtime": "xo's", "go": "go1.26.11", "measure": "3 cases"} {
		if hdr[k] != v {
			t.Errorf("hdr[%q] = %q, want %q", k, hdr[k], v)
		}
	}
	if _, ok := hdr["body"]; ok {
		t.Error("a line after the blank line was read as a header")
	}
	if !ownScoped(hdr) {
		t.Error("ownScoped: false, want true")
	}
}

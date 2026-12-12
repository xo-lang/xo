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
// zzafter's at c2. -minor=v0.1.0 makes evidence that c1's tag contains
// short too.
func TestReleaseOwn(t *testing.T) {
	saveRepo, saveCl := repo, closureFiles
	defer func() { repo, closureFiles = saveRepo, saveCl }()
	inWindow0769(t, "zzafter", "zzcode", "zztest", "zzuser")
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
		for _, k := range []string{"race", "stress", "fuzz", "perf"} {
			meas := "1 case"
			if k == "perf" {
				meas = "4 cases of 1 twin directories, worst Xo / Go 0.990 over the cases above 5 ms (Proven at or under 1.05), 3m0s"
			}
			write("std/evidence/"+m+"/"+k+".md", "kind: "+k+"\nmodule: "+m+"\nresult: pass\nsource: old\ncommit: "+at+"\ndate: 2026-11-23\nmeasure: "+meas+"\n\ntext\n")
		}
	}

	short, n := releaseOwn(mods, "")
	if n != 2 || short["zzcode"] == nil || short["zzuser"] == nil {
		t.Fatalf("releaseOwn = %d short %q, want zzcode (own code changed) and zzuser (uses zzcode)", n, short)
	}
	if w := short["zzcode"][0]; !strings.Contains(w, "own code changed since "+c1+" (2 lines; rerun)") {
		t.Errorf("zzcode: %q, want own code changed since %s (2 lines)", w, c1)
	}
	if w := strings.Join(short["zzuser"], "; "); w != "uses modules short of Proven: zzcode" {
		t.Errorf("zzuser: %q, want only its used module zzcode", w)
	}

	short, n = releaseOwn([]string{"zzafter", "zztest"}, "v0.1.0")
	if n != 1 || short["zztest"] == nil {
		t.Fatalf("releaseOwn -minor = %d short %q, want only zztest (evidence in v0.1.0)", n, short)
	}
	if w := short["zztest"][0]; !strings.Contains(w, "commit "+c1+" is in v0.1.0") {
		t.Errorf("zztest -minor: %q", w)
	}
	if n := releaseOwnCheck([]string{"zzafter", "zztest"}, ""); n != 0 {
		t.Errorf("releaseOwnCheck without -minor = %d short, want 0 (a test-only and comment-only edit)", n)
	}
	// task #1620: evidence naming a commit this clone lacks is an ERROR
	// reason, not "own code changed"
	for _, k := range []string{"race", "stress", "fuzz", "perf"} {
		p := filepath.Join(repo, "std/evidence/zzafter/"+k+".md")
		b, _ := os.ReadFile(p)
		os.WriteFile(p, []byte(strings.Replace(string(b), "commit: "+c2, "commit: deadbeef1", 1)), 0o644)
	}
	short, _ = releaseOwn([]string{"zzafter"}, "")
	if got := strings.Join(short["zzafter"], "; "); !strings.Contains(got, "ERROR commit deadbeef1 is not in this clone") || strings.Contains(got, "own code changed") {
		t.Errorf("zzafter with a missing commit: %q, want the ERROR reason only", got)
	}
	// decision 0813 (owner, 2026-12-11): a passing stress row never goes
	// stale. zzcode's other kinds rerun at c2; its stress row stays at c1,
	// before its own code changed, inside v0.1.0, and then names a commit
	// the clone lacks: zzcode is Proven each time
	for _, k := range []string{"race", "fuzz", "perf"} {
		p := filepath.Join(repo, "std/evidence/zzcode/"+k+".md")
		b, _ := os.ReadFile(p)
		os.WriteFile(p, []byte(strings.Replace(string(b), "commit: "+c1, "commit: "+c2, 1)), 0o644)
	}
	if short, n := releaseOwn([]string{"zzcode"}, ""); n != 0 {
		t.Errorf("zzcode with only its stress row old: %d short %q, want Proven", n, short)
	}
	p := filepath.Join(repo, "std/evidence/zzcode/stress.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "commit: "+c1, "commit: deadbeef2", 1)), 0o644)
	if short, n := releaseOwn([]string{"zzcode"}, ""); n != 0 {
		t.Errorf("zzcode's stress row with a missing commit: %d short %q, want Proven", n, short)
	}
	// a failed stress row still counts against the module
	os.WriteFile(p, []byte(strings.Replace(string(b), "result: pass", "result: fail", 1)), 0o644)
	if short, n := releaseOwn([]string{"zzcode"}, ""); n != 1 || !strings.Contains(strings.Join(short["zzcode"], "; "), "stress.md result \"fail\"") {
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

// TestOwnChanged: the own code bar asks xo api-diff about the module's own
// files (task #829, decision 0765 step 4a): exit 0 is unchanged even when a
// reformat changed their code lines, exit 1 or 2 is changed, and a shared
// (`// owner: rt`) file in the closure is still compared by changedSince.
// An api-diff that cannot tell falls back to changedSince on every file.
func TestOwnChanged(t *testing.T) {
	saveRepo, saveAD := repo, apiDiff
	defer func() { repo, apiDiff = saveRepo, saveAD }()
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
	write("std/native/llrt/mcore.xo", "// owner: m\npub fn g() -> Int { 2 }\n")
	write("std/native/llrt/shared.xo", "// owner: rt\npub fn h() -> Int { 3 }\n")
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	c1 := run("rev-parse", "HEAD")
	own := []string{"std/m.xo", "std/native/llrt/mcore.xo", "std/native/llrt/shared.xo"}
	mods := map[string]bool{"m": true}
	// a reformat of m's own files: code lines differ, the API does not
	write("std/m.xo", "pub fn f() -> Int {\n  1\n}\n")
	write("std/native/llrt/mcore.xo", "// owner: m\npub fn g() -> Int {\n  2\n}\n")
	run("commit", "-q", "-am", "c2")
	c2 := run("rev-parse", "HEAD")
	code := 0
	apiDiff = func(m, commit string) int { return code }
	for _, c := range []struct {
		code   int
		commit string
		want   bool
	}{
		{0, c1, false}, // api-diff: no change; shared.xo untouched
		{1, c1, true},
		{2, c1, true},
		{3, c1, true}, // cannot tell: changedSince sees the reformat
	} {
		code = c.code
		if got := ownChanged("m", c.commit, own, mods); got != c.want {
			t.Errorf("api-diff exit %d since c1: ownChanged = %v, want %v", c.code, got, c.want)
		}
	}
	// the shared rt file's code changes: changed even with api-diff 0
	write("std/native/llrt/shared.xo", "// owner: rt\npub fn h() -> Int { 4 }\n")
	run("commit", "-q", "-am", "c3")
	code = 0
	if !ownChanged("m", c2, own, mods) {
		t.Errorf("shared rt file changed since c2, api-diff 0: ownChanged = false, want true")
	}
	if ownChanged("m", c2, own[:2], mods) {
		t.Errorf("no shared file in own, api-diff 0: ownChanged = true, want false (an empty diff list is no change)")
	}
}

// TestKindStale: decision 0789's -stale keys (task #874). Between c1 and c2
// only a shared `// owner: rt` file changed (as llrt/bigmod.xo in 7739e399aa,
// which marked 68 interop and scaling rows stale with no module changed).
// rt keeps today's rule; api ignores rt files for the 0769 kinds; reach
// counts an rt file only when the evidence's reach: header lists it, and a
// row without the header keeps rt. Both keys apply to every kind.
func TestKindStale(t *testing.T) {
	saveRepo, saveAD, saveKey := repo, apiDiff, staleKey
	defer func() { repo, apiDiff, staleKey = saveRepo, saveAD, saveKey }()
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
	code := 0
	apiDiff = func(m, commit string) int { return code }
	hdr := func(reach string) map[string]string {
		h := map[string]string{"commit": c1}
		if reach != "-" {
			h["reach"] = reach
		}
		return h
	}
	for _, c := range []struct {
		key, kind, reach string
		code             int
		want             bool
	}{
		{"rt", "gotests", "-", 0, true},
		{"rt", "scaling", "std/native/llrt/cold.xo", 0, false}, // 0813: own lines only
		{"api", "gotests", "-", 0, false},
		{"api", "scaling", "-", 0, false},
		{"api", "invariants", "-", 0, false},
		{"api", "gotests", "-", 1, true},
		{"api", "scaling", "-", 2, false}, // 0813: no own lines changed
		{"api", "gotests", "-", 3, false}, // cannot tell: m's own files unchanged, rt files left out
		{"api", "race", "-", 0, false},    // every kind since 0789's amendment
		{"api", "fuzz", "-", 0, false},
		{"reach", "scaling", "std/native/llrt/hot.xo", 0, false}, // 0813
		{"reach", "scaling", "std/native/llrt/cold.xo", 0, false},
		{"reach", "gotests", "std/native/llrt/cold.xo, std/native/llrt/hot.xo", 0, true},
		{"reach", "gotests", "", 0, false},                        // reaches no rt file
		{"reach", "gotests", "-", 0, true},                        // no reach: header: rt
		{"reach", "scaling", "std/native/llrt/cold.xo", 1, false}, // 0813
		{"reach", "stress", "std/native/llrt/cold.xo", 0, false},
		{"reach", "race", "std/native/llrt/hot.xo", 0, false}, // 0813: runtime alone
		{"reach", "race", "-", 1, true},                       // own code changed
		{"reach", "fuzz", "-", 0, false},                      // 0813: own lines only
		// xw #858 (task #2052): interop on its own files only, never rt files
		{"rt", "interop", "-", 0, false},
		{"reach", "interop", "std/native/llrt/cold.xo, std/native/llrt/hot.xo", 0, false},
		{"api", "interop", "-", 1, false}, // api-diff alone: own files unchanged
	} {
		staleKey, code = c.key, c.code
		if got := kindStale("m", c.kind, hdr(c.reach), own, mods); got != c.want {
			t.Errorf("-stale=%s %s reach %q api-diff %d: kindStale = %v, want %v", c.key, c.kind, c.reach, c.code, got, c.want)
		}
	}
}

// TestKindStaleLineBar (decision 0813, owner 2026-12-11, xw #853): fuzz,
// scaling and perf rows go stale at ownLineBar own-code lines changed since
// the row's commit, cumulative, and not below it; comment lines do not
// count; a race row goes stale on its own code.
func TestKindStaleLineBar(t *testing.T) {
	saveRepo, saveAD, saveKey := repo, apiDiff, staleKey
	defer func() { repo, apiDiff, staleKey = saveRepo, saveAD, saveKey }()
	repo = t.TempDir()
	staleKey = "reach"
	apiDiff = func(m, commit string) int { return 3 }
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	body := func(n int, comments int) string {
		var b strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, "pub fn f%d() -> Int { %d }\n", i, i)
		}
		for i := 0; i < comments; i++ {
			fmt.Fprintf(&b, "// note %d\n", i)
		}
		return b.String()
	}
	run("init", "-q", "-b", "main")
	p := filepath.Join(repo, "std/m.xo")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(body(0, 0)+"pub fn g() -> Int { 0 }\n"), 0o644)
	run("add", "-A")
	run("commit", "-q", "-m", "c1")
	hdr := map[string]string{"commit": run("rev-parse", "HEAD")}
	own := []string{"std/m.xo"}
	mods := map[string]bool{"m": true}
	step := func(n, comments int) {
		os.WriteFile(p, []byte(body(n, comments)+"pub fn g() -> Int { 0 }\n"), 0o644)
		run("commit", "-q", "-am", "c")
	}
	step(5, 20) // 5 code lines, 20 comment lines
	for _, k := range []string{"fuzz", "scaling", "perf"} {
		if kindStale("m", k, hdr, own, mods) {
			t.Errorf("%s at 5 own lines: stale, want kept", k)
		}
	}
	if !kindStale("m", "race", hdr, own, mods) {
		t.Error("race with own code changed: kept, want stale")
	}
	if kindStale("m", "stress", hdr, own, mods) {
		t.Error("stress with own code changed: stale, want kept")
	}
	step(9, 20) // cumulative since the row: 9 lines
	if kindStale("m", "fuzz", hdr, own, mods) {
		t.Error("fuzz at 9 own lines: stale, want kept")
	}
	step(10, 0) // 10
	for _, k := range []string{"fuzz", "scaling", "perf"} {
		if !kindStale("m", k, hdr, own, mods) {
			t.Errorf("%s at 10 own lines: kept, want stale", k)
		}
	}
}

// TestKindStaleInterop: an interop row goes stale on the module's own
// source files only (decision 0813's addendum, owner 2026-12-12, xw #858,
// task #2052): a change to shared runtime it reaches (an `// owner: rt`
// llrt file, as d560f0e8d's tlsio staled 15 rows) or to another module
// whose name starts with its own (sqlite for sql) leaves it fresh; its
// std/M.xo, its std/native/llrt/M*.xo and an llrt file whose header names
// it stale it; a comment alone does not.
func TestKindStaleInterop(t *testing.T) {
	saveRepo, saveAD, saveKey := repo, apiDiff, staleKey
	defer func() { repo, apiDiff, staleKey = saveRepo, saveAD, saveKey }()
	repo = t.TempDir()
	staleKey = "reach"
	apiDiff = func(m, commit string) int { return 3 }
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

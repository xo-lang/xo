package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestStdTreesRebuild exercises decision 0388 stage 2's fallback: a
// separately compiled build whose std records leave every tree pending
// (XO_STD_TREES_TEST=1) meets a std body without its declaration in the
// SSA builder, joins every tree and builds the front end again
// (phase std_trees_rebuild), and the program's output is the same as the
// build that parsed std's generic files before install.
func TestStdTreesRebuild(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdtrees-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	store, facts := lines[0], lines[1]
	// a generic std function instantiated with the program's own type:
	// not among std's precompiled instances, so the SSA builder lowers
	// its body from the tree
	src := `struct Rec {
  key: Int
  name: Str
}

fn main(os: Os) {
  var rs: List[Rec] = []
  for i in 0..20 {
    rs.push(Rec{key: (i * 7) % 13, name: "r${i}"})
  }
  let sorted = rs.sort_by(fn(r) { r.key })
  let names = sorted.map(fn(r) { r.name })
  os.stdio.println("${sorted[0].key} ${sorted[19].key} ${names[0]} edit 0")
}
`
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_STD_EXPORT=1", "XO_CACHE_STATS=1",
		"XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+facts, "XO_SEPCOMP_STORE="+store)
	build := func(edit int, extra ...string) (string, string) {
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(strings.Replace(src, "edit 0", "edit "+string(rune('0'+edit)), 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, "prog"+string(rune('0'+edit)))
		b := testtmp.Guard(exec.Command(xo, "build", "--phase-times", "-o", out, "."))
		b.Dir = prog
		b.Env = append(append([]string{}, env...), extra...)
		msgs, err := b.CombinedOutput()
		if err != nil {
			t.Fatalf("build %d: %v\n%s", edit, err, msgs)
		}
		run := testtmp.Guard(exec.Command(out))
		got, err := run.Output()
		if err != nil {
			t.Fatalf("run %d: %v", edit, err)
		}
		return string(msgs), string(got)
	}
	// the declaring build, then one from the record with std's generic
	// files parsed before install (the usual path)
	build(0)
	msgs1, out1 := build(1)
	if strings.Contains(msgs1, "std_trees_rebuild") {
		t.Fatalf("the usual record path rebuilt:\n%s", msgs1)
	}
	// every tree pending: the SSA builder meets one, the front end is
	// built again, the output is the same
	msgs2, out2 := build(2, "XO_STD_TREES_TEST=1")
	if !strings.Contains(msgs2, "phase std_trees_rebuild") {
		t.Fatalf("no std_trees_rebuild phase with every tree pending:\n%s", msgs2)
	}
	want1 := strings.Replace(out1, "edit 1", "edit 2", 1)
	if out2 != want1 {
		t.Fatalf("outputs differ: %q against %q", out2, want1)
	}
}

// TestStdRecordDefaultArgs: a std function whose tree the record leaves
// pending (http.new_request) has its parameter defaults checked when the
// tree is joined (check need_tree), under its own file. They were checked
// under whichever file the checker was at, so the `headers = {}` default's
// Map type was recorded against the caller's file and the SSA builder
// reported XO1201 "this literal" (trace_ring on the linux/amd64 host,
// 2026-10-30; gotchas/need-tree-defaults-current-file.md).
func TestStdRecordDefaultArgs(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stddefaults-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	store, facts := lines[0], lines[1]
	src := `use std/http

fn main(os: Os) {
  let req = http.new_request("GET", "/x")
  let given = http.new_request("GET", "/y", {}, b"")
  os.stdio.println("${req.headers.len() == given.headers.len()} ${req.body.len()} edit 0")
}
`
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_STD_EXPORT=1", "XO_CACHE_STATS=1",
		"XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+facts, "XO_SEPCOMP_STORE="+store)
	for edit := 0; edit < 2; edit++ {
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(strings.Replace(src, "edit 0", "edit "+string(rune('0'+edit)), 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, "prog"+string(rune('0'+edit)))
		b := testtmp.Guard(exec.Command(xo, "build", "-o", out, "."))
		b.Dir = prog
		b.Env = env
		if msgs, err := b.CombinedOutput(); err != nil {
			t.Fatalf("build %d: %v\n%s", edit, err, msgs)
		}
		got, err := testtmp.Guard(exec.Command(out)).Output()
		if err != nil {
			t.Fatalf("run %d: %v", edit, err)
		}
		if want := "true 0 edit " + string(rune('0'+edit)) + "\n"; string(got) != want {
			t.Fatalf("run %d printed %q, want %q", edit, got, want)
		}
	}
}

// TestStdRecordJsonDefaults: derive Json's decoder of a std struct whose
// trees the record leaves pending (std/trace's Span), and std/toml's
// decoder through it, reads its fields'
// defaults only once the trees are joined. Read before, every defaulted
// field was required, and a Span without trace_id failed with "missing
// field `trace_id`" under XO_SEPCOMP with std's record (aws-43's
// fecache-span repro, 2026-11-16; gotchas/record-pending-struct-defaults.md).
func TestStdRecordJsonDefaults(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdjsondef-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	stdPeakCheck(t, cmd)
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	store, facts := lines[0], lines[1]
	src := `use std/json
use std/toml
use std/trace

fn main(os: Os) {
  let sp = "{\"id\":\"r\",\"name\":\"n\",\"start_ms\":1,\"micros\":2,\"status\":3}"
  match json.decode_str[trace.Span](sp) {
    Ok(s) => os.stdio.println("ok ${s.name} [${s.trace_id}] edit 0")
    Err(e) => os.stdio.println("${e} edit 0")
  }
  // std/toml decodes through derive Json (decision 0622)
  match toml.decode[trace.Span]("id = \"r\"\nname = \"t\"\nstart_ms = 1\nmicros = 2\nstatus = 3\n") {
    Ok(s) => os.stdio.println("ok ${s.name} [${s.trace_id}] toml")
    Err(e) => os.stdio.println("${e} toml")
  }
}
`
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_STD_EXPORT=1",
		"XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+facts, "XO_SEPCOMP_STORE="+store)
	// the first build writes std's record, the second declares std from it
	for edit := 0; edit < 2; edit++ {
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(strings.ReplaceAll(src, "edit 0", "edit "+string(rune('0'+edit)))), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, "prog"+string(rune('0'+edit)))
		b := testtmp.Guard(exec.Command(xo, "build", "-o", out, "."))
		b.Dir = prog
		b.Env = env
		if msgs, err := b.CombinedOutput(); err != nil {
			t.Fatalf("build %d: %v\n%s", edit, err, msgs)
		}
		got, err := testtmp.Guard(exec.Command(out)).Output()
		if err != nil {
			t.Fatalf("run %d: %v", edit, err)
		}
		if want := "ok n [] edit " + string(rune('0'+edit)) + "\nok t [] toml\n"; string(got) != want {
			t.Fatalf("run %d printed %q, want %q", edit, got, want)
		}
	}
}

// TestStdRecordSqlRowDefaults: derive SqlRow's decoder of a std struct
// whose trees the record leaves pending reads a `-` field's default only
// once the trees are joined. Read before, the field had no default and
// took its zero ("" for "dflt"), as derive Json's did
// (gotchas/record-pending-struct-defaults.md, task #123). std has no
// struct deriving SqlRow, so the test adds one to a copy of std/trace (a
// module the program uses for nothing else: in std/sql itself,
// query_one_as joins the module's trees and the default reads right).
func TestStdRecordSqlRowDefaults(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdsqldef-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	std := filepath.Join(work, "std")
	copyTreeTimes(t, filepath.Join(root, "std"), std)
	decl := filepath.Join(std, "trace.xo")
	text, err := os.ReadFile(decl)
	if err != nil {
		t.Fatal(err)
	}
	fixture := "\n/// A test fixture (TestStdRecordSqlRowDefaults).\npub struct DefRow {\n  pub id: Int\n  pub tag as \"-\": Str = \"dflt\"\n} derive SqlRow\n"
	if err := os.WriteFile(decl, append(text, fixture...), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(work, "cache")
	base := append(os.Environ(), "XO_STD="+std, "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	// std/sql uses channels: a record built without concurrency faults
	// ("concurrency in a build without it")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=1"))
	cmd.Env = base
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	src := `use std/sql
use std/trace

fn main(os: Os) ! {
  let db = sql.memory("CREATE TABLE t (id INT NOT NULL)")?
  db.exec("INSERT INTO t (id) VALUES (7)")?
  // row.decode, not query_one_as: a generic std body (query_one_as,
  // decode_all) is lowered from its tree, which runs the build again with
  // every tree joined and hid the default read
  let r = db.query_one("SELECT id FROM t")?.decode[trace.DefRow]()?
  os.stdio.println("${r.id} [${r.tag}] edit 0")
}
`
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(base, "XO_STD_EXPORT=1", "XO_SEPCOMP=1", "XO_SEPCOMP_STORE="+lines[0], "XO_SEPCOMP_FACTS="+lines[1])
	// the first build writes std's record, the second declares std from it
	for edit := 0; edit < 2; edit++ {
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(strings.ReplaceAll(src, "edit 0", "edit "+string(rune('0'+edit)))), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, "prog"+string(rune('0'+edit)))
		b := testtmp.Guard(exec.Command(xo, "build", "-o", out, "."))
		b.Dir = prog
		b.Env = env
		if msgs, err := b.CombinedOutput(); err != nil {
			t.Fatalf("build %d: %v\n%s", edit, err, msgs)
		}
		got, err := testtmp.Guard(exec.Command(out)).CombinedOutput()
		if err != nil {
			t.Fatalf("run %d: %v\n%s", edit, err, got)
		}
		if want := "7 [dflt] edit " + string(rune('0'+edit)) + "\n"; string(got) != want {
			t.Fatalf("run %d printed %q, want %q", edit, got, want)
		}
	}
}

// TestStdRecordBindRetry: a check that restarts for a missing `use c`
// binding starts again with std's records: the first check's checker no
// longer holds them, since their list was held to the end of the check
// (decision 0448 case (c)), so check_dirs_bound decodes them again.
func TestStdRecordBindRetry(t *testing.T) {
	skipWholeTier(t)
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	if _, err := exec.LookPath("clang"); err != nil && os.Getenv("XO_CLANG") == "" {
		t.Skip("clang not found")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdretry-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	// the bindings in the test's own directory, empty at the start, so the
	// first check still restarts for the missing one; never std's
	// .xo/cbind, whose files are in std's tree key
	// (gotchas/cbind-writes-into-std.md)
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_CACHE_STATS=1", "XO_BIN_CACHE=off", "XO_CBIND_DIR="+filepath.Join(work, "cbind"))
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(prog, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	build := func() string {
		t.Helper()
		b := testtmp.Guard(exec.Command(xo, "build", "-o", filepath.Join(work, "out"), "."))
		b.Dir = prog
		b.Env = env
		msgs, err := b.CombinedOutput()
		if err != nil {
			t.Fatalf("build: %v\n%s", err, msgs)
		}
		return string(msgs)
	}
	write("xo.mod", "module ex\n")
	for k := 0; k < 2; k++ {
		c := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc="+string(rune('0'+k))))
		c.Dir = prog
		c.Env = env
		if msgs, err := stdRun(c.CombinedOutput); err != nil {
			t.Fatalf("xo dev stdcache: %v\n%s", err, msgs)
		}
	}
	for edit := 0; edit < 2; edit++ {
		write("main.xo", "fn main(os: Os) {\n  os.stdio.println(\"edit "+string(rune('0'+edit))+"\")\n}\n")
		build()
	}
	write("two.h", "int two_add(int a, int b);\n")
	write("two.c", "#include \"two.h\"\nint two_add(int a, int b) { return a + b; }\n")
	write("main.xo", "use c \"two.h\" link \"two.c\"\n\nfn main(os: Os) {\n  os.stdio.println(\"${two.two_add(1, 2)}\")\n}\n")
	if msgs := build(); !strings.Contains(msgs, "cache stdx record loaded") {
		t.Fatalf("the build did not load std's records:\n%s", msgs)
	}
	got, err := testtmp.Guard(exec.Command(filepath.Join(work, "out"))).Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "3\n" {
		t.Fatalf("printed %q, want 3", got)
	}
}

// TestStdTreesRebuildDerived: TestStdTreesRebuild with std's record
// declared by a program that uses std/otlp, whose derive Proto structs
// make a generated file (otlp.xo#derive) in the record. A later program
// that joins every tree read that file back as a second file of the same
// path; the record's objects kept the first, which had no tree, and the
// build faulted "the trees of proto_zero__AnyValueMsg are not where
// std's record says" (task #782, 37 goldens on the hourly amd64 run).
func TestStdTreesRebuildDerived(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdtrees-derived-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=0"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	store, facts := lines[0], lines[1]
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_STD_EXPORT=1",
		"XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+facts, "XO_SEPCOMP_STORE="+store)
	build := func(name, src string, extra ...string) (string, string) {
		dir := filepath.Join(work, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, name+"-"+progExe)
		b := testtmp.Guard(exec.Command(xo, "build", "--phase-times", "-o", out, "."))
		b.Dir = dir
		b.Env = append(append([]string{}, env...), extra...)
		msgs, err := b.CombinedOutput()
		if err != nil {
			t.Fatalf("build %s: %v\n%s", name, err, msgs)
		}
		got, err := testtmp.Guard(exec.Command(out)).Output()
		if err != nil {
			t.Fatalf("run %s: %v", name, err)
		}
		return string(msgs), string(got)
	}
	// the declaring build: std's record holds trace and its derived file
	build("decl", `use std/json
use std/trace

fn main(os: Os) {
  let b = json.encode(trace.Span{id: "1", name: "req", start_ms: 1, micros: 2, status: 200})
  os.stdio.println("${b.len() > 0}")
}
`)
	prog := `struct Rec {
  key: Int
  name: Str
}

fn main(os: Os) {
  var rs: List[Rec] = []
  for i in 0..20 {
    rs.push(Rec{key: (i * 7) % 13, name: "r${i}"})
  }
  let sorted = rs.sort_by(fn(r) { r.key })
  os.stdio.println("${sorted[0].key} ${sorted[19].key} ${sorted[0].name}")
}
`
	_, want := build("plain", prog)
	msgs, got := build("joined", prog, "XO_STD_TREES_TEST=1")
	if !strings.Contains(msgs, "phase std_trees_rebuild") {
		t.Fatalf("no std_trees_rebuild phase with every tree pending:\n%s", msgs)
	}
	if got != want {
		t.Fatalf("outputs differ: %q against %q", got, want)
	}
}

// TestStdTaskNoTreesRebuild: a program calling std/task's concurrency
// functions (task.stop_requested, task.stopping) builds from std's record
// without phase std_trees_rebuild. std/task is merged (std/merged.txt),
// and the record leaves the tree of each of its functions pending, so
// the SSA builder's native_part read the empty declaration as a body:
// the call declared task.stopping as a function to build from source,
// its tree was missing, and the whole front end ran twice on every build
// that lowered such a body afresh (task #299: each one-file edit of the
// compiler, whose watch and link code call task.stopping, paid about
// 1.4 s for it).
func TestStdTaskNoTreesRebuild(t *testing.T) {
	t.Parallel()
	stdNoTreesRebuild(t, `use std/task

fn main(os: Os) {
  if task.stop_requested() {
    os.stdio.println("stopping")
  }
  let c = task.stopping()
  let w = os.tasks.spawn(fn() -> Int { task.stopping().len() })
  os.stdio.println("${c.len()} ${w.await} edit 0")
}
`, "0 0 edit ")
}

// TestStdOsLiteralNoTreesRebuild: a program building an Os literal calls
// native/llrt/userfs OsFields (and NoSecrets, NoStdio) methods through its wrappers;
// std's store left them unlowered (std's roots skip native/llrt), so every
// separately compiled build of such a program (compiler/xo has four) met
// their pending trees and ran the whole front end again (task #299).
func TestStdOsLiteralNoTreesRebuild(t *testing.T) {
	t.Parallel()
	stdNoTreesRebuild(t, `fn show(o: Os) {
  o.stdio.println("${o.clock.now().unix() > 0} ${o.env.get("XO_NO_SUCH_VAR").is_none()} edit 0")
}

fn main(os: Os) {
  show(Os{net: os.net, fs: os.fs, clock: os.clock, rand: os.rand, env: os.env, proc: os.proc, stdio: os.stdio, tasks: os.tasks})
  let bare = Os{clock: os.clock, rand: os.rand, tasks: os.tasks}
  os.stdio.println("bare: ${bare.fs.read_text("/etc/hosts").is_err()}")
}
`, "true true edit ", "bare: true\n")
}

// stdNoTreesRebuild builds src (whose "edit 0" each build renumbers) twice
// against a fresh std store and facts, separately compiled, and fails if a
// build ran the front end again (std_trees_rebuild) or the program printed
// other than want0, the edit number and a newline, then wantRest.
func stdNoTreesRebuild(t *testing.T, src, want0 string, wantRest ...string) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-stdtrees-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	cache := filepath.Join(work, "cache")
	cmd := testtmp.Guard(exec.Command(xo, "dev", "stdcache", "--conc=1"))
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache)
	paths, err := stdRun(cmd.Output)
	if err != nil {
		t.Fatalf("xo dev stdcache: %v", err)
	}
	lines := strings.Fields(string(paths))
	if len(lines) != 2 {
		t.Fatalf("xo dev stdcache printed %q, want the store and the facts", paths)
	}
	store, facts := lines[0], lines[1]
	prog := filepath.Join(work, progExe)
	if err := os.MkdirAll(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+cache, "XO_STD_EXPORT=1", "XO_CACHE_STATS=1",
		"XO_SEPCOMP=1", "XO_SEPCOMP_FACTS="+facts, "XO_SEPCOMP_STORE="+store)
	for edit := 0; edit < 2; edit++ {
		n := string(rune('0' + edit))
		if err := os.WriteFile(filepath.Join(prog, "main.xo"), []byte(strings.Replace(src, "edit 0", "edit "+n, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(work, "prog"+n)
		b := testtmp.Guard(exec.Command(xo, "build", "--phase-times", "-o", out, "."))
		b.Dir = prog
		b.Env = env
		msgs, err := b.CombinedOutput()
		if err != nil {
			t.Fatalf("build %d: %v\n%s", edit, err, msgs)
		}
		if strings.Contains(string(msgs), "std_trees_rebuild") {
			t.Fatalf("build %d ran the front end again:\n%s", edit, msgs)
		}
		got, err := testtmp.Guard(exec.Command(out)).Output()
		if err != nil {
			t.Fatalf("run %d: %v", edit, err)
		}
		if want := want0 + n + "\n" + strings.Join(wantRest, ""); string(got) != want {
			t.Fatalf("run %d printed %q, want %q", edit, got, want)
		}
	}
}

// TestStdMergedLocNoTreesRebuild: a std function declared without a body
// whose native implementation takes the caller's rt.Loc (regexp.must,
// decision 0597's amendment) is in std's facts, so a separately compiled
// program calling it builds no std trees again (task #299: every edit
// build of compiler/xo ran the whole front end twice for regexp.must).
func TestStdMergedLocNoTreesRebuild(t *testing.T) {
	t.Parallel()
	stdNoTreesRebuild(t, `use std/regexp

fn main(os: Os) {
  let re = regexp.must("^a+b$")
  os.stdio.println("${re.is_match("aab")} ${re.is_match("ba")} edit 0")
}
`, "true false edit ")
}

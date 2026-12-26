package progen_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/progen"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestCheckedProperty does the same with progen.Checked's programs of
// checked integer arithmetic (XO_CHK_SEEDS, XO_CHK_FIRST, XO_CHK_BACKENDS;
// by default half the seeds from 1 and half from progen.CheckedLoops).
func TestCheckedProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "checked", "XO_CHK_", progen.Checked, func(i int64) int64 { return 1 + i/2 + i%2*progen.CheckedLoops })
}

// TestTextProperty does the same with progen.Text's programs over Str and
// List[Str] (XO_TXT_SEEDS, XO_TXT_FIRST, XO_TXT_BACKENDS; seeds from 1).
func TestTextProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "text", "XO_TXT_", progen.Text, func(i int64) int64 { return 1 + i })
}

// TestAggregateProperty builds and runs progen.Aggregate's programs and
// compares each output with the generator's model of value semantics.
//
//	XO_AGG_SEEDS=N      the number of seeds (default 24, 6 in -short)
//	XO_AGG_FIRST=S      the first seed; by default half the seeds are from 1
//	                    and half from progen.AggregateWide
//	XO_AGG_BACKENDS=... comma separated (default the host's native one);
//	                    riscv64 and llvm-riscv64 build for linux/riscv64 and
//	                    run under qemu (riscv64Tools)
//
// A failing seed's program is kept and triaged (triage_test.go).
func TestAggregateProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "aggregate", "XO_AGG_", progen.Aggregate, func(i int64) int64 { return 1 + i/2 + i%2*progen.AggregateWide })
}

// modelProperty runs seeds of a generator that returns a program's files
// and its wanted output; seedAt gives the default run's i-th seed.
func modelProperty(t *testing.T, kind, env string, gen func(int64) (map[string]string, string), seedAt func(int64) int64) {
	num := func(name string, def int64) int64 {
		v := os.Getenv(name)
		if v == "" {
			return def
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			t.Fatalf("%s=%q: %v", name, v, err)
		}
		return n
	}
	def := int64(24)
	if testing.Short() {
		def = 6
	}
	backends := []string{xotool.NativeBackend()}
	if v := os.Getenv(env + "BACKENDS"); v != "" {
		backends = strings.Split(v, ",")
	}
	first, n := num(env+"FIRST", 0), num(env+"SEEDS", def)
	for i := range n {
		seed := first + i
		if first == 0 {
			seed = seedAt(i)
		}
		for _, be := range backends {
			t.Run(fmt.Sprintf("%s/%d", be, seed), func(t *testing.T) {
				t.Parallel()
				modelSeed(t, kind, gen, seed, be)
			})
		}
	}
}

func modelSeed(t *testing.T, kind string, gen func(int64) (map[string]string, string), seed int64, be string) {
	files, want := gen(seed)
	dir := t.TempDir()
	write := func(files map[string]string) {
		for name, text := range files {
			p := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if old, err := os.ReadFile(p); err == nil && string(old) == text {
				continue
			}
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(files)
	// as `xo build` does by default: linked with std's stored parts when the
	// cache holds them. --no-gc builds the whole program.
	o := xotool.Options{NoGC: os.Getenv("XO_PROP_WHOLE") == "1", StdAsIs: os.Getenv("XO_PROP_NEAR") == "1", Backend: be, Out: filepath.Join(dir, "prog"), Release: os.Getenv("XO_PROP_RELEASE") == "1",
		Race: os.Getenv("XO_PROP_RACE") == "1"} // no program has a data race: a report is a bug of Xo's
	if files["xo.work"] != "" { // which a release build refuses (XO1308)
		o.Release = false
	}
	if be == xotool.BackendWasm { // a wasip1 module under wasmtime
		o.Backend, o.Targets, o.Out = "", "wasip1/wasm", o.Out+".wasm"
	}
	if be == "riscv64" || be == "llvm-riscv64" { // a linux/riscv64 program under qemu (runPropEnv)
		o.Backend, o.Targets, o.Out = strings.TrimSuffix(be, "-riscv64"), "linux/riscv64", o.Out+rv64Suffix
	}
	if kind == "edits" { // build the program before the edit first
		before, _, _ := progen.ModulesEdit(seed)
		write(before)
		if res, err := xotool.Build([]string{dir}, o); err != nil || res.Failed {
			t.Fatalf("seed %d: the %s build before the edit failed: %v\n%s\n%s", seed, be, err, buildText(res),
				triage(kind+"-before", seed, before, be, true))
		}
		write(files)
	}
	res, err := xotool.Build([]string{dir}, o)
	if err != nil || res.Failed {
		t.Fatalf("seed %d: the %s build failed: %v\n%s\n%s", seed, be, err, buildText(res),
			triage(kind, seed, files, be, true))
	}
	bin := res.Binaries[xotool.Host()]
	if strings.HasSuffix(o.Out, rv64Suffix) {
		bin = o.Out
	}
	want = "exit 0\n" + want + "--- stderr\n"
	got, under := runProp(t, bin, dir), ""
	if be != xotool.BackendWasm && !o.Race { // which has one thread and no leak check
		envs := [][]string{{"XO_LEAKCHECK=1"}}
		if kind == "tasks" || kind == "mixed" {
			envs = tasksEnvs
		}
		runs, _ := strconv.Atoi(os.Getenv("XO_TSK_RUNS"))
		for i := 0; i < max(runs, 1)*len(envs) && got == want; i++ {
			env := envs[i%len(envs)]
			out := runPropEnv(t, bin, dir, env...)
			got, under = leakLine.ReplaceAllString(out, ""), " with "+strings.Join(env, " ")
			if got == out {
				got += "(no clean leak check)\n"
			}
		}
	}
	if o.Race {
		for i := 1; i < 5 && got == want; i++ {
			got = runProp(t, bin, dir)
		}
	}
	if got != want {
		g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
		i := 0
		for i < len(g) && i < len(w) && g[i] == w[i] {
			i++
		}
		line := func(xs []string) string {
			if i < len(xs) {
				return xs[i]
			}
			return "(no more output)"
		}
		t.Errorf("seed %d: %s%s differs from the model at line %d\n--- got\n%s\n--- want\n%s\n%s", seed, be, under, i+1, line(g), line(w),
			triage(kind, seed, files, be, false))
	}
}

// TestFloatProperty does the same with progen.Float's programs over Float
// and Float32 (XO_FLT_SEEDS, XO_FLT_FIRST, XO_FLT_BACKENDS; by default half
// the seeds from 1 and half from progen.FloatZeros).
func TestFloatProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "float", "XO_FLT_", progen.Float, func(i int64) int64 { return 1 + i/2 + i%2*progen.FloatZeros })
}

// TestFlowProperty does the same with progen.Flow's programs over
// interface values, contracts, closures, tasks and channels (XO_FLW_SEEDS,
// XO_FLW_FIRST, XO_FLW_BACKENDS; seeds from 1).
func TestFlowProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "flow", "XO_FLW_", progen.Flow, func(i int64) int64 { return 1 + i })
}

// TestTasksProperty does the same with progen.Tasks's programs of tasks,
// scopes, channels and mutexes, whose output does not depend on how the
// tasks interleave (XO_TSK_SEEDS, XO_TSK_FIRST, XO_TSK_BACKENDS; seeds
// from 1). Each program runs again under every entry of tasksEnvs, and
// XO_TSK_RUNS times under each (default 1).
func TestTasksProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "tasks", "XO_TSK_", progen.Tasks, func(i int64) int64 { return 1 + i })
}

// tasksEnvs are the settings a Tasks or Mixed program runs under besides
// the default: few and many worker threads, and no block live at the end.
var tasksEnvs = [][]string{
	{"XO_THREADS=1", "XO_LEAKCHECK=1"},
	{"XO_THREADS=2", "XO_LEAKCHECK=1"},
	{"XO_THREADS=32", "XO_LEAKCHECK=1"},
}

var leakLine = regexp.MustCompile(`(?m)^xo leakcheck: 0 live of [0-9]+ allocations\n`)

// TestGenericsProperty does the same with progen.Generics's programs of
// generic functions and types over an interface bound (XO_GNR_SEEDS,
// XO_GNR_FIRST, XO_GNR_BACKENDS; seeds from 1).
func TestGenericsProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "generics", "XO_GNR_", progen.Generics, func(i int64) int64 { return 1 + i })
}

// TestCollectionsProperty builds progen.Collections' programs of List, Map
// and Set calls and compares each run with the generator's own model.
// XO_COL_SEEDS=N, XO_COL_FIRST=N and XO_COL_BACKENDS=... as in
// TestAggregateProperty.
func TestCollectionsProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "collections", "XO_COL_", progen.Collections, func(i int64) int64 { return 1 + i })
}

// TestBytesProperty does the same with progen.Bytes's programs of Str,
// Bytes and Rune methods (XO_BYT_SEEDS, XO_BYT_FIRST, XO_BYT_BACKENDS).
func TestBytesProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "bytes", "XO_BYT_", progen.Bytes, func(i int64) int64 { return 1 + i })
}

// TestMixedProperty does the same with progen.Mixed's programs, generic
// functions over collections in fields, elements and tasks (XO_MIX_SEEDS,
// XO_MIX_FIRST, XO_MIX_BACKENDS).
func TestMixedProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "mixed", "XO_MIX_", progen.Mixed, func(i int64) int64 { return 1 + i })
}

// TestModulesProperty does the same with progen.Modules's programs of
// several packages that use each other's types, generic functions,
// constants and errors (XO_MOD_SEEDS, XO_MOD_FIRST, XO_MOD_BACKENDS; by
// default half the seeds from 1 and half from progen.ModulesWork).
func TestModulesProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "modules", "XO_MOD_", progen.Modules, func(i int64) int64 { return 1 + i/2 + i%2*progen.ModulesWork })
}

// TestEditsProperty builds progen.ModulesEdit's program before the edit,
// writes the edited package over it and builds again in the same directory:
// the second build must run as the model says (XO_EDT_SEEDS, XO_EDT_FIRST,
// XO_EDT_BACKENDS).
func TestEditsProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "edits", "XO_EDT_", progen.Modules, func(i int64) int64 { return 1 + i/2 + i%2*progen.ModulesWork })
}

// TestFaultsProperty does the same with progen.Faults's programs, which
// catch every kind of runtime fault and print its message (XO_FAU_SEEDS,
// XO_FAU_FIRST, XO_FAU_BACKENDS; seeds from 1).
func TestFaultsProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "faults", "XO_FAU_", progen.Faults, func(i int64) int64 { return 1 + i })
}

// TestIfacesProperty does the same with progen.Ifaces's programs, which
// keep interface values in maps, Options, tuples, enums, a Mutex and
// generic types, and fault in their methods (XO_IFC_SEEDS, XO_IFC_FIRST,
// XO_IFC_BACKENDS; seeds from 1).
func TestIfacesProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "ifaces", "XO_IFC_", progen.Ifaces, func(i int64) int64 { return 1 + i })
}

// TestCleanupProperty does the same with progen.Cleanup's programs of
// closures and deferred code, whose blocks are left in every way
// (XO_CLE_SEEDS, XO_CLE_FIRST, XO_CLE_BACKENDS; by default half the seeds
// from 1, a third from progen.CleanupFaults and a third from
// progen.CleanupRepeats).
func TestCleanupProperty(t *testing.T) {
	t.Parallel()
	modelProperty(t, "cleanup", "XO_CLE_", progen.Cleanup, func(i int64) int64 { return 1 + i/3 + i%3*progen.CleanupFaults })
}

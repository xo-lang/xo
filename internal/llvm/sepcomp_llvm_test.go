package llvm

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"errors"
	"fmt"
	"github.com/xo-lang/xo/internal/testtmp"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestSepcompLLVM is decision 0738's opt in: with XO_SEPCOMP_LLVM=1 a
// program built by the LLVM backend compiles its own functions, generic
// instances and clones and links std's own LLVM objects (compiler/xo
// stdcache.xo std_variant_llvm, built into the backend cache once per
// concurrency variant). Each golden here prints what its want.txt holds,
// and its build says it took the objects (`cache std llvm`): a program
// with no task (arith), one that needs the concurrent variant
// (conc_channels), a std module's generic instances (json_text), a
// fault raised in std (list_swap_guard) and the TLS and HTTP stack
// (http_tls), whose whole program build spends 30 s and more in clang.
// XO_SEPCOMP is passed empty: a tier sets it to 0 for every build of
// the test process (xotool, XO_TEST_SEPCOMP=0), and the opt in holds
// with it unset or empty.
func TestSepcompLLVM(t *testing.T) {
	if testing.Short() {
		t.Skip("builds std's LLVM objects (about 40 s a variant) and five programs")
	}
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("std's variants are built for darwin, linux and windows hosts; the LLVM objects are tested on darwin and linux")
	}
	// the objects are kept by clang and by the optimization level
	// (XO_LLVM_OPT) too, which std's variant key does not hold: a build
	// at another level must not link the default's objects
	// the backend cache on by name, in a directory of this test's own: a
	// tier and a gate export XO_BACKEND_CACHE=off, under which no std
	// objects are kept and the whole program is built (tier 924 failed
	// here: `cache std off`, task #656); and the test's std objects stay
	// out of the host's cache
	sepCache := t.TempDir()
	sepEnv := []string{"XO_SEPCOMP_LLVM=1", "XO_SEPCOMP=", "XO_WHOLE_BUILD=off", "XO_BIN_CACHE=off", "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR=" + sepCache}
	t.Run("opt level", func(t *testing.T) {
		dir := filepath.Join("testdata", "golden", "arith")
		opts := xotool.Options{Backend: xotool.BackendLLVM, Flags: []string{"--phase-times"}, Env: sepEnv}
		_, o2 := buildRunLeak(t, dir, opts)
		opts.Env = append(append([]string{}, sepEnv...), "XO_LLVM_OPT=O1")
		res, o1 := buildRunLeak(t, dir, opts)
		a, b := stdLLVMIDs(o2.Output), stdLLVMIDs(o1.Output)
		if len(a) != 1 || len(b) != 1 || a[0] == b[0] {
			t.Fatalf("std's LLVM objects at the default level %v and at XO_LLVM_OPT=O1 %v: want one directory each, not the same\n%s", a, b, o1.Output)
		}
		want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if string(want) != res.String() {
			t.Errorf("the O1 build differs from want.txt\n--- want\n%s\n--- got\n%s", want, res)
		}
	})
	// on ELF std's modules are optimized across each other when the
	// objects are made (distributed ThinLTO, which needs lld): the build
	// says which objects it linked. Without that step a program ran 1.5
	// times the whole program's time
	t.Run("std modules optimized together", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("ELF only: darwin links the plain objects")
		}
		cl, err := xotool.Clang()
		if err != nil {
			t.Skip("clang not found")
		}
		out, err := exec.Command(cl, "-print-prog-name=ld.lld").Output()
		if _, serr := os.Stat(strings.TrimSpace(string(out))); err != nil || serr != nil {
			t.Skip("no lld: the plain objects are the fallback")
		}
		_, build := buildRunLeak(t, filepath.Join("testdata", "golden", "arith"), xotool.Options{Backend: xotool.BackendLLVM, Flags: []string{"--phase-times"}, Env: sepEnv})
		if !strings.Contains(build.Output, "(thinlto)") || strings.Contains(build.Output, "(plain)") {
			t.Fatalf("std's LLVM objects are not the ThinLTO ones (want `(thinlto)` on both `cache std llvm` lines):\n%s", build.Output)
		}
		// and the program's own module took std's small functions from
		// std's bitcode, kept beside those objects (the program to std
		// half: a call into std was a call whatever its size, atomic add
		// 1.47 times the whole program's time). The goldens below then
		// run with the imports: one read a std string constant that
		// std's objects did not define under the name the import gave
		// it (`undefined hidden symbol: .rs.6211.llvm...`)
		if !strings.Contains(build.Output, "cache std llvm imports on") {
			t.Fatalf("the program's module was compiled without std's imports (want `cache std llvm imports on`):\n%s", build.Output)
		}
	})
	// two runtime functions every program runs are the code the whole
	// program's build has (task #607, sizes read from std's objects).
	// xo_tlocal_get read the thread's table through the descriptor form
	// of a position independent object, 11 instructions for 5 (std's
	// table is local exec now: its objects go into static executables
	// only), bench/perf ctx defer 1.32 times the whole program's time.
	// And cabi.budget_tick, which generated code calls at every loop
	// head, was 4 instructions that called budget.tick in another of
	// std's modules: the emitter marks that call to inline, and the mark
	// did nothing across modules (the module holds a copy of the callee
	// now, compiler/xo split.xo inline_copies), ctx budget 1.17 times
	t.Run("runtime calls as the whole program's", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("ELF only: the sizes of std's ThinLTO objects")
		}
		_, build := buildRunLeak(t, filepath.Join("testdata", "golden", "arith"), xotool.Options{Backend: xotool.BackendLLVM, Flags: []string{"--phase-times"}, Env: sepEnv})
		if !strings.Contains(build.Output, "(thinlto)") {
			t.Skip("no ThinLTO objects (no lld): the plain objects inline nothing across modules")
		}
		objs, _ := filepath.Glob(filepath.Join(sepCache, "std", "*.llvm-*", "std.*.o"))
		if len(objs) == 0 {
			t.Fatalf("no std objects under %s:\n%s", sepCache, build.Output)
		}
		sizes := map[string]uint64{}
		for _, o := range objs {
			f, err := elf.Open(o)
			if err != nil {
				t.Fatal(err)
			}
			syms, _ := f.Symbols()
			f.Close()
			for _, sy := range syms {
				if sy.Section != elf.SHN_UNDEF && (sy.Name == "xo_tlocal_get" || sy.Name == "x.cabi.budget_tick") && sy.Size > sizes[sy.Name] {
					sizes[sy.Name] = sy.Size
				}
			}
		}
		if n := sizes["x.cabi.budget_tick"]; n < 64 {
			t.Errorf("x.cabi.budget_tick is %d bytes in std's objects: want budget.tick inlined into it (64 bytes or more), not a call of it", n)
		}
		if n := sizes["xo_tlocal_get"]; runtime.GOARCH == "arm64" && (n == 0 || n > 24) {
			t.Errorf("xo_tlocal_get is %d bytes in std's objects: want the local exec read (20 bytes: mrs, add, add, ldr, ret), not the descriptor's", n)
		}
	})
	// std's objects that cannot be built are said, on a build without
	// --phase-times too: the build links the whole program instead, and
	// said so only in the phase lines. A change that broke std's IR then
	// measured as the whole program's time on every row, the two
	// binaries the same size to the byte (task #607). Here clang fails
	// on std's split modules alone (prog.N.ll, given by base name in
	// their directory); the program's one module still builds and runs
	t.Run("objects not built are said", func(t *testing.T) {
		real := os.Getenv("XO_CLANG_CACHED")
		if real == "" {
			cl, err := xotool.Clang()
			if err != nil {
				t.Skip("clang not found")
			}
			real = cl
		}
		wrap := filepath.Join(t.TempDir(), "clang")
		script := "#!/bin/sh\nfor a in \"$@\"; do case \"$a\" in prog.[0-9]*.ll|*/prog.[0-9]*.ll|*/llvm-split*) echo 'clang: error: refused by the test' >&2; exit 1;; esac; done\nexec '" + real + "' \"$@\"\n"
		if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join("testdata", "golden", "arith")
		env := []string{"XO_SEPCOMP_LLVM=1", "XO_SEPCOMP=", "XO_WHOLE_BUILD=off", "XO_BIN_CACHE=off", "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR=" + t.TempDir(), "XO_CLANG=" + wrap}
		res, build := buildRunLeak(t, dir, xotool.Options{Backend: xotool.BackendLLVM, Env: env})
		if !strings.Contains(build.Output, "xo: warning: std's LLVM objects were not built") || !strings.Contains(build.Output, "the whole program is built") {
			t.Errorf("a build whose std objects failed says nothing of it (want `xo: warning: std's LLVM objects were not built (...); the whole program is built`):\n%s", build.Output)
		}
		want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if string(want) != res.String() {
			t.Errorf("the whole program built in their place differs from want.txt\n--- want\n%s\n--- got\n%s", want, res)
		}
	})
	// two builds of std's objects, each in a cache of its own, hold the
	// same code and the same symbols. They did not (task #607): a ThinLTO
	// module is identified by the path clang was given, the modules sat
	// in a randomly named directory, and the names of promoted locals
	// and the import order follow that path; one build in three then
	// gave a fault report whose traceback named every frame `?`. The
	// objects' bytes differ by design (each names its .dwo file in its
	// cache), so the executable sections and the symbol names are
	// compared. The first build's objects are also checked for the
	// bindings a program's link needs (checkStdObjBindings, task #808)
	t.Run("std objects reproducible", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("ELF only: the ThinLTO objects")
		}
		dir := filepath.Join("testdata", "golden", "arith")
		// the cache on by name: a gate exports XO_BACKEND_CACHE=off, and
		// std's variants are kept only in a cache that is on
		// and clang itself, not the test binary's clang cache
		// (xotool.EnableTestClangCache): that answers a module's compile
		// by its content, so the second build would get the first's
		// bitcode, path and all, and the two would agree whatever xo did
		env := []string{"XO_SEPCOMP_LLVM=1", "XO_SEPCOMP=", "XO_WHOLE_BUILD=off", "XO_BIN_CACHE=off", "XO_BACKEND_CACHE=on"}
		if real := os.Getenv("XO_CLANG_CACHED"); real != "" {
			env = append(env, "XO_CLANG="+real)
		}
		// the two builds at once (task #2207: 748 s serial on host 2), each
		// with its own cache and build directory, so neither can take the
		// other's result and the comparison is of two independent builds
		var sums [2]map[string]string
		t.Run("builds", func(t *testing.T) {
			for i := range sums {
				t.Run(fmt.Sprint(i), func(t *testing.T) {
					t.Parallel()
					cache := t.TempDir()
					_, build := buildRunLeak(t, dir, xotool.Options{Backend: xotool.BackendLLVM, Flags: []string{"--phase-times"}, Env: append(append([]string{}, env...), "XO_BACKEND_CACHE_DIR="+cache, "XO_BUILD_DIR="+t.TempDir())})
					objs, _ := filepath.Glob(filepath.Join(cache, "std", "*.llvm-*", "std.*.o"))
					if len(objs) == 0 {
						t.Fatalf("no std objects under %s:\n%s", cache, build.Output)
					}
					m := map[string]string{}
					for _, o := range objs {
						rel, _ := filepath.Rel(filepath.Join(cache, "std"), o)
						m[rel] = elfCodeSum(t, o)
						if i == 0 {
							checkStdObjBindings(t, rel, o)
						}
					}
					sums[i] = m
				})
			}
		})
		if sums[0] == nil || sums[1] == nil {
			t.Fatal("a build failed (above)")
		}
		if len(sums[0]) != len(sums[1]) {
			t.Fatalf("%d objects in the first build, %d in the second", len(sums[0]), len(sums[1]))
		}
		for rel, a := range sums[0] {
			if b := sums[1][rel]; a != b {
				t.Errorf("%s: code and symbols differ between two builds (%s, %s)", rel, a, b)
			}
		}
	})
	// a fault raised under std's frames names each of them with its file
	// and line, as the whole program's build does: the frames' functions
	// and lines are the same in both (which of them are inlined is not:
	// darwin links std's plain objects, where a call stays a call). The
	// opt in lost them twice (task #607): on darwin dsymutil was given
	// the build's directory as a prefix for every object, std's cached
	// ones too, found none of them, and std's frames had no file and
	// line; on ELF std's units are split DWARF skeletons, whose header
	// the runtime read as a compile unit's, and std's inlined calls were
	// lost (a caller shown at its inlined callee's line)
	t.Run("std frames in a traceback", func(t *testing.T) {
		dir := t.TempDir()
		prog := "fn main(os: Os) {\n  let s = \"abcdef\"\n  let n = os.env.args().len() + 10\n  os.stdio.println(s[2..n])\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(prog), 0o644); err != nil {
			t.Fatal(err)
		}
		frames := func(env []string) []string {
			res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendLLVM, Env: env})
			if err != nil || res.Failed {
				t.Fatalf("build: %v\n%s", err, res.Output)
			}
			cmd := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()]))
			cmd.Env = append(os.Environ(), "XO_TRACEBACK=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			cmd.Run()
			_, tb, ok := strings.Cut(stderr.String(), "traceback:\n")
			if !ok {
				t.Fatalf("no traceback in\n%s", stderr.String())
			}
			var out []string
			for _, l := range strings.Split(tb, "\n") {
				if strings.HasPrefix(l, "  ") {
					out = append(out, strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(l), "[inlined]")))
				}
			}
			return out
		}
		whole := frames(append(append([]string{}, sepEnv[1:]...), "XO_SEPCOMP=0"))
		sep := frames(sepEnv)
		for _, f := range sep {
			if !strings.Contains(f, ".xo:") {
				t.Errorf("a frame with no file and line: %q", f)
			}
		}
		if len(whole) < 3 || strings.Join(whole, "\n") != strings.Join(sep, "\n") {
			t.Errorf("the traceback's frames differ\n--- whole program\n%s\n--- std's own objects\n%s", strings.Join(whole, "\n"), strings.Join(sep, "\n"))
		}
	})
	// time_named_layouts and time_civil_codecs: their code imports std
	// functions that call std's own helpers (drop glue of std's types),
	// which were internal to each of std's modules; the import named them
	// by a promoted name std's objects never defined, and both failed to
	// link (`undefined hidden symbol: xo.dropp.native.time.Item.llvm...`,
	// task #607)
	for _, name := range []string{"arith", "conc_channels", "json_text", "list_swap_guard", "http_tls", "time_named_layouts", "time_civil_codecs"} {
		dir := filepath.Join("testdata", "golden", name)
		t.Run(name, func(t *testing.T) {
			res, build := buildRunLeak(t, dir, xotool.Options{Backend: xotool.BackendLLVM, Flags: []string{"--phase-times"}, Env: sepEnv})
			if len(stdLLVMIDs(build.Output)) != 1 || !strings.Contains(build.Output, " conc=false") || !strings.Contains(build.Output, " conc=true") {
				t.Fatalf("the build did not take std's LLVM objects (no `cache std llvm` lines):\n%s", build.Output)
			}
			if strings.Contains(build.Output, "not built") {
				t.Fatalf("std's LLVM objects were not built:\n%s", build.Output)
			}
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != res.String() {
				t.Errorf("the separately compiled build differs from want.txt\n--- want\n%s\n--- got\n%s", want, res)
			}
		})
	}
}

// stdLLVMIDs is the distinct ids of the `cache std llvm ID conc=...`
// lines of a build's --phase-times output (stdcache.xo std_variant_llvm:
// the id names clang and the optimization level).
func stdLLVMIDs(out string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) >= 5 && f[0] == "cache" && f[1] == "std" && f[2] == "llvm" && strings.HasPrefix(f[4], "conc=") && !seen[f[3]] {
			seen[f[3]] = true
			ids = append(ids, f[3])
		}
	}
	return ids
}

// elfCodeSum hashes an ELF object's executable sections (name and
// bytes) and its symbol names, in the file's order: what two builds of
// the same sources must agree on, whatever paths their debug sections
// hold.
func elfCodeSum(t *testing.T, path string) string {
	t.Helper()
	f, err := elf.Open(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	defer f.Close()
	h := sha256.New()
	for _, s := range f.Sections {
		if s.Flags&elf.SHF_EXECINSTR == 0 {
			continue
		}
		data, err := s.Data()
		if err != nil {
			t.Fatalf("%s: section %s: %v", path, s.Name, err)
		}
		fmt.Fprintf(h, "section %s %d\n", s.Name, len(data))
		h.Write(data)
	}
	syms, err := f.Symbols()
	if err != nil && !errors.Is(err, elf.ErrNoSymbols) {
		t.Fatalf("%s: symbols: %v", path, err)
	}
	for _, s := range syms {
		fmt.Fprintf(h, "symbol %s\n", s.Name)
	}
	return fmt.Sprintf("%x", h.Sum(nil))[:16]
}

// checkStdObjBindings fails the test for each binding problem of the
// std object at path (stdObjBindingProblems), at most 20 an object.
func checkStdObjBindings(t *testing.T, rel, path string) {
	t.Helper()
	f, err := elf.Open(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	defer f.Close()
	syms, err := f.Symbols()
	if err != nil && !errors.Is(err, elf.ErrNoSymbols) {
		t.Fatalf("%s: symbols: %v", path, err)
	}
	bad := stdObjBindingProblems(syms)
	for i, b := range bad {
		if i == 20 {
			t.Errorf("%s: %d more", rel, len(bad)-20)
			break
		}
		t.Errorf("%s: %s", rel, b)
	}
}

// stdObjBindingProblems lists the defined symbols of one of std's LLVM
// objects whose binding breaks a program linked against it (task #808,
// gotchas/llvm-std-objects-roots-and-named-section.md symptoms 5, 7 and
// 8): a local function or data symbol, which a function a program
// imports from std through ThinLTO names as a promoted NAME.llvm.HASH
// that std's object never defines ("undefined hidden symbol"); and a
// strong definition of a function every program defines for itself too
// (x.main, generic instances, xo.* support, zero values: split.xo
// shared_sym), a "duplicate symbol" at the link. Section, file and
// untyped symbols are not checked.
func stdObjBindingProblems(syms []elf.Symbol) []string {
	var bad []string
	for _, s := range syms {
		if s.Section == elf.SHN_UNDEF || s.Name == "" {
			continue
		}
		typ, bind := elf.ST_TYPE(s.Info), elf.ST_BIND(s.Info)
		if typ != elf.STT_FUNC && typ != elf.STT_OBJECT {
			continue
		}
		switch {
		case bind == elf.STB_LOCAL:
			bad = append(bad, fmt.Sprintf("%s is local (%s): a program's ThinLTO import names it NAME.llvm.HASH, which no std object defines", s.Name, typ))
		case bind == elf.STB_GLOBAL && programAlsoDefines(s.Name):
			bad = append(bad, fmt.Sprintf("%s is a strong definition: a program defines it too (duplicate symbol); weak_odr or weak", s.Name))
		}
	}
	return bad
}

// programAlsoDefines reports whether the symbol name is one a program's
// own object defines as well as std's (split.xo shared_sym, and the
// stdobj stub's x.main).
func programAlsoDefines(name string) bool {
	f, ok := strings.CutPrefix(name, "x.")
	if !ok {
		return false
	}
	return f == "main" || strings.Contains(f, "[") || strings.HasPrefix(f, "xo.") || strings.HasPrefix(f, "zero.") || strings.HasPrefix(f, "zero_val.") || strings.HasSuffix(f, ".value")
}

// TestStdObjBindingProblems: the check above finds each shape the
// gotcha's symptoms had, and passes the bindings std's build now writes.
func TestStdObjBindingProblems(t *testing.T) {
	sym := func(name string, bind elf.SymBind, typ elf.SymType) elf.Symbol {
		return elf.Symbol{Name: name, Info: elf.ST_INFO(bind, typ), Section: 1}
	}
	cases := []struct {
		name string
		s    elf.Symbol
		bad  bool
	}{
		{"private constant (symptom 5)", sym(".rs.6211", elf.STB_LOCAL, elf.STT_OBJECT), true},
		{"internal helper (symptom 7)", sym("xo.dropp.native.time.Item", elf.STB_LOCAL, elf.STT_FUNC), true},
		{"strong x.main (symptom 8)", sym("x.main", elf.STB_GLOBAL, elf.STT_FUNC), true},
		{"strong generic instance (symptom 8)", sym("x.xo.debug[Int]", elf.STB_GLOBAL, elf.STT_FUNC), true},
		{"strong xo support (symptom 8)", sym("x.xo.neterr", elf.STB_GLOBAL, elf.STT_FUNC), true},
		{"strong zero value", sym("x.zero_val.time.Time", elf.STB_GLOBAL, elf.STT_FUNC), true},
		{"strong .value", sym("x.json.Json.value", elf.STB_GLOBAL, elf.STT_FUNC), true},
		{"weak x.main", sym("x.main", elf.STB_WEAK, elf.STT_FUNC), false},
		{"weak_odr generic instance", sym("x.xo.debug[Int]", elf.STB_WEAK, elf.STT_FUNC), false},
		{"hidden std function in its one home", sym("x.prelude.llrt_println", elf.STB_GLOBAL, elf.STT_FUNC), false},
		{"linkonce_odr constant", sym(".rs.6211", elf.STB_WEAK, elf.STT_OBJECT), false},
		{"section symbol", sym(".text.x.f", elf.STB_LOCAL, elf.STT_SECTION), false},
		{"file symbol", sym("std.json.o", elf.STB_LOCAL, elf.STT_FILE), false},
		{"undefined local", elf.Symbol{Name: "x.main", Info: elf.ST_INFO(elf.STB_GLOBAL, elf.STT_FUNC)}, false},
	}
	for _, c := range cases {
		got := len(stdObjBindingProblems([]elf.Symbol{c.s})) > 0
		if got != c.bad {
			t.Errorf("%s: problem %v, want %v", c.name, got, c.bad)
		}
	}
}

// Command wasilibc vendors wasi-libc's source for wasm32-wasip1 into
// std/native/wasilibc (decision 0759 step 4; owner, 2026-11-23, xw
// decisions #343 and #358: xo builds wasi-libc itself from a pinned
// source tag, vendored into the repository as std/native/sqlite's
// amalgamation is).
//
//	go run ./scripts/wasilibc CLONE [DEST]
//
// CLONE is a checkout of github.com/WebAssembly/wasi-libc at the pinned
// tag; DEST defaults to std/native/wasilibc. The tool reads the tag's
// CMakeLists.txt files and follows their rules for wasm32-wasip1 with
// one thread, dlmalloc and the Release build type:
//
//   - include/: the sysroot headers, copied to their installed names, with
//     bits/alltypes.h (musl's mkalltypes.sed) and wasi/version.h
//     (configure_file) generated as CMake generates them;
//   - src/: the sources of libc.a, libsetjmp.a and the wasi-emulated
//     archives at their paths in the tag, with every header of the
//     directories they include from and the .c files one includes;
//   - MANIFEST: the archives, each object's source and its flags;
//   - LICENSES/: the tag's license files.
//
// README.md, Xo's own, is kept.
//
// The long file lists come from the CMakeLists.txt blocks they are in, so
// a new tag's lists follow; the conditions (p1, single threaded) are
// written here, each next to the CMake line it follows. The tool checks
// every listed file exists and every block it reads was found.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/wasilibc CLONE [DEST]")
		os.Exit(2)
	}
	dest := "std/native/wasilibc"
	if len(os.Args) == 3 {
		dest = os.Args[2]
	}
	v := &vendor{root: os.Args[1], dest: dest, copied: map[string]bool{}, headers: map[string]string{}}
	if err := v.run(); err != nil {
		fmt.Fprintln(os.Stderr, "wasilibc:", err)
		os.Exit(1)
	}
}

type vendor struct {
	root, dest string
	copied     map[string]bool   // source paths (relative to root) written under src/
	headers    map[string]string // include/ name -> source path
	archives   []archive
}

type archive struct {
	name   string
	groups []group
}

// group: sources compiled with the same flags (beyond the common ones).
type group struct {
	name  string
	flags []string // -I paths are relative to src/
	srcs  []string // relative to root
}

func (v *vendor) run() error {
	if _, err := os.Stat(filepath.Join(v.root, "libc-top-half", "musl", "COPYRIGHT")); err != nil {
		return fmt.Errorf("%s is not a wasi-libc checkout: %v", v.root, err)
	}
	// replace everything but README.md, which is Xo's
	ents, err := os.ReadDir(v.dest)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range ents {
		if e.Name() == "README.md" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(v.dest, e.Name())); err != nil {
			return err
		}
	}
	if err := v.collect(); err != nil {
		return err
	}
	for _, a := range v.archives {
		for _, g := range a.groups {
			for _, s := range g.srcs {
				if err := v.copySource(s); err != nil {
					return err
				}
			}
		}
	}
	if err := v.copyHeaderDirs(); err != nil {
		return err
	}
	if err := v.writeInclude(); err != nil {
		return err
	}
	if err := v.writeLicenses(); err != nil {
		return err
	}
	if err := v.writeManifest(); err != nil {
		return err
	}
	return v.writeVersion()
}

// cmake reads one CMakeLists.txt.
type cmake struct {
	file string
	text string
}

func (v *vendor) readCMake(rel string) (*cmake, error) {
	b, err := os.ReadFile(filepath.Join(v.root, rel))
	if err != nil {
		return nil, err
	}
	// drop comments: a # to the end of the line (no file name in these
	// blocks holds a #)
	var sb strings.Builder
	for _, ln := range strings.Split(string(b), "\n") {
		if i := strings.IndexByte(ln, '#'); i >= 0 {
			ln = ln[:i]
		}
		sb.WriteString(ln)
		sb.WriteByte('\n')
	}
	return &cmake{file: rel, text: sb.String()}, nil
}

// block returns the words of the nth (0 based) command that starts with
// head, such as "set(top_half_sources" or "list(APPEND bottom_half_sources",
// up to its closing parenthesis.
func (c *cmake) block(head string, nth int) ([]string, error) {
	t := c.text
	for i := 0; ; i++ {
		k := strings.Index(t, head)
		if k < 0 {
			return nil, fmt.Errorf("%s: block %q number %d not found", c.file, head, nth+1)
		}
		t = t[k+len(head):]
		if i < nth {
			continue
		}
		e := strings.IndexByte(t, ')')
		if e < 0 {
			return nil, fmt.Errorf("%s: block %q not closed", c.file, head)
		}
		return strings.Fields(t[:e]), nil
	}
}

// expand replaces ${NAME} words with the lists in vars.
func expand(words []string, vars map[string][]string) ([]string, error) {
	var out []string
	for _, w := range words {
		if strings.HasPrefix(w, "${") && strings.HasSuffix(w, "}") {
			l, ok := vars[w[2:len(w)-1]]
			if !ok {
				return nil, fmt.Errorf("unknown variable %s", w)
			}
			out = append(out, l...)
			continue
		}
		out = append(out, w)
	}
	return out, nil
}

func remove(list, items []string) []string {
	drop := map[string]bool{}
	for _, it := range items {
		drop[it] = true
	}
	var out []string
	for _, x := range list {
		if !drop[x] {
			out = append(out, x)
		}
	}
	return out
}

func prefix(p string, list []string) []string {
	out := make([]string, len(list))
	for i, x := range list {
		out[i] = path.Clean(path.Join(p, x))
	}
	return out
}

// glob is CMake's file(GLOB) (recursive false) or file(GLOB_RECURSE) of
// one pattern relative to dir, sorted as CMake sorts.
func (v *vendor) glob(dir, pat string, recursive bool) ([]string, error) {
	base := path.Dir(pat)
	name := path.Base(pat)
	var out []string
	top := filepath.Join(v.root, dir, base)
	err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != top && !recursive {
				return filepath.SkipDir
			}
			return nil
		}
		if ok, _ := path.Match(name, d.Name()); ok {
			r, _ := filepath.Rel(filepath.Join(v.root, dir), p)
			out = append(out, filepath.ToSlash(r))
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}

func (v *vendor) collect() error {
	top, err := v.readCMake("libc-top-half/CMakeLists.txt")
	if err != nil {
		return err
	}
	bot, err := v.readCMake("libc-bottom-half/CMakeLists.txt")
	if err != nil {
		return err
	}
	vars := map[string][]string{}
	for _, n := range []string{"MUSL_PRINTSCAN_SOURCES", "MUSL_BULK_MEMORY_SOURCES"} {
		w, err := top.block("set("+n, 0)
		if err != nil {
			return err
		}
		vars[n] = w
	}

	// libc-top-half: set(top_half_sources), the globbed musl directories
	// less list(REMOVE_ITEM globbed_sources), and (not -threads, no
	// ENABLE_COOP_THREADS) the single-threaded pthread stubs. gai_strerror
	// is p2 and later only.
	topSrcs, err := top.block("set(top_half_sources", 0)
	if err != nil {
		return err
	}
	pats, err := top.block("file(GLOB globbed_sources RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS", 0)
	if err != nil {
		return err
	}
	var globbed []string
	for _, p := range pats {
		g, err := v.glob("libc-top-half", p, false)
		if err != nil {
			return err
		}
		globbed = append(globbed, g...)
	}
	rm, err := top.block("list(REMOVE_ITEM globbed_sources", 0)
	if err != nil {
		return err
	}
	if rm, err = expand(rm, vars); err != nil {
		return err
	}
	globbed = remove(globbed, rm)
	topSrcs = append(topSrcs, globbed...)
	var single []string
	for i := 0; ; i++ {
		w, err := top.block("list(APPEND top_half_sources", i)
		if err != nil {
			return fmt.Errorf("no single-threaded block: %v", err)
		}
		if contains(w, "musl/src/thread/single-threaded/futex.c") {
			single = w
			break
		}
	}
	topSrcs = append(topSrcs, single...)

	// libc-bottom-half: set(bottom_half_sources) and the p1 list(APPEND).
	botSrcs, err := bot.block("set(bottom_half_sources", 0)
	if err != nil {
		return err
	}
	p1, err := bot.block("list(APPEND bottom_half_sources", 0)
	if err != nil {
		return err
	}
	if !contains(p1, "sources/accept-wasip1.c") {
		return fmt.Errorf("%s: the first list(APPEND bottom_half_sources) is not the p1 one: %v", bot.file, p1)
	}
	botSrcs = append(botSrcs, p1...)

	// the include paths of musl-top-half-interface, which every internal
	// library links, and of the bottom half's targets
	topI := prefix("libc-top-half", []string{"musl/src/include", "musl/src/internal", "musl/arch/wasm32", "musl/arch/generic", "headers/private"})
	botI := prefix("libc-bottom-half", []string{"cloudlibc/src/include", "cloudlibc/src", "headers/private"})
	inc := func(dirs ...[]string) []string {
		var f []string
		for _, d := range dirs {
			for _, x := range d {
				f = append(f, "-I"+x)
			}
		}
		return f
	}
	c := archive{name: "c"}
	c.groups = append(c.groups,
		group{name: "bottom-half", flags: inc(botI, topI), srcs: prefix("libc-bottom-half", botSrcs)},
		group{name: "top-half", flags: inc(topI), srcs: prefix("libc-top-half", topSrcs)},
		// printscan-default: libc.a's copy (long double off, floats on)
		group{name: "printscan-default", flags: append(inc(topI), "-D__wasilibc_printscan_no_long_double", `-D__wasilibc_printscan_full_support_option="add -lc-printscan-long-double to the link command"`), srcs: prefix("libc-top-half", vars["MUSL_PRINTSCAN_SOURCES"])},
		group{name: "dlmalloc", flags: []string{"-Idlmalloc/include"}, srcs: []string{"dlmalloc/src/dlmalloc.c"}},
		group{name: "bulk-memory", flags: append(inc(topI), "-DBULK_MEMORY_THRESHOLD=32", "-mbulk-memory"), srcs: prefix("libc-top-half", vars["MUSL_BULK_MEMORY_SOURCES"])},
		group{name: "fts", flags: append([]string{"-Ifts", "-Ifts/musl-fts"}, inc(topI)...), srcs: []string{"fts/musl-fts/fts.c"}},
	)
	v.archives = append(v.archives, c,
		archive{name: "setjmp", groups: []group{{name: "setjmp", flags: append(inc(topI), "-mllvm", "-wasm-enable-sjlj"), srcs: []string{"libc-top-half/musl/src/setjmp/wasm32/rt.c"}}}},
	)
	// the wasi-emulated archives (libc-bottom-half/{clocks,mman,getpid,signal})
	for _, e := range []struct {
		dir, name string
		files     []string
	}{
		{"clocks", "wasi-emulated-process-clocks", []string{"clock.c", "getrusage.c", "times.c"}},
		{"mman", "wasi-emulated-mman", []string{"mman.c"}},
		{"getpid", "wasi-emulated-getpid", []string{"getpid.c"}},
	} {
		cm, err := v.readCMake("libc-bottom-half/" + e.dir + "/CMakeLists.txt")
		if err != nil {
			return err
		}
		w, err := cm.block("add_internal_library_pair("+e.name, 0)
		if err != nil {
			return err
		}
		if strings.Join(w, " ") != strings.Join(e.files, " ") {
			return fmt.Errorf("%s: %s lists %v, the tool knows %v", cm.file, e.name, w, e.files)
		}
		v.archives = append(v.archives, archive{name: e.name, groups: []group{{name: e.name, flags: inc(topI), srcs: prefix("libc-bottom-half/"+e.dir, e.files)}}})
	}
	sig, err := v.readCMake("libc-bottom-half/signal/CMakeLists.txt")
	if err != nil {
		return err
	}
	sigTop, err := sig.block("add_internal_object_library(top-half-emulated-signal", 0)
	if err != nil {
		return err
	}
	v.archives = append(v.archives, archive{name: "wasi-emulated-signal", groups: []group{
		{name: "bottom-half-emulated-signal", srcs: []string{"libc-bottom-half/signal/signal.c"}},
		{name: "top-half-emulated-signal", flags: append(inc(topI), "-D_WASI_EMULATED_SIGNAL"), srcs: prefix("libc-bottom-half/signal", sigTop)},
	}})
	for _, a := range v.archives {
		for _, g := range a.groups {
			for _, s := range g.srcs {
				if _, err := os.Stat(filepath.Join(v.root, s)); err != nil {
					return fmt.Errorf("archive %s group %s: %v", a.name, g.name, err)
				}
			}
		}
	}

	// the sysroot headers: the bottom half's headers/public, musl's
	// include and bits (less the ones the compiler provides, and netdb.h on
	// p1), and fts.h
	pub, err := v.glob("libc-bottom-half", "headers/public/*.h", true)
	if err != nil {
		return err
	}
	pub = remove(pub, []string{"headers/public/wasi/__generated_wasip2.h", "headers/public/wasi/__generated_wasip3.h"})
	for _, h := range pub {
		v.headers[strings.TrimPrefix(h, "headers/public/")] = "libc-bottom-half/" + h
	}
	hpats, err := top.block("file(GLOB_RECURSE globbed_headers RELATIVE ${CMAKE_CURRENT_SOURCE_DIR} CONFIGURE_DEPENDS", 0)
	if err != nil {
		return err
	}
	var hs []string
	for _, p := range hpats {
		g, err := v.glob("libc-top-half", p, true)
		if err != nil {
			return err
		}
		hs = append(hs, g...)
	}
	hrm, err := top.block("list(REMOVE_ITEM globbed_headers", 0)
	if err != nil {
		return err
	}
	hs = remove(hs, append(hrm, "musl/include/netdb.h"))
	for _, h := range hs {
		var dst string
		switch {
		case strings.HasPrefix(h, "musl/include/"):
			dst = strings.TrimPrefix(h, "musl/include/")
		case strings.HasPrefix(h, "musl/arch/generic/"):
			dst = strings.TrimPrefix(h, "musl/arch/generic/")
		case strings.HasPrefix(h, "musl/arch/wasm32/"):
			dst = strings.TrimPrefix(h, "musl/arch/wasm32/")
		default:
			return fmt.Errorf("unhandled header %s", h)
		}
		if old, ok := v.headers[dst]; ok && !strings.HasPrefix(old, "libc-top-half/musl/arch/generic/") {
			return fmt.Errorf("include/%s from both %s and %s", dst, old, h)
		}
		v.headers[dst] = "libc-top-half/" + h
	}
	v.headers["fts.h"] = "fts/musl-fts/fts.h"
	return nil
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (v *vendor) copyFile(src, dst string) error {
	b, err := os.ReadFile(filepath.Join(v.root, src))
	if err != nil {
		return err
	}
	return write(filepath.Join(v.dest, dst), b)
}

func write(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

var quotedC = regexp.MustCompile(`(?m)^\s*#\s*include\s+"([^"]+\.c)"`)

// copySource copies a source to src/, and the .c files it includes by a
// quoted name, transitively.
func (v *vendor) copySource(s string) error {
	if v.copied[s] {
		return nil
	}
	v.copied[s] = true
	if err := v.copyFile(s, "src/"+s); err != nil {
		return err
	}
	b, err := os.ReadFile(filepath.Join(v.root, s))
	if err != nil {
		return err
	}
	for _, m := range quotedC.FindAllSubmatch(b, -1) {
		inc := path.Clean(path.Join(path.Dir(s), string(m[1])))
		if _, err := os.Stat(filepath.Join(v.root, inc)); err != nil {
			continue // a name found on an -I path; the check compile says if one is missing
		}
		if err := v.copySource(inc); err != nil {
			return err
		}
	}
	return nil
}

// copyHeaderDirs copies every header under the include paths the
// manifest names and the directories of its sources (musl's sources
// include their neighbours, "libm.h" and "../internal/...").
func (v *vendor) copyHeaderDirs() error {
	dirs := map[string]bool{}
	for _, a := range v.archives {
		for _, g := range a.groups {
			for _, f := range g.flags {
				if strings.HasPrefix(f, "-I") {
					dirs[f[2:]] = true
				}
			}
			for _, s := range g.srcs {
				dirs[path.Dir(s)] = true
			}
		}
	}
	dirs["libc-bottom-half/cloudlibc/src"] = true
	dirs["libc-top-half/musl/src"] = true // the sources' ../ includes reach across musl/src
	// musl/src/include/X.h wraps "../../include/X.h"
	dirs["libc-top-half/musl/include"] = true
	var list []string
	for d := range dirs {
		list = append(list, d)
	}
	sort.Strings(list)
	for _, d := range list {
		err := filepath.WalkDir(filepath.Join(v.root, d), func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() || !strings.HasSuffix(p, ".h") {
				return err
			}
			r, _ := filepath.Rel(v.root, p)
			r = filepath.ToSlash(r)
			if v.copied[r] {
				return nil
			}
			v.copied[r] = true
			return v.copyFile(r, "src/"+r)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (v *vendor) writeInclude() error {
	for dst, src := range v.headers {
		if err := v.copyFile(src, "include/"+dst); err != nil {
			return err
		}
	}
	// bits/alltypes.h: sed -f musl/tools/mkalltypes.sed of the wasm32
	// alltypes.h.in and musl's (libc-top-half/CMakeLists.txt)
	t := filepath.Join(v.root, "libc-top-half")
	cmd := exec.Command("sed", "-f", "musl/tools/mkalltypes.sed", "musl/arch/wasm32/bits/alltypes.h.in", "musl/include/alltypes.h.in")
	cmd.Dir = t
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("mkalltypes.sed: %v", err)
	}
	if !bytes.Contains(out, []byte("#define __DEFINED_size_t")) {
		return fmt.Errorf("mkalltypes.sed: bits/alltypes.h lacks size_t (a sed without \\n in replacements?)")
	}
	if err := write(filepath.Join(v.dest, "include/bits/alltypes.h"), out); err != nil {
		return err
	}
	// wasi/version.h: configure_file of version.h.in with __wasip1__ ON
	// and no WASI_SDK_VERSION
	b, err := os.ReadFile(filepath.Join(v.root, "libc-bottom-half/headers/public/wasi/version.h.in"))
	if err != nil {
		return err
	}
	var sb strings.Builder
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		ln := sc.Text()
		if strings.HasPrefix(ln, "#cmakedefine ") {
			name := strings.Fields(ln)[1]
			if name == "__wasip1__" {
				ln = "#define __wasip1__"
			} else {
				ln = "/* #undef " + name + " */"
			}
		}
		sb.WriteString(ln + "\n")
	}
	return write(filepath.Join(v.dest, "include/wasi/version.h"), []byte(sb.String()))
}

func (v *vendor) writeLicenses() error {
	for _, l := range []string{"LICENSE", "LICENSE-APACHE", "LICENSE-APACHE-LLVM", "LICENSE-MIT", "libc-top-half/musl/COPYRIGHT", "libc-bottom-half/cloudlibc/LICENSE", "fts/musl-fts/COPYING"} {
		if err := v.copyFile(l, "LICENSES/"+strings.ReplaceAll(l, "/", "_")); err != nil {
			return err
		}
	}
	return nil
}

// The flags of every object (the root CMakeLists.txt: the target, one
// thread, -fno-trapping-math, the Release build type, the sysroot
// headers, cloudlibc's src).
var commonFlags = []string{"--target=wasm32-wasip1", "-mthread-model", "single", "-fno-trapping-math", "-O3", "-DNDEBUG", "-Ilibc-bottom-half/cloudlibc/src"}

func (v *vendor) writeManifest() error {
	var sb strings.Builder
	sb.WriteString("# wasi-libc for wasm32-wasip1 (scripts/wasilibc writes this file; decision 0759 step 4).\n")
	sb.WriteString("# Fields are tab separated; a flag is one argument as written (no shell quoting).\n")
	sb.WriteString("# flags: every object's; -I paths are relative to src/, -isystem include/ comes after them.\n")
	sb.WriteString("# archive NAME starts lib<NAME>.a; group NAME FLAGS... sets the flags of the src lines after it.\n")
	sb.WriteString("flags\t" + strings.Join(commonFlags, "\t") + "\n")
	for _, a := range v.archives {
		sb.WriteString("\narchive\t" + a.name + "\n")
		for _, g := range a.groups {
			sb.WriteString("group\t" + g.name)
			for _, f := range g.flags {
				sb.WriteString("\t" + f)
			}
			sb.WriteString("\n")
			for _, s := range g.srcs {
				sb.WriteString("src\t" + s + "\n")
			}
		}
	}
	return write(filepath.Join(v.dest, "MANIFEST"), []byte(sb.String()))
}

func (v *vendor) writeVersion() error {
	cmd := exec.Command("git", "-C", v.root, "describe", "--tags", "--exact-match")
	tag, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("%s is not at a tag: %v", v.root, err)
	}
	cmd = exec.Command("git", "-C", v.root, "rev-parse", "HEAD")
	rev, err := cmd.Output()
	if err != nil {
		return err
	}
	n := 0
	for range v.copied {
		n++
	}
	s := fmt.Sprintf("tag %s\ncommit %s\nurl https://github.com/WebAssembly/wasi-libc\nfiles %d sources and headers, %d sysroot headers\n",
		strings.TrimSpace(string(tag)), strings.TrimSpace(string(rev)), n, len(v.headers)+2)
	return write(filepath.Join(v.dest, "VERSION"), []byte(s))
}

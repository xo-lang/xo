// Command gotestparity lists the Go unit tests of the packages each std
// module ports that no Xo test names: a module -> Go package map, the Go
// package's Test* functions and their table cases, and the Xo test files
// that cite them (our porting convention names the Go test and its file in
// a test's comment), so a module's Go-test parity gap can be ranked before
// porting.
//
//	go run ./scripts/gotestparity            # every module, worst first
//	go run ./scripts/gotestparity -top 5     # the worst 5
//	go run ./scripts/gotestparity -module jwt -v   # one module, every missing test
//
// The map comes from scripts/stdaudit: map.txt rows `PKG.Symbol = std/MODULE.X`
// join a Go package's last path element to the module (a row whose right
// side is `not planned`, `gap` or a prelude name joins nothing), and
// outside.txt rows `ROLE | MODULE | GOMOD vX.Y.Z | packages...` give the Go
// module and version of the packages outside Go's standard library. A
// package of the standard library is found in GOROOT at the path whose last
// element is the row's key, and its version is the toolchain's.
// A package several modules port (package net: std/udp, std/dns, std/netip
// and the prelude's Net capability) splits its tests by
// scripts/stdaudit/testsplit.txt, `PKG GLOB std/MODULE`, first match
// wins, so each test counts under one module (task #1785).
//
// A Test* function counts as a parity row only when it tests exported API:
// one of the words of its name (TestDecodeFile: Decode, File) names an
// exported identifier of the Go package. A test of an internal (TestAuditX,
// Test_newError) is skipped unless an Xo test cites it. A test is covered
// when its name is a word of any std _test.xo file (our comment convention,
// `// go: TestName` included) or when a std/evidence/MODULE/gotests/tables.txt
// names it (the gotests runner already runs that test's tables through Go).
// A table case is the element count of the largest struct slice literal a
// test builds; a test with none counts one case. Missing counts are of the
// tests and their cases that no Xo test names.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// goPkg is a Go package a module ports.
type goPkg struct {
	mod     string // the Xo module, e.g. std/jwt
	path    string // the Go import path
	version string // the Go module's version, or the toolchain's for a std package
	dir     string // the package's source directory
}

// row is one module's aggregate.
type row struct {
	mod       string
	pkgs      []string
	versions  map[string]bool
	tests     int
	cases     int
	covered   int
	missTests int
	missCases int
}

func main() {
	top := flag.Int("top", 0, "print at most this many modules (0: every module)")
	module := flag.String("module", "", "only this module (e.g. jwt)")
	verbose := flag.Bool("v", false, "list each missing test and its cases")
	prelude := flag.Bool("prelude", false, "include std/prelude (the language core's packages, not a port)")
	root := flag.String("root", ".", "the repository root")
	flag.Parse()

	goroot, err := out("go", "env", "GOROOT")
	must(err)
	gover, err := out("go", "env", "GOVERSION")
	must(err)

	pkgs, err := mapPackages(*root, goroot, gover)
	must(err)

	covered := coveredNames(*root)
	split, err := testSplit(filepath.Join(*root, "scripts", "stdaudit", "testsplit.txt"))
	must(err)

	rows := map[string]*row{}
	for _, p := range pkgs {
		if *module != "" && strings.TrimPrefix(p.mod, "std/") != *module && p.mod != *module {
			continue
		}
		if p.mod == "std/prelude" && !*prelude && *module == "" {
			continue
		}
		r := rows[p.mod]
		if r == nil {
			r = &row{mod: p.mod, versions: map[string]bool{}}
			rows[p.mod] = r
		}
		r.pkgs = appendUnique(r.pkgs, p.path)
		r.versions[p.version] = true
		tests, err := goTests(p.dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "gotestparity: %s: %v\n", p.path, err)
			continue
		}
		exp, err := exportedNames(p.dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "gotestparity: %s: %v\n", p.path, err)
		}
		for _, t := range tests {
			// a package several modules port: each test counts once,
			// under the module testsplit.txt names (task #1785)
			if own := split.owner(p.path, t.name); own != "" && own != p.mod {
				continue
			}
			t.exported = isExportedTest(t.name, exp)
			if !t.exported && !covered[t.name] {
				if *verbose {
					fmt.Printf("  %s.%s: skipped, tests an internal\n", p.path, t.name)
				}
				continue
			}
			r.tests++
			r.cases += t.cases
			if covered[t.name] {
				r.covered++
				continue
			}
			r.missTests++
			r.missCases += t.cases
			if *verbose {
				fmt.Printf("  %s %s.%s: %d cases\n", p.path, filepath.Base(p.path), t.name, t.cases)
			}
		}
	}
	var all []*row
	for _, r := range rows {
		all = append(all, r)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].missTests != all[j].missTests {
			return all[i].missTests > all[j].missTests
		}
		return all[i].missCases > all[j].missCases
	})
	if *top > 0 && len(all) > *top {
		all = all[:*top]
	}
	fmt.Printf("%-20s %6s %6s %8s %8s  %s\n", "module", "tests", "named", "missing", "cases", "go packages (version)")
	for _, r := range all {
		var vs []string
		for v := range r.versions {
			vs = append(vs, v)
		}
		sort.Strings(vs)
		fmt.Printf("%-20s %6d %6d %8d %8d  %s (%s)\n", r.mod, r.tests, r.covered, r.missTests, r.missCases,
			strings.Join(r.pkgs, " "), strings.Join(vs, ", "))
	}
}

// splitRule is one testsplit.txt line: a Go package's tests whose name
// matches glob belong to mod.
type splitRule struct{ glob, mod string }

// splits maps a Go import path to its ordered rules.
type splits map[string][]splitRule

// testSplit reads scripts/stdaudit/testsplit.txt (`PKG GLOB std/MODULE`).
func testSplit(file string) (splits, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	s := splits{}
	for i, line := range strings.Split(string(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 3 || !strings.HasPrefix(f[2], "std/") {
			return nil, fmt.Errorf("%s:%d: want PKG GLOB std/MODULE: %q", file, i+1, line)
		}
		if _, err := path.Match(f[1], ""); err != nil {
			return nil, fmt.Errorf("%s:%d: %v", file, i+1, err)
		}
		s[f[0]] = append(s[f[0]], splitRule{f[1], f[2]})
	}
	return s, nil
}

// owner is the module that owns pkg's test name: the first matching
// rule's, or "" when pkg has no rules or none match (the test counts
// under every module that maps pkg).
func (s splits) owner(pkg, name string) string {
	for _, r := range s[pkg] {
		if ok, _ := path.Match(r.glob, name); ok {
			return r.mod
		}
	}
	return ""
}

// out runs a command and returns its trimmed stdout.
func out(name string, args ...string) (string, error) {
	b, err := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(b)), err
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "gotestparity:", err)
		os.Exit(1)
	}
}

func appendUnique(xs []string, x string) []string {
	for _, y := range xs {
		if y == x {
			return xs
		}
	}
	return append(xs, x)
}

// mapPackages reads scripts/stdaudit's mapping and resolves each Go
// package a module ports to its source directory and version.
func mapPackages(root, goroot, gover string) ([]goPkg, error) {
	outside, err := outsideMap(filepath.Join(root, "scripts", "stdaudit", "outside.txt"))
	if err != nil {
		return nil, err
	}
	stdByBase := map[string]string{} // a std package's last element -> its import path
	filepath.Walk(filepath.Join(goroot, "src"), func(p string, fi os.FileInfo, err error) error {
		if err != nil || !fi.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(filepath.Join(goroot, "src"), p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "cmd") || strings.HasPrefix(rel, "internal") || strings.Contains(rel, "/internal/") ||
			strings.Contains(rel, "/vendor/") || strings.Contains(rel, "/testdata") || rel == "vendor" {
			return filepath.SkipDir
		}
		base := filepath.Base(rel)
		if _, ok := stdByBase[base]; !ok {
			stdByBase[base] = rel
		}
		return nil
	})

	text, err := os.ReadFile(filepath.Join(root, "scripts", "stdaudit", "map.txt"))
	if err != nil {
		return nil, err
	}
	// A package's tests belong to every module that ports it: a module
	// counts a Go package when it maps at least three of its symbols and
	// at least half of the most-mapped module's count. net/http keys
	// ~700 rows on std/http and a handful on std/time (http.TimeFormat),
	// so the small overlap stays out; x/net/html's 23 on std/htmlparse
	// and 29 on std/htmltok both count, and so do protobuf/protowire and
	// protobuf/protodesc beside std/protobuf (task #1707).
	type pem struct{ base, mod string }
	var rows []pem
	counts := map[string]map[string]int{}
	for _, line := range strings.Split(string(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, " = std/") {
			continue
		}
		key, rhs, _ := strings.Cut(line, " = ")
		mod, _, _ := strings.Cut(strings.TrimSpace(rhs), ".")
		base, _, _ := strings.Cut(key, ".")
		if counts[base] == nil {
			counts[base] = map[string]int{}
		}
		counts[base][mod]++
		rows = append(rows, pem{base, mod})
	}
	owner := func(base, mod string) bool {
		n, best := counts[base][mod], 0
		for _, c := range counts[base] {
			if c > best {
				best = c
			}
		}
		// a package a single module maps with its few exports counts too
		if n == best && n >= 2 {
			return true
		}
		return n > 0 && n >= 3 && n*2 >= best
	}
	var pkgs []goPkg
	seen := map[string]bool{}
	cache := map[string]string{} // "mod@version" -> directory
	for _, pm := range rows {
		base, mod := pm.base, pm.mod
		if seen[mod+" "+base] {
			continue
		}
		short := strings.TrimPrefix(mod, "std/")
		pin, explicit := outside[short+" "+base]
		if !explicit {
			if !owner(base, mod) {
				continue
			}
			pin, _ = outside[base]
		}
		seen[mod+" "+base] = true
		var p goPkg
		if explicit && pin.goMod == "go" {
			// a go pin names the GOROOT package, as math/rand/v2 where
			// the base rand would find math/rand
			if fi, err := os.Stat(filepath.Join(goroot, "src", filepath.FromSlash(pin.pkg))); err == nil && fi.IsDir() {
				p = goPkg{mod: mod, path: pin.pkg, version: gover, dir: filepath.Join(goroot, "src", filepath.FromSlash(pin.pkg))}
			} else if path, ok := stdByBase[base]; ok {
				p = goPkg{mod: mod, path: path, version: gover, dir: filepath.Join(goroot, "src", filepath.FromSlash(path))}
			} else {
				continue
			}
		} else if path, ok := stdByBase[base]; ok && !explicit {
			p = goPkg{mod: mod, path: path, version: gover, dir: filepath.Join(goroot, "src", filepath.FromSlash(path))}
		} else if pin.goMod != "" && pin.goMod != "go" {
			im, gm, ver := pin.pkg, pin.goMod, pin.version
			k := gm + "@" + ver
			dir, ok := cache[k]
			if !ok {
				dir, err = moduleDir(gm, ver)
				if err != nil {
					fmt.Fprintf(os.Stderr, "gotestparity: %s@%s: %v\n", gm, ver, err)
					cache[k] = ""
					dir = ""
				} else {
					cache[k] = dir
				}
			}
			if dir != "" {
				rel := strings.TrimPrefix(strings.TrimPrefix(im, gm), "/")
				dir = filepath.Join(dir, filepath.FromSlash(rel))
			}
			p = goPkg{mod: mod, path: im, version: ver, dir: dir}
		} else {
			continue
		}
		if p.dir == "" {
			continue
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

// pkgBase is map.txt's key for a package: its last element, skipping a
// /vN suffix (github.com/golang-jwt/jwt/v5 keys as jwt) or a dotted .vN
// suffix (gopkg.in/yaml.v3 keys as yaml), as scripts/stdaudit's shortName.
func pkgBase(p string) string {
	parts := strings.Split(p, "/")
	last := parts[len(parts)-1]
	if len(parts) > 1 && len(last) > 1 && last[0] == 'v' && strings.Trim(last[1:], "0123456789") == "" {
		return parts[len(parts)-2]
	}
	if i := strings.LastIndex(last, ".v"); i > 0 && i+2 < len(last) && strings.Trim(last[i+2:], "0123456789") == "" {
		return last[:i]
	}
	return last
}

// outsidePin is one outside.txt row's package: its import path, Go module
// and version, and the Xo module the row names (the pin's owner).
type outsidePin struct {
	pkg, goMod, version, mod string
}

// outsideMap reads outside.txt: each row gives a Go module and version and
// the packages audited; a package's last element maps to its pin, and the
// row's Xo module plus that element too, so a package can be claimed by
// several modules (x/net/html by std/htmlparse and std/htmltok) and a
// GOROOT package by one (go go1.26.11 | html).
func outsideMap(path string) (map[string]outsidePin, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	m := map[string]outsidePin{}
	sc := bufio.NewScanner(fh)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, " | ")
		if len(f) != 4 {
			continue
		}
		gm := strings.Fields(f[2])
		if len(gm) != 2 || gm[1] == "-" {
			// a row whose reference is `spec/std.md -`: no Go package
			continue
		}
		if gm[0] != "go" && !strings.Contains(gm[0], ".") {
			continue
		}
		for _, p := range strings.Fields(f[3]) {
			pin := outsidePin{pkg: p, goMod: gm[0], version: gm[1], mod: f[1]}
			m[pkgBase(p)] = pin
			m[f[1]+" "+pkgBase(p)] = pin
		}
	}
	return m, sc.Err()
}

// moduleDir downloads a Go module and returns its directory.
func moduleDir(mod, version string) (string, error) {
	dir, err := os.MkdirTemp("", "gotestparity-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module gotestparity\n\ngo 1.21\n"), 0o644); err != nil {
		return "", err
	}
	cmd := exec.Command("go", "mod", "download", "-json", mod+"@"+version)
	cmd.Dir = dir
	b, err := cmd.Output()
	if err != nil {
		return "", err
	}
	var j struct{ Dir string }
	if err := json.Unmarshal(b, &j); err != nil {
		return "", err
	}
	return j.Dir, nil
}

// goTest is a Test* function, its table's case count, and whether one of
// its name's words names an exported identifier (an exported-API test).
type goTest struct {
	name     string
	cases    int
	exported bool
}

var testName = regexp.MustCompile(`^Test[A-Z_0-9]`)

// goTests reads the package's _test.go files: each Test* function and the
// element count of the largest struct slice literal it builds (one case
// when it builds none).
func goTests(dir string) ([]goTest, error) {
	if dir == "" {
		return nil, nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var tests []goTest
	fset := token.NewFileSet()
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, 0)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Name == nil || !testName.MatchString(fd.Name.Name) || fd.Body == nil {
				continue
			}
			tests = append(tests, goTest{name: fd.Name.Name, cases: tableCases(fd)})
		}
	}
	return tests, nil
}

// exportedNames reads the package's non-test files: its exported top-level
// functions, methods, types, constants and variables.
func exportedNames(dir string) (map[string]bool, error) {
	out := map[string]bool{}
	if dir == "" {
		return out, nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, 0)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Name != nil && ast.IsExported(d.Name.Name) {
					out[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, sp := range d.Specs {
					switch sp := sp.(type) {
					case *ast.TypeSpec:
						if ast.IsExported(sp.Name.Name) {
							out[sp.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, nm := range sp.Names {
							if ast.IsExported(nm.Name) {
								out[nm.Name] = true
							}
						}
					}
				}
			}
		}
	}
	return out, nil
}

// nameWords is the CamelCase and underscore separated words of a test name
// without its Test prefix: TestDecodeFileURL -> Decode, File, URL.
func nameWords(name string) []string {
	name = strings.TrimPrefix(name, "Test")
	name = strings.TrimPrefix(name, "_")
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) >= 3 {
			words = append(words, string(cur))
		}
		cur = nil
	}
	var prevLower bool
	for _, r := range name {
		switch {
		case r == '_' || r == '/' || r == ' ':
			flush()
			prevLower = false
		case r >= 'A' && r <= 'Z':
			// an upper rune starts a word after a lower one or a digit
			if prevLower && len(cur) > 0 {
				flush()
			}
			cur = append(cur, r)
			prevLower = false
		default:
			cur = append(cur, r)
			prevLower = r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
		}
	}
	flush()
	return words
}

// isExportedTest reports whether one of the test name's words names an
// exported identifier of the package.
func isExportedTest(name string, exp map[string]bool) bool {
	for _, w := range nameWords(name) {
		if exp[w] {
			return true
		}
	}
	return false
}

// tableCases is the largest struct or map slice literal's element count in
// the function, the table a subtest loop ranges over; 1 when none.
func tableCases(fd *ast.FuncDecl) int {
	best := 0
	ast.Inspect(fd, func(n ast.Node) bool {
		cl, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		at, ok := cl.Type.(*ast.ArrayType)
		if !ok || at.Len != nil {
			return true
		}
		if len(cl.Elts) > best {
			best = len(cl.Elts)
		}
		return true
	})
	if best == 0 {
		return 1
	}
	return best
}

// coveredNames is every word of std's and the Go-reference corpora's
// _test.xo files and every function a gotests tables.txt names.
func coveredNames(root string) map[string]bool {
	m := map[string]bool{}
	for _, dir := range []string{filepath.Join(root, "std"), filepath.Join(root, "internal", "stdtest", "testdata", "corpus")} {
		filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() {
				return nil
			}
			if !strings.HasSuffix(p, "_test.xo") {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return nil
			}
			for _, w := range wordRe.FindAllString(string(b), -1) {
				m[w] = true
				m[strings.TrimSuffix(w, ".")] = true
			}
			return nil
		})
	}
	tabs, _ := filepath.Glob(filepath.Join(root, "std", "evidence", "*", "gotests", "tables.txt"))
	for _, t := range tabs {
		b, err := os.ReadFile(t)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) >= 3 {
				name := f[2]
				if i := strings.LastIndex(name, "."); i >= 0 {
					name = name[i+1:]
				}
				m[name] = true
			}
		}
	}
	return m
}

var wordRe = regexp.MustCompile(`[A-Za-z0-9_]+`)

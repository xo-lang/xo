package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The library of the deprecation tests (decision 0775, task #1106): a
// rename (`use =`), an inline (`use inline`), a field, a method, a
// tombstone, and a deprecated wrapper whose own use of a deprecated name
// is not reported.
const depLib = `pub fn twice(x: Int) -> Int {
  x * 2
}

// xo:deprecated 0.55 use = twice: renamed
pub fn double(x: Int) -> Int {
  x * 2
}

// xo:deprecated 0.55 use inline
pub fn add_one(x: Int) -> Int { twice(x) + 1 }

pub struct Pt {
  pub x: Int
  // xo:deprecated 0.54: use x
  pub old: Int
}

// xo:deprecated 0.55 use inline
pub fn (p: Pt) sum() -> Int { p.x + p.old }

// xo:deprecated 0.55: use twice
pub fn wrap(x: Int) -> Int {
  double(x)
}

pub fn inside() -> Int {
  double(1)
}

// xo:removed 0.50 triple use twice: gone
`

type depDiag struct {
	Code  string `json:"code"`
	Since string `json:"deprecated_since"`
	Use   string `json:"use"`
	Span  struct {
		Line int `json:"line"`
	} `json:"span"`
	Notes []struct {
		Message string `json:"message"`
	} `json:"notes"`
}

func depCheck(t *testing.T, files map[string]string, pkg string) []depDiag {
	t.Helper()
	dir := writeFiles(t, files)
	var out, errOut bytes.Buffer
	run(t, []string{"check", "--json", filepath.Join(dir, pkg)}, &out, &errOut)
	var res struct {
		Diagnostics []depDiag `json:"diagnostics"`
	}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("bad JSON: %v\n%s\n%s", err, out.String(), errOut.String())
	}
	return res.Diagnostics
}

// TestDeprecatedWarns covers XO0925: each use from another module of a
// marked function, field and method is a warning carrying
// deprecated_since and use; a line under `// xo:allow XO0925` is not,
// nor are the declaring module's own uses; a removed name's XO0601
// names what to write (the tombstone's note).
func TestDeprecatedWarns(t *testing.T) {
	t.Parallel()
	app := `use example.com/dep/lib

fn main(os: Os) {
  let p = lib.Pt{x: 1, old: 2}
  let a = lib.double(1) + lib.add_one(2) + p.sum()
  // xo:allow XO0925 kept until the next minor
  let b = lib.double(3) + lib.wrap(4) + lib.inside()
  os.stdio.println("${a} ${b} ${lib.triple(1)}")
}
`
	ds := depCheck(t, map[string]string{
		"xo.mod":      "module example.com/dep\n\nxo 0.56\n",
		"lib/lib.xo":  depLib,
		"app/main.xo": app,
	}, "app")
	var lines []int
	uses := map[string]string{}
	tomb := false
	for _, d := range ds {
		switch d.Code {
		case "XO0925":
			lines = append(lines, d.Span.Line)
			if d.Since == "" {
				t.Errorf("line %d: no deprecated_since", d.Span.Line)
			}
			uses[d.Use] = d.Since
		case "XO0601":
			for _, n := range d.Notes {
				if strings.Contains(n.Message, "`lib.triple` was removed in 0.50: write `twice`") {
					tomb = true
				}
			}
		}
	}
	sort.Ints(lines)
	// line 4: old; 5: double, add_one, sum. Line 7 is under the allow;
	// lib's own uses (wrap's and inside's double) are not reported.
	want := []int{4, 5, 5, 5}
	if len(lines) != len(want) {
		t.Fatalf("XO0925 at %v, want %v (all: %+v)", lines, want, ds)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("XO0925 at %v, want %v (all: %+v)", lines, want, ds)
		}
	}
	if uses["twice"] != "0.55" || uses["inline"] != "0.55" || uses[""] != "0.54" {
		t.Errorf("use and since fields: %v", uses)
	}
	if !tomb {
		t.Errorf("no tombstone note on lib.triple: %+v", ds)
	}
}

// TestDeprecatedFix covers `xo fix` of XO0925: a `use =` mark renames
// the use, a `use inline` mark writes the function's body at the call
// (a method's receiver for its parameter, an argument that is not a
// single name in parentheses where it needs them), and the program
// still builds and prints the same.
func TestDeprecatedFix(t *testing.T) {
	t.Parallel()
	app := `use example.com/dep/lib

fn main(os: Os) {
  let p = lib.Pt{x: 1, old: 0}
  let a = lib.add_one(3 + 4) * 2
  let b = lib.double(a) + p.sum()
  os.stdio.println("${a} ${b}")
}
`
	dir := writeFiles(t, map[string]string{
		"xo.mod":      "module example.com/dep\n\nxo 0.56\n",
		"lib/lib.xo":  depLib,
		"app/main.xo": app,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"fix", filepath.Join(dir, "app")}, &out, &errOut); code != 0 {
		t.Fatalf("xo fix: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, "app", "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{
		"let a = (lib.twice(3 + 4) + 1) * 2",
		"let b = lib.twice(a) + (p.x + p.old)",
	} {
		if !strings.Contains(string(got), w) {
			t.Errorf("fixed file lacks %q:\n%s", w, got)
		}
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"run", filepath.Join(dir, "app")}, &out, &errOut); code != 0 {
		t.Fatalf("xo run: exit %d\n%s", code, errOut.String())
	}
	if s := strings.TrimSpace(out.String()); s != "30 61" {
		t.Errorf("output %q, want %q", s, "30 61")
	}
}

// TestDeprecatedBuildCaps covers the build's cap: xo build prints three
// XO0925 warnings per deprecated name and counts the rest.
func TestDeprecatedBuildCaps(t *testing.T) {
	t.Parallel()
	app := `use example.com/dep/lib

fn main(os: Os) {
  let a = lib.double(1) + lib.double(2) + lib.double(3) + lib.double(4) + lib.double(5)
  os.stdio.println("${a}")
}
`
	dir := writeFiles(t, map[string]string{
		"xo.mod":      "module example.com/dep\n\nxo 0.56\n",
		"lib/lib.xo":  depLib,
		"app/main.xo": app,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "-o", filepath.Join(dir, "out"), filepath.Join(dir, "app")}, &out, &errOut); code != 0 {
		t.Fatalf("xo build: exit %d\n%s", code, errOut.String())
	}
	e := errOut.String()
	if n := strings.Count(e, "warning XO0925"); n != 3 {
		t.Errorf("%d XO0925 warnings printed, want 3:\n%s", n, e)
	}
	if !strings.Contains(e, "xo: 2 more XO0925 deprecation warning(s) not shown") {
		t.Errorf("no count line:\n%s", e)
	}
}

// TestDeprecatedMarkerErrors covers XO0926, reported in the declaring
// module: a SINCE that is not a version, a marker above no declaration,
// `use inline` on a function of more than one expression, and a `use`
// through an import the file lacks.
func TestDeprecatedMarkerErrors(t *testing.T) {
	t.Parallel()
	lib := `// xo:deprecated soon
pub fn a() -> Int { 1 }

// xo:deprecated 0.55 use inline
pub fn b() -> Int {
  let x = 1
  x
}

// xo:deprecated 0.55 use other.c
pub fn c() -> Int { 3 }

pub fn d() -> Int { 4 }

// xo:deprecated 0.55
`
	ds := depCheck(t, map[string]string{
		"xo.mod":     "module example.com/dep\n\nxo 0.56\n",
		"lib/lib.xo": lib,
	}, "lib")
	var lines []int
	for _, d := range ds {
		if d.Code == "XO0926" {
			lines = append(lines, d.Span.Line)
		}
	}
	sort.Ints(lines)
	want := []int{1, 4, 10, 15}
	if len(lines) != len(want) {
		t.Fatalf("XO0926 at %v, want %v (all: %+v)", lines, want, ds)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("XO0926 at %v, want %v (all: %+v)", lines, want, ds)
		}
	}
}

// TestDeprecatedDoc covers xo doc's line for a marked declaration.
func TestDeprecatedDoc(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"xo.mod":     "module example.com/dep\n\nxo 0.56\n",
		"lib/lib.xo": depLib,
	})
	var out, errOut bytes.Buffer
	if code := run(t, []string{"doc", filepath.Join(dir, "lib")}, &out, &errOut); code != 0 {
		t.Fatalf("xo doc: exit %d\n%s", code, errOut.String())
	}
	for _, w := range []string{"Deprecated since 0.55: use = twice: renamed", "Deprecated since 0.55: use twice"} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("xo doc lacks %q:\n%s", w, out.String())
		}
	}
}

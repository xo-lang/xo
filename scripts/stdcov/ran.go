package main

// Executed reach (decision 0790): a row whose evidence has a ran: header
// (the runtime functions its runs executed, `PATH: fn, fn; PATH: fn`) is
// stale through the runtime only when one of those functions changed in
// code since the evidence's commit.

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	// a method's receiver (`fn (r: T) name`) is skipped (task #1843: a
	// changed method counted for the function above it)
	fnStart = regexp.MustCompile(`^\s*(?:pub\s+)?(?:extern\s+"[^"]*"\s+)?fn\s+(?:\([^)]*\)\s*)?([A-Za-z0-9_]+)`)
	// a top-level declaration that is not a function: a line in it has no
	// function of its own (a test block's, decision 0807, is opaque)
	declStart = regexp.MustCompile(`^(?:pub\s+)?(test|struct|enum|interface|type|impl|const|let|var)\b`)
	constDef  = regexp.MustCompile(`^\s*(?:pub\s+)?const\s+([A-Za-z0-9_]+)`)
	topDecl   = regexp.MustCompile(`^(?:pub\s+)?(?:struct|enum|let|var|import|use|type)\b`)
	hunkHdr   = regexp.MustCompile(`(?m)^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
)

// parseRanHdr: a ran: header value as functions by path.
func parseRanHdr(v string) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, g := range strings.Split(v, ";") {
		path, fns, ok := strings.Cut(strings.TrimSpace(g), ":")
		if !ok {
			continue
		}
		path = strings.TrimSpace(path)
		out[path] = map[string]bool{}
		for _, f := range strings.Split(fns, ",") {
			if f = strings.TrimSpace(f); f != "" {
				out[path][f] = true
			}
		}
	}
	return out
}

// enclosing: the function a line index of src lies in ("" before the
// first function).
func enclosing(src []string, ln int) string {
	name, _ := enclosingDecl(src, ln)
	return name
}

// enclosingDecl: the function a line index of src lies in, or the kind of
// the other top-level declaration it lies in ("test", "struct", ...; name
// ""); both "" before the first declaration.
func enclosingDecl(src []string, ln int) (name, decl string) {
	for i := 0; i <= ln && i < len(src); i++ {
		if m := fnStart.FindStringSubmatch(src[i]); m != nil {
			name, decl = m[1], "fn"
		} else if m := declStart.FindStringSubmatch(src[i]); m != nil {
			name, decl = "", m[1]
		}
	}
	return name, decl
}

// usersOf: the functions of src whose bodies name word.
func usersOf(src []string, word string) []string {
	w := regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`)
	seen := map[string]bool{}
	var out []string
	for i, l := range src {
		if w.MatchString(l) && !constDef.MatchString(l) {
			if e := enclosing(src, i); e != "" && !seen[e] {
				seen[e] = true
				out = append(out, e)
			}
		}
	}
	return out
}

// importLine: a `use PATH [as NAME]` line.
var importLine = regexp.MustCompile(`^use\s+\S+(\s+as\s+\w+)?\s*(//.*)?$`)

// changedFns: the functions of path whose code changed between commit and
// HEAD, by file: a changed line counts for its enclosing function (in the
// new or the old text), a changed top-level const for the functions that
// use it (in path, and as BASE.NAME in others, the other rt files), a
// comment, blank or `use` line for none, and any other top-level change for the
// whole file (whole[file] true). A file missing at commit is whole. A
// line in a test block (no function of its own in a coverage profile,
// decision 0807) sets opaque[file].
func changedFns(commit, path string, others []string) (fns map[string]map[string]bool, whole, opaque map[string]bool) {
	fns, whole, opaque = map[string]map[string]bool{}, map[string]bool{}, map[string]bool{}
	add := func(p, f string) {
		if fns[p] == nil {
			fns[p] = map[string]bool{}
		}
		fns[p][f] = true
	}
	oldB, err1 := git("show", commit+":"+path)
	newB, err2 := git("show", "HEAD:"+path)
	if err1 != nil || err2 != nil {
		whole[path] = true
		return
	}
	d, err := git("diff", "-U0", commit, "HEAD", "--", path)
	if err != nil {
		whole[path] = true
		return
	}
	oldS, newS := strings.Split(string(oldB), "\n"), strings.Split(string(newB), "\n")
	base := strings.TrimSuffix(path[strings.LastIndex(path, "/")+1:], ".xo")
	look := func(src []string, ln int) {
		if ln < 0 || ln >= len(src) {
			return
		}
		t := strings.TrimSpace(src[ln])
		if t == "" || strings.HasPrefix(t, "//") {
			return
		}
		// an import runs no code (no module init; a top-level const has
		// no effect, XO0415): what calls it is in a function, counted
		// there (task #1957: entry.xo's and heapos.xo's new use lines
		// staled every row that ran a function of theirs)
		if importLine.MatchString(t) {
			return
		}
		if m := constDef.FindStringSubmatch(src[ln]); m != nil {
			for _, u := range usersOf(newS, m[1]) {
				add(path, u)
			}
			for _, o := range others {
				if o == path {
					continue
				}
				if b, err := git("show", "HEAD:"+o); err == nil {
					for _, u := range usersOf(strings.Split(string(b), "\n"), base+"."+m[1]) {
						add(o, u)
					}
				}
			}
			return
		}
		e, decl := enclosingDecl(src, ln)
		if decl == "fn" && e != "" && !topDecl.MatchString(src[ln]) {
			add(path, e)
			return
		}
		if decl == "test" {
			opaque[path] = true
			return
		}
		whole[path] = true
	}
	for _, m := range hunkHdr.FindAllStringSubmatch(string(d), -1) {
		os1, _ := strconv.Atoi(m[1])
		on := 1
		if m[2] != "" {
			on, _ = strconv.Atoi(m[2])
		}
		ns, _ := strconv.Atoi(m[3])
		nn := 1
		if m[4] != "" {
			nn, _ = strconv.Atoi(m[4])
		}
		for i := 0; i < on; i++ {
			look(oldS, os1-1+i)
		}
		for i := 0; i < nn; i++ {
			look(newS, ns-1+i)
		}
	}
	return
}

// ranStale: whether a runtime function in ran changed since commit. rt:
// every runtime file (for constants used across files).
// ranChanged: the "FILE fn" of each function ran lists that changed
// between commit and HEAD (ranStale's test, every match), sorted; a file
// changed whole names "FILE (whole file)".
func ranChanged(commit string, ran map[string]map[string]bool, rt []string) []string {
	out, err := git(append([]string{"diff", "--name-only", commit, "HEAD", "--"}, rt...)...)
	if err != nil {
		return nil
	}
	var got []string
	for _, f := range strings.Fields(string(out)) {
		fns, whole, opaque := changedFns(commit, f, rt)
		if (whole[f] || opaque[f]) && len(ran[f]) > 0 {
			got = append(got, f+" (whole file)")
			continue
		}
		for p, set := range fns {
			for fn := range set {
				if ran[p][fn] {
					got = append(got, p+" "+fn)
				}
			}
		}
	}
	sort.Strings(got)
	return got
}

// ownScoped: whether hdr's ran: header records the module's own
// functions too (ran-scope: names own, decision 0807) and has at least
// one PATH: fn group. A fuzz row's older ran: of case counts
// (TEST=N, task #1843) is no record.
func ownScoped(hdr map[string]string) bool {
	return strings.Contains(hdr["ran-scope"], "own") && ranRecorded(hdr)
}

// ranRecorded: whether hdr has a ran: header of PATH: fn groups.
func ranRecorded(hdr map[string]string) bool {
	v, ok := hdr["ran"]
	return ok && len(parseRanHdr(v)) > 0
}

// ownRanChanged (decision 0807): the module's own code that changed since
// commit and that the runs recorded in ran executed, as "FILE fn"; a
// file changed in a way no function holds (a struct, a type, a use)
// counts as "FILE (whole file)" when the runs executed any of its
// functions, and a changed test block as "FILE (test block)". A
// function the runs never executed (new, or not reached) is not stale.
func ownRanChanged(commit string, ran map[string]map[string]bool, own []string) []string {
	if len(own) == 0 {
		return nil
	}
	out, err := git(append([]string{"diff", "--name-only", commit, "HEAD", "--"}, own...)...)
	if err != nil {
		return []string{"(git diff failed)"}
	}
	var got []string
	for _, f := range strings.Fields(string(out)) {
		fns, whole, opaque := changedFns(commit, f, own)
		if opaque[f] {
			got = append(got, f+" (test block)")
		}
		if whole[f] && len(ran[f]) > 0 {
			got = append(got, f+" (whole file)")
			continue
		}
		for p, set := range fns {
			for fn := range set {
				if ran[p][fn] {
					got = append(got, p+" "+fn)
				}
			}
		}
	}
	sort.Strings(got)
	return got
}

func ranStale(commit string, ran map[string]map[string]bool, rt []string) bool {
	out, err := git(append([]string{"diff", "--name-only", commit, "HEAD", "--"}, rt...)...)
	if err != nil {
		return true
	}
	for _, f := range strings.Fields(string(out)) {
		fns, whole, opaque := changedFns(commit, f, rt)
		if (whole[f] || opaque[f]) && len(ran[f]) > 0 {
			return true
		}
		for p, set := range fns {
			for fn := range set {
				if ran[p][fn] {
					return true
				}
			}
		}
	}
	return false
}

// rtPaths: every runtime file (`// owner: rt` under std/native), as
// repository paths.
func rtPaths() []string {
	var out []string
	filepath.WalkDir(filepath.Join(repo, "std", "native"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".xo") && !strings.HasSuffix(p, "_test.xo") && headerOwner(p) == "rt" {
			rel, _ := filepath.Rel(repo, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

package main

// Executed reach (decisions 0790 and 0807): a row's ran: header (the
// functions its runs executed, `PATH: fn, fn; PATH: fn`) scopes the code
// decision 0820 counts (stale0820.go) to those functions.

import (
	"io/fs"
	"path/filepath"
	"regexp"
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
			if e, _ := enclosingDecl(src, i); e != "" && !seen[e] {
				seen[e] = true
				out = append(out, e)
			}
		}
	}
	return out
}

// importLine: a `use PATH [as NAME]` line.
var importLine = regexp.MustCompile(`^use\s+\S+(\s+as\s+\w+)?\s*(//.*)?$`)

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

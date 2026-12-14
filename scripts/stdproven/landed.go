package main

// `stdproven landed [-n] [FILE...]` (task #1620): rewrites each evidence
// file's `commit:` line from a branch commit to the main commit its code
// landed in. Evidence names the HEAD it ran at, and the push that carries
// it squashes and rebases the branch, so on 2026-12-06 275 of 683 evidence
// files named a commit main never held (grpc's interop: b988a6822). On a
// clone without that object stdcov's diff failed and counted the row stale.
//
// The landing commit of a branch commit C: the merge base of C and main,
// or the first main commit after it, whose files equal C's on the whole
// module closure and its evidence programs. A commit with no landing (its
// code never reached main as it was, or the object is not in this clone)
// is listed and left as it is.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// landingCommit: the main commit (short) whose files equal branch commit
// c's for every path of files, "" for none; main is the ref main is read
// from. files are the module's whole closure and evidence programs
// (moduleFiles): equal on all of them, the main commit measures what c
// measured, so stdcov's diff from it to HEAD is the diff from c. Only the
// branch's changed files would not do: a runtime file main changed before
// the branch landed would then go unseen.
func landingCommit(c, main string, files []string) (string, error) {
	if _, err := gitOut("cat-file", "-e", c+"^{commit}"); err != nil {
		return "", fmt.Errorf("commit %s is not in this clone", c)
	}
	if _, err := gitOut("merge-base", "--is-ancestor", c, main); err == nil {
		return c, nil
	}
	mb, err := gitOut("merge-base", c, main)
	if err != nil {
		return "", err
	}
	same := func(m string) bool {
		_, err := gitOut(append([]string{"diff", "--quiet", c, m, "--"}, files...)...)
		return err == nil
	}
	if same(mb) {
		return gitOut("rev-parse", "--short=9", mb)
	}
	cands, err := gitOut(append([]string{"rev-list", "--reverse", "--first-parent", mb + ".." + main, "--"}, files...)...)
	if err != nil {
		return "", err
	}
	for _, m := range strings.Fields(cands) {
		if same(m) {
			return gitOut("rev-parse", "--short=9", m)
		}
	}
	return "", nil
}

// moduleFiles: module's closure (sourceHash) and its evidence programs
// (std/evidence/MODULE less its .md files).
func moduleFiles(module string) ([]string, error) {
	_, files, err := sourceHash(module)
	if err != nil {
		return nil, err
	}
	return append(files, evidenceFiles(module)...), nil
}

// evidenceFiles: the tracked files of std/evidence/MODULE less its .md
// files (its programs: run.sh, main.xo, a twin's go.mod and main.go).
// The exclude names the module's directory: with git 2.54.0 an exclude
// that is not below the include (`:(exclude)*.md`, even
// `:(exclude)std/nothing`) made `git ls-files -- DIR` list nothing, so
// every evidence program was left out of the landing comparison (task
// #2204; std/evidence/log: 0 of its 5). In a pathspec `*` also matches
// `/`, so DIR/*.md takes the .md files of every subdirectory too.
func evidenceFiles(module string) []string {
	dir := filepath.ToSlash(filepath.Join("std", "evidence", module))
	ev, _ := gitOut("ls-files", "--", dir, ":(exclude)"+dir+"/*.md")
	return strings.Fields(ev)
}

var commitLine = regexp.MustCompile(`(?m)^commit: (\S+)$`)

// landedCmd rewrites the commit: lines (every std/evidence/*/*.md with no
// FILE); -n only prints what it would change.
func landedCmd(args []string) error {
	dry := len(args) > 0 && args[0] == "-n"
	if dry {
		args = args[1:]
	}
	main := os.Getenv("STDPROVEN_MAIN")
	if main == "" {
		main = "origin/main"
	}
	if len(args) == 0 {
		var err error
		if args, err = filepath.Glob(filepath.Join("std", "evidence", "*", "*.md")); err != nil {
			return err
		}
	}
	changed, kept := 0, 0
	mfiles := map[string][]string{}
	for _, f := range args {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		m := commitLine.FindSubmatch(b)
		if m == nil {
			continue
		}
		c := string(m[1])
		mod := filepath.Base(filepath.Dir(f))
		files, ok := mfiles[mod]
		if !ok {
			if files, err = moduleFiles(mod); err != nil {
				return err
			}
			mfiles[mod] = files
		}
		l, err := landingCommit(c, main, files)
		switch {
		case err != nil:
			kept++
			fmt.Printf("%s: %s: %v\n", f, c, err)
			continue
		case l == "":
			kept++
			fmt.Printf("%s: %s: its code is not on %s\n", f, c, main)
			continue
		case l == c:
			continue
		}
		changed++
		fmt.Printf("%s: %s -> %s\n", f, c, l)
		if !dry {
			text := strings.Replace(string(b), "\ncommit: "+c+"\n", "\ncommit: "+l+"\n", 1)
			if err := os.WriteFile(f, []byte(text), 0o644); err != nil {
				return err
			}
		}
	}
	fmt.Printf("landed: %d rewritten, %d left (listed above)\n", changed, kept)
	return nil
}

// evidenceCommit: the commit a new evidence file names for module: the
// main commit HEAD's code for the module equals (its merge base with
// origin/main when the branch changed none of it, task #1620), else HEAD,
// which `stdproven landed` rewrites after the push.
func evidenceCommit(module string) (string, error) {
	if files, err := moduleFiles(module); err == nil {
		if l, err := landingCommit("HEAD", "origin/main", files); err == nil && l != "" && l != "HEAD" {
			return l, nil
		}
	}
	return gitOut("rev-parse", "--short=9", "HEAD")
}

// Command pathrest is std/path's reference program for the path/filepath
// tests the existing path corpus does not cover (task #1757): each `ID
// KIND HEX(arg)` line in, Go's path/filepath answer out as `ID ANSWER`,
// the answer the hex of its text. KIND is
//
//   - abs REL: filepath.Abs of a fixture path, with the fixture root as $;
//   - absempty: whether Abs("") is the working directory;
//   - localize S: filepath.Localize, "err" when it fails;
//   - splitlist S: filepath.SplitList, one entry per line;
//   - match PATTERN NAME: filepath.Match, "y", "n" or "err";
//   - globerr PATTERN: filepath.Glob's error alone ("err" or "ok");
//   - glob REL: filepath.Glob in a fixture (a/match.go, b/match.go), the
//     matches relative to the fixture root, one per line;
//   - globsymlink which: the globSymlinkTests case: whether Glob finds the
//     link;
//   - walktree: filepath.WalkDir over the path tests' tree, visited names;
//   - walkskipdir, walkskipall: the SkipDir/SkipAll-on-a-file tests' flags;
//   - walksymlink: the walk symlink test's visited names.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		in := ""
		if len(f) > 2 {
			b, err := hex.DecodeString(f[2])
			if err != nil {
				fail(sc.Text())
			}
			in = string(b)
		}
		a, ok := want(f[1], in)
		if !ok {
			fail(sc.Text())
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "pathrest:", err)
		os.Exit(2)
	}
}

func fail(line string) {
	fmt.Fprintf(os.Stderr, "pathrest: bad line %q\n", line)
	os.Exit(2)
}

func want(kind, in string) (string, bool) {
	switch kind {
	case "abs":
		root, err := os.MkdirTemp("", "pathrest-abs-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		for _, d := range []string{"a", "a/b", "a/b/c"} {
			if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
				return "", false
			}
		}
		// the test chdirs into the fixture's a directory
		p := filepath.Join(root, "a", filepath.FromSlash(in))
		ap, err := filepath.Abs(p)
		if err != nil {
			return "err", true
		}
		rel, err := filepath.Rel(root, ap)
		if err != nil {
			return "err", true
		}
		if rel == "." {
			return "$", true
		}
		return "$/" + filepath.ToSlash(rel), true
	case "absempty":
		cwd, err := os.Getwd()
		if err != nil {
			return "", false
		}
		ap, err := filepath.Abs("")
		if err != nil {
			return "err", true
		}
		if ap == cwd {
			return "cwd", true
		}
		return "not", true
	case "localize":
		got, err := filepath.Localize(in)
		if err != nil {
			return "err", true
		}
		return got, true
	case "splitlist":
		return strings.Join(filepath.SplitList(in), "\n"), true
	case "match":
		f := strings.SplitN(in, "\n", 2)
		if len(f) != 2 {
			return "", false
		}
		ok, err := filepath.Match(f[0], f[1])
		if err != nil {
			return "err", true
		}
		if ok {
			return "y", true
		}
		return "n", true
	case "globerr":
		_, err := filepath.Glob(in)
		if err != nil {
			return "err", true
		}
		return "ok", true
	case "glob":
		root, err := os.MkdirTemp("", "pathrest-glob-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		for _, d := range []string{"a", "b"} {
			if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
				return "", false
			}
			if err := os.WriteFile(filepath.Join(root, d, "match.go"), nil, 0o644); err != nil {
				return "", false
			}
		}
		ms, err := filepath.Glob(filepath.Join(root, "a", filepath.FromSlash(in)))
		if err != nil {
			return "err", true
		}
		var out []string
		for _, m := range ms {
			out = append(out, strings.TrimPrefix(filepath.ToSlash(m), filepath.ToSlash(root)+"/"))
		}
		return strings.Join(out, "\n"), true
	case "globsymlink":
		n, err := parseIdx(in)
		if err != nil {
			return "", false
		}
		root, err := os.MkdirTemp("", "pathrest-link-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		path := filepath.Join(root, fmt.Sprintf("test%d", n))
		dest := filepath.Join(root, fmt.Sprintf("link%d", n))
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			return "", false
		}
		if err := os.Symlink(path, dest); err != nil {
			return "", false
		}
		if n == 2 {
			// the broken link
			os.Remove(path)
		}
		ms, err := filepath.Glob(dest)
		if err != nil {
			return "err", true
		}
		for _, m := range ms {
			if m == dest {
				return "found", true
			}
		}
		return "missing", true
	case "walktree":
		root, err := os.MkdirTemp("", "pathrest-tree-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		tree := filepath.Join(root, "testdata")
		for _, d := range []string{"b", "d/y", "d/z"} {
			if err := os.MkdirAll(filepath.Join(tree, d), 0o755); err != nil {
				return "", false
			}
		}
		for _, p := range []string{"a", "c", "d/x", "d/z/u", "d/z/v"} {
			if err := os.WriteFile(filepath.Join(tree, p), nil, 0o644); err != nil {
				return "", false
			}
		}
		return walkNames(tree), true
	case "walkskipdir":
		root, err := os.MkdirTemp("", "pathrest-skip-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
			return "", false
		}
		for _, p := range []string{"dir/foo1", "dir/foo2"} {
			os.WriteFile(filepath.Join(root, p), nil, 0o644)
		}
		sawFoo2 := false
		walkOne(filepath.Join(root, "dir"), func(path string) error {
			if strings.HasSuffix(path, "foo2") {
				sawFoo2 = true
			}
			if strings.HasSuffix(path, "foo1") {
				return filepath.SkipDir
			}
			return nil
		})
		if sawFoo2 {
			return "saw", true
		}
		return "ok", true
	case "walkskipall":
		root, err := os.MkdirTemp("", "pathrest-all-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		for _, d := range []string{"dir/subdir", "dir2"} {
			os.MkdirAll(filepath.Join(root, d), 0o755)
		}
		for _, p := range []string{"dir/foo1", "dir/foo2", "dir/subdir/foo3", "dir/foo4", "dir2/bar", "last"} {
			os.WriteFile(filepath.Join(root, p), nil, 0o644)
		}
		for _, start := range []string{root, filepath.Join(root, "dir")} {
			remaining := true
			walkOne(start, func(path string) error {
				if strings.HasSuffix(path, "foo2") {
					return filepath.SkipAll
				}
				if strings.HasSuffix(path, "foo3") || strings.HasSuffix(path, "foo4") ||
					strings.HasSuffix(path, "bar") || strings.HasSuffix(path, "last") {
					remaining = false
				}
				return nil
			})
			if remaining {
				return "ok", true
			}
		}
		return "", true
	case "walksymlink":
		root, err := os.MkdirTemp("", "pathrest-sym-")
		if err != nil {
			return "", false
		}
		defer os.RemoveAll(root)
		if err := os.Symlink(root, filepath.Join(root, "link")); err != nil {
			return "", false
		}
		return walkNames(root), true
	}
	return "", false
}

// walkNames is WalkDir's visited names under root, relative to it, the
// root itself omitted (std walk_dir's order), one per line.
func walkNames(root string) string {
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	return strings.Join(out, "\n")
}

// walkOne is filepath.Walk over start with the callback.
func walkOne(start string, fn func(string) error) {
	filepath.Walk(start, func(p string, info fs.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		return fn(p)
	})
}

func parseIdx(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

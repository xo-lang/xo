// Command embed is the reference program of std/embed's Dir and its Fs
// (decision 0764 item 7, task #1539, the port of the embed corpus fuzz,
// scripts/stdcorpus/embedoracle): each `ID KIND HEX` line in, Go's io/fs
// answer out as `ID ANSWER`, the answer the hex of its text. The input is
// two fields, each hex, joined by a comma (the line's HEX is of that
// text): the tree's file paths joined by
// newlines (an fstest.MapFS of them: in memory and case sensitive as
// embed.FS) and the path or pattern asked. KIND:
//   - read: "1" when fs.ReadFile finds a file, else "0";
//   - sub: "file" when the path is a file (Dir.sub is of directories),
//     "no" when fs.Sub refuses it, else "ok" and the files under it;
//   - glob: "bad" when fs.Glob refuses the pattern, else "ok" and its
//     matches, sorted;
//   - dir: "bad" when fs.ReadDir fails, else "ok" and its entries as NAME
//     or NAME/.
//
// Lists are one item a line after the first.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing/fstest"
)

func answer(kind string, files []string, p string) (string, bool) {
	m := fstest.MapFS{}
	for _, f := range files {
		m[f] = &fstest.MapFile{}
	}
	var fsys fs.FS = m
	lines := func(head string, l []string) string {
		return strings.Join(append([]string{head}, l...), "\n")
	}
	switch kind {
	case "read":
		if _, err := fs.ReadFile(fsys, p); err == nil {
			return "1", true
		}
		return "0", true
	case "sub":
		sub, err := fs.Sub(fsys, p)
		if st, serr := fs.Stat(fsys, p); err == nil && serr == nil && !st.IsDir() {
			return "file", true
		}
		if err != nil {
			return "no", true
		}
		var got []string
		fs.WalkDir(sub, ".", func(q string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				got = append(got, q)
			}
			return nil
		})
		sort.Strings(got)
		return lines("ok", got), true
	case "glob":
		g, err := fs.Glob(fsys, p)
		if err != nil {
			return "bad", true
		}
		sort.Strings(g)
		return lines("ok", g), true
	case "dir":
		es, err := fs.ReadDir(fsys, p)
		if err != nil {
			return "bad", true
		}
		var names []string
		for _, e := range es {
			if e.IsDir() {
				names = append(names, e.Name()+"/")
			} else {
				names = append(names, e.Name())
			}
		}
		return lines("ok", names), true
	}
	return "", false
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		ok := len(f) == 3
		var a string
		if ok {
			outer, err := hex.DecodeString(f[2])
			ok = err == nil
			parts := strings.Split(string(outer), ",")
			var v []string
			for _, x := range parts {
				b, err := hex.DecodeString(x)
				ok = ok && err == nil
				v = append(v, string(b))
			}
			ok = ok && len(v) == 2
			if ok {
				var files []string
				if v[0] != "" {
					files = strings.Split(v[0], "\n")
				}
				a, ok = answer(f[1], files, v[1])
			}
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "embed: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

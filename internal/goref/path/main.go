// Command path is std/path's reference program (decision 0764 item 7,
// task xws-1380): each `ID KIND HEX` line in, Go 1.26.11's path answer out
// as `ID ANSWER`, the answer the hex of its text (or a flag: "y", "n",
// "err").
//
// One kind, op: the input is lines, the operation then its arguments (a
// path is its own line, so it may be empty; join takes any number).
//
//   - clean P, base P, dir P, ext P, isabs P ("y" or "n");
//   - join E1..En;
//   - split P: the dir's and the file's hex, joined by ",";
//   - match PATTERN NAME: "y", "n", or "err" for a bad pattern;
//   - rel BASE TARGET and islocal P: path/filepath's, which task #2177 found
//     asked of std/path's own model (m_rel, m_local) with no Go answer.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func answer(kind, in string) (string, bool) {
	if kind != "op" {
		return "", false
	}
	f := strings.Split(in, "\n")
	if len(f) < 1 {
		return "", false
	}
	op, args := f[0], f[1:]
	switch op {
	case "clean", "base", "dir", "ext", "isabs", "split":
		if len(args) != 1 {
			return "", false
		}
		switch op {
		case "clean":
			return hex.EncodeToString([]byte(path.Clean(args[0]))), true
		case "base":
			return hex.EncodeToString([]byte(path.Base(args[0]))), true
		case "dir":
			return hex.EncodeToString([]byte(path.Dir(args[0]))), true
		case "ext":
			return hex.EncodeToString([]byte(path.Ext(args[0]))), true
		case "isabs":
			if path.IsAbs(args[0]) {
				return "y", true
			}
			return "n", true
		}
		d, b := path.Split(args[0])
		return hex.EncodeToString([]byte(d)) + "," + hex.EncodeToString([]byte(b)), true
	case "join":
		return hex.EncodeToString([]byte(path.Join(args...))), true
	case "match":
		if len(args) != 2 {
			return "", false
		}
		ok, err := path.Match(args[0], args[1])
		if err != nil {
			return "err", true
		}
		if ok {
			return "y", true
		}
		return "n", true
	case "rel":
		// filepath.Rel, as std/path's m_rel models it: "err" when Go gives
		// one (a relative base against an absolute target, or a Windows
		// volume rule this Unix-only port does not have).
		if len(args) != 2 {
			return "", false
		}
		r, err := filepath.Rel(args[0], args[1])
		if err != nil {
			return "err", true
		}
		return hex.EncodeToString([]byte(r)), true
	case "islocal":
		if len(args) != 1 {
			return "", false
		}
		if filepath.IsLocal(args[0]) {
			return "y", true
		}
		return "n", true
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
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "path: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

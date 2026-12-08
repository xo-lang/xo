// Command testing is std/testing's reference program (decision 0764 item
// 7, task #1744): each `ID KIND HEX` line in, Go's answer out as
// `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - mapfsname PATH: fstest.MapFS with one file at PATH, Stat(PATH),
//     the FileInfo's Name (Go's TestMapFSFileInfoName).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing/fstest"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 64<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for in.Scan() {
		f := strings.Fields(in.Text())
		if len(f) != 3 {
			fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte("bad line")))
			continue
		}
		b, err := hex.DecodeString(f[2])
		if err != nil {
			fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte("bad hex")))
			continue
		}
		fmt.Fprintf(out, "%s %s\n", f[0], hex.EncodeToString([]byte(want(f[1], string(b)))))
	}
}

func want(kind, arg string) string {
	switch kind {
	case "mapfsname":
		m := fstest.MapFS{arg: &fstest.MapFile{}}
		info, err := m.Stat(arg)
		if err != nil {
			return "err: " + err.Error()
		}
		return info.Name()
	}
	return "bad kind " + kind
}

// Command hibits is the reference program of testdata/propref's
// property test (decision 0764 item 7): each `ID KIND HEX` line in, the
// count of the input's bytes at 0x80 or above out as `ID COUNT`.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 1<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		in := ""
		if len(f) > 2 {
			in = f[2]
		}
		b, err := hex.DecodeString(in)
		if err != nil || f[1] != "hibits" {
			fmt.Fprintf(os.Stderr, "bad line %q\n", sc.Text())
			os.Exit(2)
		}
		n := 0
		for _, c := range b {
			if c >= 0x80 {
				n++
			}
		}
		fmt.Fprintf(w, "%s %d\n", f[0], n)
	}
}

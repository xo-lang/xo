// Command quant is std/quant's reference program under task #1833: each
// `ID KIND HEX` line in, the answer of ml_dtypes 0.5.4's float8 dtypes out
// as `ID ANSWER`, the answer the hex of its text.
//
// One-byte kinds. e4: the OCP FP8 E4M3FN byte; e5: the E5M2 byte. The
// answer is the decimal uint32 of the float32 bits ml_dtypes widens the
// pattern to (table.go, generated from ml_dtypes 0.5.4, the float8 dtype
// library JAX and TensorFlow use). The property draws finite patterns
// only, so a NaN's payload bits are not compared.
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
		in, err := hex.DecodeString(h)
		if err != nil || len(in) != 1 {
			fmt.Fprintf(os.Stderr, "quant: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		var a string
		switch f[1] {
		case "e4":
			a = fmt.Sprintf("%d", e4m3[in[0]])
		case "e5":
			a = fmt.Sprintf("%d", e5m2[in[0]])
		default:
			fmt.Fprintf(os.Stderr, "quant: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "quant: %v\n", err)
		os.Exit(2)
	}
}

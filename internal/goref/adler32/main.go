// Command adler32 is std/adler32's reference program (decision 0764 item
// 7): each `ID KIND HEX` line in, Go's hash/adler32 answer out as
// `ID ANSWER`. Kinds:
//
//   - checksum: Checksum of the input;
//   - update: the input is a 4 byte big-endian digest state and the data;
//     Write of the data on a digest restored to that state (unchecked, as
//     UnmarshalBinary takes it), then Sum32.
package main

import (
	"bufio"
	"encoding"
	"encoding/hex"
	"fmt"
	"hash/adler32"
	"os"
	"strings"
)

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "checksum":
		return fmt.Sprint(adler32.Checksum(in)), true
	case "update":
		if len(in) < 4 {
			return "", false
		}
		h := adler32.New()
		st := append([]byte("adl\x01"), in[:4]...)
		if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(st); err != nil {
			return "", false
		}
		h.Write(in[4:])
		return fmt.Sprint(h.Sum32()), true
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
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "adler32: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

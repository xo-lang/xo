// Command crc32 is std/crc32's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's hash/crc32 answer out as `ID ANSWER`,
// a decimal checksum. KIND is
//
//   - ieee, cast: ChecksumIEEE, or Checksum with MakeTable(Castagnoli), of
//     the input;
//   - sieee, scast: the input is `START:DATA` (START a decimal Int), and
//     the answer is Update from START's low 32 bits over DATA.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"os"
	"strconv"
	"strings"
)

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

func answer(kind string, in []byte) (uint32, bool) {
	switch kind {
	case "ieee":
		return crc32.ChecksumIEEE(in), true
	case "cast":
		return crc32.Checksum(in, castagnoli), true
	case "sieee", "scast":
		i := bytes.IndexByte(in, ':')
		if i < 0 {
			return 0, false
		}
		start, err := strconv.ParseInt(string(in[:i]), 10, 64)
		if err != nil {
			return 0, false
		}
		t := crc32.IEEETable
		if kind == "scast" {
			t = castagnoli
		}
		return crc32.Update(uint32(start), t, in[i+1:]), true
	}
	return 0, false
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
			fmt.Fprintf(os.Stderr, "crc32: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %d\n", f[0], a)
	}
}

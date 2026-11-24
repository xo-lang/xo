// Command crc64 is std/crc64's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's hash/crc64 answer out as `ID ANSWER`,
// a decimal checksum (as an int64, Xo's Int). KIND is
//
//   - iso, ecma, nvme: Checksum of the input with MakeTable(ISO),
//     MakeTable(ECMA) or the NVMe reversed polynomial 0x9a6c9329ac4bc9b5;
//   - siso, secma, snvme: the input is `START:DATA` (START a decimal
//     Int), and the answer is Update from START's 64 bits over DATA.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"hash/crc64"
	"os"
	"strconv"
	"strings"
)

var tables = map[string]*crc64.Table{"iso": crc64.MakeTable(crc64.ISO), "ecma": crc64.MakeTable(crc64.ECMA), "nvme": crc64.MakeTable(0x9a6c9329ac4bc9b5)}

func answer(kind string, in []byte) (uint64, bool) {
	if t, ok := tables[kind]; ok {
		return crc64.Checksum(in, t), true
	}
	t, ok := tables[strings.TrimPrefix(kind, "s")]
	if !ok || !strings.HasPrefix(kind, "s") {
		return 0, false
	}
	i := bytes.IndexByte(in, ':')
	if i < 0 {
		return 0, false
	}
	start, err := strconv.ParseInt(string(in[:i]), 10, 64)
	if err != nil {
		return 0, false
	}
	return crc64.Update(uint64(start), t, in[i+1:]), true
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
			fmt.Fprintf(os.Stderr, "crc64: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %d\n", f[0], int64(a))
	}
}

// Command region is std/region's reference program under task #1833: each
// `ID KIND HEX` line in, the answer of Go's encoding/binary over the same
// bytes out as `ID ANSWER`, the answer the hex of its text.
//
// One kind. vals: the input is a 4-byte little-endian offset, a 4-byte
// little-endian n, then the file's bytes. The answer is
// "u16 U u32 U u64 U i32 I f32 B f64 B bytes X len L", where U is the
// unsigned value read as signed 64-bit (as std's Int holds it), I the
// int32, B the IEEE bit pattern as a signed 64-bit, X the hex of n bytes
// at offset, and L the file's length; "err" when offset+8 passes the file.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"
)

func vals(in []byte) (string, bool) {
	if len(in) < 8 {
		return "err", true
	}
	off := int(binary.LittleEndian.Uint32(in[0:4]))
	n := int(binary.LittleEndian.Uint32(in[4:8]))
	data := in[8:]
	if off+8 > len(data) || n < 0 || off+n > len(data) {
		return "err", true
	}
	u16 := binary.LittleEndian.Uint16(data[off:])
	u32 := binary.LittleEndian.Uint32(data[off:])
	u64 := binary.LittleEndian.Uint64(data[off:])
	i32 := int32(u32)
	f32 := math.Float32bits(math.Float32frombits(u32))
	f64 := binary.LittleEndian.Uint64(data[off:])
	return fmt.Sprintf("u16 %d u32 %d u64 %d i32 %d f32 %d f64 %d bytes %x len %d",
		u16, int64(u32), int64(u64), i32, int64(int32(f32)), int64(f64), data[off:off+n], len(data)), true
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
		in, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "region: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		var a string
		switch f[1] {
		case "vals":
			a, _ = vals(in)
		default:
			fmt.Fprintf(os.Stderr, "region: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "region: %v\n", err)
		os.Exit(2)
	}
}

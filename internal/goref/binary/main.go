// Command binary is std/binary's reference program (decision 0764 item
// 7): each `ID KIND HEX` line in, Go's encoding/binary answer out as `ID
// ANSWER`, the answer the hex of its text. KIND is
//
//   - put: the input is a decimal Int n; the answer is BigEndian.PutUint16,
//     PutUint32 and PutUint64 of n's bits, LittleEndian's, AppendUvarint
//     and AppendVarint, in hex, space separated;
//   - get: the input is `AT:DATA` (AT decimal); the answer is Uint16,
//     Uint32, Uint64 and the int16 and int32 of Uint16 and Uint32 at AT in
//     BigEndian then LittleEndian ("-" past the end), then Uvarint and
//     Varint of DATA[AT:] as VALUE/N, or none where N is 0 or less.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func put(n int64) string {
	u := uint64(n)
	var b2 [2]byte
	var b4 [4]byte
	var b8 [8]byte
	var parts []string
	for _, o := range []binary.ByteOrder{binary.BigEndian, binary.LittleEndian} {
		o.PutUint16(b2[:], uint16(u))
		parts = append(parts, hex.EncodeToString(b2[:]))
		o.PutUint32(b4[:], uint32(u))
		parts = append(parts, hex.EncodeToString(b4[:]))
		o.PutUint64(b8[:], u)
		parts = append(parts, hex.EncodeToString(b8[:]))
	}
	parts = append(parts, hex.EncodeToString(binary.AppendUvarint(nil, u)))
	parts = append(parts, hex.EncodeToString(binary.AppendVarint(nil, n)))
	return strings.Join(parts, " ")
}

func varText(v int64, n int) string {
	if n <= 0 {
		return "none"
	}
	return fmt.Sprintf("%d/%d", v, n)
}

func get(b []byte, at int) string {
	var w []string
	rd := func(sz int, f func([]byte) int64) {
		if at+sz <= len(b) {
			w = append(w, fmt.Sprint(f(b[at:])))
		} else {
			w = append(w, "-")
		}
	}
	for _, o := range []binary.ByteOrder{binary.BigEndian, binary.LittleEndian} {
		rd(2, func(x []byte) int64 { return int64(o.Uint16(x)) })
		rd(4, func(x []byte) int64 { return int64(o.Uint32(x)) })
		rd(8, func(x []byte) int64 { return int64(o.Uint64(x)) })
		rd(2, func(x []byte) int64 { return int64(int16(o.Uint16(x))) })
		rd(4, func(x []byte) int64 { return int64(int32(o.Uint32(x))) })
	}
	uv, un := binary.Uvarint(b[at:])
	w = append(w, varText(int64(uv), un))
	sv, sn := binary.Varint(b[at:])
	w = append(w, varText(sv, sn))
	return strings.Join(w, " ")
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "put":
		n, err := strconv.ParseInt(string(in), 10, 64)
		if err != nil {
			return "", false
		}
		return put(n), true
	case "get":
		i := bytes.IndexByte(in, ':')
		if i < 0 {
			return "", false
		}
		at, err := strconv.Atoi(string(in[:i]))
		d := in[i+1:]
		if err != nil || at < 0 || at > len(d) {
			return "", false
		}
		return get(d, at), true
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
			fmt.Fprintf(os.Stderr, "binary: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

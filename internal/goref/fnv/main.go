// Command fnv is std/fnv's reference program (decision 0764 item 7): each
// `ID KIND HEX` line in, Go's hash/fnv answer out as `ID ANSWER`, the
// answer the hex of its text. KIND is
//
//   - sums: the answer is New32, New32a, New64 and New64a's sums of the
//     input (decimal; a 64 bit sum as its bits in a signed int64, as
//     std/fnv returns it) and New128 and New128a's (hex), space separated;
//   - from: the input is a start (8 bytes, big endian), a 128 bit state
//     (16 bytes) and the data; the answer is Go's Write of the data on
//     each hash restored (UnmarshalBinary) to the start (its low 32 bits
//     for the 32 bit hashes) or the 128 bit state, laid out as for sums.
package main

import (
	"bufio"
	"encoding"
	"encoding/hex"
	"fmt"
	"hash"
	"hash/fnv"
	"os"
	"strings"
)

func restore(h hash.Hash, state []byte) hash.Hash {
	m, err := h.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		panic(err)
	}
	if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(append(m[:4:4], state...)); err != nil {
		panic(err)
	}
	return h
}

func sums(h32, h32a, h64, h64a, h128, h128a hash.Hash, d []byte) string {
	for _, h := range []hash.Hash{h32, h32a, h64, h64a, h128, h128a} {
		h.Write(d)
	}
	return fmt.Sprintf("%d %d %d %d %s %s",
		h32.(hash.Hash32).Sum32(), h32a.(hash.Hash32).Sum32(),
		int64(h64.(hash.Hash64).Sum64()), int64(h64a.(hash.Hash64).Sum64()),
		hex.EncodeToString(h128.Sum(nil)), hex.EncodeToString(h128a.Sum(nil)))
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "sums":
		return sums(fnv.New32(), fnv.New32a(), fnv.New64(), fnv.New64a(), fnv.New128(), fnv.New128a(), in), true
	case "from":
		if len(in) < 24 {
			return "", false
		}
		s64, s128, d := in[:8], in[8:24], in[24:]
		s32 := s64[4:8]
		return sums(restore(fnv.New32(), s32), restore(fnv.New32a(), s32),
			restore(fnv.New64(), s64), restore(fnv.New64a(), s64),
			restore(fnv.New128(), s128), restore(fnv.New128a(), s128), d), true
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
			fmt.Fprintf(os.Stderr, "fnv: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

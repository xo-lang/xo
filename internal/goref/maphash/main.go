// Command maphash is std/maphash's reference program (decision 0764 item
// 7): each `ID KIND HEX` line in, Go's hash/maphash answer out as
// `ID ANSWER`. Kinds:
//
//   - split: the input is a 2 byte little endian k then data; two Hash
//     values with one Seed, one written the data, one cloned then written
//     data[:k] and data[k:], have equal Sum64;
//   - reset: Reset then Write gives the first Write's Sum64;
//   - string: WriteString and Write of the same bytes give equal Sum64.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/maphash"
	"os"
	"strconv"
	"strings"
)

func seeded() (*maphash.Hash, maphash.Seed) {
	seed := maphash.MakeSeed()
	h := &maphash.Hash{}
	h.SetSeed(seed)
	return h, seed
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "split":
		if len(in) < 2 {
			return "", false
		}
		k := int(binary.LittleEndian.Uint16(in))
		data := in[2:]
		if k > len(data) {
			return "", false
		}
		h1, seed := seeded()
		h2 := &maphash.Hash{}
		h2.SetSeed(seed)
		h1.Write(data)
		h2.Write(data[:k])
		h2.Write(data[k:])
		return strconv.FormatBool(h1.Sum64() == h2.Sum64()), true
	case "reset":
		h, _ := seeded()
		h.Write(in)
		a := h.Sum64()
		h.Reset()
		h.Write(in)
		return strconv.FormatBool(a == h.Sum64()), true
	case "string":
		h1, seed := seeded()
		h1.Write(in)
		h2 := &maphash.Hash{}
		h2.SetSeed(seed)
		h2.WriteString(string(in))
		return strconv.FormatBool(h1.Sum64() == h2.Sum64()), true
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
			fmt.Fprintf(os.Stderr, "maphash: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

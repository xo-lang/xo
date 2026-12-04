// Command float16 is std/float16's reference program (decision 0764
// item 7, task #1423): each `ID KIND HEX` line in, the bits out as
// `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - half: a Float (64 bit bits); its nearest binary16, ties to even,
//     as github.com/x448/float16 v0.8.4's Fromfloat32 gives after
//     Float32, and as std/float16 documents for a NaN (quiet, its top
//     payload bits kept);
//   - bf16: a Float; its nearest bfloat16, ties to even, the rule
//     std/float16 documents (round to 7 bits, a carry steps the
//     exponent, a NaN keeps its top payload bits);
//   - widen_half: a binary16; its binary32 (x448's Float32, a
//     signalling NaN widened quiet);
//   - widen_bf16: a bfloat16; its binary32 (the high half).
//
// x448 narrows a binary32, std/float16 a Float: the two round the same
// value the same way when the Float is exactly a binary32, and the
// program checks that agreement here; a Float that is not a binary32
// costs bits in a binary32 (double rounding), so narrow64 below rounds
// it once, as the module documents.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/x448/float16"
)

func isNaN64(b uint64) bool {
	return (b>>52)&0x7ff == 0x7ff && b&((1<<52)-1) != 0
}

// narrow64 is x rounded once to a 16 bit format with mbits fraction
// bits and the exponent bias given: nearest, ties to even; a magnitude
// past the largest finite value becomes an infinity; a NaN stays quiet
// with its top payload bits.
func narrow64(x uint64, mbits, bias int) uint16 {
	sign := uint16((x >> 63) << 15)
	exp := int((x >> 52) & 0x7ff)
	man := x & ((1 << 52) - 1)
	top := uint16(2*bias+1) << mbits
	if exp == 0x7ff {
		if man == 0 {
			return sign | top
		}
		return sign | top | (1 << (mbits - 1)) | uint16(man>>(52-mbits))
	}
	if exp == 0 {
		// zero or a Float subnormal, below half the smallest value
		return sign
	}
	e := exp - 1023
	if e > bias {
		return sign | top
	}
	if e >= 1-bias {
		// a normal in the narrow format
		shift := 52 - mbits
		out := uint64(e+bias)<<mbits | man>>shift
		rem := man & (1<<shift - 1)
		half := uint64(1) << (shift - 1)
		if rem > half || (rem == half && out&1 == 1) {
			out++
		}
		return sign | uint16(out)
	}
	// subnormal in the narrow format: the leading 1 becomes explicit
	shift := 52 - mbits + (1 - bias - e)
	if shift > 63 {
		return sign
	}
	sig := man | 1<<52
	out := sig >> shift
	rem := sig & (1<<shift - 1)
	half := uint64(1) << (shift - 1)
	if rem > half || (rem == half && out&1 == 1) {
		out++
	}
	return sign | uint16(out)
}

func answer(kind, in string) (string, bool) {
	bits, err := strconv.ParseUint(strings.TrimSpace(in), 16, 64)
	if err != nil {
		return "", false
	}
	switch kind {
	case "half":
		h := narrow64(bits, 10, 15)
		x := math.Float64frombits(bits)
		if !isNaN64(bits) && float64(float32(x)) == x {
			if want := uint16(float16.Fromfloat32(float32(x))); want != h {
				fmt.Fprintf(os.Stderr, "float16: x448 and narrow64 differ on %016x: %04x and %04x\n", bits, want, h)
				os.Exit(2)
			}
		}
		return hex.EncodeToString([]byte(fmt.Sprintf("%04x", h))), true
	case "bf16":
		return hex.EncodeToString([]byte(fmt.Sprintf("%04x", narrow64(bits, 7, 127)))), true
	case "widen_half":
		v := float16.Frombits(uint16(bits)).Float32()
		return hex.EncodeToString([]byte(fmt.Sprintf("%08x", math.Float32bits(v)))), true
	case "widen_bf16":
		return hex.EncodeToString([]byte(fmt.Sprintf("%08x", uint32(uint16(bits))<<16))), true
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
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "float16: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

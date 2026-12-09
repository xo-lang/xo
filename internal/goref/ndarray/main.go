// Command ndarray is std/ndarray's reference program under task #1833:
// each `ID KIND HEX` line in, gonum's answer over the same float32
// operands out as `ID ANSWER`, the answer the hex of its text.
//
// One kind. elem: the input is a 1-byte op (0 add, 1 sub, 2 mul), a
// 4-byte little-endian n, then n float32 LE for a and n for b. The answer
// is the hex of n float32 LE: a+b and a-b through gonum
// blas32.Axpy (the established library's float32 axpy), a*b as the IEEE
// product per element (BLAS has no Hadamard product; a float multiply has
// one answer). The property draws finite operands only, so no NaN payload
// choice is compared.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"

	"gonum.org/v1/gonum/blas/blas32"
)

func floats(b []byte) ([]float32, bool) {
	if len(b)%4 != 0 {
		return nil, false
	}
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out, true
}

func elem(in []byte) (string, bool) {
	if len(in) < 5 {
		return "err", false
	}
	op := in[0]
	n := int(binary.LittleEndian.Uint32(in[1:5]))
	if n < 0 || len(in) != 5+8*n {
		return "err", false
	}
	a, _ := floats(in[5 : 5+4*n])
	b, _ := floats(in[5+4*n:])
	var out []float32
	switch op {
	case 0:
		out = append([]float32(nil), b...)
		blas32.Axpy(1, blas32.Vector{N: n, Inc: 1, Data: a}, blas32.Vector{N: n, Inc: 1, Data: out})
	case 1:
		out = append([]float32(nil), a...)
		blas32.Axpy(-1, blas32.Vector{N: n, Inc: 1, Data: b}, blas32.Vector{N: n, Inc: 1, Data: out})
	case 2:
		out = make([]float32, n)
		for i := range out {
			out[i] = a[i] * b[i]
		}
	default:
		return "err", false
	}
	var h strings.Builder
	for _, v := range out {
		var b4 [4]byte
		binary.LittleEndian.PutUint32(b4[:], math.Float32bits(v))
		h.Write(b4[:])
	}
	return hex.EncodeToString([]byte(h.String())), true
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
			fmt.Fprintf(os.Stderr, "ndarray: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		var a string
		switch f[1] {
		case "elem":
			a, _ = elem(in)
		default:
			fmt.Fprintf(os.Stderr, "ndarray: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "ndarray: %v\n", err)
		os.Exit(2)
	}
}

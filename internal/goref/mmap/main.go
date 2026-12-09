// Command mmap is std/mmap's reference program under task #1841: each
// `ID KIND HEX` line in, Go's answer out as `ID ANSWER`, the answer the hex
// of its text.
//
// One kind. slice: the input is an 8-byte little-endian offset, an 8-byte
// length, then the file's bytes; Go writes them to a file, maps it with
// syscall.Mmap, and answers "ok HEX" of the range or std's bounds error
// text, as std/mmap's slice and bytes do.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strings"
	"syscall"
)

func sliceAnswer(in []byte) string {
	if len(in) < 16 {
		return "err short input"
	}
	off := int64(binary.LittleEndian.Uint64(in[0:8]))
	length := int64(binary.LittleEndian.Uint64(in[8:16]))
	body := in[16:]
	size := int64(len(body))
	if off < 0 || length < 0 || off > size || length > size-off {
		// std/mmap refuses to overflow the message's end (task #1851),
		// where Go's %d wraps; the divergence is std's text here too
		end := fmt.Sprintf("%d", off+length)
		if (length > 0 && off > math.MaxInt64-length) || (length < 0 && off < math.MinInt64-length) {
			end = "past Int's range"
		}
		return fmt.Sprintf("err mmap: range [%d, %s) out of bounds for size %d", off, end, size)
	}
	if size == 0 {
		return "ok "
	}
	f, err := os.CreateTemp("", "goref-mmap-*")
	if err != nil {
		return "err " + err.Error()
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.Write(body); err != nil {
		f.Close()
		return "err " + err.Error()
	}
	if err := f.Close(); err != nil {
		return "err " + err.Error()
	}
	g, err := os.Open(name)
	if err != nil {
		return "err " + err.Error()
	}
	defer g.Close()
	m, err := syscall.Mmap(int(g.Fd()), 0, int(size), syscall.PROT_READ, syscall.MAP_PRIVATE)
	if err != nil {
		return "err " + err.Error()
	}
	defer syscall.Munmap(m)
	return "ok " + hex.EncodeToString(m[off:off+length])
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
			fmt.Fprintf(os.Stderr, "mmap: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		var a string
		switch f[1] {
		case "slice":
			a = sliceAnswer(in)
		default:
			fmt.Fprintf(os.Stderr, "mmap: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "mmap: %v\n", err)
		os.Exit(2)
	}
}

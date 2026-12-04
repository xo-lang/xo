//go:build ignore

// Writes std/testdata/brotli (task #1341): google/brotli's tests/testdata
// streams (v1.2.0) and want.txt, the rows std/brotli_test.xo checks:
//
//	decode NAME LEN SHA256                  each *.compressed* stream decodes to its original
//	mut NAME OP ARG GO CLI                  a changed stream: Go's answer and the CLI's verdict
//	enc NAME Q W REF GOLEN GOSHA256         encoding NAME's original at quality Q, window W
//
// GO is "ok LEN FNV64" or "err HEX(message)" from andybalholm/brotli v1.2.2's
// Reader through io.ReadAll (std/brotli's model); CLI is ok or fail from
// `brotli -dc` (google/brotli 1.2.0). The generator checks that the CLI
// decodes every stream in decode rows to its original, agrees with Go on
// every mut row whether the stream is good (and on its bytes when it is), and
// decodes Go's output of every enc row; REF is the CLI's size at Q and W.
// OP: cut N (the first N bytes), flip N (bit N, bit 0 the low bit of byte 0),
// byte0 V (byte 0 set to V), append HEX.
//
// Run from a scratch module that requires github.com/andybalholm/brotli
// v1.2.2, with the brotli CLI on PATH (see README.md):
//
//	go run gen.go GBTESTDATA OUTDIR ANDYTESTDATA
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/andybalholm/brotli"
)

func enc(data []byte, q, w int) []byte {
	var buf bytes.Buffer
	wr := brotli.NewWriterOptions(&buf, brotli.WriterOptions{Quality: q, LGWin: w})
	wr.Write(data)
	wr.Close()
	return buf.Bytes()
}

func dec(data []byte) ([]byte, error) {
	return io.ReadAll(brotli.NewReader(bytes.NewReader(data)))
}

func cli(data []byte, args ...string) ([]byte, bool) {
	c := exec.Command("brotli", args...)
	c.Stdin = bytes.NewReader(data)
	out, err := c.Output()
	return out, err == nil
}

func fnv(b []byte) uint64 {
	h := uint64(14695981039346656037)
	for _, c := range b {
		h ^= uint64(c)
		h *= 1099511628211
	}
	return h
}

func sha(b []byte) string { s := sha256.Sum256(b); return fmt.Sprintf("%x", s) }

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	src, out := os.Args[1], os.Args[2]
	must(0, os.MkdirAll(filepath.Join(out, "google"), 0o755))
	var b strings.Builder
	fmt.Fprintf(&b, "# go run ./gen (task #1341): google/brotli v1.2.0 tests/testdata, andybalholm/brotli v1.2.2, brotli CLI 1.2.0\n")
	names := must(filepath.Glob(filepath.Join(src, "*.compressed*")))
	sort.Strings(names)
	orig := map[string][]byte{}
	streams := map[string][]byte{}
	for _, p := range names {
		n := filepath.Base(p)
		s := must(os.ReadFile(p))
		base := n[:strings.Index(n, ".compressed")]
		o := must(os.ReadFile(filepath.Join(src, base)))
		got, ok := cli(s, "-dc")
		if !ok || !bytes.Equal(got, o) {
			panic("cli decode " + n)
		}
		g, err := dec(s)
		if err != nil || !bytes.Equal(g, o) {
			panic(fmt.Sprintf("go decode %s: %v", n, err))
		}
		must(0, os.WriteFile(filepath.Join(out, "google", n), s, 0o644))
		fmt.Fprintf(&b, "decode\t%s\t%d\t%s\n", n, len(o), sha(o))
		streams[n] = s
		if strings.HasSuffix(n, ".compressed") {
			orig[base] = o
		}
	}
	// random_chunks has no stream in google's testdata: its bytes go in as is
	rc := must(os.ReadFile(filepath.Join(src, "random_chunks")))
	must(0, os.WriteFile(filepath.Join(out, "google", "random_chunks"), rc, 0o644))
	orig["random_chunks"] = rc

	// andybalholm/brotli's test files (TestIssue22, the Opticks benchmarks):
	// stored as the CLI's quality 11 stream, encoded at every quality with
	// the default window
	type andy struct{ name, path string }
	if len(os.Args) > 3 {
		for _, a := range []andy{{"Isaac.Newton-Opticks.txt", "Isaac.Newton-Opticks.txt"}, {"issue22", "issue22.gz"}} {
			raw := must(os.ReadFile(filepath.Join(os.Args[3], a.path)))
			if strings.HasSuffix(a.path, ".gz") {
				raw = gunzip(raw)
			}
			s, ok := cli(raw, "-c", "-q", "11")
			if !ok {
				panic("cli encode " + a.name)
			}
			g, err := dec(s)
			if err != nil || !bytes.Equal(g, raw) {
				panic("go decode " + a.name)
			}
			n := "andybalholm/" + a.name
			must(0, os.MkdirAll(filepath.Join(out, "andybalholm"), 0o755))
			must(0, os.WriteFile(filepath.Join(out, n+".br"), s, 0o644))
			fmt.Fprintf(&b, "decode\t%s.br\t%d\t%s\n", n, len(raw), sha(raw))
			orig[n] = raw
		}
	}

	// malformed and changed streams
	agree, total := 0, 0
	mut := func(name, op, arg string, s []byte) {
		total++
		g, err := dec(s)
		c, ok := cli(s, "-dc")
		res := ""
		if err != nil {
			res = "err " + fmt.Sprintf("%x", err.Error())
		} else {
			res = fmt.Sprintf("ok %d %d", len(g), int64(fnv(g)))
		}
		v := "fail"
		if ok {
			v = "ok"
		}
		if (err == nil) == ok && (!ok || bytes.Equal(g, c)) {
			agree++
		} else {
			fmt.Fprintf(os.Stderr, "disagree %s %s %s go=%s cli=%s\n", name, op, arg, res, v)
		}
		fmt.Fprintf(&b, "mut\t%s\t%s\t%s\t%s\t%s\n", name, op, arg, res, v)
	}
	var small []string
	for n, s := range streams {
		if len(s) <= 200 {
			small = append(small, n)
		}
	}
	sort.Strings(small)
	for _, n := range small {
		s := streams[n]
		for i := 0; i < len(s); i++ {
			mut(n, "cut", strconv.Itoa(i), s[:i])
		}
		for i := 0; i < len(s)*8; i++ {
			m := append([]byte{}, s...)
			m[i/8] ^= 1 << (i % 8)
			mut(n, "flip", strconv.Itoa(i), m)
		}
		mut(n, "append", "00", append(append([]byte{}, s...), 0))
		mut(n, "append", "0300", append(append([]byte{}, s...), 3, 0))
	}
	for v := 0; v < 256; v++ {
		m := append([]byte{}, streams["x.compressed"]...)
		m[0] = byte(v)
		mut("x.compressed", "byte0", strconv.Itoa(v), m)
	}
	// larger streams: cut at every 997th byte and the last
	for _, n := range []string{"alice29.txt.compressed", "mapsdatazrh.compressed", "random_org_10k.bin.compressed", "compressed_file.compressed"} {
		s := streams[n]
		for i := 1; i < len(s); i += 997 {
			mut(n, "cut", strconv.Itoa(i), s[:i])
		}
		mut(n, "cut", strconv.Itoa(len(s)-1), s[:len(s)-1])
	}
	fmt.Fprintf(os.Stderr, "mut rows %d, Go and the CLI agree on %d\n", total, agree)

	// encodes
	type ew struct {
		name string
		qs   []int
		ws   []int
	}
	all := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	var wins []int
	for w := 10; w <= 24; w++ {
		wins = append(wins, w)
	}
	var plan []ew
	var bases []string
	for n := range orig {
		bases = append(bases, n)
	}
	sort.Strings(bases)
	for _, n := range bases {
		if strings.HasPrefix(n, "andybalholm/") {
			plan = append(plan, ew{n, all, []int{0}})
		} else if len(orig[n]) <= 12000 {
			plan = append(plan, ew{n, all, wins})
		} else {
			plan = append(plan, ew{n, all, []int{22}})
		}
	}
	plan = append(plan, ew{"alice29.txt", []int{1, 5, 9, 11}, wins}, ew{"mapsdatazrh", []int{1, 5, 9, 11}, wins})
	seen := map[string]bool{}
	over := 0
	for _, e := range plan {
		for _, w := range e.ws {
			for _, q := range e.qs {
				k := fmt.Sprintf("%s %d %d", e.name, q, w)
				if seen[k] {
					continue
				}
				seen[k] = true
				data := orig[e.name]
				g := enc(data, q, w)
				cw := w
				if w == 0 {
					cw = 22 // the default window of both
				}
				ref, ok := cli(data, "-c", "-q", strconv.Itoa(q), "-w", strconv.Itoa(cw))
				if !ok {
					panic("cli encode " + k)
				}
				d, ok := cli(g, "-dc")
				if !ok || !bytes.Equal(d, data) {
					panic("cli decode of go's " + k)
				}
				if float64(len(g)) > 1.02*float64(len(ref)) {
					over++
					fmt.Fprintf(os.Stderr, "over 2%%: %s go=%d ref=%d\n", k, len(g), len(ref))
				}
				fmt.Fprintf(&b, "enc\t%s\t%d\t%d\t%d\t%d\t%s\n", e.name, q, w, len(ref), len(g), sha(g))
			}
		}
	}
	fmt.Fprintf(os.Stderr, "enc rows %d, over 2%%: %d\n", len(seen), over)
	must(0, os.WriteFile(filepath.Join(out, "want.txt"), []byte(b.String()), 0o644))
}

func gunzip(b []byte) []byte {
	r := must(gzip.NewReader(bytes.NewReader(b)))
	return must(io.ReadAll(r))
}

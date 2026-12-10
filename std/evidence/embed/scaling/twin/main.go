// A Go twin of the embed scaling program's read case (task #1898,
// decision 0769 as amended 2026-12-09): a Dir of n files as Go's map, and
// the same n prebuilt paths looked up, timed alone. `stdproven scaling
// embed` runs it at n and 10n in the same run as the Xo case, and the case
// fails only when Xo grows over 1.5x this twin's growth: the growth of a
// map lookup as its table outgrows the cache is the platform's, not
// embed's.
//
//	twin read N one|bytes     prints input=BYTES work_ns=T sum=S
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "read" {
		fmt.Fprintln(os.Stderr, "usage: twin read N one|bytes")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n <= 0 {
		fmt.Fprintf(os.Stderr, "twin: N=%q is not a positive count\n", os.Args[2])
		os.Exit(2)
	}
	m := make(map[string][]byte, n)
	keys := make([]string, n)
	for i := 0; i < n; i++ {
		p := fmt.Sprintf("d%d/f%d.txt", i%100, i)
		m[p] = []byte("x")
		keys[i] = p
	}
	start := time.Now()
	s := 0
	for _, k := range keys {
		s += len(m[k])
	}
	fmt.Printf("input=%d work_ns=%d sum=%d\n", len(m), time.Since(start).Nanoseconds(), s)
}

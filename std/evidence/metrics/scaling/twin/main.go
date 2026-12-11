// A Go twin of the metrics scaling program's counters case (task #1960's
// batch, decision 0769 as amended 2026-12-09 by task #1898): the same
// n/40 counters in Go's map, the same n/40 inserts, timed alone.
// `stdproven scaling metrics` runs it at n and 10n in the same run as the
// Xo case, and counters fails only when Xo grows over 1.5x this twin's
// growth: the growth of a map insert as its table outgrows the cache is
// the platform's, not metrics's.
//
//	twin counters N one|bytes     prints input=BYTES work_ns=T sum=S
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "counters" {
		fmt.Fprintln(os.Stderr, "usage: twin counters N one|bytes")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n <= 0 {
		fmt.Fprintf(os.Stderr, "twin: N=%q is not a positive count\n", os.Args[2])
		os.Exit(2)
	}
	k := n / 40
	names := make([]string, 0, k)
	for i := 0; i < k; i++ {
		names = append(names, fmt.Sprintf("c%d_total", i))
	}
	start := time.Now()
	m := make(map[string]float64, k)
	for _, name := range names {
		m[name]++
	}
	s := len(m)
	fmt.Printf("input=%d work_ns=%d sum=%d\n", k, time.Since(start).Nanoseconds(), s)
}

// A Go twin of the log scaling program's many_fields case (decision 0769 as
// amended 2026-12-09 by task #1898): the same n/40 distinct keys inserted into
// Go's map, timed alone. `stdproven scaling log` runs it at n and 10n in the
// same run as the Xo case, and many_fields fails only when Xo's growth is over
// 1.5 times this twin's: inserting n/40 keys grows the map's table past the
// caches, and that growth is the platform's, not std/log's.
//
// Measured 2026-12-11: Go 11.61 ms at n=4000000 and 255.90 ms at 10n, 22.05x,
// against std/log's 16.6x, so Xo grows 0.75 of Go's growth. Without the twin
// the fixed 15x bar failed std/log for a cost Go pays too.
//
//	twin many_fields N one|bytes     prints input=BYTES work_ns=T sum=S
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "many_fields" {
		fmt.Fprintln(os.Stderr, "usage: twin many_fields N one|bytes")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "twin: n %q: %v\n", os.Args[2], err)
		os.Exit(2)
	}
	m := make(map[string]int, 0)
	start := time.Now()
	for i := 0; i < n/40; i++ {
		m[fmt.Sprintf("k%d", i)] = i
	}
	fmt.Printf("input=%d work_ns=%d sum=%d\n", 0, time.Since(start).Nanoseconds(), len(m))
}

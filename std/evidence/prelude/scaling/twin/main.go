// A Go twin of the prelude scaling program's map case (decision 0769 as
// amended 2026-12-09 by task #1898; task #2413): the same n/16 Str keys
// ("key-I-J", J = I*7919 % 100003), built before the clock starts, inserted
// into 20 fresh maps and each looked up, timed alone. `stdproven scaling
// prelude` runs it at n and 10n in the same run as the Xo case, and map
// fails only when Xo's growth is over 1.5 times this twin's: 250,000 keys
// at 10n outgrow the caches, and that growth is the platform's, not the
// prelude's.
//
//	twin map N one|bytes     prints input=BYTES work_ns=T sum=S
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "map" {
		fmt.Fprintln(os.Stderr, "usage: twin map N one|bytes")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "twin: n %q: %v\n", os.Args[2], err)
		os.Exit(2)
	}
	keys := make([]string, 0, n/16)
	for i := 0; i < n/16; i++ {
		keys = append(keys, fmt.Sprintf("key-%d-%d", i, i*7919%100003))
	}
	start := time.Now()
	s := 0
	for r := 0; r < 20; r++ {
		m := map[string]int{}
		for i := range keys {
			m[keys[i]] = i
		}
		for _, k := range keys {
			s += m[k]
		}
	}
	fmt.Printf("input=%d work_ns=%d sum=%d\n", 0, time.Since(start).Nanoseconds(), s&0xffff)
}

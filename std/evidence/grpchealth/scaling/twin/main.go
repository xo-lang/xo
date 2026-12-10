// A Go twin of the grpchealth scaling program's many_services case (task
// #1930, decision 0769 as amended 2026-12-09): a mutex-guarded map of
// service to status and the same n set_serving_status and check calls, the
// loop timed alone. `stdproven scaling grpchealth` runs it at n and 10n in
// the same run as the Xo case, and the case fails only when Xo grows over
// 1.5x this twin's growth: the growth of a map as it outgrows the cache is
// the platform's, not grpchealth's.
//
//	twin many_services N one|bytes     prints input=BYTES work_ns=T sum=S
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

func main() {
	if len(os.Args) != 4 || os.Args[1] != "many_services" {
		fmt.Fprintln(os.Stderr, "usage: twin many_services N one|bytes")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n <= 0 {
		fmt.Fprintf(os.Stderr, "twin: N=%q is not a positive count\n", os.Args[2])
		os.Exit(2)
	}
	k := n / 10
	if k == 0 {
		k = 1
	}
	m := make(map[string]int32, k)
	var mu sync.Mutex
	start := time.Now()
	s := 0
	for i := 0; i < n; i++ {
		svc := "svc" + strconv.Itoa(i%k)
		if i < k {
			mu.Lock()
			m[svc] = 1
			mu.Unlock()
		}
		mu.Lock()
		v := m[svc]
		mu.Unlock()
		if v == 1 {
			s++
		}
	}
	fmt.Printf("input=%d work_ns=%d sum=%d\n", k, time.Since(start).Nanoseconds(), s)
}

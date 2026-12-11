// A Go twin of the grpc scaling program's message_decode case (task
// #1974; decision 0769 as amended 2026-12-09, task #1898): the same
// percent-escaped string decoded into a fresh byte slice 20 times, with
// the output sized to the input as grpc.decode_message_bytes does. A
// 2 MB input and a 20 MB input do not see the same allocator and page
// behaviour, and that step is the platform's, not grpc's; the case is
// judged against this twin's growth in the same run, not a fixed bar.
//
//	twin message_decode N one     prints input=BYTES work_ns=T sum=S
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func hexVal(c byte) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case 'a' <= c && c <= 'f':
		return int(c-'a') + 10
	case 'A' <= c && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

func main() {
	if len(os.Args) != 4 || os.Args[1] != "message_decode" {
		fmt.Fprintln(os.Stderr, "usage: twin message_decode N one")
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[2])
	if err != nil || n <= 0 {
		fmt.Fprintf(os.Stderr, "twin: N=%q is not a positive count\n", os.Args[2])
		os.Exit(2)
	}
	esc := strings.Repeat("%41", n/3)
	start := time.Now()
	sum := 0
	for k := 0; k < 20; k++ {
		s := esc
		out := make([]byte, 0, len(s))
		i := 0
		for i < len(s) {
			if s[i] == '%' && i+2 < len(s) {
				hi, lo := hexVal(s[i+1]), hexVal(s[i+2])
				if hi >= 0 && lo >= 0 {
					out = append(out, byte(hi*16+lo))
					i += 3
					continue
				}
			}
			out = append(out, s[i])
			i++
		}
		sum += len(out)
	}
	fmt.Printf("input=%d work_ns=%d sum=%d\n", len(esc), time.Since(start).Nanoseconds(), sum)
}

// Command heap is std/heap's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's container/heap answer out as
// `ID ANSWER`, the answer the hex of its text. One kind, ops: the input
// is an initial list (space separated Ints), a newline, and operations
// (space separated, `0,V` push V, `1` pop, `2,I` remove at I, `3,I,V`
// set element I to V and Fix, `4` peek) on an IntHeap from heap.Init,
// the less function a < b. The answer is the values pop, remove and peek
// gave (-999999 for an empty heap), a `|`, and the final elements, each
// space separated.
package main

import (
	"bufio"
	"container/heap"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ints []int

func (h ints) Len() int           { return len(h) }
func (h ints) Less(i, j int) bool { return h[i] < h[j] }
func (h ints) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *ints) Push(x any)        { *h = append(*h, x.(int)) }
func (h *ints) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func nums(s, sep string) ([]int, bool) {
	if s == "" {
		return nil, true
	}
	var out []int
	for _, w := range strings.Split(s, sep) {
		v, err := strconv.Atoi(w)
		if err != nil {
			return nil, false
		}
		out = append(out, v)
	}
	return out, true
}

func join(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, " ")
}

func answer(kind string, in string) (string, bool) {
	initS, opsS, ok := strings.Cut(in, "\n")
	if kind != "ops" || !ok {
		return "", false
	}
	init, ok := nums(initS, " ")
	if !ok {
		return "", false
	}
	h := ints(init)
	heap.Init(&h)
	var got []int
	if opsS != "" {
		for _, w := range strings.Split(opsS, " ") {
			op, ok := nums(w, ",")
			if !ok || len(op) == 0 {
				return "", false
			}
			switch {
			case op[0] == 0 && len(op) == 2:
				heap.Push(&h, op[1])
			case op[0] == 1 || op[0] == 4:
				if len(h) == 0 {
					got = append(got, -999999)
				} else if op[0] == 1 {
					got = append(got, heap.Pop(&h).(int))
				} else {
					got = append(got, h[0])
				}
			case op[0] == 2 && len(op) == 2 && op[1] >= 0 && op[1] < len(h):
				got = append(got, heap.Remove(&h, op[1]).(int))
			case op[0] == 3 && len(op) == 3 && op[1] >= 0 && op[1] < len(h):
				h[op[1]] = op[2]
				heap.Fix(&h, op[1])
			default:
				return "", false
			}
		}
	}
	return join(got) + "|" + join(h), true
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
			fmt.Fprintf(os.Stderr, "heap: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

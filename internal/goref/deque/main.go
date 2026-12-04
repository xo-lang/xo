// Command deque is std/deque's reference program (decision 0764 item 7,
// task #1408): each `ID KIND HEX` line in, `ID HEX` out, where the input
// is a ";"-joined operation string and the answer is Go's container/list
// used as a double ended queue, formatted as std/deque_test.xo formats
// it: each operation's result, ","-joined, then ";fin:" and the final
// elements "."-joined.
//
// Operations: B<v> push_back, F<v> push_front, P pop_front, O pop_back,
// G<i> get, R front, K back, L len, E is_empty, T to_list. A value is
// "n<v>" or "none"; L is the count; E is "t" or "f"; T is "l:" and the
// elements "."-joined.
package main

import (
	"bufio"
	"container/list"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func nums(l *list.List) string {
	var vals []string
	for e := l.Front(); e != nil; e = e.Next() {
		vals = append(vals, strconv.Itoa(e.Value.(int)))
	}
	return strings.Join(vals, ".")
}

func run(ops string) string {
	l := list.New()
	var parts []string
	for _, op := range strings.Split(ops, ";") {
		if op == "" {
			continue
		}
		switch {
		case strings.HasPrefix(op, "B"):
			v, _ := strconv.Atoi(op[1:])
			l.PushBack(v)
		case strings.HasPrefix(op, "F"):
			v, _ := strconv.Atoi(op[1:])
			l.PushFront(v)
		case op == "P":
			if e := l.Front(); e != nil {
				l.Remove(e)
				parts = append(parts, "n"+strconv.Itoa(e.Value.(int)))
			} else {
				parts = append(parts, "none")
			}
		case op == "O":
			if e := l.Back(); e != nil {
				l.Remove(e)
				parts = append(parts, "n"+strconv.Itoa(e.Value.(int)))
			} else {
				parts = append(parts, "none")
			}
		case strings.HasPrefix(op, "G"):
			i, _ := strconv.Atoi(op[1:])
			e := l.Front()
			for k := 0; e != nil && k < i; k++ {
				e = e.Next()
			}
			if i < 0 || e == nil {
				parts = append(parts, "none")
			} else {
				parts = append(parts, "n"+strconv.Itoa(e.Value.(int)))
			}
		case op == "R":
			if e := l.Front(); e != nil {
				parts = append(parts, "n"+strconv.Itoa(e.Value.(int)))
			} else {
				parts = append(parts, "none")
			}
		case op == "K":
			if e := l.Back(); e != nil {
				parts = append(parts, "n"+strconv.Itoa(e.Value.(int)))
			} else {
				parts = append(parts, "none")
			}
		case op == "L":
			parts = append(parts, strconv.Itoa(l.Len()))
		case op == "E":
			if l.Len() == 0 {
				parts = append(parts, "t")
			} else {
				parts = append(parts, "f")
			}
		case op == "T":
			parts = append(parts, "l:"+nums(l))
		}
	}
	parts = append(parts, "fin:"+nums(l))
	return strings.Join(parts, ",")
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
		if err != nil {
			fmt.Fprintf(os.Stderr, "deque: bad hex: %v\n", err)
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(run(string(b)))))
	}
}

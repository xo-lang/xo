// Command rate is std/rate's reference program (decision 0764 item 7,
// task #1390): each `ID KIND HEX` line in, golang.org/x/time/rate
// v0.16.0's answer out as `ID ANSWER`, the answer the hex of the
// space-joined answers of the operations.
//
// One kind, seq: the input is `<limit bits> <burst> <operations...>` on
// one line, the operations in internal/stdtest/ratefuzz_test.go's form:
// t:NS (the clock at t0 + NS nanoseconds), k (tokens, as float bits),
// a:N (AllowN), r:N (ReserveN: ok and delay ns), d:J (reservation J's
// delay ns), c:J (cancel J), l:BITS (SetLimitAt) and b:N (SetBurstAt).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

// t0 is the fake clock's start, well after a new limiter's last time.
var t0 = time.Unix(1000000000, 0)

func argOf(w string) int64 {
	i := strings.IndexByte(w, ':')
	if i < 0 {
		return 0
	}
	n, _ := strconv.ParseInt(w[i+1:], 10, 64)
	return n
}

// answers plays the operations on a limiter at t0's explicit times.
func answers(in string) (string, bool) {
	f := strings.Fields(in)
	if len(f) < 2 {
		return "", false
	}
	bits, err := strconv.ParseInt(f[0], 10, 64)
	if err != nil {
		return "", false
	}
	burst, err := strconv.Atoi(f[1])
	if err != nil {
		return "", false
	}
	l := rate.NewLimiter(rate.Limit(math.Float64frombits(uint64(bits))), burst)
	now := t0
	var rs []*rate.Reservation
	var ans []string
	for _, w := range f[2:] {
		switch w[0] {
		case 't':
			// t:NS is the clock at t0 + NS nanoseconds (absolute)
			now = t0.Add(time.Duration(argOf(w)))
		case 'k':
			ans = append(ans, strconv.FormatInt(int64(math.Float64bits(l.TokensAt(now))), 10))
		case 'a':
			ans = append(ans, map[bool]string{true: "1", false: "0"}[l.AllowN(now, int(argOf(w)))])
		case 'r':
			r := l.ReserveN(now, int(argOf(w)))
			rs = append(rs, r)
			ans = append(ans, fmt.Sprintf("%v,%d", map[bool]string{true: "1", false: "0"}[r.OK()], int64(r.DelayFrom(now))))
		case 'd':
			ans = append(ans, strconv.FormatInt(int64(rs[argOf(w)].DelayFrom(now)), 10))
		case 'c':
			rs[argOf(w)].CancelAt(now)
		case 'l':
			l.SetLimitAt(now, rate.Limit(math.Float64frombits(uint64(argOf(w)))))
		case 'b':
			l.SetBurstAt(now, int(argOf(w)))
		}
	}
	return hex.EncodeToString([]byte(strings.Join(ans, " "))), true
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
		input := ""
		if len(f) > 2 {
			b, err := hex.DecodeString(f[2])
			if err != nil {
				fmt.Fprintf(os.Stderr, "rate: bad hex: %v\n", err)
				os.Exit(2)
			}
			input = string(b)
		}
		a, ok := answers(input)
		if !ok {
			fmt.Fprintf(os.Stderr, "rate: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

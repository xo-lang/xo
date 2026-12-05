// Command backoff is std/backoff's reference program (decision 0764 item
// 7, task #1426): cenkalti/backoff v4.3.0's ExponentialBackOff with a
// clock we advance by each returned interval, so the sequence is
// deterministic. Each `ID KIND HEX` line in, the sequence out as `ID
// ANSWER`: durations in ns joined by commas, "stop" for v4's Stop, "R"
// between the calls before and after Reset. The input lines are the
// initial interval (ns), the max interval (ns), the multiplier's and the
// randomization factor's float64 bits, the max elapsed time (ns), the
// calls before Reset, the calls after it, the number of random values,
// and those values' float64 bits. v4 draws its random value from
// math/rand's global; with a randomization factor of 0 the program calls
// v4's NextBackOff itself, otherwise it calls v4's formula
// (getRandomValueFromInterval and the cap in incrementCurrentInterval) on
// the given values, as scripts/stdcorpus/backoff.go does.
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

	"github.com/cenkalti/backoff/v4"
)

type clock struct{ cur time.Time }

func (c *clock) Now() time.Time { return c.cur }

type sim struct {
	cur, base, current time.Duration
	ini, maxI, maxE    time.Duration
	mult, rf           float64
}

//go:noinline
func randv(rf, r float64, ci time.Duration) time.Duration {
	if rf == 0 {
		return ci
	}
	// Go contracts a multiply and add to an FMA on arm64; Xo does not, and
	// std/backoff follows Xo (decision 0719). Round the product before the
	// subtraction so both compute the same.
	delta := math.Float64frombits(math.Float64bits(rf * float64(ci)))
	lo := float64(ci) - delta
	hi := float64(ci) + delta
	// the product is rounded before the addition: Go would fuse them into
	// an FMA on arm64, Xo does not (decision 0719)
	t := math.Float64frombits(math.Float64bits(r * (hi - lo + 1)))
	return time.Duration(lo + t)
}

func (s *sim) next(r float64) time.Duration {
	elapsed := s.cur - s.base
	next := randv(s.rf, r, s.current)
	if float64(s.current) >= float64(s.maxI)/s.mult {
		s.current = s.maxI
	} else {
		s.current = time.Duration(float64(s.current) * s.mult)
	}
	if s.maxE != 0 && elapsed+next > s.maxE {
		return -1
	}
	return next
}

func fd(d time.Duration) string {
	if d < 0 {
		return "stop"
	}
	return strconv.FormatInt(int64(d), 10)
}

func seq(ini, maxI, maxE time.Duration, mult, rf float64, k, k2 int, rs []float64) string {
	cl := &clock{cur: time.Unix(0, 0)}
	useV4 := rf == 0
	var bo *backoff.ExponentialBackOff
	s := &sim{current: ini, ini: ini, maxI: maxI, maxE: maxE, mult: mult, rf: rf}
	if useV4 {
		bo = backoff.NewExponentialBackOff(
			backoff.WithClockProvider(cl),
			backoff.WithInitialInterval(ini),
			backoff.WithMaxInterval(maxI),
			backoff.WithMultiplier(mult),
			backoff.WithRandomizationFactor(0),
			backoff.WithMaxElapsedTime(maxE),
		)
	}
	ri := 0
	step := func() time.Duration {
		var d time.Duration
		if useV4 {
			d = bo.NextBackOff()
			if d != backoff.Stop {
				cl.cur = cl.cur.Add(d)
			}
		} else {
			r := 0.5
			if ri < len(rs) {
				r = rs[ri]
			}
			ri++
			d = s.next(r)
			if d >= 0 {
				s.cur += d
			}
		}
		return d
	}
	var out []string
	for i := 0; i < k; i++ {
		out = append(out, fd(step()))
	}
	out = append(out, "R")
	if useV4 {
		bo.Reset()
	} else {
		s.base = s.cur
		s.current = ini
	}
	for i := 0; i < k2; i++ {
		out = append(out, fd(step()))
	}
	return strings.Join(out, ",")
}

func bits(s string) (float64, bool) {
	v, err := strconv.ParseInt(s, 10, 64)
	return math.Float64frombits(uint64(v)), err == nil
}

func intAt(f []string, i int) (int64, bool) {
	if i >= len(f) {
		return 0, false
	}
	v, err := strconv.ParseInt(f[i], 10, 64)
	return v, err == nil
}

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	if len(f) < 8 {
		return "", false
	}
	vals := make([]int64, 6)
	for i := range vals {
		v, ok := intAt(f, i)
		if !ok {
			return "", false
		}
		vals[i] = v
	}
	mult, ok := bits(f[2])
	if !ok {
		return "", false
	}
	rf, ok := bits(f[3])
	if !ok {
		return "", false
	}
	k, _ := strconv.Atoi(f[5])
	k2, _ := strconv.Atoi(f[6])
	n, _ := strconv.Atoi(f[7])
	var rs []float64
	for i := 0; i < n && 8+i < len(f); i++ {
		r, ok := bits(f[8+i])
		if !ok {
			return "", false
		}
		rs = append(rs, r)
	}
	out := seq(time.Duration(vals[0]), time.Duration(vals[1]), time.Duration(vals[4]), mult, rf, k, k2, rs)
	return hex.EncodeToString([]byte(out)), true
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
			fmt.Fprintf(os.Stderr, "backoff: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

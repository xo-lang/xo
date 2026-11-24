package main

// std/rate (spec/std.md 42) against golang.org/x/time/rate v0.16.0 and
// std/backoff (43) against cenkalti/backoff v4.3.0, both on a clock the
// test moves.

import (
	"errors"
	"fmt"
	"math"
	mrand "math/rand"
	"strings"
	"time"

	"github.com/cenkalti/backoff/v4"
	"golang.org/x/time/rate"
)

var rateBase = time.Unix(1_700_000_000, 0)

func fbits(f float64) string { return fmt.Sprint(int64(math.Float64bits(f))) }

func genRate(g *gen, n int) {
	limits := []float64{0, 0.5, 1, 3, 10, 1000, 1e9, float64(rate.Inf), float64(rate.Every(1500 * time.Millisecond)),
		1e-9, 0.1, 7.3, 1e18, 5e-324}
	dts := []int64{0, 0, 1, 1_000_000, 100_000_000, 333_333_333, 1_000_000_000, 10_000_000_000, 3_600_000_000_000}
	for i := 0; i < 30*n; i++ {
		lim0 := limits[g.r.IntN(len(limits))]
		burst0 := g.pick2([]int{0, 1, 3, 10, 100})
		l := rate.NewLimiter(rate.Limit(lim0), burst0)
		t := rateBase
		var ops, out []string
		var res []*rate.Reservation
		for k := 2 + g.r.IntN(14); k > 0; k-- {
			dt := dts[g.r.IntN(len(dts))]
			nn := g.pick2([]int{0, 1, 1, 1, 2, 3, 5, 10, 100})
			op := g.r.IntN(8)
			if op == 4 && len(res) == 0 {
				op = 5
			}
			t = t.Add(time.Duration(dt))
			switch op {
			case 0, 1:
				ops = append(ops, fmt.Sprintf("A %d %d", dt, nn))
				out = append(out, b2s(l.AllowN(t, nn)))
			case 2, 3:
				r := l.ReserveN(t, nn)
				res = append(res, r)
				ops = append(ops, fmt.Sprintf("R %d %d", dt, nn))
				out = append(out, fmt.Sprintf("%s %d", b2s(r.OK()), r.DelayFrom(t)))
			case 4:
				j := g.r.IntN(len(res))
				if g.r.IntN(2) == 0 {
					res[j].CancelAt(t)
					ops = append(ops, fmt.Sprintf("C %d %d", dt, j))
					out = append(out, fbits(l.TokensAt(t)))
				} else {
					ops = append(ops, fmt.Sprintf("D %d %d", dt, j))
					out = append(out, fmt.Sprint(int64(res[j].DelayFrom(t))))
				}
			case 5:
				ops = append(ops, fmt.Sprintf("T %d 0", dt))
				out = append(out, fbits(l.TokensAt(t)))
			case 6:
				x := limits[g.r.IntN(len(limits))]
				l.SetLimitAt(t, rate.Limit(x))
				ops = append(ops, fmt.Sprintf("L %d %s", dt, fbits(x)))
				out = append(out, fbits(l.TokensAt(t)))
			case 7:
				b := g.pick2([]int{0, 1, 2, 5, 50})
				l.SetBurstAt(t, b)
				ops = append(ops, fmt.Sprintf("B %d %d", dt, b))
				out = append(out, fbits(l.TokensAt(t)))
			}
		}
		g.add("rate", []string{fbits(lim0), fmt.Sprint(burst0), strings.Join(ops, ";")}, out)
	}
	for _, d := range []time.Duration{0, -1, 1, time.Millisecond, 1500 * time.Millisecond, time.Hour, math.MaxInt64} {
		g.add("rateevery", []string{fmt.Sprint(int64(d))}, []string{fbits(float64(rate.Every(d)))})
	}
}

// fake clock and timer for backoff's Retry
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

type fakeTimer struct {
	c  *fakeClock
	ch chan time.Time
}

func (f *fakeTimer) Start(d time.Duration) {
	f.c.t = f.c.t.Add(d)
	f.ch <- f.c.t
}
func (f *fakeTimer) Stop()               {}
func (f *fakeTimer) C() <-chan time.Time { return f.ch }

// randomized reports whether cenkalti's getRandomValueFromInterval would
// convert a float past Int's range (Go's conversion is undefined there)
func overflows(rf, r float64, ci time.Duration) bool {
	delta := rf * float64(ci)
	lo, hi := float64(ci)-delta, float64(ci)+delta
	v := lo + r*(hi-lo+1)
	return v >= 9.2e18 || v < -9.2e18
}

func genBackoff(g *gen, n int) {
	inits := []time.Duration{1, time.Millisecond, 500 * time.Millisecond, time.Second, 3 * time.Second, 1 << 62}
	mults := []float64{1, 1.5, 2, 0.5, 10, 1e300, 0}
	rfs := []float64{0, 0.5, 1, 0.1, 2}
	maxis := []time.Duration{60 * time.Second, time.Second, time.Hour, math.MaxInt64, 0}
	for i := 0; i < 20*n; i++ {
		seed := g.r.Int64()
		ini, mul, rf, mi := inits[g.r.IntN(len(inits))], mults[g.r.IntN(len(mults))], rfs[g.r.IntN(len(rfs))], maxis[g.r.IntN(len(maxis))]
		b := &backoff.ExponentialBackOff{InitialInterval: ini, RandomizationFactor: rf, Multiplier: mul,
			MaxInterval: mi, MaxElapsedTime: 0, Stop: backoff.Stop, Clock: backoff.SystemClock}
		b.Reset()
		mrand.Seed(seed)
		src := mrand.New(mrand.NewSource(seed))
		var floats, out []string
		skipped := false
		ci := ini
		for k := 0; k < 12; k++ {
			r := src.Float64()
			floats = append(floats, fbits(r))
			d := b.NextBackOff()
			if overflows(rf, r, ci) {
				out = append(out, SKIP)
				skipped = true
			} else {
				out = append(out, fmt.Sprint(int64(d)))
			}
			// cenkalti's incrementCurrentInterval, to know the next ci
			if float64(ci) >= float64(mi)/mul {
				ci = mi
			} else {
				ci = time.Duration(float64(ci) * mul)
			}
		}
		g.add("backoff", []string{fmt.Sprint(int64(ini)), fbits(mul), fbits(rf), fmt.Sprint(int64(mi)), strings.Join(floats, ",")}, out)
		if skipped {
			g.note("backoff: a randomized delay past Int's range, where Go's float conversion is undefined")
		}
	}
	// Retry on a fake clock: calls, notified delays, the result
	for i := 0; i < 10*n; i++ {
		seed := g.r.Int64()
		ini := []time.Duration{100 * time.Millisecond, time.Second}[g.r.IntN(2)]
		rf := rfs[g.r.IntN(3)]
		maxEl := []time.Duration{0, 5 * time.Second, 30 * time.Second, time.Minute}[g.r.IntN(4)]
		maxTries := g.pick2([]int{0, 0, 1, 2, 5})
		okAt := g.pick2([]int{0, 0, 3, 7})
		clk := &fakeClock{t: rateBase}
		eb := &backoff.ExponentialBackOff{InitialInterval: ini, RandomizationFactor: rf, Multiplier: 1.5,
			MaxInterval: 4 * time.Second, MaxElapsedTime: maxEl, Stop: backoff.Stop, Clock: clk}
		var bo backoff.BackOff = eb
		if maxTries > 0 {
			bo = backoff.WithMaxRetries(eb, uint64(maxTries-1))
		}
		if maxEl == 0 && maxTries == 0 && okAt == 0 {
			maxTries = 1 + g.r.IntN(6)
			bo = backoff.WithMaxRetries(eb, uint64(maxTries-1))
		}
		mrand.Seed(seed)
		src := mrand.New(mrand.NewSource(seed))
		var floats []string
		for k := 0; k < 64; k++ {
			floats = append(floats, fbits(src.Float64()))
		}
		calls := 0
		var notes []string
		err := backoff.RetryNotifyWithTimer(func() error {
			calls++
			if okAt > 0 && calls >= okAt {
				return nil
			}
			return errors.New("fail")
		}, bo, func(e error, d time.Duration) { notes = append(notes, fmt.Sprint(int64(d))) },
			&fakeTimer{c: clk, ch: make(chan time.Time, 1)})
		g.add("retry", []string{fmt.Sprint(int64(ini)), fbits(rf), fmt.Sprint(int64(maxEl)), fmt.Sprint(maxTries),
			fmt.Sprint(okAt), strings.Join(floats, ",")},
			[]string{fmt.Sprint(calls), strings.Join(notes, ","), b2s(err == nil), fmt.Sprint(clk.t.Sub(rateBase).Nanoseconds())})
	}
}

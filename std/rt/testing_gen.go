package rt

import (
	"math"
	"strings"
)

// Testing_Gen is testing.Gen (decision 0764): a property test's case
// generator itself, so every draw the body makes is one of the case's
// recorded choices and shrinks with them. std/native/testing.xo's Gen
// makes the same choices.
type Testing_Gen struct{ g *GenRand }

// XoGenAny hands the case's generator to a parameter of type Gen and
// marks the case: its report then counts the choices drawn.
func (Testing_Gen) XoGenAny(g *GenRand) any {
	g.late = true
	return Testing_Gen{g: g}
}

// XoDebug is the parameter's text in a failing case's report.
func (Testing_Gen) XoDebug(b *strings.Builder) { b.WriteString("testing.Gen") }

func (x Testing_Gen) M_int(*Task) int64 { return genInt(x.g) }

func (x Testing_Gen) M_int_in(_ *Task, lo, hi int64) int64 {
	if hi < lo {
		FaultHere("testing.Gen.int_in: hi %d is below lo %d", hi, lo)
	}
	// the span as a uint64, 0 for every Int (a draw of any 64 bits)
	n := uint64(hi) - uint64(lo) + 1
	if n == 1 {
		return lo
	}
	return int64(uint64(lo) + x.g.draw(n))
}

func (x Testing_Gen) M_bool(*Task) bool { return x.g.Intn(2) == 1 }

func (x Testing_Gen) M_chance(_ *Task, n int64) bool {
	if n <= 1 {
		return true
	}
	return int64(x.g.Intn(int(n))) == n-1
}

func (x Testing_Gen) M_bytes(_ *Task, max int64) Bytes {
	if max <= 0 {
		return Bytes("")
	}
	n := x.g.Intn(int(max) + 1)
	out := make([]byte, n)
	for i := range out {
		out[i] = byte(x.g.draw(256))
	}
	return Bytes(out)
}

func (x Testing_Gen) M_str(_ *Task, max int64) string {
	if max <= 0 {
		return ""
	}
	rs := []rune(alphabet)
	n := x.g.Intn(int(max) + 1)
	out := make([]rune, n)
	for i := range out {
		out[i] = rs[x.g.Intn(len(rs))]
	}
	return string(out)
}

// Testing_Gen_pick is `g.pick(xs)`.
func Testing_Gen_pick[T any](_ *Task, x Testing_Gen, xs List[T]) T {
	if len(xs.s) == 0 {
		FaultHere("testing.Gen.pick: the list is empty")
	}
	return xs.s[x.g.Intn(len(xs.s))]
}

// Testing_Gen_value is `g.value[T]()`: what a parameter of type T would be.
func Testing_Gen_value[T any](_ *Task, x Testing_Gen) T { return Gen[T](x.g) }

// Testing_hostile_ints is testing.hostile_ints (ported from
// internal/hostile, as std/native/testing.xo's).
func Testing_hostile_ints(*Task) List[int64] {
	out := []int64{0, 1, -1, math.MaxInt64, math.MaxInt64 - 1, math.MinInt64, math.MinInt64 + 1}
	for _, b := range []uint{7, 8, 15, 16, 31, 32, 53, 62} {
		for _, v := range []int64{1 << b, -(1 << b)} {
			out = append(out, v-1, v, v+1)
		}
	}
	return ListOf(out...)
}

func Testing_hostile_uints(*Task) List[int64] {
	out := []int64{0, 1, -1, -2, math.MinInt64, math.MaxInt64, math.MinInt64 + 1, math.MinInt64 | 5}
	for _, b := range []uint{8, 16, 32} {
		out = append(out, 1<<b-1, 1<<b, 1<<(b-1), 1<<(b-1)|5)
	}
	return ListOf(out...)
}

func Testing_hostile_lengths(_ *Task, width int64) List[int64] {
	if width < 1 || width > 64 {
		FaultHere("testing.hostile_lengths: width %d is not 1 to 64", width)
	}
	top := uint64(1) << (width - 1)
	ones := top | (top - 1)
	return ListOf(int64(ones), int64(top), int64(top|5), int64(top-1), int64(ones-1), 0)
}

func Testing_hostile_digits(*Task) List[string] {
	r := strings.Repeat
	return ListOf(
		r("9", 19), r("9", 20), r("9", 40),
		"1"+r("0", 19), "1"+r("0", 40),
		"9223372036854775807", "9223372036854775808", "-9223372036854775808",
		"-9223372036854775809", "18446744073709551615", "18446744073709551616",
		"-"+r("9", 20), "+"+r("9", 20),
		r("0", 40)+"1", r("0", 400)+"65",
	)
}

func Testing_hostile_hex(*Task) List[string] {
	r := strings.Repeat
	return ListOf(
		r("F", 16), r("f", 17), r("F", 32),
		"7FFFFFFFFFFFFFFF", "8000000000000000", "10000000000000000",
		r("0", 40)+"41", "1"+r("0", 16),
	)
}

func Testing_hostile_utf8(*Task) List[Bytes] {
	var out []Bytes
	for _, s := range []string{
		"\xc3", "\x80", "\xbf", "\xe6\x97", "\xf0\x9f\x98",
		"\xc0\x80", "\xc0\xaf", "\xe0\x80\xaf", "\xf0\x80\x80\xaf",
		"\xed\xa0\x80", "\xed\xbf\xbf", "\xed\xa0\xbd\xed\xb8\x80",
		"\xf4\x90\x80\x80", "\xf8\x88\x80\x80\x80",
		"\xc1", "\xf5", "\xfe", "\xff",
	} {
		out = append(out, Bytes(s))
	}
	return ListOf(out...)
}

func Testing_hostile_cut_utf8(_ *Task, s string) List[Bytes] {
	var out []Bytes
	for i := 0; i < len(s); {
		c := s[i]
		// s is UTF-8: its lead byte gives the rune's length
		w := 4
		switch {
		case c < 0x80:
			w = 1
		case c < 0xE0:
			w = 2
		case c < 0xF0:
			w = 3
		}
		for k := 1; k < w && i+k <= len(s); k++ {
			out = append(out, Bytes(s[:i+k]), Bytes(s[i+k:]))
		}
		i += w
	}
	return ListOf(out...)
}

func Testing_hostile_depths(*Task) List[int64] { return ListOf[int64](1000, 10000, 100000) }

func Testing_hostile_nest(_ *Task, open, close string, n int64) string {
	if n < 0 {
		n = 0
	}
	return strings.Repeat(open, int(n)) + strings.Repeat(close, int(n))
}

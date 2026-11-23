package rt

import (
	"encoding/binary"
	"math"
)

// Float16 and BFloat16 are the 16 bit storage floats (core 2.1): IEEE 754
// binary16, and the high 16 bits of a binary32. A value is its bits; it
// is compared, hashed and printed as the float it widens to, and has no
// arithmetic.
type Float16 uint16
type BFloat16 uint16

func (h *Float16) M_to_bits(_ *Task) uint16         { return uint16(*h) }
func Float16_from_bits(_ *Task, b uint16) Float16   { return Float16(b) }
func (h *BFloat16) M_to_bits(_ *Task) uint16        { return uint16(*h) }
func BFloat16_from_bits(_ *Task, b uint16) BFloat16 { return BFloat16(b) }

// F16Of and BF16Of are `Float16(x)` and `BFloat16(x)`: x rounded once to
// the nearest value, ties to even; past the largest finite value an
// infinity.
func F16Of(x float64) Float16   { return Float16(halfNarrow(x, 10, 15)) }
func BF16Of(x float64) BFloat16 { return BFloat16(halfNarrow(x, 7, 127)) }

// Float is `Float(h)` (exact). A binary16 NaN widens quiet; a bfloat16's
// bits are the Float32's high half as they are.
func (h Float16) Float() float64  { return halfWiden(uint64(h), 10, 15, true) }
func (h BFloat16) Float() float64 { return halfWiden(uint64(h), 7, 127, false) }

// halfNarrow is the native prelude's half_narrow.
func halfNarrow(x float64, mbits, bias uint) uint16 {
	b := math.Float64bits(x)
	sign := (b >> 63) << 15
	exp := int((b >> 52) & 0x7FF)
	man := b & 0xFFFFFFFFFFFFF
	top := uint64(2*bias+1) << mbits
	if exp == 0x7FF {
		if man == 0 {
			return uint16(sign | top)
		}
		return uint16(sign | top | 1<<(mbits-1) | man>>(52-mbits))
	}
	if exp == 0 {
		return uint16(sign)
	}
	e := exp - 1023
	if e > int(bias) {
		return uint16(sign | top)
	}
	shift := 52 - mbits
	sig := man
	field := uint64(0)
	if e < 1-int(bias) {
		shift += uint(1 - int(bias) - e)
		if shift > 54 {
			return uint16(sign)
		}
		sig = man | 0x10000000000000
	} else {
		field = uint64(e + int(bias))
	}
	rem := sig & (1<<shift - 1)
	half := uint64(1) << (shift - 1)
	out := field<<mbits | sig>>shift
	if rem > half || (rem == half && out&1 == 1) {
		out++
	}
	return uint16(sign | out)
}

// halfWiden is the native prelude's half_widen.
func halfWiden(bits uint64, mbits, bias uint, quiet bool) float64 {
	sign := (bits >> 15) & 1
	emax := uint64(1)<<(15-mbits) - 1
	exp := (bits >> mbits) & emax
	frac := bits & (1<<mbits - 1)
	var d uint64
	switch {
	case exp == emax:
		d = 0x7FF0000000000000 | frac<<(52-mbits)
		if quiet && frac != 0 {
			d |= 0x8000000000000
		}
	case exp == 0:
		if frac != 0 {
			p := mbits - 1
			for (frac>>p)&1 == 0 {
				p--
			}
			d = uint64(int(p)+1-int(bias)-int(mbits)+1023)<<52 | (frac<<(52-p))&0xFFFFFFFFFFFFF
		}
	default:
		d = uint64(int(exp)-int(bias)+1023)<<52 | frac<<(52-mbits)
	}
	return math.Float64frombits(d | sign<<63)
}

// View is a read-only window of count numbers over bytes that are not
// copied (core 2.1): little endian, at any alignment.
type View[T any] struct {
	b Bytes
	n int64
}

func (View[T]) XoProto() {}

// packedSize is the bytes of a T in a View.
func packedSize[T any]() int64 {
	var z T
	switch any(z).(type) {
	case int8, uint8:
		return 1
	case int16, uint16, Float16, BFloat16:
		return 2
	case int32, uint32, float32, Rune:
		return 4
	}
	return 8
}

// packedLoad is the T at b[off:].
func packedLoad[T any](b Bytes, off int64) T {
	var z T
	p := []byte(b[off : off+packedSize[T]()])
	switch any(z).(type) {
	case int8:
		return any(int8(p[0])).(T)
	case uint8:
		return any(p[0]).(T)
	case int16:
		return any(int16(binary.LittleEndian.Uint16(p))).(T)
	case uint16:
		return any(binary.LittleEndian.Uint16(p)).(T)
	case Float16:
		return any(Float16(binary.LittleEndian.Uint16(p))).(T)
	case BFloat16:
		return any(BFloat16(binary.LittleEndian.Uint16(p))).(T)
	case int32:
		return any(int32(binary.LittleEndian.Uint32(p))).(T)
	case uint32:
		return any(binary.LittleEndian.Uint32(p)).(T)
	case float32:
		return any(math.Float32frombits(binary.LittleEndian.Uint32(p))).(T)
	case int64:
		return any(int64(binary.LittleEndian.Uint64(p))).(T)
	case uint64:
		return any(binary.LittleEndian.Uint64(p)).(T)
	case float64:
		return any(math.Float64frombits(binary.LittleEndian.Uint64(p))).(T)
	}
	panic("rt: a View of a type that is not Packed")
}

// packedBits is v's bytes as the low bits of a word.
func packedBits[T any](v T) uint64 {
	switch x := any(v).(type) {
	case int8:
		return uint64(uint8(x))
	case uint8:
		return uint64(x)
	case int16:
		return uint64(uint16(x))
	case uint16:
		return uint64(x)
	case Float16:
		return uint64(x)
	case BFloat16:
		return uint64(x)
	case int32:
		return uint64(uint32(x))
	case uint32:
		return uint64(x)
	case float32:
		return uint64(math.Float32bits(x))
	case int64:
		return uint64(x)
	case uint64:
		return x
	case float64:
		return math.Float64bits(x)
	}
	panic("rt: a View of a type that is not Packed")
}

func Prelude_size_of[T any](_ *Task) int64 { return packedSize[T]() }

func Prelude_packed_bytes[T any](_ *Task, xs List[T]) Bytes {
	w := packedSize[T]()
	out := make([]byte, 0, int64(len(xs.s))*w)
	var tmp [8]byte
	for _, x := range xs.s {
		binary.LittleEndian.PutUint64(tmp[:], packedBits(x))
		out = append(out, tmp[:w]...)
	}
	return Bytes(out)
}

func Prelude_view_of[T any](tk *Task, xs List[T]) View[T] {
	return View[T]{b: Prelude_packed_bytes(tk, xs), n: int64(len(xs.s))}
}

// Bytes_view is `b.view[T]()`.
func Bytes_view[T any](_ *Task, b Bytes) View[T] {
	w := packedSize[T]()
	if int64(len(b))%w != 0 {
		FaultHere("view: the length is not a whole number of values")
	}
	return View[T]{b: b, n: int64(len(b)) / w}
}

func (v View[T]) M_len(_ *Task) int64 { return v.n }

// View_At is `v[i]` and `v.at(i)`.
func View_At[T any](v View[T], i int64, _ string) T {
	if i < 0 || i >= v.n {
		FaultHere("index out of range for View")
	}
	return packedLoad[T](v.b, i*packedSize[T]())
}

func (v View[T]) M_at(_ *Task, i int64) T { return View_At(v, i, "") }

func (v View[T]) M_get(_ *Task, i int64) Option[T] {
	if i < 0 || i >= v.n {
		return None[T]()
	}
	return Some(packedLoad[T](v.b, i*packedSize[T]()))
}

func (v View[T]) M_slice(_ *Task, lo, hi int64) View[T] {
	if lo < 0 || hi < lo || hi > v.n {
		FaultHere("slice out of range for View")
	}
	w := packedSize[T]()
	return View[T]{b: v.b[lo*w : hi*w], n: hi - lo}
}

func (v View[T]) M_as_bytes(_ *Task) Bytes { return v.b }

func (v View[T]) M_to_list(_ *Task) List[T] {
	out := make([]T, v.n)
	w := packedSize[T]()
	for i := range out {
		out[i] = packedLoad[T](v.b, int64(i)*w)
	}
	return ListFromSlice(out)
}

// View_dot is View[Float32].dot: the order std/prelude.xo states (16
// elements in four float32 lanes, the lanes summed in pairs, the blocks
// and the last products added to a float64), each step rounded to
// float32 and never fused.
func View_dot(_ *Task, v View[float32], w View[float32]) float64 {
	if v.n != w.n {
		FaultHere("dot of Views of different lengths")
	}
	at := func(x View[float32], i int64) float32 { return packedLoad[float32](x.b, i*4) }
	s := 0.0
	i := int64(0)
	for ; i+16 <= v.n; i += 16 {
		var l [4]float32
		for j := int64(0); j < 4; j++ {
			l[j] = float32(at(v, i+j) * at(w, i+j))
		}
		for k := int64(4); k < 16; k++ {
			l[k%4] = float32(l[k%4] + float32(at(v, i+k)*at(w, i+k)))
		}
		s += float64(float32(float32(l[0]+l[1]) + float32(l[2]+l[3])))
	}
	for ; i < v.n; i++ {
		s += float64(float32(at(v, i) * at(w, i)))
	}
	return s
}

// NumBuf is the prelude's NumBuf[T]: the values' packed bytes, written
// in place (the type is move only), and the count.
type NumBuf[T any] struct {
	b []byte
	n int64
}

func NumBuf_zeroed[T any](_ *Task, n int64) NumBuf[T] {
	if n < 0 {
		FaultHere("NumBuf.zeroed of a negative length")
	}
	return NumBuf[T]{b: make([]byte, n*packedSize[T]()), n: n}
}

func (b NumBuf[T]) M_len(_ *Task) int64 { return b.n }

func (b NumBuf[T]) M_at(_ *Task, i int64) T {
	if i < 0 || i >= b.n {
		FaultHere("index out of range for NumBuf")
	}
	return packedLoad[T](Bytes(b.b), i*packedSize[T]())
}

func (b *NumBuf[T]) M_set(_ *Task, i int64, x T) {
	if i < 0 || i >= b.n {
		FaultHere("index out of range for NumBuf")
	}
	w := packedSize[T]()
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], packedBits(x))
	copy(b.b[i*w:(i+1)*w], tmp[:w])
}

func (b NumBuf[T]) M_freeze(_ *Task) View[T] { return View[T]{b: Bytes(b.b), n: b.n} }

// M_into_buf copies: a Go Bytes may be shared.
func (v View[T]) M_into_buf(_ *Task) NumBuf[T] {
	return NumBuf[T]{b: append([]byte(nil), v.b...), n: v.n}
}

func NumBuf_dot(tk *Task, b NumBuf[float32], w View[float32]) float64 {
	return View_dot(tk, View[float32]{b: Bytes(b.b), n: b.n}, w)
}

func NumBuf_axpy(_ *Task, b *NumBuf[float32], a float32, x View[float32]) {
	if b.n != x.n {
		FaultHere("axpy of a NumBuf and a View of different lengths")
	}
	for i := int64(0); i < b.n; i++ {
		y := math.Float32frombits(binary.LittleEndian.Uint32(b.b[i*4:]))
		v := float32(y + float32(a*packedLoad[float32](x.b, i*4)))
		binary.LittleEndian.PutUint32(b.b[i*4:], math.Float32bits(v))
	}
}

// NumBuf_At is `b[i]`.
func NumBuf_At[T any](b NumBuf[T], i int64, _ string) T {
	if i < 0 || i >= b.n {
		FaultHere("index out of range for NumBuf")
	}
	return packedLoad[T](Bytes(b.b), i*packedSize[T]())
}

// NumBuf_Put is `b[i] = x`.
func NumBuf_Put[T any](b NumBuf[T], i int64, x T, _ string) {
	if i < 0 || i >= b.n {
		FaultHere("index out of range for NumBuf")
	}
	w := packedSize[T]()
	var tmp [8]byte
	binary.LittleEndian.PutUint64(tmp[:], packedBits(x))
	copy(b.b[i*w:(i+1)*w], tmp[:w])
}

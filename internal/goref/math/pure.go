// Pure copies of Go's math/exp.go and math/log.go (Copyright 2009 The Go
// Authors, BSD-3-Clause), so the reference is the same on every host:
// math.Exp and math.Log have assembly versions (exp_arm64.s, exp_amd64.s,
// log_amd64.s) whose last bit can differ from the pure algorithms, and
// -d=fmahash=n does not bypass them (task #1439, decision 0287).

package main

import "math"

// expPure is Go's math/exp.go exp.
func expPure(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 1) {
		return x
	}
	if math.IsInf(x, -1) {
		return 0
	}
	if x > 7.09782712893383973096e+02 {
		return math.Inf(1)
	}
	if x < -7.45133219101941108420e+02 {
		return 0
	}
	if -1.0/(1<<28) < x && x < 1.0/(1<<28) {
		return 1 + x
	}
	k := 0
	if x < 0 {
		k = int(1.44269504088896338700e+00*x - 0.5)
	} else if x > 0 {
		k = int(1.44269504088896338700e+00*x + 0.5)
	}
	hi := x - float64(k)*6.93147180369123816490e-01
	lo := float64(k) * 1.90821492927058770002e-10
	r := hi - lo
	t := r * r
	c := r - t*(0.16666666666666666+t*(-0.0027777777777015593+t*(6.613756321437934e-05+t*(-1.6533902205465252e-06+t*4.1381367970572385e-08))))
	y := 1 - ((lo - (r*c)/(2-c)) - hi)
	return math.Ldexp(y, k)
}

// logPure is Go's math/log.go log.
func logPure(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 1) {
		return x
	}
	if x < 0 {
		return math.NaN()
	}
	if x == 0 {
		return math.Inf(-1)
	}
	const (
		L1    = 6.666666666666735130e-01
		L2    = 3.999999999940941908e-01
		L3    = 2.857142874366239149e-01
		L4    = 2.222219843214978396e-01
		L5    = 1.818357216161805012e-01
		L6    = 1.531383769920937332e-01
		L7    = 1.479819860511658591e-01
		Ln2Hi = 6.93147180369123816490e-01
		Ln2Lo = 1.90821492927058770002e-10
		Sqrt2 = 1.41421356237309504880168872420969808
	)
	f1, ki := math.Frexp(x)
	if f1 < Sqrt2/2 {
		f1 *= 2
		ki--
	}
	f := f1 - 1
	k := float64(ki)
	s := f / (2 + f)
	s2 := s * s
	s4 := s2 * s2
	t1 := s2 * (L1 + s4*(L3+s4*(L5+s4*L7)))
	t2 := s4 * (L2 + s4*(L4+s4*L6))
	R := t1 + t2
	hfsq := 0.5 * f * f
	return k*Ln2Hi - ((hfsq - (s*(hfsq+R) + k*Ln2Lo)) - f)
}

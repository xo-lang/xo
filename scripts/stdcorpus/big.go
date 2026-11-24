package main

import (
	"math/big"
	"math/rand"
)

// bigRand is a random integer of up to bits bits, sometimes negative,
// sometimes with long runs of ones or zeros (carries and borrows), for the
// bigfloat and bigrat generators. The big generator it served is removed
// (decision 0764 stage F): std/testing_test.xo's property test draws its
// own.
func bigRand(r *rand.Rand, bits int) *big.Int {
	n := r.Intn(bits + 1)
	z := new(big.Int)
	switch r.Intn(4) {
	case 0:
		z.Lsh(big.NewInt(1), uint(n))
		z.Sub(z, big.NewInt(int64(r.Intn(3))))
	case 1:
		z.Lsh(big.NewInt(1), uint(n))
		z.Add(z, big.NewInt(int64(r.Intn(3))))
	default:
		z.Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(n)))
	}
	if r.Intn(3) == 0 {
		z.Neg(z)
	}
	return z
}

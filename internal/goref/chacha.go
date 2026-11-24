package goref

// ChaCha20-Poly1305 (RFC 8439), as std/rt's internal_crypto.go had it.

import (
	"crypto/subtle"
	"encoding/binary"
	"math/big"
	"math/bits"
)

func chachaBlock(key []byte, ctr uint32, nonce []byte) []byte {
	var s, x [16]uint32
	s[0], s[1], s[2], s[3] = 0x61707865, 0x3320646e, 0x79622d32, 0x6b206574
	for i := 0; i < 8; i++ {
		s[4+i] = binary.LittleEndian.Uint32(key[4*i:])
	}
	s[12] = ctr
	for i := 0; i < 3; i++ {
		s[13+i] = binary.LittleEndian.Uint32(nonce[4*i:])
	}
	x = s
	qr := func(a, b, c, d int) {
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 16)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 12)
		x[a] += x[b]
		x[d] = bits.RotateLeft32(x[d]^x[a], 8)
		x[c] += x[d]
		x[b] = bits.RotateLeft32(x[b]^x[c], 7)
	}
	for i := 0; i < 10; i++ {
		qr(0, 4, 8, 12)
		qr(1, 5, 9, 13)
		qr(2, 6, 10, 14)
		qr(3, 7, 11, 15)
		qr(0, 5, 10, 15)
		qr(1, 6, 11, 12)
		qr(2, 7, 8, 13)
		qr(3, 4, 9, 14)
	}
	out := make([]byte, 64)
	for i := range x {
		binary.LittleEndian.PutUint32(out[4*i:], x[i]+s[i])
	}
	return out
}

func chachaXor(key []byte, ctr uint32, nonce, src []byte) []byte {
	out := make([]byte, len(src))
	for i := 0; i < len(src); i += 64 {
		ks := chachaBlock(key, ctr, nonce)
		ctr++
		for j := i; j < len(src) && j < i+64; j++ {
			out[j] = src[j] ^ ks[j-i]
		}
	}
	return out
}

// leInt is the little endian integer of b.
func leInt(b []byte) *big.Int {
	r := make([]byte, len(b))
	for i := range b {
		r[len(b)-1-i] = b[i]
	}
	return new(big.Int).SetBytes(r)
}

func poly1305(key, msg []byte) []byte {
	rb := append([]byte(nil), key[:16]...)
	for _, i := range []int{3, 7, 11, 15} {
		rb[i] &= 15
	}
	for _, i := range []int{4, 8, 12} {
		rb[i] &= 252
	}
	r := leInt(rb)
	p := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 130), big.NewInt(5))
	acc := new(big.Int)
	for i := 0; i < len(msg); i += 16 {
		blk := append([]byte(nil), msg[i:min(i+16, len(msg))]...)
		acc.Add(acc, leInt(append(blk, 1)))
		acc.Mul(acc, r)
		acc.Mod(acc, p)
	}
	acc.Add(acc, leInt(key[16:32]))
	be := acc.FillBytes(make([]byte, 32))
	out := make([]byte, 16)
	for i := range out {
		out[i] = be[31-i]
	}
	return out
}

func chachaTag(key, nonce, ct, aad []byte) []byte {
	var m []byte
	pad := func(b []byte) {
		m = append(m, b...)
		m = append(m, make([]byte, (16-len(b)%16)%16)...)
	}
	pad(aad)
	pad(ct)
	m = binary.LittleEndian.AppendUint64(m, uint64(len(aad)))
	m = binary.LittleEndian.AppendUint64(m, uint64(len(ct)))
	return poly1305(chachaBlock(key, 0, nonce)[:32], m)
}

// ChachaSeal is crypto's chacha20_poly1305 seal: the ciphertext and its tag.
func ChachaSeal(key, nonce, pt, aad []byte) []byte {
	ct := chachaXor(key, 1, nonce, pt)
	return append(ct, chachaTag(key, nonce, ct, aad)...)
}

// ChachaOpen is the open: the plaintext and true, or nil and false.
func ChachaOpen(key, nonce, sealed, aad []byte) ([]byte, bool) {
	if len(sealed) < 16 {
		return nil, false
	}
	n := len(sealed) - 16
	ct := sealed[:n]
	if subtle.ConstantTimeCompare(chachaTag(key, nonce, ct, aad), sealed[n:]) != 1 {
		return nil, false
	}
	return chachaXor(key, 1, nonce, ct), true
}

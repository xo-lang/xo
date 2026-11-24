package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	crand "crypto/rand"
	"encoding"
	"strconv"

	"golang.org/x/crypto/blake2b"
)

// Hash states (Go's MarshalBinary and UnmarshalBinary), the AES block and
// its CBC and CTR modes, raw ECDSA keys and Ed25519's 64 byte key.
func genExtra(g *gen) {
	// a state after a prefix: Xo's equals Go's; Go's resumed by Xo
	h := g.pick(hashNames)
	pre, more := g.bytes(g.length(300)), g.bytes(g.length(300))
	x := newHash(h)()
	x.Write(pre)
	if m, ok := x.(encoding.BinaryMarshaler); ok {
		st, err := m.MarshalBinary()
		g.add("MB", ans(st, err), h, hx(pre))
		if err == nil {
			x.Write(more)
			g.add("UB", hx(x.Sum(nil)), h, hx(st), hx(more))
			bad := flip(g.r, st)
			if g.r.IntN(2) == 0 {
				bad = st[:g.r.IntN(len(st))]
			}
			y := newHash(h)()
			if err := y.(encoding.BinaryUnmarshaler).UnmarshalBinary(bad); err != nil {
				g.add("UB", "E "+err.Error(), h, hx(bad), hx(more))
			}
		}
	} else {
		g.add("MB", "E", h, hx(pre))
	}
	// a keyed BLAKE2b's state: Go's text
	k, _ := blake2b.New(32, g.bytes(1+g.r.IntN(64)))
	_, err := k.(encoding.BinaryMarshaler).MarshalBinary()
	g.add("MBK", "E "+err.Error(), hx(g.bytes(1+g.r.IntN(64))))

	// AES: one block each way, CBC both ways, CTR
	key := g.bytes([]int{16, 24, 32}[g.r.IntN(3)])
	b, _ := aes.NewCipher(key)
	blk := g.bytes(16)
	enc := make([]byte, 16)
	b.Encrypt(enc, blk)
	g.add("AB", hx(enc), hx(key), hx(blk))
	iv := g.bytes(16)
	pt := g.bytes(16 * g.r.IntN(20))
	ct := make([]byte, len(pt))
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(ct, pt)
	g.add("CBC", hx(ct)+" "+hx(pt), hx(key), hx(iv), hx(pt), hx(ct))
	data := g.bytes(g.length(500))
	ctrOut := make([]byte, len(data))
	civ := g.bytes(16)
	if g.r.IntN(3) == 0 {
		for i := 8; i < 16; i++ {
			civ[i] = 0xff // the counter wraps
		}
	}
	cipher.NewCTR(b, civ).XORKeyStream(ctrOut, data)
	g.add("CTR", hx(ctrOut), hx(key), hx(civ), g.splits(len(data)), hx(data))
	if _, err := aes.NewCipher(g.bytes(15)); err != nil {
		g.add("ABK", "E "+err.Error(), hx(g.bytes(15)))
	}

	// raw ECDSA keys: the scalar and the point, and hostile ones
	name := g.pick([]string{"EcdsaP224", "EcdsaP256", "EcdsaP384", "EcdsaP521"})
	c := map[string]elliptic.Curve{"EcdsaP224": elliptic.P224(), "EcdsaP256": elliptic.P256(), "EcdsaP384": elliptic.P384(), "EcdsaP521": elliptic.P521()}[name]
	priv, _ := ecdsa.GenerateKey(c, crand.Reader)
	d, _ := priv.Bytes()
	switch g.r.IntN(4) {
	case 0:
		d = make([]byte, len(d))
	case 1:
		d = d[1:]
	case 2:
		d = append([]byte(nil), d...)
		for i := range d {
			d[i] = 0xff
		}
	}
	var out string
	if k, err := ecdsa.ParseRawPrivateKey(c, d); err != nil {
		out = "E " + err.Error()
	} else {
		pb, _ := k.PublicKey.Bytes()
		out = hx(pb)
	}
	g.add("ECK", out, name, hx(d))
	pub, _ := priv.PublicKey.Bytes()
	switch g.r.IntN(4) {
	case 0:
		pub = flip(g.r, pub)
	case 1:
		pub = pub[:len(pub)-1]
	case 2:
		pub = append([]byte{2}, pub[1:1+(len(pub)-1)/2]...)
	}
	if _, err := ecdsa.ParseUncompressedPublicKey(c, pub); err != nil {
		out = "E " + err.Error()
	} else {
		out = "ok"
	}
	g.add("ECP", out, name, hx(pub))

	// Ed25519 with Go's 64 byte private key
	seed := g.bytes(32)
	pk := ed25519.NewKeyFromSeed(seed)
	msg := g.bytes(g.length(200))
	g.add("E0", hx(ed25519.Sign(pk, msg)), hx(pk), hx(msg))
	_ = strconv.Itoa
}

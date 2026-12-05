// Command cryptoref answers Go's crypto for std/crypto's Go-reference
// property (task #1483). It reads CASES from stdin, one per line:
//
//	ID KIND HEX
//
// HEX is the case's input bytes; the answer is one line per ID:
//
//	ID ANSWER
//
// ANSWER is ASCII: hex lowercase for byte results, "true"/"false" for
// booleans, a decimal int for the constant time helpers, or "err TEXT"
// with Go's error text. KIND and its input layout:
//
//	digest       h(1) data                                  -> hex digest
//	hmac         h(1) klen(2) key msg                       -> hex MAC
//	chunks       h(1) n(1) len(2)*n data                    -> hex digest of the
//	                                                           writes, n chunks
//	ct           op(1) per op (see ctAnswer)                -> int or hex
//	ed_sign      seed(32) msg                               -> hex signature
//	ed_sign_with flags(1) clen(2) ctx seed(32) msg          -> hex signature
//	ed_verify    flags(1) clen(2) ctx seed(32) msg sig(64)  -> true/false
//	aead_seal    alg(1) klen(2) key nlen(2) nonce alen(2)
//	             aad plaintext                              -> hex sealed
//	ecdh_public  curve(1) klen(2) priv                      -> hex public key
//	ecdh_shared  curve(1) alen(2) a blen(2) b               -> hex shared secret
//	hkdf         h(1) slen(2) salt ilen(2) info n(2) secret -> hex key
//	pbkdf2       h(1) iter(4) klen(2) slen(2) salt password -> hex key
//
// h(1) is std/crypto's Hash enum order (0 Md5, 1 Sha1, 2 Sha224, 3
// Sha256, 4 Sha384, 5 Sha512, 6 Sha3_256, 7 Sha3_512, 8 Sha3_224, 9
// Sha3_384, 10 Sha512_224, 11 Sha512_256, 12 Blake2b_256, 13
// Blake2b_384, 14 Blake2b_512, 15 Keccak256, 16 Keccak512). flags(1):
// bit 0 prehashed (Ed25519ph), bit 1 a context follows. alg(1): 0
// AesGcm, 1 ChaCha20Poly1305, 2 Aes128CbcHmacSha256, 3
// XChaCha20Poly1305. curve(1): 0 X25519, 1 P256, 2 P384, 3 P521.
package main

import (
	"bufio"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"strings"

	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/pbkdf2"
	xsha3 "golang.org/x/crypto/sha3"
)

// cur reads big endian length prefixed fields; ok is false past the end.
type cur struct{ b []byte }

func (c *cur) u8() (byte, bool) {
	if len(c.b) < 1 {
		return 0, false
	}
	v := c.b[0]
	c.b = c.b[1:]
	return v, true
}

func (c *cur) u16() (int, bool) {
	if len(c.b) < 2 {
		return 0, false
	}
	v := int(binary.BigEndian.Uint16(c.b))
	c.b = c.b[2:]
	return v, true
}

func (c *cur) u32() (uint32, bool) {
	if len(c.b) < 4 {
		return 0, false
	}
	v := binary.BigEndian.Uint32(c.b)
	c.b = c.b[4:]
	return v, true
}

func (c *cur) take(n int) ([]byte, bool) {
	if n < 0 || len(c.b) < n {
		return nil, false
	}
	v := c.b[:n]
	c.b = c.b[n:]
	return v, true
}

func (c *cur) u64() (uint64, bool) {
	if len(c.b) < 8 {
		return 0, false
	}
	v := binary.BigEndian.Uint64(c.b)
	c.b = c.b[8:]
	return v, true
}

// newHash is std/crypto's Hash enum order.
func newHash(k byte) (hash.Hash, error) {
	switch k {
	case 0:
		return md5.New(), nil
	case 1:
		return sha1.New(), nil
	case 2:
		return sha256.New224(), nil
	case 3:
		return sha256.New(), nil
	case 4:
		return sha512.New384(), nil
	case 5:
		return sha512.New(), nil
	case 6:
		return sha3.New256(), nil
	case 7:
		return sha3.New512(), nil
	case 8:
		return sha3.New224(), nil
	case 9:
		return sha3.New384(), nil
	case 10:
		return sha512.New512_224(), nil
	case 11:
		return sha512.New512_256(), nil
	case 12:
		return blake2b.New256(nil)
	case 13:
		return blake2b.New384(nil)
	case 14:
		return blake2b.New512(nil)
	case 15:
		return xsha3.NewLegacyKeccak256(), nil
	case 16:
		return xsha3.NewLegacyKeccak512(), nil
	}
	return nil, fmt.Errorf("unknown hash %d", k)
}

// hashFunc is a constructor for std/crypto's Hash enum order: the
// consumers here (hmac, hkdf, pbkdf2) call it for a fresh hash each time.
func hashFunc(k byte) (func() hash.Hash, error) {
	if _, err := newHash(k); err != nil {
		return nil, err
	}
	return func() hash.Hash {
		h, _ := newHash(k)
		return h
	}, nil
}

func layout() string { return "err layout" }

func answer(kind string, in []byte) string {
	c := &cur{b: in}
	switch kind {
	case "digest":
		k, ok := c.u8()
		if !ok {
			return layout()
		}
		h, err := newHash(k)
		if err != nil {
			return "err " + err.Error()
		}
		_, _ = h.Write(c.b)
		return hex.EncodeToString(h.Sum(nil))
	case "hmac":
		k, ok := c.u8()
		if !ok {
			return layout()
		}
		n, ok := c.u16()
		if !ok {
			return layout()
		}
		key, ok := c.take(n)
		if !ok {
			return layout()
		}
		ctor, err := hashFunc(k)
		if err != nil {
			return "err " + err.Error()
		}
		m := hmac.New(ctor, key)
		_, _ = m.Write(c.b)
		return hex.EncodeToString(m.Sum(nil))
	case "chunks":
		return chunksAnswer(c)
	case "ct":
		return ctAnswer(c)
	case "ed_sign":
		seed, ok := c.take(32)
		if !ok {
			return layout()
		}
		priv := ed25519.NewKeyFromSeed(seed)
		return hex.EncodeToString(ed25519.Sign(priv, c.b))
	case "ed_sign_with":
		return edSignWith(c)
	case "ed_verify":
		return edVerify(c)
	case "aead_seal":
		return aeadAnswer(c)
	case "ecdh_public":
		return ecdhPublic(c)
	case "ecdh_shared":
		return ecdhShared(c)
	case "hkdf":
		return hkdfAnswer(c)
	case "pbkdf2":
		return pbkdf2Answer(c)
	}
	return "err unknown kind " + kind
}

func chunksAnswer(c *cur) string {
	k, ok := c.u8()
	if !ok {
		return layout()
	}
	n, ok := c.u8()
	if !ok {
		return layout()
	}
	lens := make([]int, 0, n)
	for i := 0; i < int(n); i++ {
		l, ok := c.u16()
		if !ok {
			return layout()
		}
		lens = append(lens, l)
	}
	data := c.b
	sum := 0
	for _, l := range lens {
		sum += l
	}
	if sum != len(data) {
		return "err layout: chunks do not cover the data"
	}
	h, err := newHash(k)
	if err != nil {
		return "err " + err.Error()
	}
	off := 0
	for _, l := range lens {
		_, _ = h.Write(data[off : off+l])
		off += l
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ctAnswer reads the constant time case: op(1), then its arguments.
func ctAnswer(c *cur) string {
	op, ok := c.u8()
	if !ok {
		return layout()
	}
	switch op {
	case 0: // ct_byte_eq: x(8) y(8), the low 8 bits each
		x, ok1 := c.u64()
		y, ok2 := c.u64()
		if !ok1 || !ok2 {
			return layout()
		}
		return fmt.Sprint(subtle.ConstantTimeByteEq(uint8(x), uint8(y)))
	case 1: // ct_eq: x(8) y(8), in Go's int32 range
		x, ok1 := c.u64()
		y, ok2 := c.u64()
		if !ok1 || !ok2 {
			return layout()
		}
		return fmt.Sprint(subtle.ConstantTimeEq(int32(x), int32(y)))
	case 2: // ct_select: v(8) x(8) y(8)
		v, ok1 := c.u64()
		x, ok2 := c.u64()
		y, ok3 := c.u64()
		if !ok1 || !ok2 || !ok3 {
			return layout()
		}
		return fmt.Sprint(subtle.ConstantTimeSelect(int(v), int(x), int(y)))
	case 3: // ct_copy: v(8) n(2) x n y n
		v, ok1 := c.u64()
		n, ok2 := c.u16()
		if !ok1 || !ok2 {
			return layout()
		}
		x, ok3 := c.take(n)
		if !ok3 {
			return layout()
		}
		y, ok4 := c.take(n)
		if !ok4 {
			return layout()
		}
		out := append([]byte(nil), x...)
		subtle.ConstantTimeCopy(int(v&1), out, y)
		return hex.EncodeToString(out)
	case 4: // ct_less_or_eq: x(8) y(8), in Go's range
		x, ok1 := c.u64()
		y, ok2 := c.u64()
		if !ok1 || !ok2 {
			return layout()
		}
		return fmt.Sprint(subtle.ConstantTimeLessOrEq(int(x), int(y)))
	case 5: // xor: xn(2) x xn yn(2) y yn, Go's XORBytes over the shorter
		xn, ok := c.u16()
		if !ok {
			return layout()
		}
		x, ok2 := c.take(xn)
		if !ok2 {
			return layout()
		}
		yn, ok3 := c.u16()
		if !ok3 {
			return layout()
		}
		y, ok4 := c.take(yn)
		if !ok4 {
			return layout()
		}
		n := len(x)
		if len(y) < n {
			n = len(y)
		}
		dst := make([]byte, n)
		subtle.XORBytes(dst, x, y)
		return hex.EncodeToString(dst)
	}
	return fmt.Sprintf("err unknown ct op %d", op)
}

func edOpts(flags byte, ctx []byte) *ed25519.Options {
	o := &ed25519.Options{Context: string(ctx)}
	if flags&1 != 0 {
		o.Hash = crypto.SHA512
	}
	return o
}

func edSignWith(c *cur) string {
	flags, ok := c.u8()
	if !ok {
		return layout()
	}
	n, ok := c.u16()
	if !ok {
		return layout()
	}
	ctx, ok := c.take(n)
	if !ok {
		return layout()
	}
	seed, ok := c.take(32)
	if !ok {
		return layout()
	}
	priv := ed25519.NewKeyFromSeed(seed)
	sig, err := priv.Sign(nil, c.b, edOpts(flags, ctx))
	if err != nil {
		return "err " + err.Error()
	}
	return hex.EncodeToString(sig)
}

func edVerify(c *cur) string {
	flags, ok := c.u8()
	if !ok {
		return layout()
	}
	n, ok := c.u16()
	if !ok {
		return layout()
	}
	ctx, ok := c.take(n)
	if !ok {
		return layout()
	}
	seed, ok := c.take(32)
	if !ok {
		return layout()
	}
	pub := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	rest := c.b
	if len(rest) < 64 {
		return layout()
	}
	msg, sig := rest[:len(rest)-64], rest[len(rest)-64:]
	err := ed25519.VerifyWithOptions(pub, msg, sig, edOpts(flags, ctx))
	if err == nil {
		return "true"
	}
	// the option errors (a wrong hash or context length) are Go's texts;
	// any other error is Go's invalid signature, which std reads as false
	if strings.HasPrefix(err.Error(), "ed25519: bad ") {
		return "err " + err.Error()
	}
	return "false"
}

func aeadAnswer(c *cur) string {
	alg, ok := c.u8()
	if !ok {
		return layout()
	}
	klen, ok := c.u16()
	if !ok {
		return layout()
	}
	key, ok := c.take(klen)
	if !ok {
		return layout()
	}
	nlen, ok := c.u16()
	if !ok {
		return layout()
	}
	nonce, ok := c.take(nlen)
	if !ok {
		return layout()
	}
	alen, ok := c.u16()
	if !ok {
		return layout()
	}
	aad, ok := c.take(alen)
	if !ok {
		return layout()
	}
	pt := c.b
	switch alg {
	case 0:
		block, err := aes.NewCipher(key)
		if err != nil {
			return "err " + err.Error()
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return "err " + err.Error()
		}
		if len(nonce) != gcm.NonceSize() {
			return fmt.Sprintf("err nonce size %d, want %d", len(nonce), gcm.NonceSize())
		}
		return hex.EncodeToString(gcm.Seal(nil, nonce, pt, aad))
	case 1:
		aead, err := chacha20poly1305.New(key)
		if err != nil {
			return "err " + err.Error()
		}
		if len(nonce) != aead.NonceSize() {
			return fmt.Sprintf("err nonce size %d, want %d", len(nonce), aead.NonceSize())
		}
		return hex.EncodeToString(aead.Seal(nil, nonce, pt, aad))
	case 2:
		out, err := cbcHMACSeal(key, nonce, pt, aad)
		if err != nil {
			return "err " + err.Error()
		}
		return hex.EncodeToString(out)
	case 3:
		aead, err := chacha20poly1305.NewX(key)
		if err != nil {
			return "err " + err.Error()
		}
		if len(nonce) != aead.NonceSize() {
			return fmt.Sprintf("err nonce size %d, want %d", len(nonce), aead.NonceSize())
		}
		return hex.EncodeToString(aead.Seal(nil, nonce, pt, aad))
	}
	return fmt.Sprintf("err unknown aead %d", alg)
}

// cbcHMACSeal is std/crypto's Aes128CbcHmacSha256 (JWE A128CBC-HS256):
// AES-128-CBC with PKCS#7 padding, then HMAC-SHA-256(aad || iv ||
// ciphertext || AL) cut to 16 bytes, AL the aad's length in bits big endian.
func cbcHMACSeal(key, iv, pt, aad []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("crypto/aes: invalid key size %d", len(key))
	}
	if len(iv) != 16 {
		return nil, fmt.Errorf("cipher: the nonce can't have zero length")
	}
	block, err := aes.NewCipher(key[16:])
	if err != nil {
		return nil, err
	}
	pad := 16 - len(pt)%16
	padded := make([]byte, len(pt)+pad)
	copy(padded, pt)
	for i := len(pt); i < len(padded); i++ {
		padded[i] = byte(pad)
	}
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)
	m := hmac.New(sha256.New, key[:16])
	_, _ = m.Write(aad)
	_, _ = m.Write(iv)
	_, _ = m.Write(ct)
	var al [8]byte
	binary.BigEndian.PutUint64(al[:], uint64(len(aad))*8)
	_, _ = m.Write(al[:])
	return append(ct, m.Sum(nil)[:16]...), nil
}

func ecdhCurve(k byte) (ecdh.Curve, error) {
	switch k {
	case 0:
		return ecdh.X25519(), nil
	case 1:
		return ecdh.P256(), nil
	case 2:
		return ecdh.P384(), nil
	case 3:
		return ecdh.P521(), nil
	}
	return nil, fmt.Errorf("unknown curve %d", k)
}

func ecdhPublic(c *cur) string {
	ck, ok := c.u8()
	if !ok {
		return layout()
	}
	n, ok := c.u16()
	if !ok {
		return layout()
	}
	kb, ok := c.take(n)
	if !ok {
		return layout()
	}
	curve, err := ecdhCurve(ck)
	if err != nil {
		return "err " + err.Error()
	}
	priv, err := curve.NewPrivateKey(kb)
	if err != nil {
		return "err " + err.Error()
	}
	return hex.EncodeToString(priv.PublicKey().Bytes())
}

func ecdhShared(c *cur) string {
	ck, ok := c.u8()
	if !ok {
		return layout()
	}
	an, ok := c.u16()
	if !ok {
		return layout()
	}
	a, ok := c.take(an)
	if !ok {
		return layout()
	}
	bn, ok := c.u16()
	if !ok {
		return layout()
	}
	b, ok := c.take(bn)
	if !ok {
		return layout()
	}
	curve, err := ecdhCurve(ck)
	if err != nil {
		return "err " + err.Error()
	}
	ka, err := curve.NewPrivateKey(a)
	if err != nil {
		return "err " + err.Error()
	}
	kbb, err := curve.NewPrivateKey(b)
	if err != nil {
		return "err " + err.Error()
	}
	shared, err := ka.ECDH(kbb.PublicKey())
	if err != nil {
		return "err " + err.Error()
	}
	return hex.EncodeToString(shared)
}

func hkdfAnswer(c *cur) string {
	k, ok := c.u8()
	if !ok {
		return layout()
	}
	sn, ok := c.u16()
	if !ok {
		return layout()
	}
	salt, ok := c.take(sn)
	if !ok {
		return layout()
	}
	in, ok := c.u16()
	if !ok {
		return layout()
	}
	info, ok := c.take(in)
	if !ok {
		return layout()
	}
	n, ok := c.u16()
	if !ok {
		return layout()
	}
	secret := c.b
	ctor, err := hashFunc(k)
	if err != nil {
		return "err " + err.Error()
	}
	out, err := hkdf.Key(ctor, secret, salt, string(info), int(n))
	if err != nil {
		return "err " + err.Error()
	}
	return hex.EncodeToString(out)
}

func pbkdf2Answer(c *cur) string {
	k, ok := c.u8()
	if !ok {
		return layout()
	}
	iter, ok := c.u32()
	if !ok {
		return layout()
	}
	klen, ok := c.u16()
	if !ok {
		return layout()
	}
	sn, ok := c.u16()
	if !ok {
		return layout()
	}
	salt, ok := c.take(sn)
	if !ok {
		return layout()
	}
	h, err := hashFunc(k)
	if err != nil {
		return "err " + err.Error()
	}
	out := pbkdf2.Key(c.b, salt, int(iter), int(klen), h)
	return hex.EncodeToString(out)
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for {
		line, err := in.ReadString('\n')
		if len(line) == 0 && err != nil {
			if err != io.EOF {
				fmt.Fprintln(os.Stderr, err)
			}
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if len(line) == 0 {
			continue
		}
		fields := strings.SplitN(line, " ", 3)
		if len(fields) < 3 {
			fmt.Fprintf(out, "%s err layout\n", fields[0])
			continue
		}
		raw, decErr := hex.DecodeString(string(fields[2]))
		if decErr != nil {
			fmt.Fprintf(out, "%s err hex: %v\n", fields[0], decErr)
			continue
		}
		fmt.Fprintf(out, "%s %s\n", fields[0], answer(string(fields[1]), raw))
	}
}

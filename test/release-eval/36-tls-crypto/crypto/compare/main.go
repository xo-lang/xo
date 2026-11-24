// The Go side of the std/crypto, std/hpke, std/bcrypt and std/otp stage.
//
//	compare gen DIR N    writes DIR/cases.txt (`id KIND args`, hex fields,
//	                     "-" for empty) and DIR/expect.txt (`id answer`)
//	compare check DIR    reads DIR/cases.txt, expect.txt and xo.txt (Xo's
//	                     `id answer` lines), verifies the outputs Xo made
//	                     with randomness (kinds in randomKinds), and prints
//	                     PASS/FAIL lines; the exit status is the FAIL count
//
// Answers: hex, "-" for empty bytes, "true"/"false", "E <text>" for an
// error (Go's text where Xo promises it), "FAULT:msg" for a fault. Differences the
// spec documents are in spec.go.
package main

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/hpke"
	"crypto/md5"
	"crypto/mlkem"
	"crypto/pbkdf2"
	crand "crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"hash"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/chacha20poly1305"
	xsha3 "golang.org/x/crypto/sha3"
)

// ---------------------------------------------------------------------------
// encodings

func hx(b []byte) string {
	if len(b) == 0 {
		return "-"
	}
	return hex.EncodeToString(b)
}

func unhx(s string) []byte {
	if s == "-" {
		return nil
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		panic("bad hex " + s)
	}
	return b
}

func ans(b []byte, err error) string {
	if err != nil {
		return "E " + err.Error()
	}
	return hx(b)
}

func tf(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// ---------------------------------------------------------------------------
// hashes, by Xo's crypto.Hash names

var hashNames = []string{"Md5", "Sha1", "Sha224", "Sha256", "Sha384", "Sha512", "Sha3_256", "Sha3_512", "Sha3_224", "Sha3_384", "Sha512_224", "Sha512_256", "Blake2b_256", "Blake2b_384", "Blake2b_512", "Keccak256", "Keccak512"}

func mustB2(n int) func() hash.Hash {
	return func() hash.Hash {
		h, err := blake2b.New(n, nil)
		if err != nil {
			panic(err)
		}
		return h
	}
}

func newHash(name string) func() hash.Hash {
	switch name {
	case "Md5":
		return md5.New
	case "Sha1":
		return sha1.New
	case "Sha224":
		return sha256.New224
	case "Sha256":
		return sha256.New
	case "Sha384":
		return sha512.New384
	case "Sha512":
		return sha512.New
	case "Sha3_256":
		return func() hash.Hash { return sha3.New256() }
	case "Sha3_512":
		return func() hash.Hash { return sha3.New512() }
	case "Sha3_224":
		return func() hash.Hash { return sha3.New224() }
	case "Sha3_384":
		return func() hash.Hash { return sha3.New384() }
	case "Sha512_224":
		return sha512.New512_224
	case "Sha512_256":
		return sha512.New512_256
	case "Blake2b_256":
		return mustB2(32)
	case "Blake2b_384":
		return mustB2(48)
	case "Blake2b_512":
		return mustB2(64)
	case "Keccak256":
		return xsha3.NewLegacyKeccak256
	case "Keccak512":
		return xsha3.NewLegacyKeccak512
	}
	panic("hash " + name)
}

// Go's crypto.Hash for the name; 0 for legacy Keccak, which has none.
func cryptoHash(name string) crypto.Hash {
	return map[string]crypto.Hash{"Md5": crypto.MD5, "Sha1": crypto.SHA1, "Sha224": crypto.SHA224, "Sha256": crypto.SHA256, "Sha384": crypto.SHA384, "Sha512": crypto.SHA512, "Sha3_256": crypto.SHA3_256, "Sha3_512": crypto.SHA3_512, "Sha3_224": crypto.SHA3_224, "Sha3_384": crypto.SHA3_384, "Sha512_224": crypto.SHA512_224, "Sha512_256": crypto.SHA512_256, "Blake2b_256": crypto.BLAKE2b_256, "Blake2b_384": crypto.BLAKE2b_384, "Blake2b_512": crypto.BLAKE2b_512}[name]
}

func digest(name string, data []byte) []byte {
	h := newHash(name)()
	h.Write(data)
	return h.Sum(nil)
}

// ---------------------------------------------------------------------------
// the generator

type gen struct {
	r      *rand.Rand
	cases  *bufio.Writer
	expect *bufio.Writer
	n      int
	kinds  map[string]int
}

// add writes one case; answer "" is a kind whose output Go checks (check).
func (g *gen) add(kind string, answer string, args ...string) {
	g.n++
	g.kinds[kind]++
	fmt.Fprintf(g.cases, "%d %s %s\n", g.n, kind, strings.Join(args, " "))
	if answer != "" {
		fmt.Fprintf(g.expect, "%d %s\n", g.n, answer)
	}
}

func (g *gen) bytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(g.r.UintN(256))
	}
	return b
}

// a length biased to block edges
func (g *gen) length(max int) int {
	edges := []int{0, 1, 3, 15, 16, 17, 31, 32, 33, 55, 56, 57, 63, 64, 65, 71, 72, 73, 103, 104, 111, 112, 127, 128, 129, 135, 136, 137, 143, 144, 145, 167, 168, 169, 255, 256, 1000}
	if g.r.IntN(3) == 0 {
		return g.r.IntN(max + 1)
	}
	return edges[g.r.IntN(len(edges))]
}

func (g *gen) splits(total int) string {
	var parts []string
	left := total
	for left > 0 {
		k := 1 + g.r.IntN(min(left, 1+g.r.IntN(200)))
		parts = append(parts, strconv.Itoa(k))
		left -= k
	}
	if len(parts) == 0 {
		return "0"
	}
	return strings.Join(parts, ",")
}

func flip(r *rand.Rand, b []byte) []byte {
	c := append([]byte(nil), b...)
	if len(c) == 0 {
		return []byte{1}
	}
	i := r.IntN(len(c))
	c[i] ^= 1 << r.IntN(8)
	return c
}

func (g *gen) pick(xs []string) string { return xs[g.r.IntN(len(xs))] }

func main() {
	switch os.Args[1] {
	case "gen":
		n, _ := strconv.Atoi(os.Args[3])
		genAll(os.Args[2], n)
	case "check":
		os.Exit(check(os.Args[2]))
	default:
		panic("usage")
	}
}

func genAll(dir string, n int) {
	cf, _ := os.Create(filepath.Join(dir, "cases.txt"))
	ef, _ := os.Create(filepath.Join(dir, "expect.txt"))
	g := &gen{r: rand.New(rand.NewPCG(36, uint64(n))), cases: bufio.NewWriter(cf), expect: bufio.NewWriter(ef), kinds: map[string]int{}}
	known(g)
	for range n {
		genHash(g)
	}
	for range n / 2 {
		genAead(g)
		genKdf(g)
		genEd(g)
		genEcdh(g)
		genOtp(g)
		genUri(g)
		genExtra(g)
	}
	keys := makeKeys()
	for range n / 4 {
		genRsa(g, keys)
		genEcdsa(g, keys)
	}
	for range max(n/20, 2) {
		genMlkem(g)
	}
	genHpke(g, max(n/30, 1))
	genBcrypt(g, max(n/15, 4))
	g.cases.Flush()
	g.expect.Flush()
	var ks []string
	for k, v := range g.kinds {
		ks = append(ks, fmt.Sprintf("%s:%d", k, v))
	}
	sort.Strings(ks)
	fmt.Printf("%d cases: %s\n", g.n, strings.Join(ks, " "))
}

// Known answers from the RFCs (the expected values are the RFCs', and Go
// must agree, which check also confirms).
func known(g *gen) {
	type kat struct {
		kind, answer string
		args         []string
	}
	abc := hx([]byte("abc"))
	kats := []kat{
		// RFC 7693 appendix A: BLAKE2b-512("abc")
		{"H", "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923", []string{"Blake2b_512", abc}},
		// Keccak-256("") (Ethereum)
		{"H", "c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470", []string{"Keccak256", "-"}},
		// FIPS 202: SHA3-256("abc")
		{"H", "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532", []string{"Sha3_256", abc}},
		// RFC 4231 test case 2: HMAC-SHA-256("Jefe", "what do ya want for nothing?")
		{"HM", "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843", []string{"Sha256", hx([]byte("Jefe")), hx([]byte("what do ya want for nothing?"))}},
		// RFC 6070: PBKDF2-HMAC-SHA1("password", "salt", 4096, 20)
		{"PB", "4b007901b765489abead49d926f721d065a429c1", []string{"Sha1", hx([]byte("password")), hx([]byte("salt")), "4096", "20"}},
		// RFC 5869 test case 1 (HKDF-SHA256)
		{"HK", "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865", []string{"Sha256", "0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b", "000102030405060708090a0b0c", "f0f1f2f3f4f5f6f7f8f9", "42"}},
	}
	// RFC 4226 appendix D: HOTP of "12345678901234567890", counters 0..9
	hotpWant := []string{"755224", "287082", "359152", "969429", "338314", "254676", "287922", "162583", "399871", "520489"}
	sec := hx([]byte("12345678901234567890"))
	for i, w := range hotpWant {
		kats = append(kats, kat{"HO", w, []string{sec, strconv.Itoa(i), "6", "Sha1", "Decimal"}})
	}
	// RFC 6238 appendix B (8 digits; the SHA-256 and SHA-512 seeds are 32
	// and 64 bytes)
	s256 := hx([]byte("12345678901234567890123456789012"))
	s512 := hx([]byte("1234567890123456789012345678901234567890123456789012345678901234"))
	for _, v := range []struct {
		t       int64
		a, b, c string
	}{{59, "94287082", "46119246", "90693936"}, {1111111109, "07081804", "68084774", "25091201"}, {1111111111, "14050471", "67062674", "99943326"}, {1234567890, "89005924", "91819424", "93441116"}, {2000000000, "69279037", "90698825", "38618901"}, {20000000000, "65353130", "77737706", "47863826"}} {
		t := strconv.FormatInt(v.t, 10)
		kats = append(kats, kat{"TO", v.a, []string{sec, t, "30", "8", "Sha1", "Decimal"}}, kat{"TO", v.b, []string{s256, t, "30", "8", "Sha256", "Decimal"}}, kat{"TO", v.c, []string{s512, t, "30", "8", "Sha512", "Decimal"}})
	}
	for _, k := range kats {
		// Go must agree with the RFC
		if got := goAnswer(k.kind, k.args); got != k.answer {
			panic(fmt.Sprintf("Go disagrees with the RFC: %s %v: %s", k.kind, k.args, got))
		}
		g.add(k.kind, k.answer, k.args...)
	}
}

// goAnswer computes the answer of the deterministic kinds known() uses.
func goAnswer(kind string, a []string) string {
	switch kind {
	case "H":
		return hx(digest(a[0], unhx(a[1])))
	case "HM":
		m := hmac.New(newHash(a[0]), unhx(a[1]))
		m.Write(unhx(a[2]))
		return hx(m.Sum(nil))
	case "PB":
		it, _ := strconv.Atoi(a[3])
		n, _ := strconv.Atoi(a[4])
		return ans(pbkdf2.Key(newHash(a[0]), string(unhx(a[1])), unhx(a[2]), it, n))
	case "HK":
		n, _ := strconv.Atoi(a[4])
		return ans(hkdf.Key(newHash(a[0]), unhx(a[1]), unhx(a[2]), string(unhx(a[3])), n))
	case "HO":
		c, _ := strconv.ParseUint(a[1], 10, 64)
		d, _ := strconv.Atoi(a[2])
		code, err := hotp.GenerateCodeCustom(b32(unhx(a[0])), c, hotp.ValidateOpts{Digits: otp.Digits(d), Algorithm: otpAlg(a[3]), Encoder: otpEnc(a[4])})
		if err != nil {
			return "E " + err.Error()
		}
		return code
	case "TO":
		t, _ := strconv.ParseInt(a[1], 10, 64)
		p, _ := strconv.Atoi(a[2])
		d, _ := strconv.Atoi(a[3])
		code, err := totp.GenerateCodeCustom(b32(unhx(a[0])), time.Unix(t, 0), totp.ValidateOpts{Period: uint(p), Digits: otp.Digits(d), Algorithm: otpAlg(a[4]), Encoder: otpEnc(a[5])})
		if err != nil {
			return "E " + err.Error()
		}
		return code
	}
	panic(kind)
}

// ---- hashes

func genHash(g *gen) {
	h := g.pick(hashNames)
	data := g.bytes(g.length(3000))
	g.add("H", hx(digest(h, data)), h, hx(data))
	key := g.bytes(g.length(300))
	m := hmac.New(newHash(h), key)
	m.Write(data)
	g.add("HM", hx(m.Sum(nil)), h, hx(key), hx(data))
	// streaming: sum, written, block size, size
	x := newHash(h)()
	x.Write(data)
	g.add("HS", fmt.Sprintf("%s %d %d %d", hx(x.Sum(nil)), len(data), x.BlockSize(), x.Size()), h, g.splits(len(data)), hx(data))
	g.add("HMS", hx(m.Sum(nil)), h, hx(key), g.splits(len(data)), hx(data))
	// blake2b of any size and key (sizes and keys out of range included)
	size := g.r.IntN(70)
	if g.r.IntN(4) == 0 {
		size = []int{32, 48, 64}[g.r.IntN(3)]
	}
	bkey := g.bytes(g.r.IntN(70))
	if g.r.IntN(3) == 0 {
		bkey = nil
	}
	b, err := blake2b.New(size, bkey)
	if err != nil {
		g.add("B2", "E "+err.Error(), strconv.Itoa(size), hx(bkey), hx(data))
	} else {
		b.Write(data)
		g.add("B2", hx(b.Sum(nil)), strconv.Itoa(size), hx(bkey), hx(data))
	}
	// BLAKE2Xb: a size (or unknown), read in pieces
	xsize := []int{0, 1, 32, 64, 65, 200, 1000, g.r.IntN(3000)}[g.r.IntN(8)]
	var xkey []byte
	if g.r.IntN(2) == 0 {
		xkey = g.bytes(g.r.IntN(66))
	}
	want := xsize
	if xsize == 0 {
		want = 700
	}
	readTotal := want + g.r.IntN(3)*30
	reads := g.splits(readTotal)
	xo, err := blake2b.NewXOF(uint32(xsize), xkey)
	if err != nil {
		g.add("BX", "E "+err.Error(), strconv.Itoa(xsize), hx(xkey), reads, hx(data))
	} else {
		xo.Write(data)
		var out []string
		for _, p := range strings.Split(reads, ",") {
			k, _ := strconv.Atoi(p)
			buf := make([]byte, k)
			n, err := xo.Read(buf)
			if err != nil && n == 0 {
				out = append(out, "EOF")
				continue
			}
			out = append(out, hx(buf[:n]))
		}
		g.add("BX", strings.Join(out, ","), strconv.Itoa(xsize), hx(xkey), reads, hx(data))
	}
	// SHAKE and cSHAKE, read in pieces
	var nn, ss []byte
	if g.r.IntN(2) == 0 {
		nn = g.bytes(g.r.IntN(40))
		ss = g.bytes(g.r.IntN(200))
	}
	bits := g.pick([]string{"128", "256"})
	var sh *sha3.SHAKE
	if bits == "128" {
		sh = sha3.NewCSHAKE128(nn, ss)
	} else {
		sh = sha3.NewCSHAKE256(nn, ss)
	}
	sh.Write(data)
	reads = g.splits(1 + g.r.IntN(500))
	var out []string
	for _, p := range strings.Split(reads, ",") {
		k, _ := strconv.Atoi(p)
		buf := make([]byte, k)
		sh.Read(buf)
		out = append(out, hx(buf))
	}
	g.add("SH", strings.Join(out, ","), bits, hx(nn), hx(ss), reads, hx(data))
	k := g.r.IntN(300)
	if bits == "128" {
		g.add("SS", hx(sha3.SumSHAKE128(data, k)), bits, strconv.Itoa(k), hx(data))
	} else {
		g.add("SS", hx(sha3.SumSHAKE256(data, k)), bits, strconv.Itoa(k), hx(data))
	}
}

// ---- AEADs

// cbcHS is RFC 7518 5.2.3's AES_128_CBC_HMAC_SHA_256 (JWE A128CBC-HS256).
type cbcHS struct{ key []byte }

func (c cbcHS) seal(iv, pt, aad []byte) []byte {
	b, _ := aes.NewCipher(c.key[16:])
	p := 16 - len(pt)%16
	padded := append(append([]byte(nil), pt...), bytes.Repeat([]byte{byte(p)}, p)...)
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(ct, padded)
	return append(ct, c.tag(iv, ct, aad)...)
}

func (c cbcHS) tag(iv, ct, aad []byte) []byte {
	m := hmac.New(sha256.New, c.key[:16])
	m.Write(aad)
	m.Write(iv)
	m.Write(ct)
	al := make([]byte, 8)
	n := uint64(len(aad)) * 8
	for i := 7; i >= 0; i-- {
		al[i] = byte(n)
		n >>= 8
	}
	m.Write(al)
	return m.Sum(nil)[:16]
}

var errAuth = fmt.Errorf("cipher: message authentication failed")

func (c cbcHS) open(iv, sealed, aad []byte) ([]byte, error) {
	if len(sealed) < 32 || (len(sealed)-16)%16 != 0 {
		return nil, errAuth
	}
	ct, tag := sealed[:len(sealed)-16], sealed[len(sealed)-16:]
	if !hmac.Equal(tag, c.tag(iv, ct, aad)) {
		return nil, errAuth
	}
	b, _ := aes.NewCipher(c.key[16:])
	pt := make([]byte, len(ct))
	cipher.NewCBCDecrypter(b, iv).CryptBlocks(pt, ct)
	p := int(pt[len(pt)-1])
	if p < 1 || p > 16 {
		return nil, errAuth
	}
	for _, x := range pt[len(pt)-p:] {
		if int(x) != p {
			return nil, errAuth
		}
	}
	return pt[:len(pt)-p], nil
}

type aeadLike interface {
	seal(nonce, pt, aad []byte) []byte
	open(nonce, ct, aad []byte) ([]byte, error)
	nonceSize() int
}

type goAead struct{ a cipher.AEAD }

func (g goAead) seal(n, pt, aad []byte) []byte { return g.a.Seal(nil, n, pt, aad) }
func (g goAead) open(n, ct, aad []byte) ([]byte, error) {
	return g.a.Open(nil, n, ct, aad)
}
func (g goAead) nonceSize() int { return g.a.NonceSize() }

type cbcLike struct{ c cbcHS }

func (c cbcLike) seal(n, pt, aad []byte) []byte          { return c.c.seal(n, pt, aad) }
func (c cbcLike) open(n, ct, aad []byte) ([]byte, error) { return c.c.open(n, ct, aad) }
func (c cbcLike) nonceSize() int                         { return 16 }

// newAead is the Go AEAD for an algorithm name: AesGcm, ChaCha20Poly1305,
// XChaCha20Poly1305, Aes128CbcHmacSha256, GcmN<nonce size>, GcmT<tag size>.
func newAead(alg string, key []byte) (aeadLike, error) {
	switch {
	case alg == "AesGcm" || strings.HasPrefix(alg, "Gcm"):
		b, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		var a cipher.AEAD
		switch {
		case strings.HasPrefix(alg, "GcmN"):
			n, _ := strconv.Atoi(alg[4:])
			a, err = cipher.NewGCMWithNonceSize(b, n)
		case strings.HasPrefix(alg, "GcmT"):
			n, _ := strconv.Atoi(alg[4:])
			a, err = cipher.NewGCMWithTagSize(b, n)
		default:
			a, err = cipher.NewGCM(b)
		}
		if err != nil {
			return nil, err
		}
		return goAead{a}, nil
	case alg == "ChaCha20Poly1305":
		a, err := chacha20poly1305.New(key)
		if err != nil {
			return nil, err
		}
		return goAead{a}, nil
	case alg == "XChaCha20Poly1305":
		a, err := chacha20poly1305.NewX(key)
		if err != nil {
			return nil, err
		}
		return goAead{a}, nil
	case alg == "Aes128CbcHmacSha256":
		if len(key) != 32 {
			return nil, fmt.Errorf("bad key")
		}
		return cbcLike{cbcHS{key}}, nil
	}
	panic(alg)
}

func genAead(g *gen) {
	alg := g.pick([]string{"AesGcm", "ChaCha20Poly1305", "XChaCha20Poly1305", "Aes128CbcHmacSha256", "GcmN", "GcmT"})
	klen := 32
	switch alg {
	case "AesGcm", "GcmN", "GcmT":
		klen = []int{16, 24, 32}[g.r.IntN(3)]
	}
	if alg == "GcmN" {
		alg = fmt.Sprintf("GcmN%d", []int{1, 8, 12, 16, 24, 64}[g.r.IntN(6)])
	}
	if alg == "GcmT" {
		alg = fmt.Sprintf("GcmT%d", 12+g.r.IntN(5))
	}
	if g.r.IntN(15) == 0 {
		// a key of a wrong length: the verdict (Xo's own text)
		klen = []int{0, 15, 31, 33}[g.r.IntN(4)]
		_, err := newAead(alg, g.bytes(klen))
		v := "ok"
		if err != nil {
			v = "E"
		}
		g.add("AK", v, alg, hx(g.bytes(klen)))
		return
	}
	key := g.bytes(klen)
	a, err := newAead(alg, key)
	if err != nil {
		panic(err)
	}
	nonce := g.bytes(a.nonceSize())
	aad := g.bytes(g.length(100))
	pt := g.bytes(g.length(600))
	sealed := a.seal(nonce, pt, aad)
	g.add("AS", hx(sealed), alg, hx(key), hx(nonce), hx(aad), hx(pt))
	g.add("AO", hx(pt), alg, hx(key), hx(nonce), hx(aad), hx(sealed))
	// a tampered message: one bit of the sealed bytes, the aad or the
	// nonce, or cut short
	var tn, ta, ts = nonce, aad, sealed
	switch g.r.IntN(5) {
	case 0, 1:
		ts = flip(g.r, sealed)
	case 2:
		ta = flip(g.r, aad)
	case 3:
		tn = flip(g.r, nonce)
	case 4:
		ts = sealed[:g.r.IntN(len(sealed))]
	}
	_, err = a.open(tn, ts, ta)
	if err == nil {
		panic("tampered message opened")
	}
	// std/crypto's AeadErr is one text for every failure (spec 11, AeadErr)
	g.add("AO", "E cipher: message authentication failed", alg, hx(key), hx(tn), hx(ta), hx(ts))
}

// ---- PBKDF2 and HKDF

func genKdf(g *gen) {
	h := g.pick(hashNames)
	pw := g.bytes(g.length(150))
	salt := g.bytes(g.length(40))
	it := []int{-1, 0, 1, 2, 7, 100, 1000, g.r.IntN(3000)}[g.r.IntN(8)]
	n := []int{-1, 0, 1, 16, 31, 32, 33, 64, 65, 100, 200}[g.r.IntN(11)]
	g.add("PB", ans(pbkdf2.Key(newHash(h), string(pw), salt, it, n)), h, hx(pw), hx(salt), strconv.Itoa(it), strconv.Itoa(n))
	secret := g.bytes(g.length(100))
	prk, err := hkdf.Extract(newHash(h), secret, salt)
	g.add("HE", ans(prk, err), h, hx(secret), hx(salt))
	info := g.bytes(g.length(80))
	size := newHash(h)().Size()
	m := []int{0, 1, size, size + 1, 255 * size, g.r.IntN(5 * size)}[g.r.IntN(6)]
	g.add("HX", ans(hkdf.Expand(newHash(h), prk, string(info), m)), h, hx(prk), hx(info), strconv.Itoa(m))
	g.add("HK", ans(hkdf.Key(newHash(h), secret, salt, string(info), m)), h, hx(secret), hx(salt), hx(info), strconv.Itoa(m))
}

// ---- Ed25519

// verify with options, as Xo answers: true, false, or Go's text for a
// hash or context of a wrong length
func edVerify(pub, msg, sig []byte, opts *ed25519.Options) (out string) {
	defer func() {
		if recover() != nil {
			out = "false" // a key of a wrong length panics in Go
		}
	}()
	err := ed25519.VerifyWithOptions(pub, msg, sig, opts)
	if err == nil {
		return "true"
	}
	if err.Error() == "ed25519: invalid signature" {
		return "false"
	}
	return "E " + err.Error()
}

func genEd(g *gen) {
	seed := g.bytes(32)
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	msg := g.bytes(g.length(300))
	sig := ed25519.Sign(priv, msg)
	g.add("E0", hx(sig), hx(seed), hx(msg))
	g.add("E0K", hx(pub)+" "+hx(priv), hx(seed))
	g.add("EV0", "true", hx(pub), hx(msg), hx(sig))
	g.add("EV0", tf(ed25519.Verify(pub, msg, flip(g.r, sig))), hx(pub), hx(msg), hx(flip(g.r, sig)))
	// Ed25519ph and Ed25519ctx
	ph := g.r.IntN(2) == 0
	ctx := g.bytes([]int{0, 0, 1, 16, 255, 256}[g.r.IntN(6)])
	m := msg
	if ph {
		s := sha512.Sum512(msg)
		m = s[:]
		if g.r.IntN(6) == 0 {
			m = g.bytes(g.r.IntN(70))
		}
	}
	opts := &ed25519.Options{Context: string(ctx)}
	if ph {
		opts.Hash = crypto.SHA512
	}
	psig, err := priv.Sign(nil, m, opts)
	phs := tf(ph)
	g.add("ES", ans(psig, err), hx(seed), hx(m), phs, hx(ctx))
	if err == nil {
		g.add("EV", edVerify(pub, m, psig, opts), hx(pub), hx(m), hx(psig), phs, hx(ctx))
		// another context, the other mode, a flipped bit, a short key
		ctx2 := flip(g.r, ctx)
		o2 := &ed25519.Options{Context: string(ctx2), Hash: opts.Hash}
		g.add("EV", edVerify(pub, m, psig, o2), hx(pub), hx(m), hx(psig), phs, hx(ctx2))
		fs := flip(g.r, psig)
		g.add("EV", edVerify(pub, m, fs, opts), hx(pub), hx(m), hx(fs), phs, hx(ctx))
		g.add("EV", edVerify(pub[:31], m, psig, opts), hx(pub[:31]), hx(m), hx(psig), phs, hx(ctx))
	}
}

// ---- ECDH

var curves = map[string]ecdh.Curve{"X25519": ecdh.X25519(), "P256": ecdh.P256(), "P384": ecdh.P384(), "P521": ecdh.P521()}

func genEcdh(g *gen) {
	name := g.pick([]string{"X25519", "P256", "P384", "P521"})
	c := curves[name]
	a, _ := c.GenerateKey(crand.Reader)
	b, _ := c.GenerateKey(crand.Reader)
	priv := a.Bytes()
	peer := b.PublicKey().Bytes()
	switch g.r.IntN(4) {
	case 0: // a hostile peer key
		switch g.r.IntN(6) {
		case 0:
			peer = flip(g.r, peer)
		case 1:
			peer = peer[:len(peer)-1]
		case 2:
			peer = make([]byte, len(peer)) // zero: X25519's low order point, NIST's bad prefix
		case 3:
			peer = []byte{0}
		case 4:
			if name != "X25519" {
				peer = append([]byte{2}, peer[1:1+(len(peer)-1)/2]...) // compressed
			} else {
				// a low order point (order 8)
				peer = unhx("e0eb7a7c3b41b8ae1656e3faf19fc46ada098deb9c32b1fd866205165f49b800")
			}
		case 5:
			peer = bytes.Repeat([]byte{0xff}, len(peer))
			if name != "X25519" {
				peer[0] = 4
			}
		}
	case 1: // a hostile private key
		switch g.r.IntN(3) {
		case 0:
			priv = priv[:len(priv)-1]
		case 1:
			priv = make([]byte, len(priv))
		case 2:
			priv = bytes.Repeat([]byte{0xff}, len(priv))
		}
	}
	var out string
	if pk, err := c.NewPrivateKey(priv); err != nil {
		out = "E " + err.Error()
	} else if pp, err := c.NewPublicKey(peer); err != nil {
		out = "E " + err.Error()
	} else if sh, err := pk.ECDH(pp); err != nil {
		out = "E " + err.Error()
	} else {
		out = hx(sh) + " " + hx(pk.PublicKey().Bytes())
	}
	g.add("DH", out, name, hx(priv), hx(peer))
}

// ---- ML-KEM

func genMlkem(g *gen) {
	seed := g.bytes(64)
	p := g.pick([]string{"Mlkem768", "Mlkem1024"})
	var ek, ct, ss []byte
	var dec func([]byte) ([]byte, error)
	if p == "Mlkem768" {
		dk, _ := mlkem.NewDecapsulationKey768(seed)
		ek = dk.EncapsulationKey().Bytes()
		ss, ct = dk.EncapsulationKey().Encapsulate()
		dec = dk.Decapsulate
	} else {
		dk, _ := mlkem.NewDecapsulationKey1024(seed)
		ek = dk.EncapsulationKey().Bytes()
		ss, ct = dk.EncapsulationKey().Encapsulate()
		dec = dk.Decapsulate
	}
	g.add("MK", hx(ek)+" "+hx(ss), p, hx(seed), hx(ct))
	// another ciphertext: implicit rejection gives Go's pseudorandom key
	bad := flip(g.r, ct)
	g.add("MK", hx(ek)+" "+ans(dec(bad)), p, hx(seed), hx(bad))
	short := ct[:len(ct)-1]
	g.add("MK", hx(ek)+" "+ans(dec(short)), p, hx(seed), hx(short))
	// Xo encapsulates to the key; Go decapsulates (check)
	g.add("MKE", "", p, hx(seed))
	// encapsulation keys: Go's verdict on a hostile encoding
	bk := append([]byte(nil), ek...)
	switch g.r.IntN(3) {
	case 0:
		bk[g.r.IntN(len(bk)-32)] = 0xff // a coefficient past q, likely
		bk[g.r.IntN(len(bk)-32)|1] = 0xff
	case 1:
		bk = bk[:len(bk)-1]
	case 2:
		bk = flip(g.r, bk)
	}
	var err error
	if p == "Mlkem768" {
		_, err = mlkem.NewEncapsulationKey768(bk)
	} else {
		_, err = mlkem.NewEncapsulationKey1024(bk)
	}
	v := "ok"
	if err != nil {
		v = "E " + err.Error()
	}
	g.add("MEK", v, p, hx(bk))
}

// ---- RSA and ECDSA keys

type keys struct {
	rsa   []*rsa.PrivateKey
	ec    map[string]*ecdsa.PrivateKey
	edKey ed25519.PrivateKey
}

func makeKeys() keys {
	var k keys
	for _, bits := range []int{1024, 2048} {
		key, err := rsa.GenerateKey(crand.Reader, bits)
		if err != nil {
			panic(err)
		}
		k.rsa = append(k.rsa, key)
	}
	k.ec = map[string]*ecdsa.PrivateKey{}
	for name, c := range map[string]elliptic.Curve{"EcdsaP224": elliptic.P224(), "EcdsaP256": elliptic.P256(), "EcdsaP384": elliptic.P384(), "EcdsaP521": elliptic.P521()} {
		key, _ := ecdsa.GenerateKey(c, crand.Reader)
		k.ec[name] = key
	}
	return k
}

func pkcs8(k any) string {
	b, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		panic(err)
	}
	return hx(b)
}

func pkix(k any) string {
	b, err := x509.MarshalPKIXPublicKey(k)
	if err != nil {
		panic(err)
	}
	return hx(b)
}

// the hashes Go's rsa signs PKCS #1 v1.5 with (a DigestInfo prefix)
func pkcs1Hash(h string) bool {
	switch h {
	case "Blake2b_256", "Blake2b_384", "Blake2b_512", "Keccak256", "Keccak512":
		return false
	}
	return true
}

func genRsa(g *gen, k keys) {
	key := k.rsa[g.r.IntN(len(k.rsa))]
	priv, pub := pkcs8(key), pkix(&key.PublicKey)
	h := g.pick(hashNames)
	msg := g.bytes(g.length(500))
	d := digest(h, msg)
	// PKCS #1 v1.5: deterministic
	if pkcs1Hash(h) {
		sig, err := rsa.SignPKCS1v15(nil, key, cryptoHash(h), d)
		g.add("RS1", ans(sig, err), priv, h, hx(msg))
		if err == nil {
			g.add("RV1", "true", pub, h, hx(msg), hx(sig))
			fs := flip(g.r, sig)
			g.add("RV1", tf(rsa.VerifyPKCS1v15(&key.PublicKey, cryptoHash(h), d, fs) == nil), pub, h, hx(msg), hx(fs))
			g.add("RSD", hx(sig), priv, h, hx(d))
			g.add("RVD", "true", pub, h, hx(d), hx(sig))
		}
	} else {
		// no DigestInfo: Xo refuses too (verdict only)
		g.add("RS1", "E", priv, h, hx(msg))
	}
	// PKCS #1 v1.5 over raw bytes (crypto.Hash(0))
	raw := g.bytes(g.r.IntN(60))
	g.add("RSD", ans(rsa.SignPKCS1v15(nil, key, 0, raw)), priv, "-", hx(raw))
	// PSS: Go's signature verified by Xo; Xo's checked by Go
	if ch := cryptoHash(h); ch != 0 {
		salt := []int{rsa.PSSSaltLengthEqualsHash, rsa.PSSSaltLengthAuto, 0, 1, 20, 64}[g.r.IntN(6)]
		sig, err := rsa.SignPSS(crand.Reader, key, ch, d, &rsa.PSSOptions{SaltLength: salt})
		if err == nil {
			g.add("RVP", "true", pub, h, hx(msg), hx(sig))
			fs := flip(g.r, sig)
			g.add("RVP", "false", pub, h, hx(msg), hx(fs))
			// Xo's salt_len: -1 equals hash, 0 auto, else exact (Go's
			// PSSSaltLengthAuto is 0, EqualsHash -1: the same numbers)
			for _, vs := range []int{0, -1, salt} {
				err := rsa.VerifyPSS(&key.PublicKey, ch, d, sig, &rsa.PSSOptions{SaltLength: vs})
				g.add("RVPD", tf(err == nil), pub, h, hx(d), hx(sig), strconv.Itoa(vs))
			}
		}
		g.add("RSP", "", priv, h, hx(msg))
		g.add("RSPD", "", priv, h, hx(d), strconv.Itoa(salt))
	}
	// OAEP: decrypt Go's; Go decrypts Xo's
	mh := h
	if !strings.HasPrefix(h, "Keccak") && g.r.IntN(3) == 0 {
		mh = g.pick([]string{"Sha1", "Sha256", "Sha512"})
	}
	label := g.bytes(g.r.IntN(20))
	maxm := key.Size() - 2*newHash(h)().Size() - 2
	if maxm >= 0 && !strings.HasPrefix(h, "Keccak") {
		m := g.bytes(g.r.IntN(maxm + 1))
		ct, err := rsa.EncryptOAEPWithOptions(crand.Reader, &key.PublicKey, m, &rsa.OAEPOptions{Hash: cryptoHash(h), MGFHash: cryptoHash(mh), Label: label})
		if err != nil {
			panic(err)
		}
		g.add("RDO", hx(m), priv, h, hx(ct), hx(label), mh)
		g.add("RDO", "E crypto/rsa: decryption error", priv, h, hx(flip(g.r, ct)), hx(label), mh)
		g.add("REO", "", priv, pub, h, hx(m), hx(label), mh)
	}
	m := g.bytes(g.r.IntN(key.Size() - 11))
	ct, _ := rsa.EncryptPKCS1v15(crand.Reader, &key.PublicKey, m)
	g.add("RD1", hx(m), priv, hx(ct))
	g.add("RE1", "", priv, pub, hx(m))
}

func genEcdsa(g *gen, k keys) {
	names := []string{"EcdsaP224", "EcdsaP256", "EcdsaP384", "EcdsaP521"}
	name := g.pick(names)
	key := k.ec[name]
	priv, pub := pkcs8(key), pkix(&key.PublicKey)
	h := g.pick(hashNames)
	msg := g.bytes(g.length(300))
	d := digest(h, msg)
	sig, _ := ecdsa.SignASN1(crand.Reader, key, d)
	g.add("CV", "true", pub, h, hx(msg), hx(sig))
	fs := flip(g.r, sig)
	g.add("CV", tf(ecdsa.VerifyASN1(&key.PublicKey, d, fs)), pub, h, hx(msg), hx(fs))
	g.add("CVD", "true", pub, hx(d), hx(sig))
	// raw r || s, each the order's size
	r, s, _ := ecdsa.Sign(crand.Reader, key, d)
	size := (key.Curve.Params().BitSize + 7) / 8
	rs := append(r.FillBytes(make([]byte, size)), s.FillBytes(make([]byte, size))...)
	g.add("CVR", "true", pub, h, hx(msg), hx(rs))
	frs := flip(g.r, rs)
	fr := new(big.Int).SetBytes(frs[:size])
	fsv := new(big.Int).SetBytes(frs[size:])
	g.add("CVR", tf(ecdsa.Verify(&key.PublicKey, d, fr, fsv)), pub, h, hx(msg), hx(frs))
	// Xo signs; Go verifies (check)
	g.add("CS", "", priv, h, hx(msg))
	g.add("CSR", "", priv, h, hx(msg))
	g.add("CSD", "", priv, hx(d))
	// another key's signature
	other := k.ec[names[(indexOf(names, name)+1)%4]]
	osig, _ := ecdsa.SignASN1(crand.Reader, other, d)
	g.add("CV", "false", pub, h, hx(msg), hx(osig))
}

func indexOf(xs []string, x string) int {
	for i, y := range xs {
		if y == x {
			return i
		}
	}
	return -1
}

// ---- HPKE (Go 1.26 crypto/hpke)

var kemNames = []string{"DhkemP256", "DhkemP384", "DhkemP521", "DhkemX25519", "Mlkem768", "Mlkem1024", "Mlkem768X25519", "Mlkem768P256", "Mlkem1024P384"}
var kdfNames = []string{"HkdfSha256", "HkdfSha384", "HkdfSha512", "Shake128", "Shake256"}
var aeadNames = []string{"Aes128Gcm", "Aes256Gcm", "ChaCha20Poly1305", "ExportOnly"}

func kemOf(n string) hpke.KEM {
	switch n {
	case "DhkemP256":
		return hpke.DHKEM(ecdh.P256())
	case "DhkemP384":
		return hpke.DHKEM(ecdh.P384())
	case "DhkemP521":
		return hpke.DHKEM(ecdh.P521())
	case "DhkemX25519":
		return hpke.DHKEM(ecdh.X25519())
	case "Mlkem768":
		return hpke.MLKEM768()
	case "Mlkem1024":
		return hpke.MLKEM1024()
	case "Mlkem768X25519":
		return hpke.MLKEM768X25519()
	case "Mlkem768P256":
		return hpke.MLKEM768P256()
	case "Mlkem1024P384":
		return hpke.MLKEM1024P384()
	}
	panic(n)
}

func kdfOf(n string) hpke.KDF {
	return map[string]hpke.KDF{"HkdfSha256": hpke.HKDFSHA256(), "HkdfSha384": hpke.HKDFSHA384(), "HkdfSha512": hpke.HKDFSHA512(), "Shake128": hpke.SHAKE128(), "Shake256": hpke.SHAKE256()}[n]
}

func aeadOf(n string) hpke.AEAD {
	return map[string]hpke.AEAD{"Aes128Gcm": hpke.AES128GCM(), "Aes256Gcm": hpke.AES256GCM(), "ChaCha20Poly1305": hpke.ChaCha20Poly1305(), "ExportOnly": hpke.ExportOnly()}[n]
}

func genHpke(g *gen, rounds int) {
	for range rounds {
		for _, kn := range kemNames {
			for _, fn := range kdfNames {
				for _, an := range aeadNames {
					hpkeCase(g, kn, fn, an)
				}
			}
		}
	}
}

func hpkeCase(g *gen, kn, fn, an string) {
	kem, kdf, aead := kemOf(kn), kdfOf(fn), aeadOf(an)
	ikm := g.bytes(32 + g.r.IntN(40))
	priv, err := kem.DeriveKeyPair(ikm)
	if err != nil {
		panic(err)
	}
	pub := priv.PublicKey()
	pb, _ := priv.Bytes()
	info := g.bytes(g.r.IntN(40))
	enc, s, err := hpke.NewSender(pub, kdf, aead, info)
	if err != nil {
		panic(err)
	}
	aad := g.bytes(g.r.IntN(30))
	pt1, pt2 := g.bytes(g.r.IntN(200)), g.bytes(g.r.IntN(200))
	ct1, e1 := s.Seal(aad, pt1)
	ct2, _ := s.Seal(nil, pt2)
	ectx := g.bytes(g.r.IntN(30))
	elen := []int{0, 1, 32, 100, 65535, 65536}[g.r.IntN(6)]
	ex, eerr := s.Export(string(ectx), elen)
	// answer: public key, private key, the two plaintexts (or the
	// export-only error), the export
	var p1, p2 string
	if e1 != nil {
		p1, p2 = "E "+e1.Error(), "E "+e1.Error()
	} else {
		p1, p2 = hx(pt1), hx(pt2)
	}
	answer := strings.Join([]string{hx(pub.Bytes()), hx(pb), strings.ReplaceAll(p1, " ", "_"), strings.ReplaceAll(p2, " ", "_"), strings.ReplaceAll(ans(ex, eerr), " ", "_")}, " ")
	g.add("HP", answer, kn, fn, an, hx(ikm), hx(info), hx(enc), hx(aad), hx(ct1), hx(ct2), hx(ectx), strconv.Itoa(elen))
	// tampered: the second ciphertext, or the enc
	if e1 == nil {
		r, _ := hpke.NewRecipient(enc, priv, kdf, aead, info)
		r.Open(aad, ct1)
		bad := flip(g.r, ct2)
		_, err := r.Open(nil, bad)
		g.add("HPT", ans(nil, err), kn, fn, an, hx(ikm), hx(info), hx(enc), hx(aad), hx(ct1), hx(bad))
	}
	benc := flip(g.r, enc)
	if g.r.IntN(3) == 0 {
		benc = enc[:len(enc)-1]
	}
	var out string
	if r, err := hpke.NewRecipient(benc, priv, kdf, aead, info); err != nil {
		out = "E " + err.Error()
	} else if e1 != nil {
		out = "ok"
	} else {
		_, err := r.Open(aad, ct1)
		out = ans(nil, err)
	}
	g.add("HPE", out, kn, fn, an, hx(ikm), hx(info), hx(benc), hx(aad), hx(ct1))
	// one-shot Seal / Open
	if e1 == nil {
		one, _ := hpke.Seal(pub, kdf, aead, info, pt1)
		g.add("HPO", hx(pt1), kn, fn, an, hx(ikm), hx(info), hx(one))
	}
	// Xo seals to the key, Go opens (check)
	g.add("HPS", "", kn, fn, an, hx(ikm), hx(info), hx(aad), hx(pt1), hx(pt2), hx(ectx), "32")
}

// ---- bcrypt

func genBcrypt(g *gen, n int) {
	for i := range n {
		pwl := []int{0, 1, 8, 71, 72, 73, g.r.IntN(80)}[i%7]
		pw := g.bytes(pwl)
		cost := 4 + g.r.IntN(2)
		hs, err := bcrypt.GenerateFromPassword(pw, cost)
		if err != nil {
			g.add("BH", "", hx(pw), strconv.Itoa(cost))
			continue
		}
		h := string(hs)
		g.add("BC", "ok", hx([]byte(h)), hx(pw))
		g.add("BC", bcErr(bcrypt.CompareHashAndPassword(hs, flip(g.r, pw))), hx([]byte(h)), hx(flip(g.r, pw)))
		// hostile hashes: a changed character, a cut, another prefix,
		// version or cost, a salt or hash character outside the alphabet
		for range 4 {
			bad := []byte(h)
			switch g.r.IntN(8) {
			case 0:
				bad[g.r.IntN(len(bad))] = "$./aZ09x!"[g.r.IntN(9)]
			case 1:
				bad = bad[:g.r.IntN(len(bad))]
			case 2:
				bad[2] = "abcxyz$"[g.r.IntN(7)]
			case 3:
				bad[1] = "1234"[g.r.IntN(4)]
			case 4:
				// costs Go refuses, or cheap ones (a valid high cost would
				// take hours)
				c := []string{"00", "03", "06", "32", "99", "0a", "a5", "-1"}[g.r.IntN(8)]
				bad[4], bad[5] = c[0], c[1]
			case 5:
				bad[0] = 'x'
			case 6:
				bad[7+g.r.IntN(len(bad)-7)] = "!*=\x00\x7f"[g.r.IntN(5)]
			case 7:
				bad = append(bad, "abc$"[g.r.IntN(4)])
			}
			g.add("BC", bcErr(bcrypt.CompareHashAndPassword(bad, pw)), hx(bad), hx(pw))
			c, err := bcrypt.Cost(bad)
			if err != nil {
				g.add("BCC", bcErr(err), hx(bad))
			} else {
				g.add("BCC", strconv.Itoa(c), hx(bad))
			}
		}
		g.add("BH", "", hx(pw), strconv.Itoa(cost))
	}
	// costs out of range and too long a password
	g.add("BH", "", hx(g.bytes(73)), "4")
	g.add("BH", "", hx(g.bytes(10)), "32")
	g.add("BH", "", hx(g.bytes(10)), "3")
}

func bcErr(err error) string {
	if err == nil {
		return "ok"
	}
	return "E " + err.Error()
}

// ---- OTP (pquerna/otp)

func b32(b []byte) string { return base32.StdEncoding.EncodeToString(b) }

func otpAlg(n string) otp.Algorithm {
	return map[string]otp.Algorithm{"Sha1": otp.AlgorithmSHA1, "Sha256": otp.AlgorithmSHA256, "Sha512": otp.AlgorithmSHA512}[n]
}

func otpEnc(n string) otp.Encoder {
	if n == "Steam" {
		return otp.EncoderSteam
	}
	return otp.EncoderDefault
}

func genOtp(g *gen) {
	sec := g.bytes(g.r.IntN(70))
	alg := g.pick([]string{"Sha1", "Sha256", "Sha512"})
	enc := "Decimal"
	digits := 6 + g.r.IntN(3)
	if g.r.IntN(5) == 0 {
		enc = "Steam"
		digits = 1 + g.r.IntN(8)
	}
	ctr := []uint64{0, 1, 1 << 31, 1<<53 - 1, g.r.Uint64() >> 1, uint64(g.r.IntN(1000000))}[g.r.IntN(6)]
	args := []string{hx(sec), strconv.FormatUint(ctr, 10), strconv.Itoa(digits), alg, enc}
	g.add("HO", goAnswer("HO", args), args...)
	unix := []int64{0, 29, 30, 59, 1700000000 + g.r.Int64N(1e9), g.r.Int64N(1 << 40)}[g.r.IntN(6)]
	period := []int{1, 30, 30, 60, 7, 3600}[g.r.IntN(6)]
	targs := []string{hx(sec), strconv.FormatInt(unix, 10), strconv.Itoa(period), strconv.Itoa(digits), alg, enc}
	code := goAnswer("TO", targs)
	g.add("TO", code, targs...)
	// verify: the code at a step off by -2..2 under skew 0..2, a wrong code,
	// one of the wrong length
	off := g.r.IntN(5) - 2
	skew := g.r.IntN(3)
	t := unix + int64(off*period)
	if t < 0 {
		t = unix
	}
	c, _ := totp.GenerateCodeCustom(b32(sec), time.Unix(t, 0), totp.ValidateOpts{Period: uint(period), Digits: otp.Digits(digits), Algorithm: otpAlg(alg), Encoder: otpEnc(enc)})
	switch g.r.IntN(5) {
	case 0:
		c = c[:len(c)-1]
	case 1:
		b := []byte(c)
		if b[0] == '2' {
			b[0] = '3'
		} else {
			b[0] = '2'
		}
		c = string(b)
	}
	ok, err := totp.ValidateCustom(c, b32(sec), time.Unix(unix, 0), totp.ValidateOpts{Period: uint(period), Skew: uint(skew), Digits: otp.Digits(digits), Algorithm: otpAlg(alg), Encoder: otpEnc(enc)})
	v := tf(ok && err == nil)
	// pquerna wraps a step under 0 to 2^64 minus it (Xo skips it, spec 57):
	// only steps at 0 or above are generated here
	if unix/int64(period)-int64(skew) < 0 {
		return
	}
	g.add("TV", v, hx(sec), c, strconv.FormatInt(unix, 10), strconv.Itoa(period), strconv.Itoa(digits), alg, strconv.Itoa(skew), enc)
}

// ---------------------------------------------------------------------------
// check: compare Xo's answers and verify its random outputs

var randomKinds = map[string]bool{"MKE": true, "RSP": true, "RSPD": true, "REO": true, "RE1": true, "CS": true, "CSR": true, "CSD": true, "HPS": true, "BH": true}

func readLines(path string) map[string]string {
	m := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return m
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		l := sc.Text()
		if i := strings.IndexByte(l, ' '); i > 0 {
			m[l[:i]] = l[i+1:]
		}
	}
	return m
}

func check(dir string) int {
	expect := readLines(filepath.Join(dir, "expect.txt"))
	got := readLines(filepath.Join(dir, "xo.txt"))
	f, _ := os.Open(filepath.Join(dir, "cases.txt"))
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	fails := 0
	type diff struct{ id, kind, args, want, got string }
	var diffs, rdiffs []diff
	known := map[string]int{}
	byKind := map[string]int{}
	n, nr := 0, 0
	for sc.Scan() {
		f := strings.Split(sc.Text(), " ")
		id, kind, args := f[0], f[1], f[2:]
		x, ok := got[id]
		if !ok {
			continue // crashed or hung: run.sh reports those
		}
		if strings.HasPrefix(x, "FAULT") {
			// a fault where Go answers
			diffs = append(diffs, diff{id, kind, strings.Join(args, " "), expect[id], x})
			byKind[kind]++
			continue
		}
		if randomKinds[kind] {
			nr++
			if msg := verify(kind, args, x); msg != "" {
				rdiffs = append(rdiffs, diff{id, kind, strings.Join(args, " "), msg, x})
				byKind[kind]++
			}
			continue
		}
		n++
		w := expect[id]
		if same(kind, w, x) {
			continue
		}
		if k := knownDiff(kind, args, w, x); k != "" {
			known[k]++
			continue
		}
		diffs = append(diffs, diff{id, kind, strings.Join(args, " "), w, x})
		byKind[kind]++
	}
	short := func(s string) string {
		if len(s) > 150 {
			return s[:150] + "..."
		}
		return s
	}
	var kinds []string
	for k, v := range byKind {
		kinds = append(kinds, fmt.Sprintf("%s:%d", k, v))
	}
	sort.Strings(kinds)
	report := func(name string, ds []diff) {
		if len(ds) == 0 {
			fmt.Printf("PASS  %s\n", name)
			return
		}
		fails++
		ex := ""
		for _, d := range ds[:min(3, len(ds))] {
			ex += fmt.Sprintf(" [%s %s %s want=%s xo=%s]", d.id, d.kind, short(d.args), short(d.want), short(d.got))
		}
		fmt.Printf("FAIL  %s: %d differ (by kind: %s):%s\n", name, len(ds), strings.Join(kinds, " "), ex)
	}
	report(fmt.Sprintf("same answers as Go (%d cases)", n), diffs)
	report(fmt.Sprintf("Go accepts Xo's random outputs (%d cases)", nr), rdiffs)
	if len(known) > 0 {
		var ks []string
		for k, v := range known {
			ks = append(ks, fmt.Sprintf("%d %s", v, k))
		}
		sort.Strings(ks)
		fmt.Printf("KNOWN %s\n", strings.Join(ks, ", "))
	}
	// keep the differences for a reader
	if df, err := os.Create(filepath.Join(dir, "diffs.txt")); err == nil {
		for _, d := range append(diffs, rdiffs...) {
			fmt.Fprintf(df, "%s %s %s\n  want %s\n  xo   %s\n", d.id, d.kind, d.args, d.want, d.got)
		}
		df.Close()
	}
	return fails
}

// same: an expected "E" alone accepts any error (a verdict only)
func same(kind, want, got string) bool {
	if want == got {
		return true
	}
	if want == "E" && strings.HasPrefix(got, "E") {
		return true
	}
	if kind == "AK" && want == "E" && strings.HasPrefix(got, "E") {
		return true
	}
	return false
}

func rsaPub(h string) *rsa.PublicKey {
	k, err := x509.ParsePKIXPublicKey(unhx(h))
	if err != nil {
		panic(err)
	}
	return k.(*rsa.PublicKey)
}

func privKey(h string) any {
	k, err := x509.ParsePKCS8PrivateKey(unhx(h))
	if err != nil {
		panic(err)
	}
	return k
}

// verify checks an output Xo made with randomness; "" when Go accepts it.
func verify(kind string, a []string, x string) string {
	if strings.HasPrefix(x, "E ") {
		// Xo refused: only right where Go refuses too
		return verifyErr(kind, a, x)
	}
	f := strings.Split(x, " ")
	switch kind {
	case "MKE":
		ss, ct := unhx(f[0]), unhx(f[1])
		var got []byte
		var err error
		if a[0] == "Mlkem768" {
			dk, _ := mlkem.NewDecapsulationKey768(unhx(a[1]))
			got, err = dk.Decapsulate(ct)
		} else {
			dk, _ := mlkem.NewDecapsulationKey1024(unhx(a[1]))
			got, err = dk.Decapsulate(ct)
		}
		if err != nil || !bytes.Equal(got, ss) {
			return "Go decapsulates another key"
		}
	case "RSP", "RSPD":
		key := privKey(a[0]).(*rsa.PrivateKey)
		var d []byte
		salt := rsa.PSSSaltLengthEqualsHash
		if kind == "RSP" {
			d = digest(a[1], unhx(a[2]))
		} else {
			d = unhx(a[2])
			salt, _ = strconv.Atoi(a[3])
		}
		// what salt length Go would use: the same rules decide whether a
		// signature exists at all (verifyErr), then Go verifies the exact
		// salt length asked for (Auto's is the largest)
		vs := salt
		if salt == rsa.PSSSaltLengthAuto {
			vs = (key.N.BitLen()-1+7)/8 - 2 - newHash(a[1])().Size()
		}
		if err := rsa.VerifyPSS(&key.PublicKey, cryptoHash(a[1]), d, unhx(f[0]), &rsa.PSSOptions{SaltLength: vs}); err != nil {
			return "Go: " + err.Error()
		}
	case "REO":
		key := privKey(a[0]).(*rsa.PrivateKey)
		m, err := key.Decrypt(nil, unhx(f[0]), &rsa.OAEPOptions{Hash: cryptoHash(a[2]), MGFHash: cryptoHash(a[5]), Label: unhx(a[4])})
		if err != nil || !bytes.Equal(m, unhx(a[3])) {
			return fmt.Sprintf("Go decrypts: %v", err)
		}
	case "RE1":
		key := privKey(a[0]).(*rsa.PrivateKey)
		m, err := rsa.DecryptPKCS1v15(nil, key, unhx(f[0]))
		if err != nil || !bytes.Equal(m, unhx(a[2])) {
			return fmt.Sprintf("Go decrypts: %v", err)
		}
	case "CS", "CSR", "CSD":
		key := privKey(a[0]).(*ecdsa.PrivateKey)
		var d []byte
		if kind == "CSD" {
			d = unhx(a[1])
		} else {
			d = digest(a[1], unhx(a[2]))
		}
		sig := unhx(f[0])
		if kind == "CSR" {
			size := (key.Curve.Params().BitSize + 7) / 8
			if len(sig) != 2*size {
				return "raw signature of the wrong length"
			}
			r, s := new(big.Int).SetBytes(sig[:size]), new(big.Int).SetBytes(sig[size:])
			if !ecdsa.Verify(&key.PublicKey, d, r, s) {
				return "Go: invalid signature"
			}
		} else if !ecdsa.VerifyASN1(&key.PublicKey, d, sig) {
			return "Go: invalid signature"
		}
	case "HPS":
		return verifyHPS(a, f)
	case "BH":
		pw := unhx(a[0])
		cost, _ := strconv.Atoi(a[1])
		h := unhx(f[0])
		if err := bcrypt.CompareHashAndPassword(h, pw); err != nil {
			return "Go: " + err.Error()
		}
		c, err := bcrypt.Cost(h)
		want := cost
		if cost < bcrypt.MinCost {
			want = bcrypt.DefaultCost
		}
		if err != nil || c != want {
			return fmt.Sprintf("Go: cost %d, want %d", c, want)
		}
	}
	return ""
}

// verifyErr: Xo refused to make an output; Go's verdict on the same input.
func verifyErr(kind string, a []string, x string) string {
	var err error
	switch kind {
	case "RSPD":
		key := privKey(a[0]).(*rsa.PrivateKey)
		salt, _ := strconv.Atoi(a[3])
		_, err = rsa.SignPSS(crand.Reader, key, cryptoHash(a[1]), unhx(a[2]), &rsa.PSSOptions{SaltLength: salt})
	case "RSP":
		key := privKey(a[0]).(*rsa.PrivateKey)
		_, err = rsa.SignPSS(crand.Reader, key, cryptoHash(a[1]), digest(a[1], unhx(a[2])), &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash})
	case "BH":
		cost, _ := strconv.Atoi(a[1])
		_, err = bcrypt.GenerateFromPassword(unhx(a[0]), cost)
	case "HPS":
		// export-only: seal refuses
		if a[2] == "ExportOnly" && strings.Contains(x, "export-only") {
			return ""
		}
	}
	if err == nil {
		return "Go makes one, Xo: " + x
	}
	if "E "+err.Error() != x {
		return "Go's error: " + err.Error()
	}
	return ""
}

func verifyHPS(a []string, f []string) string {
	kem, kdf, aead := kemOf(a[0]), kdfOf(a[1]), aeadOf(a[2])
	priv, _ := kem.DeriveKeyPair(unhx(a[3]))
	info, aad, pt1, pt2 := unhx(a[4]), unhx(a[5]), unhx(a[6]), unhx(a[7])
	// Xo's line: enc ct1 ct2 export
	r, err := hpke.NewRecipient(unhx(f[0]), priv, kdf, aead, info)
	if err != nil {
		return "Go: " + err.Error()
	}
	if a[2] != "ExportOnly" {
		p1, err := r.Open(aad, unhx(f[1]))
		if err != nil || !bytes.Equal(p1, pt1) {
			return fmt.Sprintf("Go opens message 1: %v", err)
		}
		p2, err := r.Open(nil, unhx(f[2]))
		if err != nil || !bytes.Equal(p2, pt2) {
			return fmt.Sprintf("Go opens message 2: %v", err)
		}
	}
	ex, _ := r.Export(string(unhx(a[8])), 32)
	if hx(ex) != f[3] {
		return "exports differ"
	}
	return ""
}

// ---- otpauth:// URIs (pquerna's Key.URL and NewKeyFromURL)

func (g *gen) name() string {
	parts := []string{"a", "Z", "0", " ", "/", ":", "?", "#", "%", "&", "=", "+", ";", "@", ".", "~", "é", "日本", "-", "_", "%41", "\t"}
	var b strings.Builder
	for range 1 + g.r.IntN(8) {
		b.WriteString(parts[g.r.IntN(len(parts))])
	}
	return b.String()
}

func keyFields(u string) string {
	k, err := otp.NewKeyFromURL(u)
	if err != nil {
		return "E " + err.Error()
	}
	enc := "Decimal"
	if k.Encoder() == otp.EncoderSteam {
		enc = "Steam"
	}
	alg := map[otp.Algorithm]string{otp.AlgorithmSHA1: "Sha1", otp.AlgorithmSHA256: "Sha256", otp.AlgorithmSHA512: "Sha512", otp.AlgorithmMD5: "Md5"}[k.Algorithm()]
	sb := "E"
	if s, err := b32Decode(k.Secret()); err == nil {
		sb = hx(s)
	}
	return strings.Join([]string{hx([]byte(k.Type())), hx([]byte(k.Issuer())), hx([]byte(k.AccountName())), hx([]byte(k.Secret())), strconv.FormatUint(k.Period(), 10), strconv.Itoa(int(k.Digits())), alg, enc, sb}, " ")
}

// pquerna's secret decoding (hotp.GenerateCodeCustom's)
func b32Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if n := len(s) % 8; n != 0 {
		s = s + strings.Repeat("=", 8-n)
	}
	return base32.StdEncoding.DecodeString(strings.ToUpper(s))
}

func genUri(g *gen) {
	issuer, account := g.name(), g.name()
	sec := g.bytes(1 + g.r.IntN(40))
	alg := g.pick([]string{"Sha1", "Sha256", "Sha512"})
	digits := 6 + g.r.IntN(3)
	period := []int{30, 60, 1, 3600}[g.r.IntN(4)]
	var u string
	if g.r.IntN(2) == 0 {
		k, err := totp.Generate(totp.GenerateOpts{Issuer: issuer, AccountName: account, Period: uint(period), Secret: sec, Digits: otp.Digits(digits), Algorithm: otpAlg(alg)})
		if err != nil {
			panic(err)
		}
		u = k.URL()
		g.add("UR", hx([]byte(u)), hx([]byte(issuer)), hx([]byte(account)), hx(sec), strconv.Itoa(period), strconv.Itoa(digits), alg)
	} else {
		k, err := hotp.Generate(hotp.GenerateOpts{Issuer: issuer, AccountName: account, Secret: sec, Digits: otp.Digits(digits), Algorithm: otpAlg(alg)})
		if err != nil {
			panic(err)
		}
		u = k.URL()
		g.add("URH", hx([]byte(u)), hx([]byte(issuer)), hx([]byte(account)), hx(sec), strconv.Itoa(digits), alg)
	}
	g.add("PU", keyFields(u), hx([]byte(u)))
	// a changed URI
	m := u
	switch g.r.IntN(8) {
	case 0:
		m = " \t" + u + "\n "
	case 1:
		m = strings.Replace(u, "period=", "period=x", 1)
	case 2:
		m = strings.Replace(u, "algorithm=SHA", "algorithm="+g.pick([]string{"md", "sHa", "SHA3-", "MD5&x="}), 1)
	case 3:
		m = u + "&encoder=" + g.pick([]string{"steam", "STEAM", "other"})
	case 4:
		m = strings.Replace(u, "issuer=", "x=", 1)
	case 5:
		i := g.r.IntN(len(u))
		m = u[:i] + g.pick([]string{"%", "%zz", ":", "?", "#", " ", "%3A", "\x7f"}) + u[i:]
	case 6:
		m = strings.Replace(u, "secret=", "secret="+g.pick([]string{"a", "1", "=", "%20", "========"}), 1)
	case 7:
		m = strings.Replace(u, "digits=", "digits="+g.pick([]string{"-", "0", "1", "+"}), 1)
	}
	g.add("PU", keyFields(m), hx([]byte(m)))
}

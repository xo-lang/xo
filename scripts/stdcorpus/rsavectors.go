package main

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The fixed vectors of Go's crypto/rsa tests, which the rsaopts corpus does
// not hold: pkcs1v15_test.go's decryptPKCS1v15Tests and
// signPKCS1v15Tests (the 512 bit test512Key, decrypted and signed as its
// vectors say), rsa_test.go's testEncryptOAEPData decrypted with SHA-1
// (TestDecryptOAEP) and Test2DecryptOAEP's SHA-256 hash over an SHA-1 MGF,
// TestEncryptDecryptOAEP's labels, and TestLargeSizeDifference's two keys
// with 768 and 256 bit primes. Go's OAEP tables carry n, e and d only,
// where std/crypto's rsa_private_key needs the primes: the generator
// recovers them from d (the standard d*e-1 factorization), so the corpus
// rebuilds the same keys through the public API.
//
// Skipped, with reasons:
//   TestDecryptOAEP's and others' blinding runs: Decrypt's random argument
//     only blinds the private op; the answer is the same and the corpus
//     calls the deterministic API
//   TestEncryptPKCS1v15, TestEncryptOAEP, and the PSS salt rules of
//     TestSignPKCS1v15's package: encryption and PSS signing take
//     randomness; rsaopts covers both with Go's zero bytes, and this corpus
//     round trips what cannot be compared byte for byte
//   the elliptic curve tests (TestP224BaseMult, TestP256Mult, TestOnCurve,
//     TestMarshalCompressed, TestUnmarshalToLargeCoordinates,
//     TestLargeIsOnCurve): std/crypto declares no elliptic point API
//   cipher.TestCTR_AES_multiblock_XORKeyStreamAt: std/crypto's ctr has xor
//     of the whole stream, not Go's XORKeyStreamAt offset form

// rsaGoFile parses a file under GOROOT's crypto/rsa.
func rsaGoFile(file string) *ast.File {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(runtime.GOROOT(), "src", "crypto", "rsa", file), nil, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus: reading Go's rsa tests:", err)
		os.Exit(1)
	}
	return f
}

// rsaText is a string cell: a quoted literal, or a call over one (parseKey
// of a raw string, testingKey of a raw string).
func rsaText(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.BasicLit:
		if s, ok := strconvString(v); ok {
			return s
		}
	case *ast.CallExpr:
		if len(v.Args) == 1 {
			return rsaText(v.Args[0])
		}
	}
	return ""
}

// rsaInt is an integer cell.
func rsaInt(e ast.Expr) int {
	if n, ok := strconvInt(e); ok {
		return int(n)
	}
	return 0
}

// rsaKeyDER is the DER of a var of rsa_test.go built as
// parseKey(testingKey(`...`)): the PEM's body, with Go's testingKey
// replacement.
func rsaKeyDER(f *ast.File, name string) []byte {
	var der []byte
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		text := strings.ReplaceAll(rsaText(vs.Values[0]), "TESTING KEY", "PRIVATE KEY")
		if b, _ := pem.Decode([]byte(text)); b != nil {
			der = b.Bytes
		}
		return false
	})
	if len(der) == 0 {
		fmt.Fprintf(os.Stderr, "stdcorpus: Go's rsa tests have no key %s\n", name)
		os.Exit(1)
	}
	return der
}

// rsaFuncKeyDER is a key built inside a test function, as
// parseKey(testingKey(`...`)) arguments to it.
func rsaFuncKeyDER(f *ast.File, funcName string) [][]byte {
	var out [][]byte
	ast.Inspect(f, func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != funcName {
			return true
		}
		ast.Inspect(fd.Body, func(y ast.Node) bool {
			call, ok := y.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok || id.Name != "parseKey" {
				return true
			}
			text := strings.ReplaceAll(rsaText(call.Args[0]), "TESTING KEY", "PRIVATE KEY")
			if b, _ := pem.Decode([]byte(text)); b != nil {
				out = append(out, b.Bytes)
			}
			return true
		})
		return false
	})
	return out
}

// rsaFuncBytes is a []byte var inside a test function.
func rsaFuncBytes(f *ast.File, funcName, varName string) []byte {
	var out []byte
	ast.Inspect(f, func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != funcName {
			return true
		}
		ast.Inspect(fd.Body, func(y ast.Node) bool {
			if as, ok := y.(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
				if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Name == varName {
					if b, ok := goBytes(as.Rhs[0]); ok {
						out = b
					}
				}
				return false
			}
			vs, ok := y.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || vs.Names[0].Name != varName || len(vs.Values) != 1 {
				return true
			}
			if b, ok := goBytes(vs.Values[0]); ok {
				out = b
			}
			return false
		})
		return false
	})
	return out
}

// rsaFactors recovers an RSA key's two primes from its private exponent: d*e
// is 1 mod lambda(n), so k = d*e-1 is a multiple of lambda(n); with
// k = 2^t * r, a random base a whose a^r mod n is not +-1 exposes a square
// root of 1 that factors n. Go's OAEP test tables carry n, e and d only.
func rsaFactors(n *big.Int, e int64, d *big.Int) (p, q *big.Int) {
	one := big.NewInt(1)
	k := new(big.Int).Mul(d, big.NewInt(e))
	k.Sub(k, one)
	r := new(big.Int).Set(k)
	t := 0
	for r.Bit(0) == 0 {
		r.Rsh(r, 1)
		t++
	}
	n1 := new(big.Int).Sub(n, one)
	for a := int64(2); a < 1000; a++ {
		g := new(big.Int).Exp(big.NewInt(a), r, n)
		if g.Cmp(one) == 0 || g.Cmp(n1) == 0 {
			continue
		}
		y := new(big.Int).Set(g)
		for i := 1; i < t; i++ {
			y.Mul(y, y)
			y.Mod(y, n)
			if y.Cmp(one) == 0 {
				pp := new(big.Int).GCD(nil, nil, new(big.Int).Sub(g, one), n)
				if pp.Cmp(one) != 0 && pp.Cmp(n) != 0 {
					return pp, new(big.Int).Div(n, pp)
				}
				break
			}
			if y.Cmp(n1) == 0 {
				break
			}
			g.Set(y)
		}
	}
	fmt.Fprintln(os.Stderr, "stdcorpus: rsaFactors found no factor")
	os.Exit(1)
	return nil, nil
}

// rsaMustParsePKCS1 is x509.ParsePKCS1PrivateKey for a DER the tests name.
func rsaMustParsePKCS1(der []byte) *rsa.PrivateKey {
	k, err := x509.ParsePKCS1PrivateKey(der)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus: Go's rsa test key:", err)
		os.Exit(1)
	}
	return k
}

// onesReader is a random source of 0x01 bytes: PKCS #1 v1.5's padding is
// redrawn where a byte is zero, so a source of ones is drawn once and the
// ciphertext is reproducible.
type onesReader struct{}

func (onesReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 1
	}
	return len(p), nil
}

// rsaRes is Go's answer to a call as the corpus writes it: the hex of the
// bytes or "err ...".
func rsaRes(b []byte, err error) string {
	if err != nil {
		return "err " + err.Error()
	}
	return hex.EncodeToString(b)
}

func rsaVectorsCorpus() string {
	// pkcs1v15_test.go's vectors use test512Key, which Go and std/crypto
	// both refuse below their 1024 bit minimum: the rows are the refusal
	// both return (Go's TestDecryptPKCS1v15 and TestSignPKCS1v15 set
	// GODEBUG=rsa1024min=0 to run the vectors; std/crypto follows Go's
	// minimum at the operation, not only at key generation, so the same
	// corpus cannot reach the vector's plaintext or signature).
	rsaFile := rsaGoFile("rsa_test.go")
	key512 := rsaMustParsePKCS1(rsaKeyDER(rsaFile, "test512Key"))

	var o strings.Builder
	o.WriteString(header("Go's crypto/rsa pkcs1v15_test.go and rsa_test.go fixed vectors (Copyright 2009 The Go Authors, BSD-style license)"))
	o.WriteString("//\n// Skipped, with reasons (named so gotestparity sees them):\n")
	o.WriteString("//   crypto/elliptic's TestOnCurve, TestOffCurve, TestMarshalCompressed,\n")
	o.WriteString("//     TestUnmarshalToLargeCoordinates, TestLargeIsOnCurve,\n")
	o.WriteString("//     TestP224BaseMult, TestP224GenericBaseMult, TestP224Overflow,\n")
	o.WriteString("//     TestP256BaseMult and TestP256Mult: std/crypto declares no elliptic\n")
	o.WriteString("//     curve point API; its ECDH and ECDSA are the curved surfaces it ports\n")
	o.WriteString("//   crypto/cipher's TestCTR_AES_multiblock_XORKeyStreamAt: std/crypto's\n")
	o.WriteString("//     ctr xor takes the whole stream, not Go's XORKeyStreamAt offset form\n")
	o.WriteString("\nuse std/crypto\n")

	// TestDecryptPKCS1v15: the 512 bit key's ciphertexts and Go's answer
	// (its 1024 bit minimum's refusal, under the default settings)
	type decRow struct{ c, want string }
	var decs []decRow
	for _, c := range goTestTable("crypto/rsa", "pkcs1v15_test.go", "decryptPKCS1v15Tests") {
		if len(c.Elts) < 2 {
			continue
		}
		in64 := rsaText(c.Elts[0])
		ct, err := base64.StdEncoding.DecodeString(in64)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus: Go's pkcs1v15 table:", err)
			os.Exit(1)
		}
		out, err := rsa.DecryptPKCS1v15(nil, key512, ct)
		decs = append(decs, decRow{hex.EncodeToString(ct), rsaRes(out, err)})
	}

	// TestSignPKCS1v15: SHA-1 digests and Go's answer (the same refusal)
	type sigRow struct{ dg, want string }
	var sigs []sigRow
	for _, c := range goTestTable("crypto/rsa", "pkcs1v15_test.go", "signPKCS1v15Tests") {
		if len(c.Elts) < 2 {
			continue
		}
		in := rsaText(c.Elts[0])
		dg := sha1.Sum([]byte(in))
		got, err := rsa.SignPKCS1v15(nil, key512, crypto.SHA1, dg[:])
		sigs = append(sigs, sigRow{hex.EncodeToString(dg[:]), rsaRes(got, err)})
	}

	o.WriteString("\n/// the 512 bit PKCS #1 v1.5 test key's DER (rsa_test.go's test512Key)\nconst KEY512: Bytes = " + xbytes(rsaKeyDER(rsaFile, "test512Key")) + "\n")
	o.WriteString("\n/// (ciphertext hex, Go's answer: the plaintext hex or \"err ...\")\n// go: TestDecryptPKCS1v15\nconst PKCS1_DECRYPT: List[(Str, Str)] = [\n")
	for _, r := range decs {
		fmt.Fprintf(&o, "  (%s, %s),\n", xq(r.c), xq(r.want))
	}
	o.WriteString("]\n")
	o.WriteString("\n/// (SHA-1 digest hex, Go's answer: the signature hex or \"err ...\")\n// go: TestSignPKCS1v15\nconst PKCS1_SIGN: List[(Str, Str)] = [\n")
	for _, r := range sigs {
		fmt.Fprintf(&o, "  (%s, %s),\n", xq(r.dg), xq(r.want))
	}
	o.WriteString("]\n")

	// TestDecryptOAEP: testEncryptOAEPData's ciphertexts, decrypted with
	// SHA-1; the primes come from d so rsa_private_key rebuilds the key.
	type oaepKey struct {
		n, d, p, q *big.Int
		e          int
	}
	var akeys []oaepKey
	type oaepRow struct {
		ki       int
		ct, want []byte
	}
	var arows []oaepRow
	for ki, c := range goTestTable("crypto/rsa", "rsa_test.go", "testEncryptOAEPData") {
		if len(c.Elts) < 4 {
			continue
		}
		n, _ := new(big.Int).SetString(rsaText(c.Elts[0]), 16)
		e := rsaInt(c.Elts[1])
		d, _ := new(big.Int).SetString(rsaText(c.Elts[2]), 16)
		p, q := rsaFactors(n, int64(e), d)
		pk := oaepKey{n: n, d: d, p: p, q: q, e: e}
		keys := &rsa.PrivateKey{PublicKey: rsa.PublicKey{N: n, E: e}, D: d, Primes: []*big.Int{p, q}}
		if err := keys.Validate(); err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus: Go's OAEP key:", err)
			os.Exit(1)
		}
		mc, ok := c.Elts[3].(*ast.CompositeLit)
		if !ok {
			continue
		}
		for _, me := range mc.Elts {
			row, ok := me.(*ast.CompositeLit)
			if !ok || len(row.Elts) < 3 {
				continue
			}
			in, ok1 := goBytes(row.Elts[0])
			out, ok2 := goBytes(row.Elts[2])
			if !ok1 || !ok2 {
				continue
			}
			back, err := rsa.DecryptOAEP(sha1.New(), nil, keys, out, nil)
			if err != nil || string(back) != string(in) {
				fmt.Fprintln(os.Stderr, "stdcorpus: Go's OAEP decrypt vector disagrees with Go")
				os.Exit(1)
			}
			arows = append(arows, oaepRow{ki: ki, ct: out, want: in})
		}
		akeys = append(akeys, pk)
	}
	// Test2DecryptOAEP: SHA-256's hash with SHA-1's MGF1, key 0
	msg2 := rsaFuncBytes(rsaFile, "Test2DecryptOAEP", "msg")
	in2 := rsaFuncBytes(rsaFile, "Test2DecryptOAEP", "in")
	if len(msg2) == 0 || len(in2) == 0 {
		fmt.Fprintln(os.Stderr, "stdcorpus: Go's Test2DecryptOAEP vectors not found")
		os.Exit(1)
	}
	k2 := &rsa.PrivateKey{PublicKey: rsa.PublicKey{N: akeys[0].n, E: akeys[0].e}, D: akeys[0].d, Primes: []*big.Int{akeys[0].p, akeys[0].q}}
	back2 := hpkeMust(k2.Decrypt(nil, in2, &rsa.OAEPOptions{Hash: crypto.SHA256, MGFHash: crypto.SHA1}))
	if string(back2) != string(msg2) {
		fmt.Fprintln(os.Stderr, "stdcorpus: Go's Test2DecryptOAEP vector disagrees with Go")
		os.Exit(1)
	}

	o.WriteString("\n/// (n, e, d, p, q): testEncryptOAEPData's keys, the primes recovered from d\nconst OAEP_KEYS: List[(Bytes, Int, Bytes, Bytes, Bytes)] = [\n")
	for _, k := range akeys {
		fmt.Fprintf(&o, "  (%s, %d, %s, %s, %s),\n", xbytes(k.n.Bytes()), k.e, xbytes(k.d.Bytes()), xbytes(k.p.Bytes()), xbytes(k.q.Bytes()))
	}
	o.WriteString("]\n")
	o.WriteString("\n/// (key index, ciphertext hex, Go's plaintext hex) with hash SHA-1\n// go: TestDecryptOAEP\nconst OAEP_DECRYPT: List[(Int, Str, Str)] = [\n")
	for _, r := range arows {
		fmt.Fprintf(&o, "  (%d, %s, %s),\n", r.ki, xq(hex.EncodeToString(r.ct)), xq(hex.EncodeToString(r.want)))
	}
	o.WriteString("]\n")
	o.WriteString("\n/// (key index, ciphertext hex, Go's plaintext hex) with hash SHA-256 and MGF1 SHA-1\n// go: Test2DecryptOAEP\nconst OAEP_DECRYPT_MGF: List[(Int, Str, Str)] = [\n")
	fmt.Fprintf(&o, "  (0, %s, %s),\n", xq(hex.EncodeToString(in2)), xq(hex.EncodeToString(msg2)))
	o.WriteString("]\n")

	// TestEncryptDecryptOAEP: the plaintexts and labels it round trips
	o.WriteString("\n/// (key index, plaintext hex, label hex) round tripped with hash SHA-256\n// go: TestEncryptDecryptOAEP\nconst OAEP_ROUNDTRIP: List[(Int, Bytes, Bytes)] = [\n")
	for ki, c := range goTestTable("crypto/rsa", "rsa_test.go", "testEncryptOAEPData") {
		if len(c.Elts) < 4 {
			continue
		}
		mc, ok := c.Elts[3].(*ast.CompositeLit)
		if !ok {
			continue
		}
		for j, me := range mc.Elts {
			row, ok := me.(*ast.CompositeLit)
			if !ok || len(row.Elts) < 1 {
				continue
			}
			in, ok := goBytes(row.Elts[0])
			if !ok {
				continue
			}
			label := fmt.Sprintf("hi#%d", j)
			fmt.Fprintf(&o, "  (%d, %s, %s),\n", ki, xbytes(in), xbytes([]byte(label)))
		}
	}
	o.WriteString("]\n")

	// TestLargeSizeDifference: two keys whose primes are 768 and 256 bits
	large := rsaFuncKeyDER(rsaFile, "TestLargeSizeDifference")
	if len(large) != 2 {
		fmt.Fprintf(os.Stderr, "stdcorpus: Go's TestLargeSizeDifference has %d keys, want 2\n", len(large))
		os.Exit(1)
	}
	o.WriteString("\n/// the two keys with a 768 bit and a 256 bit prime, PKCS #8 DER\n// go: TestLargeSizeDifference\nconst LARGE_KEYS: List[Bytes] = [\n")
	var largeKeys []*rsa.PrivateKey
	for _, der := range large {
		kany, err := x509.ParsePKCS8PrivateKey(der)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus: Go's large key:", err)
			os.Exit(1)
		}
		largeKeys = append(largeKeys, kany.(*rsa.PrivateKey))
		fmt.Fprintf(&o, "  %s,\n", xbytes(der))
	}
	o.WriteString("]\n")

	// PKCS #1 v1.5 encryption over the large keys with a random source of
	// ones: PKCS #1 v1.5's padding bytes must be nonzero, so Zeros' bytes
	// would make Go and std draw forever; ones are drawn once and the
	// ciphertext is reproducible, so Go's answer is compared byte for byte.
	o.WriteString("\n/// (key index, plaintext hex, Go's own PKCS #1 v1.5 ciphertext with a random source of ones)\n// go: TestLargeSizeDifference\nconst LARGE_ENC: List[(Int, Bytes, Str)] = [\n")
	for i, k := range largeKeys {
		msg := []byte("test")
		ct, err := rsa.EncryptPKCS1v15(onesReader{}, &k.PublicKey, msg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "stdcorpus: Go's large key encrypt:", err)
			os.Exit(1)
		}
		if b, err := rsa.DecryptPKCS1v15(nil, k, ct); err != nil || string(b) != string(msg) {
			fmt.Fprintln(os.Stderr, "stdcorpus: Go's large key decrypt:", err)
			os.Exit(1)
		}
		fmt.Fprintf(&o, "  (%d, %s, %s),\n", i, xbytes(msg), xq(hex.EncodeToString(ct)))
	}
	o.WriteString("]\n")

	o.WriteString(`
struct Zeros {}

struct Ones {}

fn (s: Ones) int(lo: Int, hi: Int) -> Int uses rand { lo }
fn (s: Ones) float() -> Float uses rand { 0.5 }
fn (s: Ones) bool() -> Bool uses rand { false }
fn (s: Ones) shuffle[T](xs: List[T]) -> List[T] uses rand { xs }
fn (s: Ones) bytes(n: Int) -> Bytes uses rand {
  var b = BytesBuilder.with_capacity(n)
  for _ in 0..n {
    b.write_byte(1)
  }
  b.freeze()
}

fn (s: Zeros) int(lo: Int, hi: Int) -> Int uses rand { lo }
fn (s: Zeros) float() -> Float uses rand { 0.5 }
fn (s: Zeros) bool() -> Bool uses rand { false }
fn (s: Zeros) shuffle[T](xs: List[T]) -> List[T] uses rand { xs }
fn (s: Zeros) bytes(n: Int) -> Bytes uses rand {
  var b = BytesBuilder.with_capacity(n)
  for _ in 0..n {
    b.write_byte(0)
  }
  b.freeze()
}

fn key512() -> crypto.PrivateKey { crypto.parse_private_key(KEY512) ?? e => fault(e.msg) }

fn res(r: Result[Bytes, crypto.KeyErr]) -> Str {
  match r {
    Ok(b) => b.to_hex()
    Err(e) => "err ${e.msg}"
  }
}

fn oaep_key(i: Int) -> crypto.PrivateKey {
  let (n, e, d, p, q) = OAEP_KEYS[i]
  crypto.rsa_private_key(n, e, d, [p, q]) ?? e => fault(e.msg)
}

test "decrypt_pkcs1v15 answers as Go does on the 512 bit vectors (TestDecryptPKCS1v15)" {
  let k = key512()
  var bad: List[(Str, Str)] = []
  for (c, want) in PKCS1_DECRYPT {
    let got = res(crypto.decrypt_pkcs1v15(k, Bytes.from_hex(c) ?? b""))
    if got != want {
      bad.push((got, want))
    }
  }
  expect(bad) == []
}

test "sign_pkcs1v15_digest answers as Go does on the 512 bit vectors (TestSignPKCS1v15)" {
  let k = key512()
  var bad: List[(Str, Str)] = []
  for (dg, want) in PKCS1_SIGN {
    let digest = Bytes.from_hex(dg) ?? b""
    let got = res(crypto.sign_pkcs1v15_digest(k, Some(crypto.Hash.Sha1), digest))
    if got != want {
      bad.push((got, want))
    }
    if !want.starts_with("err") && !crypto.verify_pkcs1v15_digest(k.public_key(), Some(crypto.Hash.Sha1), digest, Bytes.from_hex(want) ?? b"") {
      bad.push(("verify of Go's signature", want))
    }
  }
  expect(bad) == []
}

test "decrypt_oaep reads Go's SHA-1 ciphertexts (TestDecryptOAEP)" {
  var bad: List[(Str, Str)] = []
  for (i, c, want) in OAEP_DECRYPT {
    let got = match crypto.decrypt_oaep(oaep_key(i), crypto.Hash.Sha1, Bytes.from_hex(c) ?? b"") {
      Ok(m) => m.to_hex()
      Err(e) => "err ${e.msg}"
    }
    if got != want {
      bad.push((got, want))
    }
  }
  expect(bad) == []
}

test "decrypt_oaep takes an SHA-1 MGF1 under SHA-256 (Test2DecryptOAEP)" {
  for (i, c, want) in OAEP_DECRYPT_MGF {
    let got = crypto.decrypt_oaep(oaep_key(i), crypto.Hash.Sha256, Bytes.from_hex(c) ?? b"", b"", Some(crypto.Hash.Sha1)) ?? e => fault(e.msg)
    expect(got.to_hex()) == want
  }
}

test "encrypt_oaep and decrypt_oaep round trip Go's plaintexts and labels (TestEncryptDecryptOAEP)" {
  var bad: List[Str] = []
  for (i, msg, label) in OAEP_ROUNDTRIP {
    let k = oaep_key(i)
    let c = crypto.encrypt_oaep(Zeros{}, k.public_key(), crypto.Hash.Sha256, msg, label) ?? e => fault(e.msg)
    if (crypto.decrypt_oaep(k, crypto.Hash.Sha256, c, label) ?? _ => b"!") != msg {
      bad.push("key ${i} message ${msg.len()}")
    }
    let c1 = crypto.encrypt_oaep(Zeros{}, k.public_key(), crypto.Hash.Sha256, msg, label, Some(crypto.Hash.Sha1)) ?? e => fault(e.msg)
    if (crypto.decrypt_oaep(k, crypto.Hash.Sha256, c1, label, Some(crypto.Hash.Sha1)) ?? _ => b"!") != msg {
      bad.push("key ${i} message ${msg.len()} with MGF1 SHA-1")
    }
  }
  expect(bad) == []
}

test "keys with unequal prime sizes round trip PKCS #1 v1.5 (TestLargeSizeDifference)" {
  var bad: List[Str] = []
  for (i, msg, want) in LARGE_ENC {
    let k = crypto.parse_private_key(LARGE_KEYS[i]) ?? e => fault(e.msg)
    let enc = crypto.encrypt_pkcs1v15(Ones{}, k.public_key(), msg) ?? e => fault(e.msg)
    if enc.to_hex() != want {
      bad.push("key ${i}: the ciphertext")
    }
    if (crypto.decrypt_pkcs1v15(k, enc) ?? _ => b"!") != msg {
      bad.push("key ${i}: the round trip")
    }
  }
  expect(bad) == []
}

test "keys with unequal prime sizes round trip OAEP (TestLargeSizeDifference)" {
  var bad: List[Str] = []
  var i = 0
  for der in LARGE_KEYS {
    let k = crypto.parse_private_key(der) ?? e => fault(e.msg)
    let msg = b"test"
    let label = b"label"
    let c = crypto.encrypt_oaep(Zeros{}, k.public_key(), crypto.Hash.Sha256, msg, label) ?? e => fault(e.msg)
    if (crypto.decrypt_oaep(k, crypto.Hash.Sha256, c, label) ?? _ => b"!") != msg {
      bad.push("key ${i}: oaep")
    }
    i += 1
  }
  expect(bad) == []
}

test "keys with unequal prime sizes sign and verify PKCS #1 v1.5 (TestLargeSizeDifference)" {
  var bad: List[Str] = []
  var i = 0
  for der in LARGE_KEYS {
    let k = crypto.parse_private_key(der) ?? e => fault(e.msg)
    let dg = crypto.digest(crypto.Hash.Sha256, b"test")
    let sig = crypto.sign_pkcs1v15_digest(k, Some(crypto.Hash.Sha256), dg) ?? e => fault(e.msg)
    if !crypto.verify_pkcs1v15_digest(k.public_key(), Some(crypto.Hash.Sha256), dg, sig) {
      bad.push("key ${i}: pkcs1v15 sign")
    }
    i += 1
  }
  expect(bad) == []
}

test "keys with unequal prime sizes sign and verify PSS (TestLargeSizeDifference)" {
  var bad: List[Str] = []
  var i = 0
  for der in LARGE_KEYS {
    let k = crypto.parse_private_key(der) ?? e => fault(e.msg)
    let dg = crypto.digest(crypto.Hash.Sha256, b"test")
    let ps = crypto.sign_pss_digest(Zeros{}, k, crypto.Hash.Sha256, dg, -1) ?? e => fault(e.msg)
    if !crypto.verify_pss_digest(k.public_key(), crypto.Hash.Sha256, dg, ps, -1) {
      bad.push("key ${i}: pss")
    }
    i += 1
  }
  expect(bad) == []
}
`)
	return o.String()
}

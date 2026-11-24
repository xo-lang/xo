// Command hpke is std/hpke's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's crypto/hpke answer out as `ID ANSWER`,
// the answer the hex of its text. One kind, open: the input is 13 comma
// separated fields, the KEM, KDF and AEAD identifiers, then the hex of
// the key pair's IKM, the encapsulated key, the info, two additional data
// and ciphertext pairs and the export context, the export length, and the
// hex of a public key's bytes. Go derives the key pair, builds the
// recipient (NewRecipient), opens both ciphertexts in order, exports, and
// reads the public key (NewPublicKey). The answer is "rec err TEXT; pk P"
// when the recipient fails, else "open A; open B; export X; pk P", each
// part "ok HEX" or "err TEXT".
package main

import (
	"bufio"
	"crypto/hpke"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ans(b []byte, err error) string {
	if err != nil {
		return "err " + err.Error()
	}
	return "ok " + hex.EncodeToString(b)
}

func answer(kind, in string) (string, bool) {
	if kind != "open" {
		return "", false
	}
	f := strings.Split(in, ",")
	if len(f) != 13 {
		return "", false
	}
	var ids [3]uint16
	for i := range ids {
		v, err := strconv.ParseUint(f[i], 10, 16)
		if err != nil {
			return "", false
		}
		ids[i] = uint16(v)
	}
	var hx [9][]byte
	for i, j := range []int{3, 4, 5, 6, 7, 8, 9, 10, 12} {
		b, err := hex.DecodeString(f[j])
		if err != nil {
			return "", false
		}
		hx[i] = b
	}
	n, err := strconv.Atoi(f[11])
	if err != nil {
		return "", false
	}
	ikm, enc, info, aad1, ct1, aad2, ct2, ctx, pk := hx[0], hx[1], hx[2], hx[3], hx[4], hx[5], hx[6], hx[7], hx[8]
	kem, err1 := hpke.NewKEM(ids[0])
	kdf, err2 := hpke.NewKDF(ids[1])
	aead, err3 := hpke.NewAEAD(ids[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return "", false
	}
	k, err := kem.DeriveKeyPair(ikm)
	if err != nil {
		return "derive err " + err.Error(), true
	}
	pa := ""
	if p, err := kem.NewPublicKey(pk); err != nil {
		pa = "err " + err.Error()
	} else {
		pa = "ok " + hex.EncodeToString(p.Bytes())
	}
	rec, err := hpke.NewRecipient(enc, k, kdf, aead, info)
	if err != nil {
		return "rec err " + err.Error() + "; pk " + pa, true
	}
	a, aerr := rec.Open(aad1, ct1)
	b, berr := rec.Open(aad2, ct2)
	x, xerr := rec.Export(string(ctx), n)
	return fmt.Sprintf("open %s; open %s; export %s; pk %s", ans(a, aerr), ans(b, berr), ans(x, xerr), pa), true
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "hpke: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

// Package goref holds Go reference implementations that std/rt (the Go
// backend's runtime) carried and the tests still compare Xo's std
// against: Argon2id and BLAKE2b vendored from golang.org/x/crypto,
// ChaCha20-Poly1305, crypto.verify_password, the LZ4 block codec and
// x/crypto/pkcs12. They moved here when the Go backend was removed
// (decision 0746 stage 4); only tests and scripts/stdcorpus import it.
package goref

import (
	"bytes"
	"crypto/x509"
	"encoding/asn1"
	"errors"
)

// Pkcs12 is x509.parse_pkcs12's result as the corpus summarizes it.
type Pkcs12 struct {
	CommonName string // the leaf's subject common name
	CA         int    // the other certificates
}

// ParsePkcs12 is x509.parse_pkcs12 on x/crypto/pkcs12: any number of
// bags, the leaf the certificate whose localKeyID names the key.
func ParsePkcs12(data []byte, password string) (Pkcs12, error) {
	enc, err := xp12_bmpString(password)
	if err != nil {
		return Pkcs12{}, xp12_ErrIncorrectPassword
	}
	bags, pw, err := xp12_getSafeContents(data, enc)
	if err != nil {
		return Pkcs12{}, err
	}
	var certs []*x509.Certificate
	var ids [][]byte
	var keyDER, keyID []byte
	for _, bag := range bags {
		var id []byte
		for _, a := range bag.Attributes {
			if a.Id.Equal(xp12_oidLocalKeyID) {
				var v []byte
				if _, e := asn1.Unmarshal(a.Value.Bytes, &v); e == nil {
					id = v
				}
			}
		}
		switch {
		case bag.Id.Equal(xp12_oidCertBag):
			der, err := xp12_decodeCertBag(bag.Value.Bytes)
			if err != nil {
				return Pkcs12{}, err
			}
			cs, err := x509.ParseCertificates(der)
			if err != nil {
				return Pkcs12{}, err
			}
			for _, c := range cs {
				certs = append(certs, c)
				ids = append(ids, id)
			}
		case bag.Id.Equal(xp12_oidPKCS8ShroundedKeyBag):
			if keyDER != nil {
				return Pkcs12{}, errors.New("pkcs12: expected exactly one key bag")
			}
			k, err := xp12_decodePkcs8ShroudedKeyBag(bag.Value.Bytes, pw)
			if err != nil {
				return Pkcs12{}, err
			}
			keyDER, err = x509.MarshalPKCS8PrivateKey(k)
			if err != nil {
				return Pkcs12{}, errors.New("pkcs12: error parsing PKCS#8 private key: " + err.Error())
			}
			keyID = id
		}
	}
	if len(certs) == 0 {
		return Pkcs12{}, errors.New("pkcs12: certificate missing")
	}
	if keyDER == nil {
		return Pkcs12{}, errors.New("pkcs12: private key missing")
	}
	if _, err := x509.ParsePKCS8PrivateKey(keyDER); err != nil {
		return Pkcs12{}, errors.New("pkcs12: error parsing PKCS#8 private key")
	}
	leaf := 0
	for i := range certs {
		if len(keyID) > 0 && bytes.Equal(ids[i], keyID) {
			leaf = i
			break
		}
	}
	return Pkcs12{CommonName: certs[leaf].Subject.CommonName, CA: len(certs) - 1}, nil
}

// PemBlock is crypto's PemBlock; Headers keeps the bag's attribute order.
type PemBlock struct {
	Kind    string
	Headers [][2]string
	Bytes   []byte
}

// Pkcs12ToPEM is x509.pkcs12_to_pem: x/crypto/pkcs12's ToPEM.
func Pkcs12ToPEM(data []byte, password string) ([]PemBlock, error) {
	enc, err := xp12_bmpString(password)
	if err != nil {
		return nil, xp12_ErrIncorrectPassword
	}
	bags, pw, err := xp12_getSafeContents(data, enc)
	if err != nil {
		return nil, err
	}
	out := make([]PemBlock, 0, len(bags))
	for i := range bags {
		b, err := xp12_convertBag(&bags[i], pw)
		if err != nil {
			return nil, err
		}
		var hs [][2]string
		seen := map[string]int{}
		for j := range bags[i].Attributes {
			k, _, err := xp12_convertAttribute(&bags[i].Attributes[j])
			if err != nil {
				continue
			}
			// a Map put of a key already there replaces its value in place
			if at, ok := seen[k]; ok {
				hs[at][1] = b.Headers[k]
				continue
			}
			seen[k] = len(hs)
			hs = append(hs, [2]string{k, b.Headers[k]})
		}
		out = append(out, PemBlock{Kind: b.Type, Headers: hs, Bytes: b.Bytes})
	}
	return out, nil
}

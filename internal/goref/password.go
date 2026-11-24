package goref

// crypto.verify_password, as std/rt's crypto.go had it.

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
)

const (
	pbkdf2Prefix  = "pbkdf2-sha256"
	pbkdf2SaltLen = 16
	pbkdf2KeyLen  = 32
	// pbkdf2MaxIter bounds the work verify_password does for a stored hash.
	pbkdf2MaxIter = 100_000_000
)

// VerifyPassword is `crypto.verify_password(password, hash)`:
// whether password matches a hash_password or hash_password_argon2id
// result, told apart by the prefix. A malformed hash is false. The key
// comparison is constant time.
func VerifyPassword(password, hash string) bool {
	if strings.HasPrefix(hash, argon2idPrefix) {
		return verifyArgon2id(password, hash)
	}
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != pbkdf2Prefix {
		return false
	}
	iter, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || iter < 1 || iter > pbkdf2MaxIter {
		return false
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := enc.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, int(iter), len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// Argon2id (RFC 9106) in the PHC string format:
// $argon2id$v=19$m=<KiB>,t=<passes>,p=<lanes>$<salt>$<key>, salt and key
// in unpadded standard base64.
const (
	argon2idPrefix  = "$argon2id$"
	argon2idSaltLen = 16
	argon2idKeyLen  = 32
	// The bounds hash_password_argon2id accepts; verify_password rejects a
	// stored hash outside them rather than doing unbounded work.
	argon2idMaxMemory = 4 * 1024 * 1024 // KiB, 4 GiB
	argon2idMaxPasses = 1000
	argon2idMaxLanes  = 255
	argon2idMaxKeyLen = 1024
)

// argon2idParamsOK reports whether m, t, p are within the accepted bounds.
func argon2idParamsOK(m, t, p int64) bool {
	return p >= 1 && p <= argon2idMaxLanes && m >= 8*p && m <= argon2idMaxMemory && t >= 1 && t <= argon2idMaxPasses
}

// verifyArgon2id checks password against a PHC Argon2id string. Only
// version 19 (0x13) and the parameter order m, t, p are accepted.
func verifyArgon2id(password, hash string) bool {
	parts := strings.Split(hash, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, key
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	ps := strings.Split(parts[3], ",")
	if len(ps) != 3 {
		return false
	}
	var vals [3]int64
	for i, name := range []string{"m=", "t=", "p="} {
		if !strings.HasPrefix(ps[i], name) {
			return false
		}
		v, err := strconv.ParseInt(ps[i][2:], 10, 64)
		if err != nil {
			return false
		}
		vals[i] = v
	}
	m, t, p := vals[0], vals[1], vals[2]
	if !argon2idParamsOK(m, t, p) {
		return false
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return false
	}
	want, err := enc.DecodeString(parts[5])
	if err != nil || len(want) < 4 || len(want) > argon2idMaxKeyLen {
		return false
	}
	got := argon2Key(argon2ModeID, []byte(password), salt, nil, nil, uint32(t), uint32(m), uint8(p), uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

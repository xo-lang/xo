// Command jwtrest is std/jwt's reference program for the golang-jwt
// tests the existing jwt property does not cover (task #1758): each `ID
// KIND HEX(arg)` line in, github.com/golang-jwt/jwt/v5 v5.3.1's answer
// out as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - peek TOKEN: ParseUnverified's header as "ok ALG KID" or "malformed";
//   - edverify TOKEN: ParseWithClaims with the Ed25519 public key as "ok"
//     or "signature" (or "malformed");
//   - cat CLAIMS|OPTS: sign the registered claims with HS256 and parse
//     them with the options: the category ("ok", "expired", "notyet",
//     "issuer", "subject", "claim", "signature", "malformed");
//   - none TOKEN: Parse with the none method and its unsafe key: "ok" or
//     the category.
//
// CLAIMS is "exp,nbf,iat,iss,sub" with "" for absent; OPTS is
// "now,leeway,iss,sub,require_nbf,check_iat,max_age" ("" for unset).
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// the oracle's HMAC secret, as internal/goref/jwt's
var secret = []byte("the shared secret of the jwt oracle")

// the module's test/ed25519-public.pem
const edPEM = `-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAWH7z6hpYqvPns2i4n9yymwvB3APhi4LyQ7iHOT6crtE=
-----END PUBLIC KEY-----
`

func edPublicKey() (any, error) {
	return jwt.ParseEdPublicKeyFromPEM([]byte(edPEM))
}

// edVerify is the Ed25519 test's own method.Verify: the token's header
// names the method "Ed25519", so the parser's alg check is not used.
func edVerify(token string) string {
	p := strings.Split(token, ".")
	if len(p) != 3 {
		return "malformed"
	}
	sig, err := decodeSegment(p[2])
	if err != nil {
		return "malformed"
	}
	key, err := edPublicKey()
	if err != nil {
		return "malformed"
	}
	if err := jwt.SigningMethodEdDSA.Verify(strings.Join(p[:2], "."), sig, key); err != nil {
		return "signature"
	}
	return "ok"
}

// decodeSegment is golang-jwt's test helper: raw URL base64, no padding.
func decodeSegment(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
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
		in := ""
		if len(f) > 2 {
			b, err := hex.DecodeString(f[2])
			if err != nil {
				fail(sc.Text())
			}
			in = string(b)
		}
		a, ok := want(f[1], in)
		if !ok {
			fail(sc.Text())
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

func fail(line string) {
	fmt.Fprintf(os.Stderr, "jwtrest: bad line %q\n", line)
	os.Exit(2)
}

func want(kind, in string) (string, bool) {
	switch kind {
	case "peek":
		var claims jwt.MapClaims
		_, _, err := jwt.NewParser().ParseUnverified(in, claims)
		if err != nil {
			return "malformed", true
		}
		return "ok", true
	case "edverify":
		return edVerify(in), true
	case "none":
		_, err := jwt.Parse(in, func(t *jwt.Token) (any, error) {
			return jwt.UnsafeAllowNoneSignatureType, nil
		})
		if err != nil {
			return cat(err), true
		}
		return "ok", true
	case "cat":
		return catRow(in)
	case "catbad":
		return catBad(in)
	}
	return "", false
}

// catRow signs the claims and parses with the options.
func catRow(in string) (string, bool) {
	f := strings.Split(in, "|")
	if len(f) != 2 {
		return "", false
	}
	cl := strings.Split(f[0], ",")
	if len(cl) != 5 {
		return "", false
	}
	reg := jwt.RegisteredClaims{}
	if cl[0] != "" {
		reg.ExpiresAt = numeric(cl[0])
	}
	if cl[1] != "" {
		reg.NotBefore = numeric(cl[1])
	}
	if cl[2] != "" {
		reg.IssuedAt = numeric(cl[2])
	}
	reg.Issuer = cl[3]
	reg.Subject = cl[4]
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, reg).SignedString(secret)
	if err != nil {
		return "", false
	}
	op := strings.Split(f[1], ",")
	if len(op) != 6 {
		return "", false
	}
	now, _ := strconv.ParseInt(op[0], 10, 64)
	leeway, _ := strconv.ParseInt(op[1], 10, 64)
	var opts []jwt.ParserOption
	opts = append(opts, jwt.WithValidMethods([]string{"HS256"}))
	opts = append(opts, jwt.WithTimeFunc(func() time.Time { return time.Unix(now, 0) }))
	if leeway != 0 {
		opts = append(opts, jwt.WithLeeway(time.Duration(leeway)*time.Second))
	}
	if op[2] != "" {
		opts = append(opts, jwt.WithIssuer(op[2]))
	}
	if op[3] != "" {
		opts = append(opts, jwt.WithSubject(op[3]))
	}
	if op[4] == "1" {
		opts = append(opts, jwt.WithNotBeforeRequired())
	}
	if op[5] == "1" {
		opts = append(opts, jwt.WithIssuedAt())
	}
	_, err = jwt.ParseWithClaims(tok, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, opts...)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenRequiredClaimMissing) {
			if op[2] != "" {
				return "issuer", true
			}
			if op[3] != "" {
				return "subject", true
			}
		}
		return cat(err), true
	}
	return "ok", true
}

// catBad signs a MapClaims token whose named claim holds a string, the
// invalid-type rows, and parses it with the options.
func catBad(in string) (string, bool) {
	f := strings.Split(in, "|")
	if len(f) != 2 {
		return "", false
	}
	claim := f[0]
	if claim != "exp" && claim != "nbf" && claim != "iat" && claim != "iss" && claim != "sub" {
		return "", false
	}
	op := strings.Split(f[1], ",")
	if len(op) != 6 {
		return "", false
	}
	m := jwt.MapClaims{"exp": int64(5000), claim: "string"}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, m).SignedString(secret)
	if err != nil {
		return "", false
	}
	now, _ := strconv.ParseInt(op[0], 10, 64)
	var opts []jwt.ParserOption
	opts = append(opts, jwt.WithValidMethods([]string{"HS256"}))
	opts = append(opts, jwt.WithTimeFunc(func() time.Time { return time.Unix(now, 0) }))
	switch claim {
	case "iss":
		opts = append(opts, jwt.WithIssuer("me"))
	case "sub":
		opts = append(opts, jwt.WithSubject("me"))
	case "exp":
		opts = append(opts, jwt.WithExpirationRequired())
	case "nbf":
		opts = append(opts, jwt.WithNotBeforeRequired())
	case "iat":
		opts = append(opts, jwt.WithIssuedAt())
	}
	_, err = jwt.ParseWithClaims(tok, &jwt.MapClaims{}, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, opts...)
	if err != nil {
		return "err", true
	}
	return "ok", true
}

func numeric(s string) *jwt.NumericDate {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return jwt.NewNumericDate(time.Unix(n, 0))
}

// cat is the category of a golang-jwt error, as internal/goref/jwt names
// them.
func cat(err error) string {
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return "expired"
	case errors.Is(err, jwt.ErrTokenNotValidYet):
		return "notyet"
	case errors.Is(err, jwt.ErrTokenInvalidIssuer):
		return "issuer"
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return "audience"
	case errors.Is(err, jwt.ErrTokenInvalidSubject):
		return "subject"
	case errors.Is(err, jwt.ErrTokenRequiredClaimMissing):
		return "claim"
	case errors.Is(err, jwt.ErrTokenInvalidClaims):
		return "claim"
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		return "signature"
	case errors.Is(err, jwt.ErrTokenUnverifiable):
		return "alg"
	case errors.Is(err, jwt.ErrTokenMalformed), errors.Is(err, jwt.ErrTokenInvalidClaims):
		return "malformed"
	}
	return "malformed"
}

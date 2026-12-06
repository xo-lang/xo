// Command jwt is std/jwt's reference program (decision 0764 item 7, task
// #1420): each `ID KIND HEX` line in, github.com/golang-jwt/jwt/v5
// v5.3.1's answer out as `ID ANSWER`, the answer the hex of its text.
// KIND is
//
//   - sign: a token signed with the key and the claims, its text;
//   - verify: the category of the parse, as scripts/stdcorpus/jwtoracle
//     writes it ("ok", "signature", "expired", "notyet", "issuer",
//     "audience", "subject", "alg", "malformed", "claim").
//
// The keys are the oracle's fixed ones (scripts/stdcorpus/jwtoracle): the
// shared HMAC secret, the two RSA keys, one P-256, P-384 and P-521 key
// and the Ed25519 key, by name. The input's lines, all hex but the
// numbers, are
//
//   - sign: the algorithm, the claims JSON, the kid ("" for none), the
//     key name;
//   - reject: the token, the key name and the allowed algorithms; "y"
//     when golang-jwt rejects it, "n" when it accepts (the attacks a
//     token must not pass: tampered, none, alg confusion, malformed);
//   - verify: the token, the key name, the allowed algorithms joined by
//     ",", now, the leeway in seconds, the expected issuer, audience and
//     subject ("" when not set), exp required, nbf required, and iat
//     checked. golang-jwt v5.3.1 has no maximum age. The claims parse into
//     MapClaims;
//   - registered: the same input as verify, parsed into golang-jwt's
//     RegisteredClaims struct instead (the reading std/jwt documents: a
//     null registered claim decodes into the struct's zero value, so it is
//     absent, where MapClaims makes it an invalid type; task #1402).
package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var keyPEMs = map[string][2]string{
	"rsa":     {"-----BEGIN PRIVATE KEY-----\nMIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDB4VbTYTHERXZ/\n9ObD76o0l4GPFoyb+5KOqnGnhlq3t7e8s09gdi6sGOGrVHbQK7FBrHt9Z0l2XY5A\npoVMq+q2LW81n7fdRaHtpkTuetISI4xkC1/Px3Akgqr4btBs1ZvA+uUiJfkB6p2i\nrnz8TzZleAuLaKezvGQOkSIiDkTnfQJR72VCPDAC+iL7QblYkDRXRp6PQKr/KD5/\nW9swaUFopFPDQFkVeAxSjVqlZtdQJtdpmrmn3EZbuEUb6i8YoUdOLhDuJ9NnCOOE\nPvbyIwl4Fv4bM8a3Wrbw1Sgj9bWQ+qG3aO/CLB+63b4SmJ/D10R6dPapchK56wfL\n1TUf90yLAgMBAAECggEAFTl8flaBEroB/38JdkC58tj1K3tt+DOBt1GMcKkCLGOV\n3zgIBAjcEiYFKnLsMNzfok9mE3PntGgIhyZTqHGXl8sAhi/OepBBallN6YeTkL3I\nhDlEi2QLcEvHuLu04H0/+E/fHq5mhKGxERql/x8S1ufd56yU01XX5EpaIL1MKMUz\nTEVCuuYaQ1ckXwSEL1bVehGXiayqkiPwa0Sqf7Cxt3doTUnrZPKJnZjOXS/ZtuM3\nZj0JreMA0iEIxto2R4iATsuj4MsXGuA31COnfDHY1nFQFmZTaV3BHWgE7ry+xd//\nJIvd/MkLQRG5+qeFn7504bdm+kKa0dR4ymulCOIycQKBgQDSTlaUlNbMG/wB04Jt\nv7uNTfKz+mYiqGKBHzDYhGiUaJJXxC043AZIZstPPsNQ0fmc0d15kasbLEf3pHFA\nqX429xxwD87x/ARBgr9PKBRbyH7aZkSdTOtXWRecdpbCh6QCTw/U6CGk0f0rHRgT\nEPZl56MJ5BHYLe4r+cIKqNyCOwKBgQDsAV1eeLxJrZoIvj1jVKRPXpHI9abEZgat\nweXU3IXu6rpgKplIjLp7m1Dc48kViIJR7inDE+bjrItxK6YQd0fAImd5EVZ5w2QF\na7lwGF4Irq3VQKHPYiai78fhm6YCcmBYarh2sQqRYp/qq192Z+hk0hLuMUZthVKZ\nGWfE8vvp8QKBgGb0CLiWII0tSfJO6/P0P8mOFjl7ZJKk4gwaC9yC/XthsfqbRBQo\nyj6ZbAAwVodzM4JMzuJbqGsWA2k9LGAeWXZpBJfrdUDLQf4cFrGWiljgTxF1rTNg\nW3mYWNG00FsM8gJbWAG/XfEFB64agRWcYTND8XG/H+k3mvgWPaLgRYrPAoGBANhr\nP/Xb/b4Kxk/yNFUcTzjBXirMqcs8TC+WuW4Dc4ZuFc8OAVZ4RqIHAZYuBD4M2oTL\nQ9yyKW7q0UxMXJKI73EPm5d4ALbUKKqX6IsUrVaE6L+/7yI/vXJ5M/B9TTS9MgCi\njNm67Bf6Ou91i6sHCiM6SUXIRe807VOb6n6+26fhAoGBAKoVJLW4AE6RUm/AnCdA\n1nf6UF5mwhQ3ZfxLkw8nHUP3X5QOJ1GcCAR8oIshARBb6Grf96vO4QFQxi9YNOjq\n10309Htd0Ejcc3usUj+MFsswG6AtkXKTE0x6gjoIQRoSX+FJqvKzeh2p35KsZeXC\nZComAH7nKEXIAUHFDCTh1yku\n-----END PRIVATE KEY-----\n", "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAweFW02ExxEV2f/Tmw++q\nNJeBjxaMm/uSjqpxp4Zat7e3vLNPYHYurBjhq1R20CuxQax7fWdJdl2OQKaFTKvq\nti1vNZ+33UWh7aZE7nrSEiOMZAtfz8dwJIKq+G7QbNWbwPrlIiX5Aeqdoq58/E82\nZXgLi2ins7xkDpEiIg5E530CUe9lQjwwAvoi+0G5WJA0V0aej0Cq/yg+f1vbMGlB\naKRTw0BZFXgMUo1apWbXUCbXaZq5p9xGW7hFG+ovGKFHTi4Q7ifTZwjjhD728iMJ\neBb+GzPGt1q28NUoI/W1kPqht2jvwiwfut2+Epifw9dEenT2qXISuesHy9U1H/dM\niwIDAQAB\n-----END PUBLIC KEY-----\n"},
	"rsa2":    {"-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQDaX5Xlv2rbmwqM\nVaX8kS8HHFi0h0aC5H1NeHA51bBz0Ip+G7MebEHAtfik1SY0A5XH+xXd/clHNywu\noHXuVNQ8ZvPJHAcvmLN5MpwPE2Yh7ykieNErqt1D8Zf49M6EfofUbDz2z7NZ2aY+\nkunPexN6hO2yU2D71m9bTRrLu/2Q8i2WedD3n0mfev6xLd/VjYUAtniPSxMSiULV\niVEmmVyyCBc5+a0EqMJhbblf3FtdG1LZe4R7jy38w8D3kSxBdRekFMll4ccyb5Y1\nDfeLmemr8u4Y+2pnivH22DjzmY5q4wKgYnwkK4xyHNx/4FY8/8wIDVS+dKWa+6m8\nAfgu/BS/AgMBAAECggEAFJXiKZBL4HvTGLuSNCbzifYQHqSJ7xje/wiVe747Lg/A\nnna6AeouoJ4G3HMDcO/NlNaEjzK3YLFAxvx1YYw5naAO5yxvOPtqH8i3kWxAun4z\nIH7HKRioVxlVPDDHrxHGeC3j6VhXDedIlql+xQJTKb+SMLdPcy4ZvT+dgQstshYV\nvVrZ4v1E5AIix5fnIqEoRy2+2jzO55PYoU2XjYTIq4+ifJcc5/8Chh3+W1OA6TRF\nA2YJ2Nsa1yetg9FQd0dwgj2uLUj4caoK/gBDzT+gooQCedTWcB3eZqaTeqfRGgTe\noPqwLg9TPECICiPg2XDk43E52DvQChEg96RMxdsCkQKBgQD17HHd4YUQl6FJoUvq\n8/pefkYgf46pz5zJIxifugtfdJvIsl6635ie1Nj3mtvxaZN+dkYLT0SXiFp9haW7\nICMjj8hAbWXgAg3eXMce79MNM8tFxAbvl0NjdmgePTkw8DtI/r5eyJRMB4e2MHn2\n5U2GWGqy/OKocOybUzsicG1phQKBgQDjUijMo5rENQ625YFgmKIHv8PhYrUnXCte\nYjVRvZeYSMOnnFcs22QRxGrNe6nMyp/asyOvwBm0R2OEcI8wy3dBf12BzaxQKjqS\n9rj5CF3H6RYhQK3b/HBkdnPUDVdXhNmWv1apYpKjzPbuAqlLUKmjvCUF+Vvxe+QA\nXxxYLsdWcwKBgErChV8RVtVTcymiCiUz5DHjq0fn3yPKRHx02eB8u0ZaeZ1KdDfV\nD12BkS+8eQ5rrPXt2J9Jiq2SOwgbn+VCAMynwhWr7CNsHHEzvSiveXZy/2GHFSCy\n2D6dWUuQCxnQfgVTw+WmjkaKp3wAQqOG08l6iX0+GV1hbtxNMhXnHavNAoGAQGiC\nCOF+M4O5BJdonf8BQeLS1GSMYXebDiYTZ3KppktPrIj+pkYPR314qXoVdWIgAu5o\n+R4b6lmj192wpKmxw4wb6XBmF1yvtf5UELOPJtpjG87gtAkFq2FoljelfLW2lSDn\npBy64dBsUqnMX/ud5Tek4dlydKyewIAyXsX6UwMCgYEAxQ0Z02/0vmOfN2PFkdr+\nUdVE8gJmsWypC8LFqJmlywK2yr6Yw0MntMfFakrv7mEXk6wzdLeYBHcDr4JvO/r7\nOjo/SkUjoxntGBvG2su8oeiYZqGKhV/AlYdFxPu4PoSiPGORLT0jNnGXoX6Jj1HD\nYS0GygF82QrQefewur05mKo=\n-----END PRIVATE KEY-----\n", "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA2l+V5b9q25sKjFWl/JEv\nBxxYtIdGguR9TXhwOdWwc9CKfhuzHmxBwLX4pNUmNAOVx/sV3f3JRzcsLqB17lTU\nPGbzyRwHL5izeTKcDxNmIe8pInjRK6rdQ/GX+PTOhH6H1Gw89s+zWdmmPpLpz3sT\neoTtslNg+9ZvW00ay7v9kPItlnnQ959Jn3r+sS3f1Y2FALZ4j0sTEolC1YlRJplc\nsggXOfmtBKjCYW25X9xbXRtS2XuEe48t/MPA95EsQXUXpBTJZeHHMm+WNQ33i5np\nq/LuGPtqZ4rx9tg485mOauMCoGJ8JCuMchzcf+BWPP/MCA1UvnSlmvupvAH4LvwU\nvwIDAQAB\n-----END PUBLIC KEY-----\n"},
	"p256":    {"-----BEGIN PRIVATE KEY-----\nMIGHAgEAMBMGByqGSM49AgEGCCqGSM49AwEHBG0wawIBAQQgdZudbn82KK6ToN5K\nhguL9VxnTS6RI6YWkiFZsZDOmwShRANCAAQTdSfQcmyCEGbTxpGvMCpqt7+og3xZ\nj8bNz2+LdeS5RASHtjcVTY6annrHSO15nje7cjPweljkgbI1nk1+Clc9\n-----END PRIVATE KEY-----\n", "-----BEGIN PUBLIC KEY-----\nMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEE3Un0HJsghBm08aRrzAqare/qIN8\nWY/Gzc9vi3XkuUQEh7Y3FU2Omp56x0jteZ43u3Iz8HpY5IGyNZ5NfgpXPQ==\n-----END PUBLIC KEY-----\n"},
	"p384":    {"-----BEGIN PRIVATE KEY-----\nMIG2AgEAMBAGByqGSM49AgEGBSuBBAAiBIGeMIGbAgEBBDBPQhxZjLS6WFt9TZlD\nxuyqHzRFm6sviHubQrLKIsieoJQLiUHmAMTacr2zf1SnVAKhZANiAAQMPN4G63Ek\nIrDNpcLT1Acg84StnU33I5tOYSp+NmFj6lu52RE5uLfwO3ry3bWnNmHwd2BoqwxB\ni3FVFn8GEuKtGMVy31oOaycAni1P6z4RWzQxQfVEWGaLTumcjO15Qcg=\n-----END PRIVATE KEY-----\n", "-----BEGIN PUBLIC KEY-----\nMHYwEAYHKoZIzj0CAQYFK4EEACIDYgAEDDzeButxJCKwzaXC09QHIPOErZ1N9yOb\nTmEqfjZhY+pbudkRObi38Dt68t21pzZh8HdgaKsMQYtxVRZ/BhLirRjFct9aDmsn\nAJ4tT+s+EVs0MUH1RFhmi07pnIzteUHI\n-----END PUBLIC KEY-----\n"},
	"p521":    {"-----BEGIN PRIVATE KEY-----\nMIHuAgEAMBAGByqGSM49AgEGBSuBBAAjBIHWMIHTAgEBBEIB3c2vMofya6ZZrTXp\n+5HAiuxs7TInCz80d0s5t4qL0hsW5dxdAG/Kv4F0ZrEdXozDev0oKKcD9uqEZfJd\ncJw1M9OhgYkDgYYABAFACIHpuD0DSNkETYADd4AYFil0XLpNJlVISKNua8lT6q5R\n2/vjdeHXikg7YgsIOFti13HTnHov/8CRO2an0/Bx9AGZL4jE5spdSnpb/QdVoL/K\nzgJp07IOT0jVMqSHutT0WWfYOa2ZxqZnF1lbqKa0LSnWr1x8qqiTx2LrI0bAxyEm\nHA==\n-----END PRIVATE KEY-----\n", "-----BEGIN PUBLIC KEY-----\nMIGbMBAGByqGSM49AgEGBSuBBAAjA4GGAAQBQAiB6bg9A0jZBE2AA3eAGBYpdFy6\nTSZVSEijbmvJU+quUdv743Xh14pIO2ILCDhbYtdx05x6L//AkTtmp9PwcfQBmS+I\nxObKXUp6W/0HVaC/ys4CadOyDk9I1TKkh7rU9Fln2DmtmcamZxdZW6imtC0p1q9c\nfKqok8di6yNGwMchJhw=\n-----END PUBLIC KEY-----\n"},
	"ed25519": {"-----BEGIN PRIVATE KEY-----\nMC4CAQAwBQYDK2VwBCIEIC7Z8Ua7ufdSALkYsD/akRduAGTeVMHobs5KcOahwkRv\n-----END PRIVATE KEY-----\n", "-----BEGIN PUBLIC KEY-----\nMCowBQYDK2VwAyEAmtD1+qnxS5ac/r6NLnoHFt+7PAraxfLpVr3bdVEfSwc=\n-----END PUBLIC KEY-----\n"},
}

const hmacSecret = "secret-for-jwt-tests-0123456789abcdef"

type algInfo struct {
	method jwt.SigningMethod
	key    string
}

var algs = map[string]algInfo{
	"HS256": {jwt.SigningMethodHS256, "hmac"},
	"HS384": {jwt.SigningMethodHS384, "hmac"},
	"HS512": {jwt.SigningMethodHS512, "hmac"},
	"RS256": {jwt.SigningMethodRS256, "rsa"},
	"RS384": {jwt.SigningMethodRS384, "rsa"},
	"RS512": {jwt.SigningMethodRS512, "rsa"},
	"PS256": {jwt.SigningMethodPS256, "rsa"},
	"PS384": {jwt.SigningMethodPS384, "rsa"},
	"PS512": {jwt.SigningMethodPS512, "rsa"},
	"ES256": {jwt.SigningMethodES256, "p256"},
	"ES384": {jwt.SigningMethodES384, "p384"},
	"ES512": {jwt.SigningMethodES512, "p521"},
	"EdDSA": {jwt.SigningMethodEdDSA, "ed25519"},
}

func privKey(name string) any {
	switch name {
	case "hmac":
		return []byte(hmacSecret)
	case "hmac2":
		return []byte("a-different-secret")
	}
	b, _ := pem.Decode([]byte(keyPEMs[name][0]))
	k, err := x509.ParsePKCS8PrivateKey(b.Bytes)
	if err != nil {
		panic(err)
	}
	return k
}

func pubKey(name string) any {
	switch name {
	case "hmac":
		return []byte(hmacSecret)
	case "hmac2":
		return []byte("a-different-secret")
	}
	switch k := privKey(name).(type) {
	case *rsa.PrivateKey:
		return &k.PublicKey
	case *ecdsa.PrivateKey:
		return &k.PublicKey
	case ed25519.PrivateKey:
		return k.Public()
	}
	panic("key")
}

type opts struct {
	algs     []string
	now      int64
	leeway   int64
	iss, aud string
	sub      string
	reqExp   bool
	reqNbf   bool
	checkIat bool
}

func category(token, keyName string, o opts, registered bool) string {
	// the header's alg, to tell a disallowed algorithm (golang-jwt calls
	// it an invalid signature) from the rest
	if parts := strings.Split(token, "."); len(parts) == 3 {
		if hb, err := base64.RawURLEncoding.DecodeString(parts[0]); err == nil {
			var h map[string]any
			if json.Unmarshal(hb, &h) == nil {
				if name, ok := h["alg"].(string); !ok || !slices.Contains(o.algs, name) {
					return "alg"
				}
			}
		}
	}
	popts := []jwt.ParserOption{jwt.WithValidMethods(o.algs), jwt.WithLeeway(time.Duration(o.leeway) * time.Second),
		jwt.WithTimeFunc(func() time.Time { return time.Unix(o.now, 0) })}
	if o.reqExp {
		popts = append(popts, jwt.WithExpirationRequired())
	}
	if o.reqNbf {
		popts = append(popts, jwt.WithNotBeforeRequired())
	}
	if o.checkIat {
		popts = append(popts, jwt.WithIssuedAt())
	}
	if o.iss != "" {
		popts = append(popts, jwt.WithIssuer(o.iss))
	}
	if o.aud != "" {
		popts = append(popts, jwt.WithAudience(o.aud))
	}
	if o.sub != "" {
		popts = append(popts, jwt.WithSubject(o.sub))
	}
	keyf := func(*jwt.Token) (any, error) { return pubKey(keyName), nil }
	var err error
	if registered {
		// golang-jwt's RegisteredClaims struct reading: a null registered
		// claim decodes into the struct's zero value, as std/jwt's
		// null-is-absent rule (owner ask #662, task #1402)
		_, err = jwt.NewParser(popts...).ParseWithClaims(token, &jwt.RegisteredClaims{}, keyf)
	} else {
		_, err = jwt.NewParser(popts...).Parse(token, keyf)
	}
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, jwt.ErrTokenExpired):
		return "expired"
	case errors.Is(err, jwt.ErrTokenNotValidYet), errors.Is(err, jwt.ErrTokenUsedBeforeIssued):
		// a future iat is golang-jwt's ErrTokenUsedBeforeIssued (a kind of
		// invalid claim); std/jwt documents it as NotYetValid
		return "notyet"
	case errors.Is(err, jwt.ErrTokenInvalidIssuer):
		return "issuer"
	case errors.Is(err, jwt.ErrTokenInvalidAudience):
		return "audience"
	case errors.Is(err, jwt.ErrTokenInvalidSubject):
		return "subject"
	case errors.Is(err, jwt.ErrTokenSignatureInvalid):
		return "signature"
	case errors.Is(err, jwt.ErrTokenUnverifiable):
		return "alg"
	case errors.Is(err, jwt.ErrTokenMalformed):
		return "malformed"
	case errors.Is(err, jwt.ErrTokenRequiredClaimMissing), errors.Is(err, jwt.ErrTokenInvalidClaims):
		return "claim"
	}
	return "other: " + err.Error()
}

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	hx := func(s string) (string, bool) {
		b, err := hex.DecodeString(s)
		return string(b), err == nil
	}
	intAt := func(s string) (int64, bool) {
		v, err := strconv.ParseInt(s, 10, 64)
		return v, err == nil
	}
	switch kind {
	case "sign":
		if len(f) != 4 {
			return "", false
		}
		a, ok := algs[f[0]]
		if !ok {
			return "", false
		}
		claims, ok := hx(f[1])
		if !ok {
			return "", false
		}
		kid, ok := hx(f[2])
		if !ok {
			return "", false
		}
		var m jwt.MapClaims
		if err := json.Unmarshal([]byte(claims), &m); err != nil {
			return "", false
		}
		t := jwt.NewWithClaims(a.method, m)
		if kid != "" {
			t.Header["kid"] = kid
		}
		tok, err := t.SignedString(privKey(f[3]))
		if err != nil {
			return "", false
		}
		return hex.EncodeToString([]byte(tok)), true
	case "reject":
		if len(f) != 3 {
			return "", false
		}
		tok, ok := hx(f[0])
		if !ok {
			return "", false
		}
		o := opts{algs: strings.Split(f[2], ","), now: 1000}
		if category(tok, f[1], o, false) == "ok" {
			return hex.EncodeToString([]byte("n")), true
		}
		return hex.EncodeToString([]byte("y")), true
	case "verify", "registered":
		if len(f) != 11 {
			return "", false
		}
		tok, ok := hx(f[0])
		if !ok {
			return "", false
		}
		now, ok1 := intAt(f[3])
		leeway, ok2 := intAt(f[4])
		if !ok1 || !ok2 {
			return "", false
		}
		iss, ok4 := hx(f[5])
		aud, ok5 := hx(f[6])
		sub, ok6 := hx(f[7])
		if !ok4 || !ok5 || !ok6 {
			return "", false
		}
		o := opts{algs: strings.Split(f[2], ","), now: now, leeway: leeway,
			iss: iss, aud: aud, sub: sub, reqExp: f[8] == "1", reqNbf: f[9] == "1",
			checkIat: f[10] == "1"}
		return hex.EncodeToString([]byte(category(tok, f[1], o, kind == "registered"))), true
	}
	return "", false
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 3 {
			continue
		}
		b, err := hex.DecodeString(f[2])
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "jwt: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

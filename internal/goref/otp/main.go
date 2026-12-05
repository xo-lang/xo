// Command otp is std/otp's reference program (decision 0764 item 7, task
// #1403): each `ID KIND HEX` line in, github.com/pquerna/otp v1.5.0's
// answer out as `ID ANSWER`, the answer the hex of its text. Kinds, each
// with its input lines (a "|" joins the parse fields before the hex):
//
//   - code: kind (hotp or totp), secret hex, counter or unix, digits,
//     algorithm (sha1, sha256, sha512), encoder (dec or steam), period;
//     the code, or "err";
//   - verify: secret hex, code, unix, period, digits, algorithm, skew,
//     encoder; "y" or "n" (an error is not accepted);
//   - uri: kind, issuer, account, secret hex, period, digits, algorithm;
//     pquerna's Key.String(), or "err";
//   - parse: a URI; kind, issuer, account, secret text, period, digits,
//     algorithm, encoder and the secret's bytes in hex, or "err";
//   - image: a URI, a width and a height; pquerna's Key.Image body on the
//     trimmed text (qr.Encode, barcode.Scale), the size and the sha256 of
//     its gray pixels, or "err".
//
// The generator keeps to what std/otp promises to match (its doc lists
// the departures: the integer step, no trimming of a code, a decoded
// period and digits past Int's bounds, a Str's UTF-8).
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func algoOf(s string) otp.Algorithm {
	switch s {
	case "sha256":
		return otp.AlgorithmSHA256
	case "sha512":
		return otp.AlgorithmSHA512
	}
	return otp.AlgorithmSHA1
}

func encOf(s string) otp.Encoder {
	if s == "steam" {
		return otp.EncoderSteam
	}
	return otp.EncoderDefault
}

func encName(e otp.Encoder) string {
	if e == otp.EncoderSteam {
		return "steam"
	}
	return "dec"
}

func hx(s string) (string, bool) {
	b, err := hex.DecodeString(s)
	return string(b), err == nil
}

func intAt(f []string, i int) (int64, bool) {
	if i >= len(f) {
		return 0, false
	}
	v, err := strconv.ParseInt(f[i], 10, 64)
	return v, err == nil
}

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	switch kind {
	case "code":
		if len(f) != 7 {
			return "", false
		}
		sec, ok := hx(f[1])
		if !ok {
			return "", false
		}
		n, ok := intAt(f, 2)
		if !ok {
			return "", false
		}
		d, ok := intAt(f, 3)
		if !ok {
			return "", false
		}
		per, ok := intAt(f, 6)
		if !ok {
			return "", false
		}
		var code string
		var err error
		if f[0] == "totp" {
			code, err = totp.GenerateCodeCustom(b32.EncodeToString([]byte(sec)), time.Unix(n, 0),
				totp.ValidateOpts{Period: uint(per), Digits: otp.Digits(d), Algorithm: algoOf(f[4]), Encoder: encOf(f[5])})
		} else {
			code, err = hotp.GenerateCodeCustom(b32.EncodeToString([]byte(sec)), uint64(n),
				hotp.ValidateOpts{Digits: otp.Digits(d), Algorithm: algoOf(f[4]), Encoder: encOf(f[5])})
		}
		if err != nil {
			code = "err"
		}
		return hex.EncodeToString([]byte(code)), true
	case "verify":
		if len(f) != 8 {
			return "", false
		}
		sec, ok := hx(f[0])
		if !ok {
			return "", false
		}
		unix, ok := intAt(f, 2)
		if !ok {
			return "", false
		}
		per, ok := intAt(f, 3)
		if !ok {
			return "", false
		}
		d, ok := intAt(f, 4)
		if !ok {
			return "", false
		}
		skew, ok := intAt(f, 6)
		if !ok {
			return "", false
		}
		o := totp.ValidateOpts{Period: uint(per), Digits: otp.Digits(d), Skew: uint(skew), Algorithm: algoOf(f[5]), Encoder: encOf(f[7])}
		okv, err := totp.ValidateCustom(f[1], b32.EncodeToString([]byte(sec)), time.Unix(unix, 0), o)
		if err != nil {
			okv = false
		}
		if okv {
			return hex.EncodeToString([]byte("y")), true
		}
		return hex.EncodeToString([]byte("n")), true
	case "uri":
		if len(f) != 7 {
			return "", false
		}
		sec, ok := hx(f[3])
		if !ok {
			return "", false
		}
		per, ok := intAt(f, 4)
		if !ok {
			return "", false
		}
		d, ok := intAt(f, 5)
		if !ok {
			return "", false
		}
		var key *otp.Key
		var err error
		if f[0] == "totp" {
			key, err = totp.Generate(totp.GenerateOpts{Issuer: f[1], AccountName: f[2], Secret: []byte(sec), Period: uint(per), Digits: otp.Digits(d), Algorithm: algoOf(f[6])})
		} else {
			key, err = hotp.Generate(hotp.GenerateOpts{Issuer: f[1], AccountName: f[2], Secret: []byte(sec), Digits: otp.Digits(d), Algorithm: algoOf(f[6])})
		}
		if err != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		return hex.EncodeToString([]byte(key.String())), true
	case "image":
		if len(f) != 3 {
			return "", false
		}
		u, ok := hx(f[0])
		if !ok {
			return "", false
		}
		w, ok := intAt(f, 1)
		if !ok {
			return "", false
		}
		h, ok := intAt(f, 2)
		if !ok {
			return "", false
		}
		b, err := qr.Encode(strings.TrimSpace(u), qr.M, qr.Auto)
		if err == nil {
			b, err = barcode.Scale(b, int(w), int(h))
		}
		if err != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		r := b.Bounds()
		px := make([]byte, 0, r.Dx()*r.Dy())
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				px = append(px, color.GrayModel.Convert(b.At(x, y)).(color.Gray).Y)
			}
		}
		return hex.EncodeToString([]byte(fmt.Sprintf("%dx%d %x", r.Dx(), r.Dy(), sha256.Sum256(px)))), true
	case "parse":
		if len(f) != 1 {
			return "", false
		}
		key, err := otp.NewKeyFromURL(f[0])
		if err != nil {
			return hex.EncodeToString([]byte("err")), true
		}
		raw := strings.TrimSpace(key.Secret())
		if n := len(raw) % 8; n != 0 {
			raw += strings.Repeat("=", 8-n)
		}
		sb := "err"
		if b, err := base32.StdEncoding.DecodeString(strings.ToUpper(raw)); err == nil {
			sb = hex.EncodeToString(b)
		}
		s := strings.Join([]string{string(key.Type()), key.Issuer(), key.AccountName(), key.Secret(),
			strconv.FormatInt(int64(key.Period()), 10), strconv.FormatInt(int64(key.Digits()), 10),
			key.Algorithm().String(), encName(key.Encoder()), sb}, "|")
		return hex.EncodeToString([]byte(s)), true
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
			fmt.Fprintf(os.Stderr, "otp: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

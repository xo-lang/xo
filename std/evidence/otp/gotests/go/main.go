// Command go is the Go side of std/otp's gotests evidence (decision 0720,
// task #1549): main CASES prints, for each case line `KIND<TAB>B64...`,
// the base64 of package otp's result as text;
// std/evidence/otp/gotests/main.xo prints std/otp's the same way. See
// scripts/stdproven/gotests.go.
package main

import (
	"bufio"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
)

// the RFCs' secrets by algorithm, as the tables' secSha1, secSha256 and
// secSha512
func secret(mode string) (string, otp.Algorithm, bool) {
	switch mode {
	case "otp.AlgorithmSHA1":
		return "12345678901234567890", otp.AlgorithmSHA1, true
	case "otp.AlgorithmSHA256":
		return "12345678901234567890123456789012", otp.AlgorithmSHA256, true
	case "otp.AlgorithmSHA512":
		return "1234567890123456789012345678901234567890123456789012345678901234", otp.AlgorithmSHA512, true
	}
	return "", 0, false
}

func run(kind string, in []string) string {
	n, err := strconv.ParseInt(in[0], 10, 64)
	if err != nil {
		return "bad input " + in[0]
	}
	raw, alg, ok := secret(in[2])
	if !ok {
		return "unknown mode " + in[2]
	}
	sec := base32.StdEncoding.EncodeToString([]byte(raw))
	switch kind {
	case "hgen":
		c, err := hotp.GenerateCodeCustom(sec, uint64(n), hotp.ValidateOpts{Digits: otp.DigitsSix, Algorithm: alg})
		if err != nil {
			return "err " + err.Error()
		}
		return c
	case "hval":
		ok, err := hotp.ValidateCustom(in[1], uint64(n), sec, hotp.ValidateOpts{Digits: otp.DigitsSix, Algorithm: alg})
		if err != nil {
			return "err " + err.Error()
		}
		return fmt.Sprint(ok)
	case "tgen":
		c, err := totp.GenerateCodeCustom(sec, time.Unix(n, 0).UTC(), totp.ValidateOpts{Period: 30, Digits: otp.DigitsEight, Algorithm: alg})
		if err != nil {
			return "err " + err.Error()
		}
		return c
	case "tval":
		ok, err := totp.ValidateCustom(in[1], sec, time.Unix(n, 0).UTC(), totp.ValidateOpts{Period: 30, Digits: otp.DigitsEight, Algorithm: alg})
		if err != nil {
			return "err " + err.Error()
		}
		return fmt.Sprint(ok)
	}
	return "unknown kind " + kind
}

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		in := make([]string, 0, len(f)-1)
		for _, s := range f[1:] {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			in = append(in, string(b))
		}
		fmt.Fprintln(w, base64.StdEncoding.EncodeToString([]byte(run(f[0], in))))
	}
}

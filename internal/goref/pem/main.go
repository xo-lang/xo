// Command pem is the PEM reader's reference program (decision 0764 item
// 7): each `ID KIND HEX` line in, Go's answer out as `ID ANSWER`, the
// answer the hex of its text. KIND pem: the input is a PEM text; the
// answer is the CERTIFICATE blocks encoding/pem's Decode finds, each
// through crypto/x509's ParseCertificate, as "serials " and their serial
// numbers in hex, comma separated, or "error: " and the first parse
// error's text.
package main

import (
	"bufio"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
)

func want(rest []byte) string {
	var serials []string
	for {
		var p *pem.Block
		p, rest = pem.Decode(rest)
		if p == nil {
			break
		}
		if p.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(p.Bytes)
		if err != nil {
			return "error: " + err.Error()
		}
		serials = append(serials, fmt.Sprintf("%x", c.SerialNumber.Bytes()))
	}
	return "serials " + strings.Join(serials, ",")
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
		if err != nil || f[1] != "pem" {
			fmt.Fprintf(os.Stderr, "pem: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(want(b))))
	}
}

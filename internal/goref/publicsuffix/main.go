// Command publicsuffix is std/publicsuffix's reference program (decision
// 0764 item 7, task #1418): each `ID KIND HEX` line in, `ID HEX` out.
//
// Kind "domain": the input is a domain. x/net's publicsuffix (the list
// the module's tables were generated from, via the replace to
// scripts/stdcorpus/psloracle/xnet) answers "ok", PublicSuffix, whether
// it is an ICANN suffix, and EffectiveTLDPlusOne or, after "!", its
// error text.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/publicsuffix"
)

func domainAnswer(in []byte) string {
	d := string(in)
	ps, icann := publicsuffix.PublicSuffix(d)
	etld, err := publicsuffix.EffectiveTLDPlusOne(d)
	tail := etld
	if err != nil {
		tail = "!" + err.Error()
	}
	return fmt.Sprintf("ok %s %t %s", ps, icann, tail)
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "domain":
		return domainAnswer(in), true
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
		if err != nil {
			fmt.Fprintf(os.Stderr, "publicsuffix: bad hex: %v\n", err)
			os.Exit(2)
		}
		a, ok := answer(f[1], b)
		if !ok {
			fmt.Fprintf(os.Stderr, "publicsuffix: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

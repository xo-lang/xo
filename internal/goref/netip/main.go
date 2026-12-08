// Command netip is std/netip's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's net/netip (and net's SplitHostPort and
// JoinHostPort) answer out as `ID ANSWER`, the answer the hex of its
// text. The input holds the case's arguments joined by "\n" (from's one
// argument is raw bytes); KIND is
//
//   - addr S B Z: ParseAddr(S), then every accessor, Prefix(B),
//     WithZone(Z), Next and Prev;
//   - prefix S A P: ParsePrefix(S), then Masked, Bits, IsSingleIP,
//     Contains(ParseAddr(A)) and Overlaps(ParsePrefix(P));
//   - addrport S: ParseAddrPort(S);
//   - split S: SplitHostPort(S), then JoinHostPort of the result;
//   - from B: AddrFromSlice(B);
//   - cmp S T: Compare of ParseAddr(S) and ParseAddr(T).
//
// The text is the lines std/testing_test.xo's nf_answer writes, as the
// removed internal/stdtest/netipfuzz_test.go's nifGo wrote them.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

func b01(x bool) string {
	if x {
		return "1"
	}
	return "0"
}

func describe(a netip.Addr) string {
	flags := b01(a.Is4()) + b01(a.Is6()) + b01(a.Is4In6()) + b01(a.IsLoopback()) + b01(a.IsPrivate()) + b01(a.IsUnspecified()) + b01(a.IsLinkLocalUnicast()) + b01(a.IsMulticast())
	return fmt.Sprintf("%s bits %d zone %s bytes %x flags %s unmap %s", a, a.BitLen(), strconv.Quote(a.Zone()), a.AsSlice(), flags, a.Unmap())
}

func opt(a netip.Addr) string {
	if !a.IsValid() {
		return "none"
	}
	return a.String()
}

func arg(w []string, i int) string {
	if i < len(w) {
		return w[i]
	}
	return ""
}

func want(kind string, in []byte) (string, bool) {
	w := strings.Split(string(in), "\n")
	var b strings.Builder
	switch kind {
	case "addr":
		a, err := netip.ParseAddr(arg(w, 0))
		if err != nil {
			return "error " + err.Error() + "\n", true
		}
		b.WriteString(describe(a) + "\n")
		bits, _ := strconv.Atoi(arg(w, 1))
		if p, err := a.Prefix(bits); err != nil {
			fmt.Fprintf(&b, "prefix %d error %s\n", bits, err)
		} else {
			fmt.Fprintf(&b, "prefix %d %s\n", bits, p)
		}
		fmt.Fprintf(&b, "zone %s\n", describe(a.WithZone(arg(w, 2))))
		fmt.Fprintf(&b, "next %s prev %s\n", opt(a.Next()), opt(a.Prev()))
	case "prefix":
		p, err := netip.ParsePrefix(arg(w, 0))
		if err != nil {
			return "error " + err.Error() + "\n", true
		}
		fmt.Fprintf(&b, "%s masked %s bits %d single %s\n", p, p.Masked(), p.Bits(), b01(p.IsSingleIP()))
		if a, err := netip.ParseAddr(arg(w, 1)); err == nil {
			fmt.Fprintf(&b, "contains %s %s\n", a, b01(p.Contains(a)))
		}
		if q, err := netip.ParsePrefix(arg(w, 2)); err == nil {
			fmt.Fprintf(&b, "overlaps %s %s\n", q, b01(p.Overlaps(q)))
		}
	case "apstring":
		ap, err := netip.ParseAddrPort(arg(w, 0))
		if err != nil {
			return "error " + err.Error() + "\n", true
		}
		fmt.Fprintf(&b, "%s addr %s port %d\n", ap, ap.Addr(), ap.Port())
		if b2, err := netip.ParseAddrPort(arg(w, 1)); err == nil {
			fmt.Fprintf(&b, "cmp %d\n", ap.Compare(b2))
		}
	case "split":
		h, p, err := net.SplitHostPort(string(in))
		if err != nil {
			return "error " + err.Error() + "\n", true
		}
		fmt.Fprintf(&b, "host %s port %s join %s\n", strconv.Quote(h), strconv.Quote(p), strconv.Quote(net.JoinHostPort(h, p)))
	case "from":
		a, ok := netip.AddrFromSlice(in)
		if !ok {
			return "none\n", true
		}
		b.WriteString(describe(a) + "\n")
	case "pcontains":
		p, perr := prefixSpec(arg(w, 0))
		a, aerr := addrSpec(arg(w, 1))
		if perr != "" || aerr != "" {
			return "err " + perr + aerr + "\n", true
		}
		fmt.Fprintf(&b, "%s\n", b01(p.Contains(a)))
	case "pvalid":
		p, err := prefixSpec(arg(w, 0))
		if err != "" {
			return "err " + err + "\n", true
		}
		fmt.Fprintf(&b, "%s\n", b01(p.IsValid()))
	case "pstring":
		p, err := prefixSpec(arg(w, 0))
		if err != "" {
			return "err " + err + "\n", true
		}
		fmt.Fprintf(&b, "%s\n", p.String())
	case "addrport":
		ap, err := netip.ParseAddrPort(arg(w, 0))
		if err != nil {
			return "err\n", true
		}
		fmt.Fprintf(&b, "ok %s\n", ap)
	case "from16":
		bb, err := hex.DecodeString(arg(w, 0))
		if err != nil || len(bb) != 16 {
			return "err bad input\n", true
		}
		var a16 [16]byte
		copy(a16[:], bb)
		fmt.Fprintf(&b, "%s\n", netip.AddrFrom16(a16).String())
	case "aprefix":
		a, err := addrSpec(arg(w, 0))
		if err != "" {
			return "err " + err + "\n", true
		}
		bits, _ := strconv.Atoi(arg(w, 1))
		if p, err := a.Prefix(bits); err != nil {
			fmt.Fprintf(&b, "err\n")
		} else {
			fmt.Fprintf(&b, "ok %s\n", p)
		}
	case "cmp":
		x, e1 := netip.ParseAddr(arg(w, 0))
		y, e2 := netip.ParseAddr(arg(w, 1))
		if e1 != nil || e2 != nil {
			return "cmp skip\n", true
		}
		fmt.Fprintf(&b, "cmp %d\n", x.Compare(y))
	default:
		return "", false
	}
	return b.String(), true
}

// prefixSpec builds a Prefix: "pzero" is the zero Prefix; otherwise
// "<addr spec>|<bits>" is PrefixFrom of the addr, where an addr spec is
// t:text, z:addr:zone or zero.
func prefixSpec(s string) (netip.Prefix, string) {
	if s == "pzero" {
		return netip.Prefix{}, ""
	}
	if i := strings.LastIndexByte(s, '|'); i >= 0 {
		bits, e := strconv.Atoi(s[i+1:])
		if e != nil {
			return netip.Prefix{}, "bad bits"
		}
		a, err := addrSpec(s[:i])
		if err != "" {
			return netip.Prefix{}, err
		}
		return netip.PrefixFrom(a, bits), ""
	}
	if strings.HasPrefix(s, "t:") {
		p, err := netip.ParsePrefix(s[2:])
		if err != nil {
			return netip.Prefix{}, err.Error()
		}
		return p, ""
	}
	return netip.Prefix{}, "bad spec"
}


// addrSpec builds an Addr: t: ParseAddr, z: WithZone, zero.
func addrSpec(s string) (netip.Addr, string) {
	switch {
	case s == "zero":
		return netip.Addr{}, ""
	case strings.HasPrefix(s, "t:"):
		a, err := netip.ParseAddr(s[2:])
		if err != nil {
			return netip.Addr{}, err.Error()
		}
		return a, ""
	case strings.HasPrefix(s, "z:"):
		rest := s[2:]
		i := strings.LastIndexByte(rest, ':')
		if i < 0 {
			return netip.Addr{}, "bad spec"
		}
		a, err := netip.ParseAddr(rest[:i])
		if err != nil {
			return netip.Addr{}, err.Error()
		}
		return a.WithZone(rest[i+1:]), ""
	}
	return netip.Addr{}, "bad spec"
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
		a, ok := want(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "netip: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

package main

// std/netip (spec/std.md 28) against net/netip and net's SplitHostPort,
// JoinHostPort and ParseMAC.

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"reflect"
)

var ipAlpha = []string{".", ":", "::", "%", "/", "0", "00", "1", "9", "f", "F", "g", "x", "ffff",
	"255", "256", "-", " ", "[", "]", "é", "\x00", "%25", "12345", ":::", "1.2.3.4", "e", "0x1"}

func (g *gen) octet() string {
	switch g.r.IntN(12) {
	case 0:
		return g.pick([]string{"00", "01", "000", "256", "999", "-1", "", "1234", "0x1", "1e1"})
	case 1:
		return "255"
	case 2:
		return "0"
	default:
		return fmt.Sprint(g.r.IntN(256))
	}
}

func (g *gen) group() string {
	switch g.r.IntN(12) {
	case 0:
		return g.pick([]string{"12345", "g", "", "0000", "00000", "FFFF", "fFfF", "-1", "1.2"})
	case 1:
		return "0"
	default:
		return fmt.Sprintf("%x", g.r.IntN(65536))
	}
}

func (g *gen) ipText() string {
	var s string
	switch g.r.IntN(6) {
	case 0, 1:
		n := 4
		if g.r.IntN(8) == 0 {
			n = 1 + g.r.IntN(6)
		}
		for i := 0; i < n; i++ {
			if i > 0 {
				s += "."
			}
			s += g.octet()
		}
	case 2: // well known
		s = g.pick([]string{"::", "::1", "0.0.0.0", "127.0.0.1", "10.1.2.3", "172.16.0.1", "172.32.0.1",
			"192.168.1.1", "169.254.1.1", "224.0.0.1", "239.255.255.255", "255.255.255.255",
			"fe80::1", "fe80::1%eth0", "fc00::1", "fd12:3456::1", "ff02::1", "ff01::1", "::ffff:1.2.3.4",
			"::ffff:127.0.0.1", "::ffff:10.0.0.1", "::ffff:169.254.0.1", "64:ff9b::1.2.3.4",
			"2001:db8::1", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff", "::ffff:255.255.255.255",
			"::ffff:0:0", "fe80::%", "%eth0", "::1%", "fe80::1%eth0%1", "fec0::1", "::127.0.0.1",
			"1::", "1:2:3:4:5:6:7::", "::2:3:4:5:6:7:8", "1:2:3:4:5:6:1.2.3.4", "0:0:0:0:0:ffff:7f00:1"})
	default:
		n := 8
		if g.r.IntN(4) == 0 {
			n = 1 + g.r.IntN(9)
		}
		var gs []string
		for i := 0; i < n; i++ {
			gs = append(gs, g.group())
		}
		if g.r.IntN(3) == 0 {
			k := g.r.IntN(len(gs) + 1)
			gs = append(gs[:k:k], append([]string{""}, gs[k:]...)...)
			if k == 0 || k == len(gs)-1 {
				gs = append(gs[:k:k], append([]string{""}, gs[k:]...)...)
			}
		}
		for i, x := range gs {
			if i > 0 {
				s += ":"
			}
			s += x
		}
		if g.r.IntN(6) == 0 {
			s += ":" + g.octet() + "." + g.octet() + "." + g.octet() + "." + g.octet()
		}
		if g.r.IntN(6) == 0 {
			s += "%" + g.pick([]string{"eth0", "1", "", "en0%", "a b", "é", "%25"})
		}
	}
	if g.r.IntN(4) == 0 {
		s = g.mutate(s, ipAlpha)
	}
	return s
}

// errParts reads net/netip's parseAddrError (in, msg, at), unexported.
func errParts(err error) []string {
	v := reflect.ValueOf(err)
	if v.Kind() != reflect.Struct || v.Type().Name() != "parseAddrError" {
		return []string{SKIP, SKIP, SKIP}
	}
	return []string{v.FieldByName("in").String(), v.FieldByName("msg").String(), v.FieldByName("at").String()}
}

func addrFields(a netip.Addr) []string {
	next, prev := "N", "N"
	if x := a.Next(); x.IsValid() {
		next = x.String()
	}
	if x := a.Prev(); x.IsValid() {
		prev = x.String()
	}
	return []string{"OK", a.String(), b2s(a.Is4()), b2s(a.Is6()), b2s(a.Is4In6()), a.Unmap().String(),
		b2s(a.IsLoopback()), b2s(a.IsPrivate()), b2s(a.IsUnspecified()), b2s(a.IsLinkLocalUnicast()),
		b2s(a.IsMulticast()), hex.EncodeToString(a.AsSlice()), next, prev, a.Zone(), a.WithZone("z1").String()}
}

func genNetip(g *gen, n int) {
	for i := 0; i < 60*n; i++ {
		s := g.ipText()
		a, err := netip.ParseAddr(s)
		if err != nil {
			g.add("addr", []string{s}, append([]string{"E", err.Error()}, errParts(err)...))
		} else {
			g.add("addr", []string{s}, addrFields(a))
		}
	}
	for i := 0; i < 30*n; i++ {
		s := g.ipText() + "/" + g.pick([]string{"0", "1", "8", "24", "32", "33", "64", "127", "128", "129",
			"", "-1", "01", "+8", "1e1", " 8", "99999999999999999999", fmt.Sprint(g.r.IntN(140))})
		if g.r.IntN(5) == 0 {
			s = g.mutate(s, ipAlpha)
		}
		other := g.ipText()
		otherP := g.ipText() + "/" + fmt.Sprint(g.r.IntN(129))
		p, err := netip.ParsePrefix(s)
		if err != nil {
			g.add("prefix", []string{s, other, otherP}, []string{"E", err.Error()})
			continue
		}
		f := []string{"OK", p.String(), p.Masked().String(), fmt.Sprint(p.Bits()), b2s(p.IsSingleIP())}
		if a, err := netip.ParseAddr(other); err == nil {
			f = append(f, b2s(p.Contains(a)))
		} else {
			f = append(f, "-")
		}
		if q, err := netip.ParsePrefix(otherP); err == nil {
			f = append(f, b2s(p.Overlaps(q)))
		} else {
			f = append(f, "-")
		}
		g.add("prefix", []string{s, other, otherP}, f)
	}
	for i := 0; i < 20*n; i++ {
		a := g.ipText()
		bits := g.r.IntN(140) - 4
		x, err := netip.ParseAddr(a)
		if err != nil {
			continue
		}
		if p, err := x.Prefix(bits); err != nil {
			g.add("addrprefix", []string{a, fmt.Sprint(bits)}, []string{"E", err.Error()})
		} else {
			g.add("addrprefix", []string{a, fmt.Sprint(bits)}, []string{"OK", p.String()})
		}
	}
	ports := []string{"80", "0", "65535", "65536", "", "-1", "http", "080", "1e2", " 80", "99999999999"}
	for i := 0; i < 30*n; i++ {
		var s string
		switch g.r.IntN(4) {
		case 0:
			s = g.ipText() + ":" + g.pick(ports)
		case 1:
			s = "[" + g.ipText() + "]:" + g.pick(ports)
		case 2:
			s = g.pick([]string{"example.com", "localhost", "", "a:b", "[a]", "[]"}) + ":" + g.pick(ports)
		default:
			s = g.mutate("["+g.ipText()+"]:"+g.pick(ports), ipAlpha)
		}
		f := []string{}
		if ap, err := netip.ParseAddrPort(s); err != nil {
			f = append(f, "E", err.Error())
		} else {
			f = append(f, "OK", ap.String())
		}
		if host, port, err := net.SplitHostPort(s); err != nil {
			var ae *net.AddrError
			msg := err.Error()
			if errors.As(err, &ae) {
				msg = ae.Err
			}
			f = append(f, "E", err.Error(), msg)
		} else {
			f = append(f, "OK", host, port)
		}
		g.add("addrport", []string{s}, f)
	}
	for i := 0; i < 5*n; i++ {
		host := g.pick([]string{"example.com", "::1", "fe80::1%eth0", "1.2.3.4", "", "[::1]", "a:b:c"})
		port := g.pick(ports)
		g.add("join", []string{host, port}, []string{net.JoinHostPort(host, port)})
	}
	macAlpha := []string{":", "-", ".", "0", "f", "F", "g", "00", "0000", " ", "é"}
	for i := 0; i < 20*n; i++ {
		nb := g.pick([]string{"6", "8", "20", "6", "6", "5", "7", "21"})
		var cnt int
		fmt.Sscan(nb, &cnt)
		var s string
		sep := g.pick([]string{":", "-", ".", ":", "-", ""})
		if sep == "." {
			for j := 0; j < cnt/2; j++ {
				if j > 0 {
					s += "."
				}
				s += fmt.Sprintf("%04x", g.r.IntN(65536))
			}
		} else {
			for j := 0; j < cnt; j++ {
				if j > 0 {
					s += sep
				}
				s += fmt.Sprintf("%02X", g.r.IntN(256))
			}
		}
		if g.r.IntN(3) == 0 {
			s = g.mutate(s, macAlpha)
		}
		if m, err := net.ParseMAC(s); err != nil {
			g.add("mac", []string{s}, []string{"E", err.Error()})
		} else {
			g.add("mac", []string{s}, []string{"OK", m.String()})
		}
	}
}

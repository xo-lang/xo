// The strict check: std/dns's answer loop reads every answer record,
// where Go's resolver reads only what it needs, so a reply that std/dns
// refuses is "cannot unmarshal DNS message" even when Go reads records
// out of it (the retired harness's refused changed cases, task #1505).
package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

// qtypeOf is the case's question type, as the lookup line names it.
func qtypeOf(line string) (int, bool) {
	switch strings.Fields(line)[0] {
	case "mx":
		return 15, true
	case "txt":
		return 16, true
	case "srv":
		return 33, true
	case "cname":
		return 5, true
	case "ns":
		return 2, true
	default:
		return 12, true
	}
}

// questionName is the rooted wire name the line's lookup asks.
func questionName(line string) []byte {
	w := strings.Fields(line)
	name := w[1]
	if w[0] == "srv" {
		name = "_" + w[1] + "._" + w[2] + "." + w[3]
	} else if w[0] == "addr" {
		ip := net.ParseIP(w[1]).To4()
		name = fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa.", ip[3], ip[2], ip[1], ip[0])
	}
	var b []byte
	for _, l := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		if l == "" {
			continue
		}
		b = append(b, byte(len(l)))
		b = append(b, l...)
	}
	return append(b, 0)
}

// synthQuery is a query the case's question answers, for the strict check.
func synthQuery(c dnsCase) []byte {
	qt, _ := qtypeOf(c.line)
	q := make([]byte, 12)
	q[0], q[1], q[2] = 0x12, 0x34, 0x01
	binary.BigEndian.PutUint16(q[4:], 1)
	q = append(q, questionName(c.line)...)
	return append(q, byte(qt>>8), byte(qt), 0, 1)
}

// skipName steps over the name at off: the position after its wire
// bytes (2 for a compression pointer, which is followed only to check
// it), or false when it does not parse (a label past the message, a
// pointer that loops).
func skipName(m []byte, off int) (int, bool) {
	end := -1
	total := 0
	pos := off
	for jumps := 0; ; {
		if pos >= len(m) {
			return 0, false
		}
		n := int(m[pos])
		if n&0xc0 == 0xc0 {
			if pos+1 >= len(m) || jumps > 10 {
				return 0, false
			}
			if end < 0 {
				end = pos + 2
			}
			pos = int(m[pos]&0x3f)<<8 | int(m[pos+1])
			jumps++
			continue
		}
		if n > 63 || pos+1+n > len(m) {
			return 0, false
		}
		for k := 0; k < n; k++ {
			// a "." inside a label: std/dns and Go's dnsmessage refuse
			// the message (golang/go#56246)
			if m[pos+1+k] == '.' {
				return 0, false
			}
		}
		total += 1 + n
		if total > 255 {
			return 0, false
		}
		pos++
		if n == 0 {
			if end < 0 {
				end = pos
			}
			return end, true
		}
		pos += n
	}
}

// rdataFails is whether std/dns's record reader refuses the record's
// data (mx_at, srv_at, txt_at, ptr_at: a name that runs past RDLENGTH, a
// string past it, an SRV or MX record too short). Go's resolver reads on
// where std/dns says "cannot unmarshal DNS message".
func rdataFails(m []byte, ty, d, n int) bool {
	switch ty {
	case 15: // MX: a preference, then a name
		if n < 3 {
			return true
		}
		e, ok := skipName(m, d+2)
		return !ok || e > d+n
	case 33: // SRV: priority, weight, port, then a name
		if n < 7 {
			return true
		}
		e, ok := skipName(m, d+6)
		return !ok || e > d+n
	case 16: // TXT: character strings to RDLENGTH
		for i := d; i < d+n; {
			l := int(m[i])
			if i+1+l > d+n {
				return true
			}
			i += 1 + l
		}
		return false
	case 2, 5, 12: // NS, CNAME, PTR: a name
		e, ok := skipName(m, d)
		return !ok || e > d+n
	}
	return false
}

// strictlyFails is whether std/dns's parser refuses the reply (its
// answer loop reads every record; Go's resolver reads what it needs, so
// a malformed trailing record leaves Go an answer where std/dns says
// "cannot unmarshal DNS message", the harness's refused changed cases).
func strictlyFails(c dnsCase) bool {
	m := c.build(synthQuery(c), true)
	if m == nil {
		return true
	}
	qd := int(binary.BigEndian.Uint16(m[4:]))
	an := int(binary.BigEndian.Uint16(m[6:]))
	off := 12
	for i := 0; i < qd; i++ {
		e, ok := skipName(m, off)
		if !ok || e+4 > len(m) {
			return true
		}
		off = e + 4
	}
	if c.rcode == 3 {
		// NXDOMAIN answers before the answer section is examined
		return false
	}
	if an > 0 {
		e, ok := skipName(m, off)
		if !ok || e+10 > len(m) {
			return true
		}
	}
	if c.rcode != 0 {
		return false
	}
	qt, _ := qtypeOf(c.line)
	seen := false
	found := false
	for i := 0; i < an; i++ {
		e, ok := skipName(m, off)
		if !ok || e+10 > len(m) {
			return true
		}
		ty := int(binary.BigEndian.Uint16(m[e:]))
		rd := int(binary.BigEndian.Uint16(m[e+8:]))
		if e+10+rd > len(m) {
			return true
		}
		// std/dns validates the data of the records of the type it
		// reads (only the first CNAME: the chain's first name wins)
		if ty == qt && !(qt == 5 && seen) && rdataFails(m, ty, e+10, rd) {
			return true
		}
		if ty == qt {
			seen = true
			found = true
		}
		// its answer loop checks an A or AAAA record's length once a
		// record of the asked type was seen (KIND_FAIL)
		if found && ((ty == 1 && rd != 4) || (ty == 28 && rd != 16)) {
			return true
		}
		off = e + 10 + rd
		if off > len(m) {
			return true
		}
	}
	return false
}

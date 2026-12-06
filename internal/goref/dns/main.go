// Command dns is std/dns's reference program (decision 0764 items 7 and
// 9): each `ID KIND HEX` line in, Go's net.Resolver answer out as
// `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - client: the input is a lookup line ("mx NAME", "txt NAME", "srv
//     SERVICE PROTO NAME", "cname NAME", "ns NAME" or "addr IP"), then
//     six bytes of answer counts (AN, NS, AR), one byte of flags (the
//     low four bits the rcode, bit 5 a truncated UDP answer, bit 4 no
//     recursion available), then the answer records. This program
//     replays those bytes on a loopback server of its own (UDP, and TCP
//     on the same port for a truncated answer), runs Go's resolver
//     against it and answers the records sorted or the error, as
//     std/dns's test prints both (task #1505).
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// dnsCase is one hostile answer: its counts, flags and records.
type dnsCase struct {
	line    string
	counts  [6]byte
	rcode   byte
	lame    bool
	trunc   bool
	records []byte
}

// build is the reply to query q (its ID and question kept).
func (c dnsCase) build(q []byte, tcp bool) []byte {
	if len(q) < 12 {
		return nil
	}
	p := 12
	for p < len(q) && q[p] != 0 {
		n := int(q[p])
		if p+1+n > len(q) {
			return nil
		}
		p += 1 + n
	}
	qend := p + 5
	if qend > len(q) {
		return nil
	}
	flags1 := byte(0x80) | q[2]&0x01
	flags2 := byte(0x80) | c.rcode
	if c.lame {
		flags2 &^= 0x80
	}
	an := c.counts[0:2]
	records := c.records
	if c.trunc && !tcp {
		flags1 |= 0x02
		an = []byte{0, 0}
		records = nil
	}
	m := make([]byte, 0, qend+len(records))
	m = append(m, q[0], q[1], flags1, flags2, 0, 1)
	m = append(m, an...)
	m = append(m, c.counts[2:6]...)
	m = append(m, q[12:qend]...)
	return append(m, records...)
}

// serve answers UDP and TCP queries at one loopback address.
func serve(c dnsCase) (string, func()) {
	var pc net.PacketConn
	var l net.Listener
	for try := 0; ; try++ {
		var err error
		pc, err = net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			panic(err)
		}
		l, err = net.Listen("tcp", pc.LocalAddr().String())
		if err == nil {
			break
		}
		pc.Close()
		if try > 20 {
			panic(err)
		}
	}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if m := c.build(buf[:n], false); m != nil {
				pc.WriteTo(m, from)
			}
		}
	}()
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(10 * time.Second))
				// one answer, then the server closes first: a client that
				// closed first would put every retry's local port in
				// TIME_WAIT and run out of ephemeral ports on a long batch
				// (task #1582; net.Resolver asks once per connection)
				var lb [2]byte
				if _, err := io.ReadFull(conn, lb[:]); err != nil {
					return
				}
				q := make([]byte, binary.BigEndian.Uint16(lb[:]))
				if _, err := io.ReadFull(conn, q); err != nil {
					return
				}
				m := c.build(q, true)
				if m == nil {
					return
				}
				conn.Write(binary.BigEndian.AppendUint16(nil, uint16(len(m))))
				conn.Write(m)
			}(conn)
		}
	}()
	return pc.LocalAddr().String(), func() { pc.Close(); l.Close() }
}

// norm takes "lookup NAME: " and " on SERVER" out of an error line.
func norm(msg, server string) string {
	msg = strings.ReplaceAll(msg, " on "+server, "")
	if strings.HasPrefix(msg, "lookup ") {
		if k := strings.Index(msg, ": "); k >= 0 {
			msg = msg[k+2:]
		}
	}
	return msg
}

// lookup runs the case's lookup against addr and renders the records
// sorted or the error, as std/dns's test renders both.
func lookup(addr string, c dnsCase) string {
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}}
	ctx := context.Background()
	w := strings.Fields(c.line)
	var recs []string
	var err error
	switch w[0] {
	case "mx":
		var xs []*net.MX
		xs, err = r.LookupMX(ctx, w[1])
		for _, x := range xs {
			recs = append(recs, fmt.Sprintf("mx %d %s", x.Pref, x.Host))
		}
	case "txt":
		var xs []string
		xs, err = r.LookupTXT(ctx, w[1])
		for _, x := range xs {
			recs = append(recs, "txt "+hex.EncodeToString([]byte(x)))
		}
	case "srv":
		var xs []*net.SRV
		_, xs, err = r.LookupSRV(ctx, w[1], w[2], w[3])
		for _, x := range xs {
			recs = append(recs, fmt.Sprintf("srv %d %d %d %s", x.Priority, x.Weight, x.Port, x.Target))
		}
	case "cname":
		var x string
		x, err = r.LookupCNAME(ctx, w[1])
		if err == nil {
			recs = append(recs, "cname "+x)
		}
	case "ns":
		var xs []*net.NS
		xs, err = r.LookupNS(ctx, w[1])
		for _, x := range xs {
			recs = append(recs, "ns "+x.Host)
		}
	default:
		recs, err = r.LookupAddr(ctx, w[1])
		for k := range recs {
			recs[k] = "ptr " + recs[k]
		}
	}
	// Go returns the records it kept with a malformed-record error;
	// std/dns returns the records alone (its doc)
	var de *net.DNSError
	if err != nil && !(errors.As(err, &de) && strings.Contains(de.Err, "invalid names") && len(recs) > 0) {
		return "error " + norm(err.Error(), addr) + "\n"
	}
	if w[0] == "txt" {
		// std/dns leaves out a record that is not UTF-8 (its doc: a Str
		// is UTF-8), Err when all are; Go keeps them
		kept := recs[:0]
		for _, x := range recs {
			if d, _ := hex.DecodeString(strings.TrimPrefix(x, "txt ")); utf8.Valid(d) {
				kept = append(kept, x)
			}
		}
		if len(kept) == 0 && len(recs) > 0 {
			return "error DNS response contained records which are not UTF-8\n"
		}
		recs = kept
	}
	sort.Strings(recs)
	return strings.Join(recs, "\n") + "\n"
}

func parse(in []byte) (dnsCase, bool) {
	k := strings.IndexByte(string(in), '\n')
	if k < 0 || len(in) < k+8 {
		return dnsCase{}, false
	}
	c := dnsCase{line: string(in[:k])}
	copy(c.counts[:], in[k+1:k+7])
	f := in[k+7]
	c.rcode = f & 0x0f
	c.lame = f&0x10 != 0
	c.trunc = f&0x20 != 0
	c.records = in[k+8:]
	return c, true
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
		in, err := hex.DecodeString(h)
		if err != nil || f[1] != "client" {
			fmt.Fprintf(os.Stderr, "dns: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		c, ok := parse(in)
		if !ok {
			fmt.Fprintf(os.Stderr, "dns: bad input %q\n", sc.Text())
			os.Exit(2)
		}
		a := "error cannot unmarshal DNS message\n"
		if !strictlyFails(c) {
			addr, stop := serve(c)
			a = lookup(addr, c)
			stop()
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

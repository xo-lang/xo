// Command udp is std/udp's reference program (decision 0764 items 7 and
// 9, task #1505): each `ID KIND HEX` line in, Go's net package answer
// out as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - step: the input is one step of the old differential test
//     (scripts/udpdiff/xo): "listen ADDR" and "dial ADDR" answer ok or
//     error (their address texts differ by design), "port TEXT" answers
//     ok or the exact error of listening on "127.0.0.1:"+TEXT, and
//     "send VIA LEN MAX SEED" exchanges datagrams of LEN bytes from a
//     second loopback socket and answers each read's length, first and
//     last 8 bytes, and whether the sender is the peer (udfSend).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

func payload(n, seed int) []byte {
	b := make([]byte, n)
	for k := range b {
		b[k] = byte((seed + 7*k) % 256)
	}
	return b
}

func show(d []byte) string {
	head, tail := d, d
	if len(d) > 8 {
		head, tail = d[:8], d[len(d)-8:]
	}
	return fmt.Sprintf("%d %s %s", len(d), hex.EncodeToString(head), hex.EncodeToString(tail))
}

func fromOf(from, want net.Addr) string {
	if from.String() == want.String() {
		return "peer"
	}
	return "other " + from.String()
}

func send(w []string) (string, error) {
	n, _ := strconv.Atoi(w[2])
	max, _ := strconv.Atoi(w[3])
	seed, _ := strconv.Atoi(w[4])
	a, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer a.Close()
	dial := w[1] == "dial"
	var b net.PacketConn
	var bc net.Conn
	if dial {
		bc, err = net.Dial("udp", a.LocalAddr().String())
	} else {
		b, err = net.ListenPacket("udp", "127.0.0.1:0")
	}
	if err != nil {
		return "", err
	}
	var blocal net.Addr
	if dial {
		defer bc.Close()
		blocal = bc.LocalAddr()
		_, err = bc.Write(payload(n, seed))
	} else {
		defer b.Close()
		blocal = b.LocalAddr()
		_, err = b.WriteTo(payload(n, seed), a.LocalAddr())
	}
	if err != nil {
		return "", err
	}
	buf := make([]byte, max)
	k, from, err := a.ReadFrom(buf)
	if err != nil {
		return "", err
	}
	first := show(buf[:k]) + " " + fromOf(from, blocal)
	if _, err := a.WriteTo(payload(n, seed+1), from); err != nil {
		return "", err
	}
	buf2 := make([]byte, max)
	var second string
	if dial {
		k, err = bc.Read(buf2)
		if err != nil {
			return "", err
		}
		second = show(buf2[:k]) + " peer"
	} else {
		var f2 net.Addr
		k, f2, err = b.ReadFrom(buf2)
		if err != nil {
			return "", err
		}
		second = show(buf2[:k]) + " " + fromOf(f2, a.LocalAddr())
	}
	return first + "\n" + second, nil
}

// step is one step's answer.
func step(line string) string {
	w := strings.Split(line, " ")
	switch w[0] {
	case "listen":
		c, err := net.ListenPacket("udp", w[1])
		if err != nil {
			return "error"
		}
		c.Close()
		return "ok"
	case "dial":
		c, err := net.Dial("udp", w[1])
		if err != nil {
			return "error"
		}
		c.Close()
		return "ok"
	case "port":
		c, err := net.ListenPacket("udp", "127.0.0.1:"+w[1])
		if err != nil {
			return err.Error()
		}
		c.Close()
		return "ok"
	}
	s, err := send(w)
	if err != nil {
		return "error"
	}
	return s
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
		if err != nil || f[1] != "step" {
			fmt.Fprintf(os.Stderr, "udp: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(step(string(in)))))
	}
}

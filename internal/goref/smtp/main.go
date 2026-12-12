// Command smtp is std/smtp's reference program (decision 0764 item 7,
// task #1404): each `ID KIND HEX` line in, Go 1.26 net/smtp's answer out
// as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - session: one SendMail against a scripted server on 127.0.0.1.
//
// The input's lines, all hex but the two numbers, are the script and the
// message: greeting, whether EHLO succeeds, the extension lines joined by
// ";", the HELO reply, the AUTH reply, the answer to a 334 challenge, the
// MAIL reply, the RCPT replies joined by ";" (one per recipient, "250
// 2.1.5 ok" when empty), the DATA reply, the reply that ends the data,
// the QUIT reply, the sender, the recipients joined by ";", the message,
// and the authentication (0 none, 1 PLAIN user/pw, 2 CRAM-MD5
// user/pass). A reply's lines are joined by "\n", as scripts/stdcorpus
// smtp.go writes them. The answer is the result ("ok" or
// "err CODE MSG", Go's error text) and the server's transcript (the
// client's lines, the data payload folded as "== data" and its lines
// joined by "|"), the two joined by "\n".
//
// The same fake server and SendMail run as internal/stdtest
// TestSmtpFuzz (task #90) and the committed corpus (scripts/stdcorpus
// smtp.go), so the property compares what those already compare, on
// cases from the test's own generator.
package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"time"
)

// script is the fake server's replies; each reply's lines are joined by
// "\n" and written with CRLF (scripts/stdcorpus smtp.go's smtpScript).
type script struct {
	greet, ext, helo, auth, auth2, mail, rcpts, data, end, quit string
	ehloOK                                                      bool
}

// serve answers one session on c: the client's lines (the DATA payload
// as one line of |-joined lines after "== data").
func serve(c net.Conn, s script) []string {
	defer c.Close()
	// a script that leaves the client waiting ends here instead of hanging
	c.SetDeadline(time.Now().Add(30 * time.Second))
	var seen []string
	write := func(r string) {
		for _, l := range strings.Split(r, "\n") {
			c.Write([]byte(l + "\r\n"))
		}
	}
	write(s.greet)
	rd := bufio.NewReader(c)
	rcpts := strings.Split(s.rcpts, ";")
	nrcpt := 0
	inData := false
	data := ""
	authed := false
	for {
		line, err := rd.ReadString('\n')
		if errors.Is(err, os.ErrDeadlineExceeded) {
			panic(fmt.Sprintf("smtp ref: a script leaves the client waiting: %+v", s))
		}
		if err != nil {
			return seen
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if inData {
			if line == "." {
				inData = false
				seen = append(seen, "== data", data)
				write(s.end)
			} else {
				data += line + "|"
			}
			continue
		}
		seen = append(seen, line)
		var reply string
		switch {
		case strings.HasPrefix(line, "EHLO"):
			if !s.ehloOK {
				reply = "502 5.5.1 no EHLO"
			} else {
				lines := []string{"mail.test"}
				if s.ext != "" {
					lines = append(lines, strings.Split(s.ext, ";")...)
				}
				var rs []string
				for k, e := range lines {
					sep := "-"
					if k == len(lines)-1 {
						sep = " "
					}
					rs = append(rs, "250"+sep+e)
				}
				reply = strings.Join(rs, "\n")
			}
		case strings.HasPrefix(line, "HELO"):
			reply = s.helo
		case strings.HasPrefix(line, "AUTH"):
			reply = s.auth
			// a 334 challenge: the next line answers it
			authed = strings.HasPrefix(s.auth, "334")
		case authed && !strings.HasPrefix(line, "MAIL") && !strings.HasPrefix(line, "QUIT") && !strings.HasPrefix(line, "*"):
			// a CRAM-MD5 response line
			reply = s.auth2
			authed = false
		case strings.HasPrefix(line, "MAIL"):
			reply = s.mail
		case strings.HasPrefix(line, "RCPT"):
			reply = "250 2.1.5 ok"
			if nrcpt < len(rcpts) && rcpts[nrcpt] != "" {
				reply = rcpts[nrcpt]
			}
			nrcpt++
		case line == "DATA":
			reply = s.data
			if strings.HasPrefix(s.data, "354") {
				inData = true
			}
		case line == "QUIT":
			write(s.quit)
			return seen
		default:
			reply = "500 5.5.2 unknown"
		}
		write(reply)
	}
}

// errText is the code and Go's own error text, as the corpus writes it.
func errText(err error) string {
	var te *textproto.Error
	code := 0
	if errors.As(err, &te) {
		code = te.Code
	}
	return fmt.Sprintf("err %d %s", code, err.Error())
}

// run is SendMail against the script: the transcript and the result.
func run(s script, from string, to []string, msg string, kind int) ([]string, string) {
	l, err := listenCase()
	if err != nil {
		panic(err)
	}
	done := make(chan []string, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			done <- nil
			return
		}
		done <- serve(c, s)
	}()
	var a smtp.Auth
	switch kind {
	case 1:
		a = smtp.PlainAuth("", "user", "pw", "127.0.0.1")
	case 2:
		a = smtp.CRAMMD5Auth("user", "pass")
	}
	res := "ok"
	if err := smtp.SendMail(l.Addr().String(), a, from, to, []byte(msg)); err != nil {
		res = errText(err)
	}
	l.Close()
	seen := <-done
	return seen, res
}

func answer(kind, in string) (string, bool) {
	if kind != "session" {
		return "", false
	}
	f := strings.Split(in, "\n")
	if len(f) != 15 {
		return "", false
	}
	hx := func(s string) (string, bool) {
		b, err := hex.DecodeString(s)
		return string(b), err == nil
	}
	vals := make([]string, 0, 15)
	for _, i := range []int{0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13} {
		v, ok := hx(f[i])
		if !ok {
			return "", false
		}
		vals = append(vals, v)
	}
	if f[1] != "0" && f[1] != "1" {
		return "", false
	}
	kindN, err := strconv.Atoi(f[14])
	if err != nil || kindN < 0 || kindN > 2 {
		return "", false
	}
	s := script{
		greet: vals[0], ehloOK: f[1] == "1", ext: vals[1], helo: vals[2],
		auth: vals[3], auth2: vals[4], mail: vals[5], rcpts: vals[6],
		data: vals[7], end: vals[8], quit: vals[9],
	}
	from := vals[10]
	to := strings.Split(vals[11], ";")
	msg := vals[12]
	seen, res := run(s, from, to, msg, kindN)
	out := res + "\n" + strings.Join(seen, "‣")
	return hex.EncodeToString([]byte(out)), true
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
			fmt.Fprintf(os.Stderr, "smtp: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

// lastPort is the port the case before this one listened on (task #2038):
// each case listened on a new port, which with the client's and the
// TIME_WAIT left by every case ran a long property row out of ports (sql
// fuzz seed 225 failed after 115000 cases with this side answering "err
// listen"), as Xo's peer_listen did before task #2034. A case listens on
// the port the one before it closed (SO_REUSEADDR, which Go sets), and on
// any free port when that fails.
var lastPort = "0"

// listenCase is one case's listener, closed by the case as before.
func listenCase() (net.Listener, error) {
	l, err := net.Listen("tcp", "127.0.0.1:"+lastPort)
	if err != nil && lastPort != "0" {
		l, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err == nil {
		_, lastPort, _ = net.SplitHostPort(l.Addr().String())
	}
	return l, err
}

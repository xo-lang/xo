package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func rss(pid string) int {
	out, err := exec.Command("ps", "-o", "rss=", "-p", pid).Output()
	if err != nil {
		return -1
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// soak runs against `ui37 PORT main`: rounds of 10k Msgs from 20 writers
// with live sockets opening and closing, RSS sampled after each round.
func soak(port, pid string) {
	c := newC(port)
	nonce := fmt.Sprint(time.Now().UnixNano())
	start, _ := c.model("tok-root")
	if start == nil {
		t("soak: model readable", false)
		return
	}
	const W, PerRound = 20, 10000
	// 20 rounds: RSS is measured from round 10, past the heap's warm-up
	Rounds := 20
	if n, err := strconv.Atoi(os.Getenv("SOAK_ROUNDS")); err == nil && n >= 3 {
		Rounds = n
	}
	var samples []int
	var errs int64
	total := 0
	for round := 0; round < Rounds; round++ {
		var wg sync.WaitGroup
		stop := make(chan struct{})
		// live socket churn alongside
		var opened int64
		live := 8
		if os.Getenv("SOAK_LIVE") == "0" {
			live = 0
		}
		for k := 0; k < live; k++ {
			wg.Add(1)
			go func(k int) {
				defer wg.Done()
				for {
					select {
					case <-stop:
						return
					default:
					}
					q := ""
					if k%2 == 0 {
						q = "?push=1&q="
					}
					cn, _, err := dialWS(port, "/_xo/live"+q, fmt.Sprintf("tok-u%d", k), "")
					if err != nil {
						atomic.AddInt64(&errs, 1)
						time.Sleep(20 * time.Millisecond)
						continue
					}
					atomic.AddInt64(&opened, 1)
					cn.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
					for {
						_, b, err := cn.ReadMessage()
						if err != nil {
							break
						}
						leak("soak live", b)
					}
					cn.Close()
				}
			}(k)
		}
		var wwg sync.WaitGroup
		for w := 0; w < W; w++ {
			wwg.Add(1)
			go func(w int) {
				defer wwg.Done()
				tok := fmt.Sprintf("tok-u%d", w)
				client := fmt.Sprintf("s%d-%d-%s", round, w, nonce)
				per := PerRound / W
				seq := 1
				if os.Getenv("SOAK_SAMEIDS") == "1" {
					// one client id per writer for every round: seqs continue
					client = fmt.Sprintf("s-%d-%s", w, nonce)
					seq = round*per + 1
					per = (round + 1) * per
				}
				for seq <= per {
					k := min(5, per-seq+1)
					var es []Env
					for i := 0; i < k; i++ {
						es = append(es, Env{Seq: seq + i, Msg: inc(1)})
					}
					_, s := c.sync(tok, Up{Client: client, Ver: 0, Msgs: es}, "thin=1")
					if s == nil {
						atomic.AddInt64(&errs, 1)
						continue
					}
					seq = s.Down.Acked + 1
				}
			}(w)
		}
		wwg.Wait()
		close(stop)
		wg.Wait()
		total += PerRound
		time.Sleep(300 * time.Millisecond)
		samples = append(samples, rss(pid))
		fmt.Printf("NOTE  soak round %d: %d Msgs total, %d live sockets opened, RSS %d KB\n", round+1, total, opened, samples[len(samples)-1])
	}
	mm, _ := c.model("tok-root")
	t(fmt.Sprintf("soak: count grew by exactly %d", total), mm != nil && mm.Count-start.Count == total, mm.Count-start.Count)
	t("soak: no failed sync or dial", errs == 0, errs)
	// a leak per Msg grows RSS linearly; the heap's growth here is
	// warm-up that slows and stops: one 40 round run on host 2
	// (2026-12-07, task #1655) grew about 350 bytes per Msg from round 2
	// to 6, the window this bound used to read (0.59.1's ui item, raised
	// to 400 by 01577cf1ee), and about 30 from round 20 to 40, while the
	// live heap stayed flat. So the bound is 200 bytes per Msg read from
	// round 10 to the last (round 2 when SOAK_ROUNDS is under 12): 106,
	// 120 and 117 in three runs of the 0.59.1 seed on host 2. The
	// heap keeps freed small-class pages (task #1669). keepall, which
	// keeps every log entry, grows linearly.
	from := 2
	if Rounds >= 12 {
		from = 10
	}
	grow := samples[len(samples)-1] - samples[from-1]
	per := float64(grow*1024) / float64(total-from*PerRound)
	name := fmt.Sprintf("soak: RSS from round %d to %d grew %d KB, %.0f bytes per Msg (< 200)", from, Rounds, grow, per)
	// run.sh starts this server with XO_THP=off (task #903)
	t(name, per < 200, samples)
	ok := false
	for i := 0; i < 50; i++ {
		r := c.do("GET", "/live-count", "", "", nil, nil)
		if string(r.body) == "0" {
			ok = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	t("soak: live connections back to 0", ok)
	// many distinct client ids: each binds an owner and a last seq forever
	r0 := rss(pid)
	var wg sync.WaitGroup
	for w := 0; w < 20; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				c.sync("tok-u1", Up{Client: fmt.Sprintf("id-%d-%d-%s-%s", w, i, nonce, strings.Repeat("k", 200)), Ver: 0, Msgs: envs(1, inc(1))}, "thin=1")
			}
		}(w)
	}
	wg.Wait()
	r1 := rss(pid)
	fmt.Printf("NOTE  10000 new client ids (220-byte ids): RSS %d -> %d KB (each id is kept in the model's seqs and owners)\n", r0, r1)
	t("soak: server up", c.alive())
}

// rawws sends malformed websocket frames on raw TCP to the live socket and
// checks the server closes them and stays up.
func rawws(port string) {
	c := newC(port)
	frame := func(fin bool, op byte, mask bool, payload []byte, lenOverride int64) []byte {
		b0 := op
		if fin {
			b0 |= 0x80
		}
		out := []byte{b0}
		n := int64(len(payload))
		if lenOverride >= 0 {
			n = lenOverride
		}
		mb := byte(0)
		if mask {
			mb = 0x80
		}
		switch {
		case n < 126:
			out = append(out, mb|byte(n))
		case n < 65536:
			out = append(out, mb|126, byte(n>>8), byte(n))
		default:
			out = append(out, mb|127)
			for i := 7; i >= 0; i-- {
				out = append(out, byte(uint64(n)>>(8*i)))
			}
		}
		if mask {
			key := []byte{1, 2, 3, 4}
			out = append(out, key...)
			for i, x := range payload {
				out = append(out, x^key[i%4])
			}
		} else {
			out = append(out, payload...)
		}
		return out
	}
	cases := []struct {
		name string
		data []byte
	}{
		{"unmasked client frame", frame(true, 1, false, []byte("hi"), -1)},
		{"reserved opcode 3", frame(true, 3, true, []byte("x"), -1)},
		{"reserved opcode 11", frame(true, 11, true, []byte("x"), -1)},
		{"RSV bits set", append([]byte{0xF1}, frame(true, 1, true, []byte("x"), -1)[1:]...)},
		{"fragmented ping", frame(false, 9, true, []byte("x"), -1)},
		{"control frame of 200 bytes", frame(true, 9, true, make([]byte, 200), -1)},
		{"close with code 999", frame(true, 8, true, []byte{3, 0xe7}, -1)},
		{"close with 1 byte", frame(true, 8, true, []byte{3}, -1)},
		{"text with invalid UTF-8", frame(true, 1, true, []byte{0xff, 0xfe, 0xfd}, -1)},
		{"continuation without start", frame(true, 0, true, []byte("x"), -1)},
		{"length 2^63-1", frame(true, 2, true, nil, 1<<62)},
		{"length 64 MB claimed", frame(true, 2, true, nil, 64<<20)},
		{"half a header", []byte{0x81}},
		{"10k fragments", func() []byte {
			var b []byte
			b = append(b, frame(false, 1, true, []byte("a"), -1)...)
			for i := 0; i < 10000; i++ {
				b = append(b, frame(false, 0, true, []byte("a"), -1)...)
			}
			return b
		}()},
	}
	for _, cs := range cases {
		conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 3*time.Second)
		if err != nil {
			t("rawws dial", false, err)
			continue
		}
		key := make([]byte, 16)
		rand.Read(key)
		req := "GET /_xo/live HTTP/1.1\r\nHost: 127.0.0.1:" + port + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + base64.StdEncoding.EncodeToString(key) + "\r\nOrigin: http://127.0.0.1:" + port + "\r\nAuthorization: Bearer tok-alice\r\n\r\n"
		conn.Write([]byte(req))
		br := bufio.NewReader(conn)
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		line, _ := br.ReadString('\n')
		for {
			l, err := br.ReadString('\n')
			if err != nil || l == "\r\n" {
				break
			}
		}
		if !strings.Contains(line, "101") {
			t("rawws upgrade ("+cs.name+")", false, line)
			conn.Close()
			continue
		}
		conn.Write(cs.data)
		// the server should close: read until EOF within 5 s
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		buf := make([]byte, 4096)
		closed := false
		for {
			_, err := br.Read(buf)
			if err != nil {
				closed = !strings.Contains(err.Error(), "timeout")
				break
			}
		}
		conn.Close()
		up := c.alive()
		if cs.name == "half a header" || cs.name == "length 2^63-1" || cs.name == "length 64 MB claimed" || cs.name == "10k fragments" {
			// waiting for more bytes is fine; the server must stay up
			fmt.Printf("NOTE  raw frame: %s: closed within 5 s: %v\n", cs.name, closed)
			t("raw frame: "+cs.name+": server up", up)
			continue
		}
		t("raw frame: "+cs.name+": connection closed, server up", closed && up, "closed=", closed, " up=", up)
	}
}

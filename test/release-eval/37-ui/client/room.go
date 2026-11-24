package main

import (
	"encoding/binary"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// roomView is ui.room_view in Go (decision 0695's frame format).
func roomView(last, f []byte) (tick, ack uint64, view []byte, ok bool) {
	if len(f) == 0 {
		return
	}
	kind := f[0]
	at := 1
	tk, n := binary.Uvarint(f[at:])
	if n <= 0 {
		return
	}
	at += n
	ak, n := binary.Uvarint(f[at:])
	if n <= 0 {
		return
	}
	at += n
	if kind == 0 {
		return tk, ak, append([]byte(nil), f[at:]...), true
	}
	if kind != 1 {
		return
	}
	vl, n := binary.Uvarint(f[at:])
	if n <= 0 || vl > uint64(len(last)+len(f)) {
		return
	}
	at += n
	out := make([]byte, 0, vl)
	pos := 0
	for at < len(f) {
		skip, n1 := binary.Uvarint(f[at:])
		if n1 <= 0 {
			return
		}
		at += n1
		cnt, n2 := binary.Uvarint(f[at:])
		if n2 <= 0 {
			return
		}
		at += n2
		if uint64(pos)+skip > uint64(len(last)) || uint64(at)+cnt > uint64(len(f)) || uint64(pos)+skip+cnt > vl {
			return
		}
		out = append(out, last[pos:pos+int(skip)]...)
		out = append(out, f[at:at+int(cnt)]...)
		pos += int(skip) + int(cnt)
		at += int(cnt)
	}
	if int(vl) > pos {
		if int(vl) > len(last) {
			return
		}
		out = append(out, last[pos:vl]...)
	}
	return tk, ak, out, true
}

var viewRe = regexp.MustCompile(`^t=(\d+);me=(-?\d+);n=(\d+);in=(\d+)$`)

type player struct {
	conn   *websocket.Conn
	mu     sync.Mutex
	last   []byte
	frames int
	bad    int
	ticks  []uint64
	times  []time.Time
	ack    uint64
	view   string
	closed bool
}

func joinRoom(port, room, tok string) (*player, error) {
	cn, _, err := dialWS(port, "/g/_xo/room?room="+room, tok, "")
	if err != nil {
		return nil, err
	}
	p := &player{conn: cn}
	go func() {
		for {
			_, b, err := cn.ReadMessage()
			if err != nil {
				p.mu.Lock()
				p.closed = true
				p.mu.Unlock()
				return
			}
			leak("room frame", b)
			p.mu.Lock()
			tk, ak, v, ok := roomView(p.last, b)
			if !ok || !viewRe.Match(v) {
				p.bad++
			} else {
				p.last = v
				p.frames++
				p.ticks = append(p.ticks, tk)
				p.times = append(p.times, time.Now())
				p.ack = ak
				p.view = string(v)
			}
			p.mu.Unlock()
		}
	}()
	return p, nil
}

func (p *player) snap() (string, uint64, int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.view, p.ack, p.frames, p.bad
}

func field(view, k string) int {
	m := viewRe.FindStringSubmatch(view)
	if m == nil {
		return -999
	}
	i := map[string]int{"t": 1, "me": 2, "n": 3, "in": 4}[k]
	v, _ := strconv.Atoi(m[i])
	return v
}

func stats(c *C) map[string]int {
	r := c.do("GET", "/stats", "", "", nil, nil)
	out := map[string]int{}
	for _, kv := range strings.Fields(string(r.body)) {
		k, v, _ := strings.Cut(kv, "=")
		out[k], _ = strconv.Atoi(v)
	}
	return out
}

// room runs against any ui37 instance (rooms are mounted at /g, 20 Hz,
// idle 1.5 s, snapshot every 1 s).
func room(port string) {
	c := newC(port)
	nonce := fmt.Sprint(time.Now().UnixNano() % 1000000)
	// refusals
	for _, name := range []string{"", "UPPER", "a/b", "..", "%2e%2e", strings.Repeat("a", 17), "a%00b"} {
		_, hr, err := dialWS(port, "/g/_xo/room?room="+name, "tok-alice", "")
		t(fmt.Sprintf("room name %q is 404", name), err != nil && status(hr) == 404, status(hr))
	}
	_, hr, err := dialWS(port, "/g/_xo/room?room=lobby", "tok-alice", "http://evil.example")
	t("room socket with a foreign Origin is 403", err != nil && status(hr) == 403, status(hr))

	// step rate: one player for 3 s
	rn := "r" + nonce
	a, err := joinRoom(port, rn, "tok-alice")
	if err != nil {
		t("join room", false, err)
		return
	}
	s0 := stats(c)
	time.Sleep(3 * time.Second)
	a.mu.Lock()
	ticks := append([]uint64(nil), a.ticks...)
	times := append([]time.Time(nil), a.times...)
	a.mu.Unlock()
	if len(ticks) < 2 {
		t("room frames arrive", false, len(ticks))
		return
	}
	rate := float64(ticks[len(ticks)-1]-ticks[0]) / times[len(times)-1].Sub(times[0]).Seconds()
	fps := float64(len(ticks)-1) / times[len(times)-1].Sub(times[0]).Seconds()
	s1 := stats(c)
	fmt.Printf("NOTE  room step rate %.1f ticks/s (hz 20), %.1f frames/s to one player, late ticks %d\n", rate, fps, s1["late"]-s0["late"])
	t("a room steps at its rate (20 Hz +-15%)", rate > 17 && rate < 23, rate)
	t("one frame per tick when the view changes every tick", fps > 17 && fps < 23, fps)
	_, _, _, bad := a.snap()
	t("every frame decodes (room_view in Go) to the view", bad == 0, bad)

	// inputs: acks and positions; malformed inputs are ignored
	a.conn.WriteMessage(websocket.TextMessage, []byte(`{"s":1,"i":3}`))
	a.conn.WriteMessage(websocket.TextMessage, []byte(`{"s":2,"i":2}`))
	time.Sleep(300 * time.Millisecond)
	v, ack, _, _ := a.snap()
	t("inputs move the player and are acked", field(v, "me") == 5 && ack == 2, v, " ack ", ack)
	for _, junk := range []string{`not json`, `{"s":"x","i":1}`, `{"s":3}`, `{"s":3,"i":"x"}`, `{"s":3,"i":1e400}`, `[1,2]`, `{"s":3,"i":99999999999999999999999}`, `{"s":3,"i":1,"x":` + strings.Repeat("[", 50000) + strings.Repeat("]", 50000) + `}`} {
		a.conn.WriteMessage(websocket.TextMessage, []byte(junk))
	}
	a.conn.WriteMessage(websocket.BinaryMessage, []byte{0, 1, 2, 3, 0xff})
	a.conn.WriteMessage(websocket.TextMessage, []byte(`{"s":9,"i":100}`))
	time.Sleep(300 * time.Millisecond)
	v, ack, _, _ = a.snap()
	a.mu.Lock()
	closed := a.closed
	a.mu.Unlock()
	t("malformed inputs are ignored; an out-of-range input is acked and does not move", !closed && field(v, "me") == 5 && ack == 9, v, " ack ", ack, " closed ", closed)
	// a second player sees both; a client-chosen seq is reported back as given
	b, err := joinRoom(port, rn, "tok-bob")
	if err == nil {
		time.Sleep(300 * time.Millisecond)
		vb, _, _, _ := b.snap()
		va, _, _, _ := a.snap()
		t("two players: both views show n=2", field(vb, "n") == 2 && field(va, "n") == 2, vb, va)
		b.conn.WriteMessage(websocket.TextMessage, []byte(`{"s":-7,"i":1}`))
		time.Sleep(200 * time.Millisecond)
		_, ackb, _, _ := b.snap()
		fmt.Printf("NOTE  a negative input seq -7 is acked as %d (seqs are the client's own)\n", int64(ackb))
	}
	// a 2 MB input closes that connection only
	big := `{"s":10,"i":` + strings.Repeat("1", 2<<20) + `}`
	a.conn.WriteMessage(websocket.TextMessage, []byte(big))
	time.Sleep(500 * time.Millisecond)
	a.mu.Lock()
	closed = a.closed
	a.mu.Unlock()
	_, _, fb0, _ := b.snap()
	time.Sleep(300 * time.Millisecond)
	_, _, fb1, _ := b.snap()
	t("a 2 MB input closes its connection; the other player keeps getting frames", closed && fb1 > fb0, closed, fb0, fb1)

	// flood: one connection sends inputs as fast as it can for 3 s; the
	// other player's frame rate and the late ticks are measured
	f, err := joinRoom(port, rn, "tok-carol")
	if err == nil && b != nil {
		var sent int64
		stop := make(chan struct{})
		go func() {
			msg := []byte(`{"s":1,"i":1}`)
			for {
				select {
				case <-stop:
					return
				default:
				}
				if f.conn.WriteMessage(websocket.TextMessage, msg) != nil {
					return
				}
				atomic.AddInt64(&sent, 1)
			}
		}()
		l0 := stats(c)
		_, _, n0, _ := b.snap()
		tm0 := time.Now()
		time.Sleep(3 * time.Second)
		_, _, n1, _ := b.snap()
		el := time.Since(tm0).Seconds()
		close(stop)
		l1 := stats(c)
		vb, _, _, _ := b.snap()
		bfps := float64(n1-n0) / el
		fmt.Printf("NOTE  flood: %d inputs in %.1fs from one player (%.0f/s); other player %.1f frames/s; late ticks %d; step_us +%d; inputs stepped %d\n", sent, el, float64(sent)/el, bfps, l1["late"]-l0["late"], l1["step_us"]-l0["step_us"], field(vb, "in"))
		t("under an input flood the other player still gets >= 15 frames/s", bfps >= 15, bfps)
		t("server up after the flood", c.alive())
		f.conn.Close()
	}
	a.conn.Close()
	if b != nil {
		b.conn.Close()
	}

	// many rooms: 300 rooms opened and left; all close after idle_ms
	o0 := stats(c)["open"]
	for i := 0; i < 300; i++ {
		p, err := joinRoom(port, fmt.Sprintf("m%s%d", nonce[:4], i), "tok-u1")
		if err == nil {
			p.conn.Close()
		}
	}
	peak := stats(c)["open"]
	closedAll := false
	for i := 0; i < 60; i++ {
		if stats(c)["open"] == 0 {
			closedAll = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Printf("NOTE  300 rooms opened by one principal: open %d -> peak %d\n", o0, peak)
	t("300 opened rooms all close after idle_ms", closedAll, stats(c))
	// a room opened again starts from its snapshot (tick continues)
	p2, err := joinRoom(port, rn, "tok-alice")
	if err == nil {
		time.Sleep(300 * time.Millisecond)
		v, _, _, _ := p2.snap()
		a.mu.Lock()
		lastTick := a.ticks[len(a.ticks)-1]
		a.mu.Unlock()
		t("a reopened room starts from its snapshot (ticks continue)", field(v, "t") >= int(lastTick)-25 && field(v, "t") > 60, v, " last tick before close ", lastTick)
		p2.conn.Close()
	}
	t("server up after rooms", c.alive())
}

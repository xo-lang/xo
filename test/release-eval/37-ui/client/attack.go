package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func chatHas(mm *Model, l Line) int {
	n := 0
	for _, x := range mm.Chat {
		if x == l {
			n++
		}
	}
	return n
}

// attack runs against `ui37 PORT main`: auth, redact, allow, server
// fields, malformed and forged syncs, live sockets, XSS, confirm.
func attack(port string) {
	c := newC(port)
	nonce := fmt.Sprint(time.Now().UnixNano())

	// ---- unauthenticated ----
	r := c.do("GET", "/", "", "", nil, nil)
	t("GET / without a principal is 401", r.status == 401, r.status)
	r = c.do("GET", "/", "tok-mallory", "", nil, nil)
	t("GET / with an unknown token is 401", r.status == 401, r.status)
	r, _ = c.sync("", Up{Client: "anon", Ver: 0, Msgs: envs(1, inc(1))}, "")
	t("sync without a principal is 401", r.status == 401, r.status)
	_, hr, err := dialWS(port, "/_xo/live", "", "")
	t("live socket without a principal is refused (401)", err != nil && status(hr) == 401, status(hr), err)
	_, hr, err = dialWS(port, "/g/_xo/room?room=lobby", "", "")
	t("room socket without a principal is refused (401)", err != nil && status(hr) == 401, status(hr), err)
	mm, _ := c.model("tok-root")
	t("an unauthenticated sync changed nothing", mm != nil && mm.Count == 0, mm)

	// ---- content types and malformed bodies ----
	good, _ := json.Marshal(Up{Client: "ct-" + nonce, Ver: 0, Msgs: envs(1, inc(1))})
	for _, ct := range []string{"", "text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x", "text/plain; charset=application/json"} {
		r = c.do("POST", "/_xo/sync", "tok-alice", ct, good, nil)
		t(fmt.Sprintf("sync with Content-Type %q is 415", ct), r.status == 415, r.status, string(r.body))
	}
	bad := map[string]string{
		"empty":                     ``,
		"truncated":                 `{"client":"x","ver":0,"msgs":[`,
		"null":                      `null`,
		"array":                     `[]`,
		"client number":             `{"client":1,"ver":0,"msgs":[]}`,
		"ver string":                `{"client":"x","ver":"0","msgs":[]}`,
		"msgs missing":              `{"client":"x","ver":0}`,
		"unknown variant":           `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Nope":{}}}]}`,
		"variant two keys":          `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Inc":{"by":1},"Reset":{}}}]}`,
		"field wrong type":          `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Inc":{"by":"9"}}}]}`,
		"field missing":             `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Say":{"user":"alice"}}}]}`,
		"seq float":                 `{"client":"x","ver":0,"msgs":[{"seq":1.5,"msg":{"Inc":{"by":1}}}]}`,
		"seq huge":                  `{"client":"x","ver":0,"msgs":[{"seq":1e40,"msg":{"Inc":{"by":1}}}]}`,
		"by overflow":               `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Inc":{"by":99999999999999999999999}}}]}`,
		"invalid utf8":              "{\"client\":\"x\xff\xfe\",\"ver\":0,\"msgs\":[]}",
		"lone surrogate":            `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Say":{"user":"alice","text":"\ud800"}}}]}`,
		"nul in key":                "{\"cli\x00ent\":\"x\",\"ver\":0,\"msgs\":[]}",
		"trailing garbage":          `{"client":"x","ver":0,"msgs":[]} xx`,
		"nested 100k arrays":        `{"client":"x","ver":0,"msgs":[{"seq":1,"msg":{"Inc":{"by":` + strings.Repeat("[", 100000) + strings.Repeat("]", 100000) + `}}}]}`,
		"nested 100k unknown field": `{"client":"x","ver":0,"zz":` + strings.Repeat(`{"a":`, 100000) + `1` + strings.Repeat("}", 100000) + `,"msgs":[]}`,
	}
	for name, body := range bad {
		r = c.do("POST", "/_xo/sync", "tok-alice", "application/json", []byte(body), nil)
		ok := r.err == nil && (r.status == 400)
		if name == "lone surrogate" || name == "nested 100k unknown field" || name == "invalid utf8" {
			// a decoder may accept these (Go's encoding/json does); it must not crash
			ok = r.err == nil && (r.status == 400 || r.status == 200)
		}
		t("malformed sync ("+name+") is refused, server up", ok && c.alive(), r.status, r.err, " ", string(r.body))
	}
	// an oversized body: 70 MB is past http's 64 MB default
	big := make([]byte, 70<<20)
	copy(big, `{"client":"x","ver":0,"msgs":[],"seen":"`)
	for i := 40; i < len(big)-2; i++ {
		big[i] = 'a'
	}
	copy(big[len(big)-2:], `"}`)
	r = c.do("POST", "/_xo/sync", "tok-alice", "application/json", big, nil)
	// std/http's 64 MB cap: spec says 413; native truncates the body (the sync then
	// fails to decode, 400), the Go backend reads it all
	known("bugs/b113-http-max-body-truncates", "a 70 MB sync is 413 (http's 64 MB body cap)", r.status != 413 && r.err == nil, "status ", r.status, " ", string(r.body[:min(80, len(r.body))]))
	t("a 70 MB sync: server up", c.alive(), r.status, r.err)
	// a large but legal sync: 2000 Msgs of 400 bytes in one Up
	var many []json.RawMessage
	for i := 0; i < 2000; i++ {
		many = append(many, say("alice", strings.Repeat("x", 400)))
	}
	r, s := c.sync("tok-alice", Up{Client: "bulk-" + nonce, Ver: 0, Msgs: envs(1, many...)}, "thin=1")
	t("a 2000-Msg sync is applied in one request", s != nil && s.Down.Acked == 2000, r.status, r.err)
	r, _ = c.sync("tok-alice", Up{Client: "~server", Ver: 0, Msgs: envs(1, inc(1))}, "")
	t("a sync naming the server's client id ~server is 400", r.status == 400, r.status)

	// ---- authorization (allow) ----
	ca := "a-" + nonce
	r, s = c.sync("tok-alice", Up{Client: ca, Ver: 0, Msgs: envs(1, say("bob", "forged by alice "+nonce))}, "")
	t("alice's Say as bob is refused and acknowledged", s != nil && s.Down.Refused == 1 && s.Down.Acked == 1, r.status, string(r.body))
	r, s = c.sync("tok-alice", Up{Client: ca, Ver: 0, Msgs: envs(2, grant("alice"), m("Reset", nil))}, "")
	t("alice's Grant and Reset (admin Msgs) are refused", s != nil && s.Down.Refused == 2 && s.Down.Acked == 3, r.status, string(r.body))
	mm, _ = c.model("tok-root")
	t("refused Msgs left the model as it was", mm != nil && chatHas(mm, Line{"bob", "forged by alice " + nonce}) == 0 && !contains(mm.Admins, "alice"), mm)
	r, _ = c.sync("tok-bob", Up{Client: ca, Ver: 0, Msgs: envs(4, inc(1))}, "")
	t("bob using alice's client id is 403", r.status == 403, r.status)
	r, _ = c.sync("tok-bob", Up{Client: ca, Ver: 0, Msgs: []Env{}}, "")
	t("bob using alice's client id without Msgs is 403", r.status == 403, r.status)
	r, s = c.sync("tok-root", Up{Client: "root-" + nonce, Ver: 0, Msgs: envs(1, grant("bob"))}, "")
	t("root's Grant(bob) is applied", s != nil && s.Down.Refused == 0 && s.Down.Acked == 1, r.status)
	before, _ := c.model("tok-root")
	r, s = c.sync("tok-bob", Up{Client: "b-" + nonce, Ver: 0, Msgs: envs(1, m("Reset", nil))}, "")
	after, _ := c.model("tok-root")
	t("bob's Reset is allowed once he is an admin", s != nil && s.Down.Refused == 0 && after != nil && after.Count == 0, r.status, before, after)

	// ---- replay, order, seqs ----
	base, _ := c.model("tok-root")
	cr := "r-" + nonce
	c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: envs(1, inc(1))}, "")
	c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: envs(1, inc(1))}, "")
	c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: []Env{{1, inc(1)}, {1, inc(1)}, {1, inc(1)}}}, "")
	now, _ := c.model("tok-root")
	t("a replayed seq is applied once", now.Count == base.Count+1, base.Count, "->", now.Count)
	_, s = c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: []Env{{3, inc(5)}}}, "")
	now2, _ := c.model("tok-root")
	t("a Msg after a gap is not applied or acknowledged", s != nil && s.Down.Acked == 1 && now2.Count == now.Count, s, now2.Count)
	_, s = c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: []Env{{3, inc(5)}, {2, inc(2)}}}, "")
	now3, _ := c.model("tok-root")
	t("out of order in one sync: only the next seq applies", s != nil && s.Down.Acked == 2 && now3.Count == now.Count+2, s, now3.Count)
	_, s = c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: []Env{{0, inc(1)}, {-1, inc(1)}, {1 << 53, inc(1)}, {-9223372036854775808, inc(1)}}}, "")
	now4, _ := c.model("tok-root")
	t("seq 0, negative and huge seqs are not applied", s != nil && s.Down.Acked == 2 && now4.Count == now3.Count, s, now4.Count)
	_, s = c.sync("tok-alice", Up{Client: cr, Ver: 0, Msgs: []Env{{3, inc(1000000)}, {4, inc(-5)}, {5, inc(0)}}}, "")
	now5, _ := c.model("tok-root")
	t("Msgs update refuses (by out of range) change nothing but are acknowledged", s != nil && s.Down.Acked == 5 && now5.Count == now4.Count, s, now5.Count)
	_, s = c.sync("tok-alice", Up{Client: cr, Ver: 1 << 40, Msgs: []Env{}}, "")
	// with redact a snapshot would be the whole model: the Host sends none, and
	// the reply's html and model are the principal's
	t("with redact a client ahead of the log gets no snapshot, only its view", s != nil && string(s.Down.Reset) == "null" && s.HTML != "", s)
	_, s = c.sync("tok-alice", Up{Client: cr, Ver: -5, Msgs: []Env{}}, "")
	t("a negative version: no snapshot with redact, no crash", s != nil && string(s.Down.Reset) == "null" && c.alive(), s)

	// ---- a server field set by a client (Tag.trusted) ----
	f0, _ := c.model("tok-root")
	tag := json.RawMessage(`{"Tag":{"t":{"name":"n","trusted":true}}}`)
	c.sync("tok-alice", Up{Client: "tag-" + nonce, Ver: 0, Msgs: envs(1, tag)}, "")
	f1, _ := c.model("tok-root")
	known("bugs/b111-ui-client-sets-server-field", "a client cannot set a Msg's server field (Tagged.trusted)", f1.Forged != f0.Forged, "forged ", f0.Forged, " -> ", f1.Forged)

	// ---- redaction and server fields ----
	secretNote := "alice-private-" + nonce
	c.sync("tok-alice", Up{Client: "n-" + nonce, Ver: 0, Msgs: envs(1, note("alice", secretNote), say("alice", "hello "+nonce))}, "")
	am, araw := c.model("tok-alice")
	bm, braw := c.model("tok-bob")
	t("alice is shown her own note", am != nil && contains(am.Notes["alice"], secretNote), am)
	t("bob's model holds no note of alice", bm != nil && len(bm.Notes["alice"]) == 0 && !bytes.Contains(braw["notes"], []byte(secretNote)), braw["notes"])
	_, hasSecret := araw["secret"]
	_, hasAudit := araw["audit"]
	t("the model a client gets has no server fields (secret, audit)", araw != nil && !hasSecret && !hasAudit, keys(araw))
	t("a nested server field (vault.pin) is left out", am != nil && am.Vault["pin"] == nil && am.Vault["label"] == "v", am.Vault)
	bx := am.Boxes["alice"]
	t("serve ran (boxes[alice] exists) and its server field (pin) is left out", bx != nil && bx["label"] == "alice" && bx["pin"] == nil, am.Boxes)
	for _, tok := range []string{"tok-alice", "tok-bob", "tok-carol"} {
		r = c.do("GET", "/", tok, "", nil, nil)
		ok := r.status == 200
		if tok != "tok-alice" {
			ok = ok && !bytes.Contains(r.body, []byte(secretNote))
		}
		t("page for "+tok+" holds no other principal's note", ok, r.status)
		for _, q := range []string{"", "thin=1", "model=1", "model=1&view=0"} {
			_, s := c.sync(tok, Up{Client: "q-" + tok + q + nonce, Ver: 0, Msgs: []Env{}}, q)
			b, _ := json.Marshal(s)
			ok := s != nil
			if tok != "tok-alice" {
				ok = ok && !bytes.Contains(b, []byte(secretNote))
			}
			t("sync ?"+q+" for "+tok+" holds no other principal's note, and no log entries (redact)", ok && len(s.Down.Entries) == 0, string(b[:min(len(b), 300)]))
		}
	}
	_ = braw

	// ---- the live socket ----
	liveChecks(c, port, nonce)

	// ---- XSS ----
	xss(c, port, nonce)

	// ---- confirm: four principals race for three seats ----
	var wg sync.WaitGroup
	users := []string{"alice", "bob", "carol", "root", "u1", "u2", "u3"}
	for i, u := range users {
		wg.Add(1)
		go func(i int, u string) {
			defer wg.Done()
			c.sync("tok-"+u, Up{Client: fmt.Sprintf("book-%s-%s", u, nonce), Ver: 0, Msgs: envs(1, book(u))}, "thin=1")
		}(i, u)
	}
	wg.Wait()
	bm2, _ := c.model("tok-root")
	t("seven concurrent Books of three seats: exactly three holders, seats 0", bm2 != nil && bm2.Seats == 0 && len(bm2.Holders) == 3, bm2.Seats, bm2.Holders)
	_, s = c.sync("tok-alice", Up{Client: "book2-" + nonce, Ver: 0, Msgs: envs(1, book("bob"))}, "")
	t("a Book naming another principal is refused", s != nil && s.Down.Refused == 1, s)

	t("server still up after attack", c.alive())
}

func keys(m map[string]json.RawMessage) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// liveChecks: origin, auth, what each principal's live socket hears.
func liveChecks(c *C, port, nonce string) {
	for _, o := range []string{"http://evil.example", "null", "http://127.0.0.1.evil.example"} {
		_, hr, err := dialWS(port, "/_xo/live", "tok-alice", o)
		t("live socket with Origin "+o+" is 403", err != nil && status(hr) == 403, status(hr), err)
	}
	// another port of the same host is another origin (gorilla compares host:port)
	_, hr, err := dialWS(port, "/_xo/live", "tok-alice", "http://127.0.0.1:1")
	known("bugs/b112-websocket-origin-ignores-port", "live socket with Origin http://127.0.0.1:1 (another port) is 403", err == nil && status(hr) == 101, "status ", status(hr))
	conn, hr, err := dialWS(port, "/_xo/live", "tok-alice", "")
	t("live socket with a same-host Origin upgrades", err == nil && status(hr) == 101, status(hr), err)
	if conn != nil {
		conn.Close()
	}
	conn, hr, err = dialWS(port, "/_xo/live", "tok-alice", "-")
	fmt.Printf("NOTE  live socket without an Origin header: status %d (err %v)\n", status(hr), err)
	if conn != nil {
		conn.Close()
	}
	// a message past max_message (1 MB) closes the socket; the server stays up
	conn, _, err = dialWS(port, "/_xo/live", "tok-alice", "")
	if err == nil {
		conn.ReadMessage()
		werr := conn.WriteMessage(websocket.TextMessage, bytes.Repeat([]byte("a"), 2<<20))
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, _, rerr := conn.ReadMessage()
		t("a 2 MB message on the live socket closes it", werr != nil || rerr != nil, werr, rerr)
		conn.Close()
	}
	t("server up after an oversized live message", c.alive())

	// bob's push socket and plain socket: alice's private note never reaches them,
	// and bob is not woken by a change to alice's note alone
	type got struct {
		mu     sync.Mutex
		frames [][]byte
	}
	listen := func(tok, q string, g *got) *websocket.Conn {
		cn, _, err := dialWS(port, "/_xo/live?"+q, tok, "")
		if err != nil {
			t("dial live "+tok+" "+q, false, err)
			return nil
		}
		go func() {
			for {
				_, b, err := cn.ReadMessage()
				if err != nil {
					return
				}
				leak("live "+tok+" "+q, b)
				g.mu.Lock()
				g.frames = append(g.frames, b)
				g.mu.Unlock()
			}
		}()
		return cn
	}
	var bobPush, bobPlain, alicePush got
	c1 := listen("tok-bob", "push=1&q=", &bobPush)
	c2 := listen("tok-bob", "", &bobPlain)
	c3 := listen("tok-alice", "push=1&q=", &alicePush)
	time.Sleep(300 * time.Millisecond)
	bobPush.mu.Lock()
	n0push := len(bobPush.frames)
	bobPush.mu.Unlock()
	bobPlain.mu.Lock()
	n0plain := len(bobPlain.frames)
	bobPlain.mu.Unlock()
	priv := "live-private-" + nonce
	c.sync("tok-alice", Up{Client: "ln-" + nonce, Ver: 0, Msgs: envs(1, note("alice", priv))}, "")
	time.Sleep(500 * time.Millisecond)
	bobPush.mu.Lock()
	n1push := len(bobPush.frames)
	allBob := bytes.Join(bobPush.frames, []byte("\n"))
	bobPush.mu.Unlock()
	bobPlain.mu.Lock()
	n1plain := len(bobPlain.frames)
	bobPlain.mu.Unlock()
	alicePush.mu.Lock()
	allAlice := bytes.Join(alicePush.frames, []byte("\n"))
	alicePush.mu.Unlock()
	t("alice's push socket gets her note's view", bytes.Contains(allAlice, []byte(priv)), string(allAlice[:min(300, len(allAlice))]))
	t("bob's push socket never holds alice's note", !bytes.Contains(allBob, []byte(priv)))
	t("bob is not woken by alice's private note (redact digest)", n1push == n0push && n1plain == n0plain, n0push, "->", n1push, " ", n0plain, "->", n1plain)
	// a shared change wakes bob
	c.sync("tok-alice", Up{Client: "ln-" + nonce, Ver: 0, Msgs: envs(2, inc(1))}, "")
	time.Sleep(500 * time.Millisecond)
	bobPush.mu.Lock()
	n2push := len(bobPush.frames)
	var last []byte
	if n2push > 0 {
		last = bobPush.frames[n2push-1]
	}
	bobPush.mu.Unlock()
	var push struct {
		Ver  int    `json:"ver"`
		HTML string `json:"html"`
	}
	perr := json.Unmarshal(last, &push)
	t("a shared change pushes bob a view as JSON", n2push > n1push && perr == nil && strings.Contains(push.HTML, "count"), n1push, "->", n2push, " ", string(last[:min(200, len(last))]))
	for _, cn := range []*websocket.Conn{c1, c2, c3} {
		if cn != nil {
			cn.Close()
		}
	}
	// the live count returns to zero
	ok := false
	for i := 0; i < 50; i++ {
		r := c.do("GET", "/live-count", "", "", nil, nil)
		if string(r.body) == "0" {
			ok = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	t("live connections drop to 0 after the sockets close", ok)
	_ = rand.Int
}

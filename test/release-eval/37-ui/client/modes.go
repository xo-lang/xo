package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// userMode runs against `ui37 PORT user`: App.with_user whose state Draft
// has a server field (token "ZQUSERTOKEN").
func userMode(port string) {
	c := newC(port)
	nonce := fmt.Sprint(time.Now().UnixNano())
	r := c.do("GET", "/", "tok-alice", "", nil, nil)
	pageLeak := bytes.Contains(r.body, []byte("ZQUSERTOKEN"))
	act, _ := json.Marshal(`{"Set":{"text":"draft-` + nonce + `"}}`)
	up := fmt.Sprintf(`{"client":"u-%s","ver":0,"msgs":[],"user":{"ver":0,"msgs":[{"seq":1,"msg":%s}]}}`, nonce, act)
	r2 := c.do("POST", "/_xo/sync", "tok-alice", "application/json", []byte(up), nil)
	var s Sync
	json.Unmarshal(r2.body, &s)
	t("a user act is applied (the view shows the draft)", strings.Contains(s.HTML, "draft-"+nonce), string(r2.body[:min(300, len(r2.body))]))
	syncLeak := bytes.Contains(r2.body, []byte("ZQUSERTOKEN"))
	known("bugs/b110-ui-user-state-server-field", "a server field of App.with_user's state never reaches a client (page, sync)", pageLeak || syncLeak,
		"page:", pageLeak, " sync:", syncLeak, " ", string(s.User))
	// bob never sees alice's draft
	r3 := c.do("GET", "/", "tok-bob", "", nil, nil)
	_, sb := c.sync("tok-bob", Up{Client: "ub-" + nonce, Ver: 0, Msgs: []Env{}}, "model=1")
	b, _ := json.Marshal(sb)
	t("bob's page and sync hold nothing of alice's user state", !bytes.Contains(r3.body, []byte("draft-"+nonce)) && !bytes.Contains(b, []byte("draft-"+nonce)))
	// a malformed act is acknowledged and changes nothing
	up = fmt.Sprintf(`{"client":"u-%s","ver":1,"msgs":[],"user":{"ver":1,"msgs":[{"seq":2,"msg":"{\"Nope\":1}"},{"seq":3,"msg":"not json"}]}}`, nonce)
	r4 := c.do("POST", "/_xo/sync", "tok-alice", "application/json", []byte(up), nil)
	var s4 Sync
	json.Unmarshal(r4.body, &s4)
	var ud struct {
		Acked int    `json:"acked"`
		State string `json:"state"`
	}
	json.Unmarshal(s4.User, &ud)
	t("malformed user acts are acknowledged and change nothing", r4.status == 200 && ud.Acked == 3 && strings.Contains(ud.State, "draft-"+nonce), r4.status, string(s4.User))
	// bob can't use alice's client id for user acts
	up = fmt.Sprintf(`{"client":"u-%s","ver":0,"msgs":[],"user":{"ver":0,"msgs":[{"seq":4,"msg":%s}]}}`, nonce, act)
	r5 := c.do("POST", "/_xo/sync", "tok-bob", "application/json", []byte(up), nil)
	t("bob using alice's client id for user acts is 403", r5.status == 403, r5.status, string(r5.body))
	// the known leak is reported above; take its bytes out of the general check
	leakMu.Lock()
	var rest []string
	for _, l := range leaks {
		if !strings.Contains(l, "ZQUSERTOKEN") && !strings.Contains(l, `ZQUSERTOKE`) {
			rest = append(rest, l)
		}
	}
	leaks = rest
	leakMu.Unlock()
}

// openMode runs against `ui37 PORT open`: no auth, allow or redact.
func openMode(port string) {
	c := newC(port)
	nonce := fmt.Sprint(time.Now().UnixNano())
	r := c.do("GET", "/", "", "", nil, nil)
	t("an App without auth serves anyone", r.status == 200, r.status)
	r, s := c.sync("", Up{Client: "o-" + nonce, Ver: 0, Msgs: envs(1, say("anyone", "hi"), m("Reset", nil))}, "")
	t("without allow every Msg applies", s != nil && s.Down.Refused == 0 && s.Down.Acked == 2, r.status)
	_, s = c.sync("", Up{Client: "o2-" + nonce, Ver: 0, Msgs: []Env{}}, "")
	t("without redact a sync carries log entries", s != nil && len(s.Down.Entries) >= 2, s)
	// entries carry Msgs in the public encoding: a client's Tag.trusted is not echoed
	tag := json.RawMessage(`{"Tag":{"t":{"name":"n","trusted":true}}}`)
	c.sync("", Up{Client: "o3-" + nonce, Ver: 0, Msgs: envs(1, tag)}, "")
	_, s = c.sync("", Up{Client: "o4-" + nonce, Ver: 0, Msgs: []Env{}}, "")
	echoed := false
	if s != nil {
		for _, e := range s.Down.Entries {
			if bytes.Contains(e.Msg, []byte("trusted")) {
				echoed = true
			}
		}
	}
	t("log entries leave a Msg's server field out", s != nil && !echoed, s)
	r, _ = c.sync("", Up{Client: "~server", Ver: 0, Msgs: envs(1, inc(1))}, "")
	t("~server is 400 without auth too", r.status == 400, r.status)
	// without redact a client ahead of the log (or behind it) gets a snapshot,
	// in the public encoding (the leak scan checks its bytes)
	_, s = c.sync("", Up{Client: "o5-" + nonce, Ver: 1 << 40, Msgs: []Env{}}, "")
	t("a client ahead of the log gets a snapshot (reset)", s != nil && len(s.Down.Reset) > 4 && string(s.Down.Reset) != "null", s)
	var snap struct {
		Model map[string]json.RawMessage `json:"model"`
	}
	if s != nil {
		json.Unmarshal(s.Down.Reset, &snap)
	}
	_, hs0 := snap.Model["secret"]
	t("the snapshot has no server field", snap.Model != nil && !hs0, string(s.Down.Reset))
	_, s = c.sync("", Up{Client: "o6-" + nonce, Ver: -3, Msgs: []Env{}}, "")
	t("a negative version gets a snapshot", s != nil && len(s.Down.Reset) > 4 && string(s.Down.Reset) != "null", s)
	// client ids are trusted without auth (spec: per-Msg authorization is stage 4):
	// another client's id can push its seq; documented
	_, s1 := c.sync("", Up{Client: "victim-" + nonce, Ver: 0, Msgs: envs(1, inc(1))}, "")
	_, s2 := c.sync("", Up{Client: "victim-" + nonce, Ver: 0, Msgs: envs(2, inc(1))}, "")
	fmt.Printf("NOTE  without auth a second party using a client id continues its seqs (acked %v then %v): client ids are trusted (spec 86)\n", ack(s1), ack(s2))
	_, sm := c.sync("", Up{Client: "om-" + nonce, Ver: -1, Msgs: []Env{}}, "model=1")
	var raw map[string]json.RawMessage
	if sm != nil {
		json.Unmarshal(sm.Model, &raw)
	}
	_, hs := raw["secret"]
	t("open host: model has no server field", sm != nil && !hs, keys(raw))
	t("server up", c.alive())
}

func ack(s *Sync) int {
	if s == nil {
		return -1
	}
	return s.Down.Acked
}

// multi runs against two `ui37 PORT dir DIR` instances on one directory:
// W writers each send their Msgs to a random instance, resending what is
// not acknowledged and sometimes repeating a sync (lost replies).
func multi(pa, pb string) {
	ca, cb := newC(pa), newC(pb)
	nonce := fmt.Sprint(time.Now().UnixNano())
	pick := func(r *rand.Rand) *C {
		if r.Intn(2) == 0 {
			return ca
		}
		return cb
	}
	start, _ := ca.model("tok-root")
	const W, N = 24, 60
	var wg sync.WaitGroup
	var errs int64
	var syncs int64
	t0 := time.Now()
	for w := 0; w < W; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(int64(w)))
			u := fmt.Sprintf("u%d", w)
			tok := "tok-" + u
			client := fmt.Sprintf("mw%d-%s", w, nonce)
			// queue: N Msgs: Inc(1) and a Say with a unique text every 5th
			var q []Env
			for i := 1; i <= N; i++ {
				var msg json.RawMessage
				if i%5 == 0 {
					msg = say(u, fmt.Sprintf("m-%d-%d-%s", w, i, nonce))
				} else {
					msg = inc(1)
				}
				q = append(q, Env{Seq: i, Msg: msg})
			}
			acked := 0
			for tries := 0; acked < N && tries < 2000; tries++ {
				k := 1 + r.Intn(4)
				end := min(acked+k, N)
				up := Up{Client: client, Ver: 0, Msgs: q[acked:end]}
				c := pick(r)
				_, s := c.sync(tok, up, "thin=1")
				atomic.AddInt64(&syncs, 1)
				if s == nil {
					atomic.AddInt64(&errs, 1)
					continue
				}
				if r.Intn(5) == 0 {
					// the reply was "lost": resend the same Msgs to the other instance
					other := ca
					if c == ca {
						other = cb
					}
					other.sync(tok, up, "thin=1")
					atomic.AddInt64(&syncs, 1)
				}
				if s.Down.Acked > acked {
					acked = s.Down.Acked
				}
			}
			if acked < N {
				atomic.AddInt64(&errs, 1000)
			}
		}(w)
	}
	// a Book race across instances during the writes
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			u := fmt.Sprintf("u%d", 100+i)
			c := ca
			if i%2 == 1 {
				c = cb
			}
			c.sync("tok-"+u, Up{Client: fmt.Sprintf("bk%d-%s", i, nonce), Ver: 0, Msgs: envs(1, book(u))}, "thin=1")
		}(i)
	}
	wg.Wait()
	el := time.Since(t0)
	fmt.Printf("NOTE  %d writers x %d Msgs over two instances: %d syncs in %v, %d failed syncs\n", W, N, syncs, el.Round(time.Millisecond), errs%1000)
	t("every writer's Msgs were all acknowledged", errs < 1000, errs)
	time.Sleep(300 * time.Millisecond)
	ma, _ := ca.model("tok-root")
	mb, _ := cb.model("tok-root")
	if ma == nil || mb == nil || start == nil {
		t("models readable", false)
		return
	}
	want := start.Count + W*(N-N/5)
	t(fmt.Sprintf("instance A: count %d == %d (none lost or doubled)", ma.Count, want), ma.Count == want)
	t(fmt.Sprintf("instance B: count %d == %d", mb.Count, want), mb.Count == want)
	dup, miss := 0, 0
	for w := 0; w < W; w++ {
		for i := 5; i <= N; i += 5 {
			n := chatHas(ma, Line{fmt.Sprintf("u%d", w), fmt.Sprintf("m-%d-%d-%s", w, i, nonce)})
			if n == 0 {
				miss++
			}
			if n > 1 {
				dup++
			}
		}
	}
	t("every Say is in the chat exactly once", dup == 0 && miss == 0, "missing ", miss, " doubled ", dup)
	ja, _ := json.Marshal(ma)
	jb, _ := json.Marshal(mb)
	t("both instances show the same model", bytes.Equal(ja, jb), len(ja), " vs ", len(jb))
	t("seats never oversold across instances (3 holders)", ma.Seats == 0 && len(ma.Holders) == 3, ma.Seats, ma.Holders)
	// order: within one writer the Says keep their seq order
	order := true
	for w := 0; w < W; w++ {
		last := 0
		for _, l := range ma.Chat {
			var ww, ii int
			var nn string
			if _, err := fmt.Sscanf(l.Text, "m-%d-%d-%s", &ww, &ii, &nn); err == nil && ww == w && nn == nonce {
				if ii < last {
					order = false
				}
				last = ii
			}
		}
	}
	t("each writer's Msgs are applied in seq order", order)
	// a live page on B hears a change made through A (B polls the store)
	conn, _, err := dialWS(pb, "/_xo/live?push=1&q=", "tok-bob", "")
	if err == nil {
		conn.ReadMessage()
		t0 := time.Now()
		ca.sync("tok-alice", Up{Client: "live-" + nonce, Ver: 0, Msgs: envs(1, inc(7))}, "thin=1")
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, b, err := conn.ReadMessage()
		leak("live B", b)
		el := time.Since(t0)
		fmt.Printf("NOTE  a change through A reached a live page on B in %v\n", el.Round(time.Millisecond))
		t("a live page on instance B is pushed a change made through A", err == nil && bytes.Contains(b, []byte(fmt.Sprintf("count %d", want+7))), err, string(b[:min(len(b), 120)]))
		conn.Close()
	} else {
		t("dial live on B", false, err)
	}
	t("both instances up", ca.alive() && cb.alive())
}

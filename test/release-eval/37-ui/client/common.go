// A hostile client for tests/37-ui's std/ui app: it speaks the page, sync,
// live and room protocols directly (spec/std.md 86) and prints PASS/FAIL
// lines. Every byte it receives from the server goes through leak(), which
// counts any server field value (all start with "ZQ").
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

var fails int32

func t(name string, ok bool, detail ...any) {
	if ok {
		fmt.Printf("PASS  %s\n", name)
		return
	}
	atomic.AddInt32(&fails, 1)
	d := fmt.Sprint(detail...)
	if len(d) > 1500 {
		d = d[:1500] + "..."
	}
	fmt.Printf("FAIL  %s: %s\n", name, d)
}

// known counts a filed bug's pattern instead of failing.
func known(bug, name string, hit bool, detail ...any) {
	if hit {
		d := fmt.Sprint(detail...)
		if len(d) > 300 {
			d = d[:300] + "..."
		}
		fmt.Printf("KNOWN %s (%s): %s\n", name, bug, d)
		return
	}
	fmt.Printf("PASS  %s (%s no longer reproduces)\n", name, bug)
}

// ---- leak accounting ----

var (
	leakMu    sync.Mutex
	leaks     []string
	scanned   int64
	scanBytes int64
	// bytes received by the user-state probe go to their own bucket (a
	// known bug), so they don't fail the general check
	userLeaks int64
)

const marker = "ZQ"

func leak(where string, b []byte) {
	atomic.AddInt64(&scanned, 1)
	atomic.AddInt64(&scanBytes, int64(len(b)))
	if i := bytes.Index(b, []byte(marker)); i >= 0 {
		lo, hi := max(0, i-60), min(len(b), i+60)
		leakMu.Lock()
		leaks = append(leaks, fmt.Sprintf("%s: ...%q...", where, b[lo:hi]))
		leakMu.Unlock()
	}
}

func leakCount() int {
	leakMu.Lock()
	defer leakMu.Unlock()
	return len(leaks)
}

// ---- HTTP ----

type C struct {
	base string
	hc   *http.Client
}

func newC(port string) *C {
	tr := &http.Transport{MaxIdleConnsPerHost: 64, MaxConnsPerHost: 128}
	return &C{base: "http://127.0.0.1:" + port, hc: &http.Client{Transport: tr, Timeout: 20 * time.Second}}
}

type resp struct {
	status int
	body   []byte
	hdr    http.Header
	err    error
}

func (c *C) do(method, path, token, ctype string, body []byte, hdr map[string]string) resp {
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return resp{err: err}
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	r, err := c.hc.Do(req)
	if err != nil {
		return resp{err: err}
	}
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	leak(method+" "+path, b)
	for k, vs := range r.Header {
		leak("header "+k, []byte(strings.Join(vs, ",")))
	}
	return resp{status: r.StatusCode, body: b, hdr: r.Header, err: err}
}

func (c *C) alive() bool {
	r := c.do("GET", "/stats", "", "", nil, nil)
	return r.err == nil && r.status == 200
}

// ---- the protocol (spec/std.md 86) ----

type Env struct {
	Seq int             `json:"seq"`
	Msg json.RawMessage `json:"msg"`
}

type Up struct {
	Client string          `json:"client"`
	Ver    int             `json:"ver"`
	Msgs   []Env           `json:"msgs"`
	Seen   string          `json:"seen,omitempty"`
	Query  string          `json:"query,omitempty"`
	User   json.RawMessage `json:"user,omitempty"`
}

type Entry struct {
	Ver     int             `json:"ver"`
	Client  string          `json:"client"`
	Seq     int             `json:"seq"`
	Msg     json.RawMessage `json:"msg"`
	Refused bool            `json:"refused"`
}

type Down struct {
	Acked   int             `json:"acked"`
	Reset   json.RawMessage `json:"reset"`
	Entries []Entry         `json:"entries"`
	Refused int             `json:"refused"`
}

type Sync struct {
	Down  Down            `json:"down"`
	Ver   int             `json:"ver"`
	HTML  string          `json:"html"`
	Model json.RawMessage `json:"model"`
	Same  bool            `json:"same"`
	Seen  string          `json:"seen"`
	User  json.RawMessage `json:"user"`
}

type Line struct {
	User string `json:"user"`
	Text string `json:"text"`
}

type Link struct {
	User string `json:"user"`
	Href string `json:"href"`
}

type Model struct {
	Count   int                        `json:"count"`
	Chat    []Line                     `json:"chat"`
	Links   []Link                     `json:"links"`
	Notes   map[string][]string        `json:"notes"`
	Seats   int                        `json:"seats"`
	Holders []string                   `json:"holders"`
	Admins  []string                   `json:"admins"`
	Forged  int                        `json:"forged"`
	Vault   map[string]any             `json:"vault"`
	Boxes   map[string]map[string]any  `json:"boxes"`
	Extra   map[string]json.RawMessage `json:"-"`
}

func m(variant string, fields any) json.RawMessage {
	if fields == nil {
		b, _ := json.Marshal(variant)
		return b
	}
	b, _ := json.Marshal(map[string]any{variant: fields})
	return b
}

func inc(by int) json.RawMessage          { return m("Inc", map[string]any{"by": by}) }
func say(u, text string) json.RawMessage  { return m("Say", map[string]any{"user": u, "text": text}) }
func note(u, text string) json.RawMessage { return m("Note", map[string]any{"user": u, "text": text}) }
func href(u, h string) json.RawMessage    { return m("Href", map[string]any{"user": u, "href": h}) }
func book(u string) json.RawMessage       { return m("Book", map[string]any{"user": u}) }
func grant(u string) json.RawMessage      { return m("Grant", map[string]any{"user": u}) }

func envs(start int, msgs ...json.RawMessage) []Env {
	var out []Env
	for i, x := range msgs {
		out = append(out, Env{Seq: start + i, Msg: x})
	}
	return out
}

// sync posts up as token; query is the URL's query ("model=1" etc.).
func (c *C) sync(token string, up Up, query string) (resp, *Sync) {
	b, _ := json.Marshal(up)
	path := "/_xo/sync"
	if query != "" {
		path += "?" + query
	}
	r := c.do("POST", path, token, "application/json", b, nil)
	if r.err != nil || r.status != 200 {
		return r, nil
	}
	var s Sync
	if err := json.Unmarshal(r.body, &s); err != nil {
		r.err = err
		return r, nil
	}
	return r, &s
}

// model reads the model token's principal is shown.
func (c *C) model(token string) (*Model, map[string]json.RawMessage) {
	_, s := c.sync(token, Up{Client: "peek-" + token + fmt.Sprint(time.Now().UnixNano()), Ver: -1, Msgs: []Env{}}, "model=1&view=0")
	if s == nil || len(s.Model) == 0 {
		return nil, nil
	}
	var mm Model
	if err := json.Unmarshal(s.Model, &mm); err != nil {
		return nil, nil
	}
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(s.Model, &raw)
	return &mm, raw
}

// ---- websockets ----

func dialWS(port, path, token, origin string) (*websocket.Conn, *http.Response, error) {
	h := http.Header{}
	if token != "" {
		h.Set("Authorization", "Bearer "+token)
	}
	if origin != "-" {
		if origin == "" {
			origin = "http://127.0.0.1:" + port
		}
		h.Set("Origin", origin)
	}
	d := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	return d.Dial("ws://127.0.0.1:"+port+path, h)
}

func status(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage: client attack|user|open|multi|room|soak|rawws PORT [...]")
		os.Exit(2)
	}
	port := os.Args[2]
	switch os.Args[1] {
	case "attack":
		attack(port)
	case "user":
		userMode(port)
	case "open":
		openMode(port)
	case "multi":
		multi(port, os.Args[3])
	case "room":
		room(port)
	case "soak":
		soak(port, os.Args[3])
	case "rawws":
		rawws(port)
	default:
		fmt.Println("unknown command")
		os.Exit(2)
	}
	n := leakCount()
	t(fmt.Sprintf("no server field value in any byte received (%d responses/frames, %d bytes)", atomic.LoadInt64(&scanned), atomic.LoadInt64(&scanBytes)), n == 0, strings.Join(leaks[:min(n, 5)], "\n"))
	os.Exit(int(atomic.LoadInt32(&fails)))
}

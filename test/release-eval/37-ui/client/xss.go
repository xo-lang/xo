package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var xssText = []string{
	`<script>alert(1)</script>`,
	`"><img src=x onerror=alert(1)>`,
	`'><svg onload=alert(1)>`,
	`</script><script>alert(1)</script>`,
	`<!--`,
	`]]><![CDATA[`,
	"  </SCRIPT >",
	`</title><script>alert(1)</script>`,
	`&lt;script&gt;`,
	`<iframe srcdoc="<script>alert(1)</script>">`,
	"\x00<script>",
	`{"Say":{"user":"bob","text":"x"}}`,
	"<style>*{x:expression(alert(1))}</style>",
	"<img src=x onerror=alert(1)>",
	"`${alert(1)}`",
}

var xssHref = []string{
	"javascript:alert(1)",
	" JaVaScRiPt:alert(1)",
	"\tjavascript:alert(1)",
	"java\nscript:alert(1)",
	"java\tscript:alert(1)",
	"\x01javascript:alert(1)",
	"javascript&colon;alert(1)",
	"&#106;avascript:alert(1)",
	"vbscript:msgbox(1)",
	"data:text/html,<script>alert(1)</script>",
	"data:image/svg+xml,<svg onload=alert(1)>",
	"jar:http://x/!/",
	"\u0000javascript:alert(1)",
	"javascript :alert(1)",
	"//evil.example/x",
	"https://ok.example/?a=<b>&c=\"",
	"/rel:ative",
	"?q=javascript:alert(1)",
	"#javascript:alert(1)",
	"mailto:a@b.c",
}

// browserScheme is what a browser takes as an href's scheme: it strips
// leading and trailing C0 controls and spaces and every tab and newline.
func browserScheme(v string) string {
	v = strings.TrimFunc(v, func(r rune) bool { return r <= 0x20 })
	v = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, v)
	i := strings.IndexByte(v, ':')
	if i < 0 {
		return ""
	}
	if j := strings.IndexAny(v, "/?#"); j >= 0 && j < i {
		return ""
	}
	return strings.ToLower(v[:i])
}

// checkTree walks a parsed document or fragment: no script but the two the
// page carries, no event handler attribute, no unsafe URL, no raw-text
// element from user content.
func checkTree(where string, nodes []*html.Node, page bool) []string {
	var bad []string
	scripts := 0
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Script:
				scripts++
				typ, src := "", ""
				for _, a := range n.Attr {
					if a.Key == "type" {
						typ = a.Val
					}
					if a.Key == "src" {
						src = a.Val
					}
				}
				if !page || !(typ == "application/json" || strings.HasPrefix(src, "/_xo/ui.js")) {
					bad = append(bad, where+": a script element "+fmt.Sprint(n.Attr))
				}
			case atom.Iframe, atom.Style, atom.Object, atom.Embed, atom.Svg, atom.Math, atom.Title:
				if !(n.DataAtom == atom.Title && page) {
					bad = append(bad, where+": element "+n.Data)
				}
			}
			if n.Data == "img" || n.Data == "a" {
				// only the ones the view makes
			}
			for _, a := range n.Attr {
				if strings.HasPrefix(strings.ToLower(a.Key), "on") {
					bad = append(bad, where+": attribute "+a.Key)
				}
				if a.Key == "href" || a.Key == "src" || a.Key == "action" || a.Key == "formaction" {
					sch := browserScheme(a.Val)
					if !(sch == "" || sch == "http" || sch == "https" || sch == "mailto" || sch == "tel" || a.Val == "about:invalid#xo-unsafe") {
						bad = append(bad, fmt.Sprintf("%s: %s=%q (scheme %q)", where, a.Key, a.Val, sch))
					}
				}
			}
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			walk(k)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	if page && scripts != 2 {
		bad = append(bad, fmt.Sprintf("%s: %d script elements, want 2", where, scripts))
	}
	return bad
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			f(k)
		}
	}
	f(n)
	return b.String()
}

func findID(n *html.Node, id string) *html.Node {
	if n.Type == html.ElementNode {
		for _, a := range n.Attr {
			if a.Key == "id" && a.Val == id {
				return n
			}
		}
	}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if x := findID(k, id); x != nil {
			return x
		}
	}
	return nil
}

func xss(c *C, port, nonce string) {
	// valid UTF-8 for the parser's comparison (html escapes NUL as U+FFFD)
	var msgs []json.RawMessage
	for _, x := range xssText {
		msgs = append(msgs, say("carol", x+nonce))
	}
	for _, h := range xssHref {
		msgs = append(msgs, href("carol", h))
	}
	r, s := c.sync("tok-carol", Up{Client: "x-" + nonce, Ver: 0, Msgs: envs(1, msgs...)}, "")
	t("XSS payloads are accepted as Msgs", s != nil && s.Down.Acked == len(msgs) && s.Down.Refused == 0, r.status, string(r.body[:min(len(r.body), 300)]))

	// the page
	r = c.do("GET", "/", "tok-carol", "", nil, nil)
	doc, err := html.Parse(bytes.NewReader(r.body))
	if err != nil {
		t("page parses", false, err)
		return
	}
	bad := checkTree("page", []*html.Node{doc}, true)
	t(fmt.Sprintf("page with %d XSS texts and %d hrefs: no script, handler or unsafe URL", len(xssText), len(xssHref)), len(bad) == 0, strings.Join(bad, "\n"))
	// every payload reads back as text: in the chat, the title attribute, the state JSON
	chat := findID(doc, "chat")
	ct := ""
	if chat != nil {
		ct = textOf(chat)
	}
	missing := 0
	for _, x := range xssText {
		// an HTML parser drops a NUL in body text
		want := strings.ReplaceAll(x+nonce, "\x00", "")
		if !strings.Contains(ct, want) {
			missing++
			fmt.Printf("  missing text %q\n", want)
		}
	}
	t("every XSS text reads back as the chat's text", chat != nil && missing == 0, missing)
	state := findID(doc, "xo-state")
	var ps struct {
		Model Model `json:"model"`
	}
	serr := json.Unmarshal([]byte(textOf(state)), &ps)
	got := 0
	for _, l := range ps.Model.Chat {
		for _, x := range xssText {
			if l.Text == x+nonce {
				got++
			}
		}
	}
	t("the page's state JSON holds every XSS text exactly", serr == nil && got == len(xssText), serr, got)
	st := textOf(state)
	t("the state element's text has no '<' (json.html_escape)", !strings.Contains(st, "<"), st[:min(200, len(st))])

	// the sync's html and a pushed view parse safely as a fragment of the view root
	_, s = c.sync("tok-carol", Up{Client: "x2-" + nonce, Ver: 0, Msgs: []Env{}}, "")
	if s != nil {
		ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
		nodes, err := html.ParseFragment(strings.NewReader(s.HTML), ctx)
		bad := checkTree("sync html", nodes, false)
		t("sync html: no script, handler or unsafe URL", err == nil && len(bad) == 0, err, strings.Join(bad, "\n"))
	}
	conn, _, err := dialWS(port, "/_xo/live?push=1&q=", "tok-carol", "")
	if err == nil {
		conn.ReadMessage()
		c.sync("tok-carol", Up{Client: "x-" + nonce, Ver: 0, Msgs: envs(len(msgs)+1, inc(1))}, "")
		_, b, err := conn.ReadMessage()
		var push struct {
			HTML string `json:"html"`
		}
		json.Unmarshal(b, &push)
		ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
		nodes, perr := html.ParseFragment(strings.NewReader(push.HTML), ctx)
		bad := checkTree("pushed html", nodes, false)
		t("pushed view: no script, handler or unsafe URL", err == nil && perr == nil && push.HTML != "" && len(bad) == 0, err, perr, strings.Join(bad, "\n"))
		conn.Close()
	}
	// the hrefs: the unsafe ones became about:invalid, the safe ones are kept
	links := findID(doc, "links")
	var hrefs []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					hrefs = append(hrefs, a.Val)
				}
			}
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			walk(k)
		}
	}
	if links != nil {
		walk(links)
	}
	kept := 0
	for _, h := range hrefs {
		if h != "about:invalid#xo-unsafe" {
			kept++
		}
	}
	fmt.Printf("NOTE  %d hrefs rendered, %d kept as given, %d replaced\n", len(hrefs), kept, len(hrefs)-kept)
	t("safe hrefs are kept (//, https, relative, ?, #, mailto)", kept >= 6, hrefs)
}

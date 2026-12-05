// Command fakenet is the reference program of std/testing's FakeNet routing
// (decision 0764 item 7, task #1539, the port of the fakenet corpus fuzz,
// scripts/stdcorpus/fakenetoracle): each `ID KIND HEX` line in, net/http's
// ServeMux answer out as `ID ANSWER`, the answer the hex of its text. KIND
// mux: the input's lines are a host, then patterns ("METHOD path" or
// "path", each with its wildcard names after a tab, joined by commas),
// then a blank line, then request paths. The answer is "refused" when
// ServeMux refuses the set (a conflict, a bad pattern), else one line per
// request: "INDEX name=value,..." for the pattern it picks, or "none" for
// any other answer (a 404, a 405, a redirect: a fake never redirects,
// std/changes/testing.md 2026-11-11).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

func answer(in string) (string, bool) {
	parts := strings.SplitN(in, "\n\n", 2)
	if len(parts) != 2 {
		return "", false
	}
	lines := strings.Split(parts[0], "\n")
	host := lines[0]
	mux := http.NewServeMux()
	ok := true
	func() {
		defer func() {
			if recover() != nil {
				ok = false
			}
		}()
		for k, l := range lines[1:] {
			pat, ns, _ := strings.Cut(l, "\t")
			var names []string
			if ns != "" {
				names = strings.Split(ns, ",")
			}
			m, p, found := strings.Cut(pat, " ")
			if !found {
				m, p = "", pat
			} else {
				m += " "
			}
			mux.HandleFunc(m+host+p, func(w http.ResponseWriter, q *http.Request) {
				var vs []string
				for _, nm := range names {
					vs = append(vs, nm+"="+q.PathValue(nm))
				}
				fmt.Fprintf(w, "%d %s", k, strings.Join(vs, ","))
			})
		}
	}()
	if !ok {
		return "refused", true
	}
	var out []string
	for _, p := range strings.Split(parts[1], "\n") {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "https://"+host+p, nil))
		if w.Code == 200 {
			out = append(out, w.Body.String())
		} else {
			out = append(out, "none")
		}
	}
	return strings.Join(out, "\n"), true
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		var a string
		ok := len(f) >= 2 && f[1] == "mux" && err == nil
		if ok {
			a, ok = answer(string(b))
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "fakenet: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

package stdtest

// The helpers two harnesses' comparisons share (TestMysqlFuzz and
// TestPgFuzz retired at decision 0764 stage F, task #1519; the websocket
// and dns harnesses still read a reference's output with them).

import (
	"math/rand"
	"strconv"
	"strings"
)

func myfBlocks(out string) map[int]string {
	m := map[int]string{}
	cur, k := -1, ""
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "== SELECT c") {
			if cur >= 0 {
				m[cur] = k
			}
			cur, _ = strconv.Atoi(strings.TrimPrefix(l, "== SELECT c"))
			k = ""
			continue
		}
		// go-sql-driver's own log lines ("[mysql] ...") go to stderr; a
		// stray one on stdout is not a value
		if cur >= 0 && l != "" && !strings.HasPrefix(l, "[mysql] ") {
			k += l + "\n"
		}
	}
	if cur >= 0 {
		m[cur] = k
	}
	return m
}

func myfTail(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// pgfPick is one of xs, drawn from r (TestWebsocketFuzz and others share
// it; it was TestPgFuzz's).
func pgfPick[T any](r *rand.Rand, xs ...T) T { return xs[r.Intn(len(xs))] }

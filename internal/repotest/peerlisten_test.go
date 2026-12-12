package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestPropertyListensThroughPeerListen: a property (`test ... for g:
// testing.Gen`) that listens on loopback port 0 itself, or through a
// helper of its file, takes a new port each case; with each case's closed
// connections in TIME_WAIT a long fuzz row ran the Mac's ephemeral ports
// out ("bind: address already in use": std/tls's row after #2034, task
// #2039). testing.peer_listen listens on the row's port again.
func TestPropertyListensThroughPeerListen(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, "std", "*_test.xo"))
	if err != nil {
		t.Fatal(err)
	}
	more, _ := filepath.Glob(filepath.Join(root, "std", "*", "*_test.xo"))
	files = append(files, more...)
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(root, f)
		for _, p := range directLoopbackProperties(string(src)) {
			t.Errorf("%s:%s: listen through testing.peer_listen (task #2039)", rel, p)
		}
	}
}

var (
	loopbackListen = regexp.MustCompile(`\.listen\("127\.0\.0\.1:0"\)`)
	propertyHead   = regexp.MustCompile(`^test .*\bfor \w+: testing\.Gen\b`)
	fnHead         = regexp.MustCompile(`^(?:pub )?fn (\w+)`)
)

type topItem struct {
	line int
	head string
	body string
}

// topItems splits Xo source into its top level items: a line starting
// `test `, `fn ` or `pub fn ` to the next line that is a lone `}`.
func topItems(src string) []topItem {
	var out []topItem
	var cur *topItem
	var b strings.Builder
	for i, l := range strings.Split(src, "\n") {
		if cur == nil && (strings.HasPrefix(l, "test ") || strings.HasPrefix(l, "fn ") || strings.HasPrefix(l, "pub fn ")) {
			cur = &topItem{line: i + 1, head: l}
			b.Reset()
		}
		if cur != nil {
			b.WriteString(l)
			b.WriteByte('\n')
			if l == "}" {
				cur.body = b.String()
				out = append(out, *cur)
				cur = nil
			}
		}
	}
	return out
}

// directLoopbackProperties names the properties of src that listen on
// loopback port 0 themselves or through a function of src that does,
// transitively: "LINE: why".
func directLoopbackProperties(src string) []string {
	items := topItems(src)
	listens := map[string]bool{}
	for _, it := range items {
		if m := fnHead.FindStringSubmatch(it.head); m != nil && loopbackListen.MatchString(it.body) {
			listens[m[1]] = true
		}
	}
	for grew := true; grew; {
		grew = false
		for _, it := range items {
			m := fnHead.FindStringSubmatch(it.head)
			if m == nil || listens[m[1]] {
				continue
			}
			for h := range listens {
				if regexp.MustCompile(`\b` + h + `\(`).MatchString(it.body) {
					listens[m[1]] = true
					grew = true
					break
				}
			}
		}
	}
	var out []string
	for _, it := range items {
		if !propertyHead.MatchString(it.head) {
			continue
		}
		if loopbackListen.MatchString(it.body) {
			out = append(out, strconv.Itoa(it.line)+": the property listens on 127.0.0.1:0 itself")
			continue
		}
		for h := range listens {
			if regexp.MustCompile(`\b` + h + `\(`).MatchString(it.body) {
				out = append(out, strconv.Itoa(it.line)+": the property calls "+h+", which listens on 127.0.0.1:0")
				break
			}
		}
	}
	return out
}

// TestDirectLoopbackProperties: the check finds a property that listens
// itself and one that listens through a helper two calls down, and passes
// one on peer_listen.
func TestDirectLoopbackProperties(t *testing.T) {
	src := `fn inner(net: Net) {
  let l = net.listen("127.0.0.1:0").or_fault("listen")
}

fn outer(net: Net) {
  inner(net)
}

test "a" for g: testing.Gen uses net {
  let l = os.net.listen("127.0.0.1:0").or_fault("listen")
}

test "b" for g: testing.Gen uses net {
  outer(os.net)
}

test "c" for g: testing.Gen uses net {
  let l = testing.peer_listen(os.net).or_fault("listen")
}

test "d" uses net {
  let l = os.net.listen("127.0.0.1:0").or_fault("listen")
}
`
	got := directLoopbackProperties(src)
	want := []string{"9: the property listens on 127.0.0.1:0 itself", "13: the property calls outer, which listens on 127.0.0.1:0"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

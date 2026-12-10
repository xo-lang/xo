// Command ssepeer is Go's side of std/sse's interop evidence (decision
// 0769 item 1, task #1933): Go's net/http carrying the WHATWG event
// stream (HTML Living Standard 9.2.6) against std/sse's peer
// (std/evidence/sse/interop/peer), in both roles on loopback. Go has no
// SSE package, so this side writes and parses the wire format itself;
// what is Go's is the transport: the request and response headers, the
// flush of every event, chunked bodies and the connection.
//
//	ssepeer serve ADDR EVENTS
//
// listens (port 0: any), prints `addr ADDR`, and serves
// GET /events: EVENTS events, each with its name, data lines and id,
// comments before every ninth and a retry field before every sixth after
// a fifth, flushed as each is written.
//
//	ssepeer client URL EVENTS
//
// reads EVENTS events from URL and checks each event's name, data lines
// and id in order; prints `ok EVENTS`, or `FAIL WHY` and exits 1.
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// eventOf is std/sse's peer's event i, mirrored here: its name, data and
// id ("" is the id reset the Xo side writes as `id` with no value).
func eventOf(i int) (name, data, id string, retry int) {
	names := []string{"", "update", "message", "tick é"}
	name = names[i%4]
	lines := []string{fmt.Sprintf("line %d", i)}
	if i%5 == 0 {
		lines = append(lines, fmt.Sprintf("more %d é", i))
	}
	if i%7 == 3 {
		lines = append(lines, "")
	}
	data = strings.Join(lines, "\n")
	if i%11 == 10 {
		id = ""
	} else {
		id = fmt.Sprintf("id%d", i)
	}
	if i%11 == 5 {
		retry = 2500
	}
	return name, data, id, retry
}

func main() {
	switch {
	case len(os.Args) == 4 && os.Args[1] == "serve":
		n, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("FAIL events:", err)
			os.Exit(2)
		}
		serve(os.Args[2], n)
	case len(os.Args) == 4 && os.Args[1] == "client":
		n, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("FAIL events:", err)
			os.Exit(2)
		}
		if err := client(os.Args[2], n); err != nil {
			fmt.Println("FAIL", err)
			os.Exit(1)
		}
		fmt.Printf("ok %d\n", n)
	default:
		fmt.Println("usage: ssepeer serve ADDR EVENTS | ssepeer client URL EVENTS")
		os.Exit(2)
	}
}

func serve(addr string, events int) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Println("FAIL listen:", err)
		os.Exit(1)
	}
	fmt.Println("addr", ln.Addr().String())
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/events" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(200)
		f := w.(http.Flusher)
		for i := 0; i < events; i++ {
			if i%9 == 0 {
				fmt.Fprintf(w, ": keep-alive %d\n\n", i)
			}
			name, data, id, retry := eventOf(i)
			var b strings.Builder
			if name != "" && name != "message" {
				fmt.Fprintf(&b, "event: %s\n", name)
			}
			if id == "" {
				b.WriteString("id\n")
			} else {
				fmt.Fprintf(&b, "id: %s\n", id)
			}
			if retry > 0 {
				fmt.Fprintf(&b, "retry: %d\n", retry)
			}
			for _, l := range strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n") {
				if l == "" {
					b.WriteString("data\n")
				} else {
					fmt.Fprintf(&b, "data: %s\n", l)
				}
			}
			b.WriteString("\n")
			if _, err := io.WriteString(w, b.String()); err != nil {
				return
			}
			f.Flush()
		}
	})
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fmt.Println("FAIL serve:", err)
		os.Exit(1)
	}
}

func client(url string, events int) error {
	c := &http.Client{Timeout: 60 * time.Second}
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		return fmt.Errorf("content type %q", ct)
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 4096), 1<<20)
	var data []string
	lastID := ""
	name := ""
	got := 0
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if line == "" {
			if len(data) > 0 {
				if got >= events {
					return fmt.Errorf("more than %d events", events)
				}
				wantName, wantData, wantID, _ := eventOf(got)
				if wantName == "" {
					wantName = "message"
				}
				if name == "" {
					name = "message"
				}
				if d := strings.Join(data, "\n"); d != wantData || name != wantName || lastID != wantID {
					return fmt.Errorf("event %d: got (%s, %d bytes, id %q), want (%s, %d bytes, id %q)",
						got, name, len(d), lastID, wantName, len(wantData), wantID)
				}
				got++
			}
			data = nil
			name = ""
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, value := line, ""
		if k := strings.IndexByte(line, ':'); k >= 0 {
			field, value = line[:k], line[k+1:]
			if strings.HasPrefix(value, " ") {
				value = value[1:]
			}
		}
		switch field {
		case "event":
			name = value
		case "data":
			data = append(data, value)
		case "id":
			if !strings.ContainsRune(value, 0) {
				lastID = value
			}
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if got != events {
		return fmt.Errorf("%d of %d events", got, events)
	}
	return nil
}

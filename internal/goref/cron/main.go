// Command cron is std/cron's reference program (decision 0764 item 7,
// task #1394): each `ID next HEX` line holds a JSON request
// {"spec": ..., "start": unix seconds, "n": ...}; the answer is the hex
// of "err" when robfig/cron v3.0.1's ParseStandard refuses the spec,
// else of "ok" and the next n fire times as unix seconds, "none" where
// Next finds none in its five years.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

type request struct {
	Spec  string `json:"spec"`
	Start int64  `json:"start"`
	N     int    `json:"n"`
}

// next is the answer for r: "err", or "ok" and the fire times.
func next(r request) string {
	sched, err := cron.ParseStandard(r.Spec)
	if err != nil {
		return "err"
	}
	t := time.Unix(r.Start, 0).UTC()
	var out []string
	for i := 0; i < r.N; i++ {
		nx := sched.Next(t)
		if nx.IsZero() {
			out = append(out, "none")
			break
		}
		out = append(out, strconv.FormatInt(nx.Unix(), 10))
		t = nx
	}
	return "ok " + strings.Join(out, ",")
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		var r request
		if err == nil {
			err = json.Unmarshal(b, &r)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "cron: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(next(r))))
	}
}

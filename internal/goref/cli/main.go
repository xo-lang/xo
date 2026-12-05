// Command cli is std/cli's reference program (decision 0764 item 7, task
// #1444): each `ID KIND HEX` line in, Go's flag package's answer out as
// `ID ANSWER`, the answer the hex of its text. The input is a flag list
// and the user's arguments: a line with their count N, N lines of
// "name kind" (bool, str, int, dur, float or strs), then one line per
// argument, each in hex. The command is std/cli's with single_dash_long
// and stop_at_positional (decision 0556: a port of a Go tool sets both).
// The answer is "usage" when Go rejects the line, "help" for -h or
// --help, else "ok" and each flag's value and the rest arguments,
// "name=value" fields joined by U+001F and values by U+001E, as
// std/cli_test.xo's go_answer writes them: a duration in nanoseconds, a
// float as its bits (and "nan"), every strs value in order.
//
// Left out, as std/cli's spec documents: bool values beyond
// true/false/1/0, Go's base-0 integers (0x, 0o, 0b, _), short clusters
// and attached short values, Go's error and usage texts, env variables
// and choice flags.
package main

import (
	"bufio"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

type strsValue []string

func (s *strsValue) String() string { return strings.Join(*s, ",") }
func (s *strsValue) Set(v string) error {
	*s = append(*s, v)
	return nil
}

type def struct {
	name, kind string
	boolv      *bool
	strv       *string
	intv       *int
	floatv     *float64
	durv       *time.Duration
	strsv      *strsValue
}

func run(in string) string {
	lines := strings.Split(in, "\n")
	if len(lines) < 1 {
		return "bad"
	}
	n, err := strconv.Atoi(lines[0])
	if err != nil || n < 0 || n+1 > len(lines) {
		return "bad"
	}
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var defs []def
	for _, l := range lines[1 : n+1] {
		f := strings.Fields(l)
		if len(f) != 2 {
			return "bad"
		}
		d := def{name: f[0], kind: f[1]}
		switch d.kind {
		case "bool":
			d.boolv = fs.Bool(d.name, false, "")
		case "str":
			d.strv = fs.String(d.name, "", "")
		case "int":
			d.intv = fs.Int(d.name, 0, "")
		case "float":
			d.floatv = fs.Float64(d.name, 0, "")
		case "dur":
			d.durv = fs.Duration(d.name, 0, "")
		case "strs":
			var sv strsValue
			fs.Var(&sv, d.name, "")
			d.strsv = &sv
		default:
			return "bad"
		}
		defs = append(defs, d)
	}
	var args []string
	for _, l := range lines[n+1:] {
		b, err := hex.DecodeString(l)
		if err != nil {
			return "bad"
		}
		args = append(args, string(b))
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return "help"
		}
		return "usage"
	}
	var parts []string
	for _, d := range defs {
		var v string
		switch d.kind {
		case "bool":
			v = strconv.FormatBool(*d.boolv)
		case "str":
			v = *d.strv
		case "int":
			v = strconv.Itoa(*d.intv)
		case "float":
			f := *d.floatv
			if math.IsNaN(f) {
				v = "nan"
			} else {
				v = strconv.FormatInt(int64(math.Float64bits(f)), 10)
			}
		case "dur":
			v = strconv.FormatInt(d.durv.Nanoseconds(), 10)
		case "strs":
			v = strings.Join(*d.strsv, "\u001e")
		}
		parts = append(parts, d.name+"="+v)
	}
	parts = append(parts, "rest="+strings.Join(fs.Args(), "\u001e"))
	return "ok\u001f" + strings.Join(parts, "\u001f")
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
		if err != nil {
			os.Exit(2)
		}
		a := run(string(b))
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

// Command go is the Go side of std/float16's gotests evidence (decision
// 0720, task #1549): main CASES prints, for each case line
// `KIND<TAB>B64...`, the base64 of package float16's result as text;
// std/evidence/float16/gotests/main.xo prints std/float16's the same way.
// See scripts/stdproven/gotests.go.
package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/x448/float16"
)

func run(kind string, in []string) string {
	n, err := strconv.ParseUint(in[0], 10, 32)
	if err != nil {
		return "bad input " + in[0]
	}
	switch kind {
	case "f32to16":
		return fmt.Sprint(float16.Fromfloat32(math.Float32frombits(uint32(n))).Bits())
	case "f16to32":
		return fmt.Sprint(math.Float32bits(float16.Frombits(uint16(n)).Float32()))
	}
	return "unknown kind " + kind
}

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		in := make([]string, 0, len(f)-1)
		for _, s := range f[1:] {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			in = append(in, string(b))
		}
		fmt.Fprintln(w, base64.StdEncoding.EncodeToString([]byte(run(f[0], in))))
	}
}

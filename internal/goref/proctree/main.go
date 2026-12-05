// Command proctree is std/proctree's reference program (task #1479):
// the argument and environment encoding of a spawned command, as Go's
// os/exec does it. Each `ID KIND HEX` line in, `ID ANSWER` out; the
// answer is the hex of what the child printed: its arguments NUL
// separated through od and its environment through od.
//
//   - argenv: the arguments, then the environment, each as hex lines
//     after their counts; the child runs /bin/sh with the arguments and
//     exactly those variables (an empty base environment, as the test
//     gives its Cmd the empty Env plus the setters).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const script = `printf '%s\0' "$@" | od -An -tx1; echo ARGEND; env | od -An -tx1`

func hx(s string) (string, bool) {
	b, err := hex.DecodeString(s)
	return string(b), err == nil
}

func answer(kind, in string) (string, bool) {
	if kind != "argenv" {
		return "", false
	}
	f := strings.Split(strings.TrimSuffix(in, "\n"), "\n")
	na, err := strconv.Atoi(f[0])
	if err != nil || na < 0 || len(f) < 1+na+1 {
		return "", false
	}
	var args []string
	for _, s := range f[1 : 1+na] {
		a, ok := hx(s)
		if !ok {
			return "", false
		}
		args = append(args, a)
	}
	rest := f[1+na:]
	ne, err := strconv.Atoi(rest[0])
	if err != nil || ne < 0 || len(rest) != 1+2*ne {
		return "", false
	}
	var envs []string
	for k := 0; k < ne; k++ {
		n, ok1 := hx(rest[1+2*k])
		v, ok2 := hx(rest[2+2*k])
		if !ok1 || !ok2 {
			return "", false
		}
		envs = append(envs, n+"="+v)
	}
	argv := append([]string{"-c", script, "x"}, args...)
	cmd := exec.Command("/bin/sh", argv...)
	cmd.Env = append([]string{}, envs...)
	out, err := cmd.Output()
	if err != nil {
		return hex.EncodeToString([]byte("err")), true
	}
	return hex.EncodeToString(out), true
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
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "proctree: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

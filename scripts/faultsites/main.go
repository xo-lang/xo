// Command faultsites counts a fault's call sites (the checks a backend
// kept) per function, in a native binary's `objdump -d` text or in an
// LLVM IR file, so the backends' checks can be compared like for like
// (task #1653, ADR 0793).
//
//	go run ./scripts/faultsites [-kind overflow] [-top N] FILE...
//
// A FILE ending in .ll is LLVM IR: each `call` or `invoke` of
// @xo_x_fault_raise_KIND counts (a function with a landing pad raises
// through invoke; ADR 0793's first breakdown counted only call and lost
// every check in such functions). Any other FILE is objdump -d text: each
// `bl` (arm64) or `call` (x86-64) to the fault counts. Prints the total,
// then the N functions with the most. Kinds: overflow, shl, divzero, or
// any name the runtime's xo_x_fault_raise_* functions use.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Counts holds a file's fault sites by function.
type Counts struct {
	Total int
	By    map[string]int
}

var (
	irDefine  = regexp.MustCompile(`^define [^@]*@"?([^"(]+)"?\(`)
	asmFunc   = regexp.MustCompile(`^[0-9a-f]+ <(.+)>:`)
	asmCallee = regexp.MustCompile(`\b(?:bl|call[q]?)\s+(?:0x)?[0-9a-f]+ <_?([^>+]+)>`)
)

// CountIR counts the IR's call and invoke sites of @xo_x_fault_raise_KIND.
func CountIR(r io.Reader, kind string) (Counts, error) {
	site := regexp.MustCompile(`\b(?:call|invoke)\b[^@]*@_?xo_x_fault_raise_` + regexp.QuoteMeta(kind) + `\(`)
	c := Counts{By: map[string]int{}}
	fn := ""
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		l := sc.Text()
		if m := irDefine.FindStringSubmatch(l); m != nil {
			fn = m[1]
			continue
		}
		if strings.HasPrefix(l, "}") {
			fn = ""
			continue
		}
		if fn != "" && site.MatchString(l) {
			c.Total++
			c.By[fn]++
		}
	}
	return c, sc.Err()
}

// CountAsm counts objdump -d text's bl or call sites of the fault.
func CountAsm(r io.Reader, kind string) (Counts, error) {
	want := "xo_x_fault_raise_" + kind
	c := Counts{By: map[string]int{}}
	fn := ""
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		l := sc.Text()
		if m := asmFunc.FindStringSubmatch(l); m != nil {
			fn = strings.TrimPrefix(m[1], "_")
			continue
		}
		if m := asmCallee.FindStringSubmatch(l); m != nil && m[1] == want && fn != "" {
			c.Total++
			c.By[fn]++
		}
	}
	return c, sc.Err()
}

func main() {
	kind := flag.String("kind", "overflow", "the fault: overflow, shl, divzero, ...")
	top := flag.Int("top", 10, "functions to list, most sites first")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/faultsites [-kind K] [-top N] FILE...")
		os.Exit(2)
	}
	for _, name := range flag.Args() {
		f, err := os.Open(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, "faultsites:", err)
			os.Exit(1)
		}
		var c Counts
		if strings.HasSuffix(name, ".ll") {
			c, err = CountIR(f, *kind)
		} else {
			c, err = CountAsm(f, *kind)
		}
		f.Close()
		if err != nil {
			fmt.Fprintln(os.Stderr, "faultsites:", name+":", err)
			os.Exit(1)
		}
		fmt.Printf("%s: %d %s sites in %d functions\n", name, c.Total, *kind, len(c.By))
		names := make([]string, 0, len(c.By))
		for k := range c.By {
			names = append(names, k)
		}
		sort.Slice(names, func(i, j int) bool {
			if c.By[names[i]] != c.By[names[j]] {
				return c.By[names[i]] > c.By[names[j]]
			}
			return names[i] < names[j]
		})
		for i, k := range names {
			if i >= *top {
				break
			}
			fmt.Printf("  %6d %s\n", c.By[k], k)
		}
	}
}

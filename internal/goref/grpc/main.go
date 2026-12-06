// Command grpc is std/grpc's reference program (decision 0764 item 7,
// task #1366): each `ID KIND HEX` line in, grpc-go v1.85.0's answer out as
// `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - sc: the input is a service config's JSON text, parsed by grpc-go's
//     parser (resolver.ClientConn.ParseServiceConfig, as a resolver's
//     service config and WithDefaultServiceConfig are parsed): "err" (the
//     text differs by design), or "ok" and one line per part std/grpc keeps
//     (canon below), each method config under grpc-go's path for its name,
//     strings as hex and floats as their IEEE 754 bits.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"reflect"
	"sort"
	"strings"
	"unsafe"

	"google.golang.org/grpc"
	"google.golang.org/grpc/balancer"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/resolver/manual"
)

// field reads an unexported field (grpc-go keeps the throttling, health and
// balancer parts of a ServiceConfig unexported).
func field(v reflect.Value, name string) reflect.Value {
	f := v.FieldByName(name)
	return reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem()
}

func fbits(f float64) string { return fmt.Sprint(math.Float64bits(f)) }

// canon is the parsed config as std/grpc's test prints its ServiceConfig.
func canon(sc *grpc.ServiceConfig) string {
	var b strings.Builder
	v := reflect.ValueOf(sc).Elem()
	lb := field(v, "lbConfig")
	name := "?"
	if !lb.IsNil() {
		cb := field(lb.Elem().Elem(), "childBuilder")
		name = cb.Interface().(balancer.Builder).Name()
	}
	fmt.Fprintf(&b, "balancer %s\n", name)
	if rt := field(v, "retryThrottling"); !rt.IsNil() {
		fmt.Fprintf(&b, "throttle %s %s\n", fbits(rt.Elem().FieldByName("MaxTokens").Float()), fbits(rt.Elem().FieldByName("TokenRatio").Float()))
	}
	if hc := field(v, "healthCheckConfig"); !hc.IsNil() {
		fmt.Fprintf(&b, "health %x\n", hc.Elem().FieldByName("ServiceName").String())
	}
	var paths []string
	for p := range sc.Methods {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		m := sc.Methods[p]
		fmt.Fprintf(&b, "method %x", p)
		if m.Timeout != nil {
			fmt.Fprintf(&b, " timeout=%d", int64(*m.Timeout))
		}
		if m.MaxReqSize != nil {
			fmt.Fprintf(&b, " req=%d", *m.MaxReqSize)
		}
		if m.MaxRespSize != nil {
			fmt.Fprintf(&b, " resp=%d", *m.MaxRespSize)
		}
		if r := m.RetryPolicy; r != nil {
			var cs []int
			for c := range r.RetryableStatusCodes {
				cs = append(cs, int(c))
			}
			sort.Ints(cs)
			fmt.Fprintf(&b, " retry=%d,%d,%d,%s,%v", r.MaxAttempts, int64(r.InitialBackoff), int64(r.MaxBackoff), fbits(r.BackoffMultiplier), cs)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func main() {
	r := manual.NewBuilderWithScheme("xoref")
	cc, err := grpc.NewClient("xoref:///t", grpc.WithResolvers(r), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	cc.Connect()
	var rcc resolver.ClientConn = r.CC()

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
		in, err := hex.DecodeString(h)
		if err != nil || (f[1] != "sc" && f[1] != "call") {
			fmt.Fprintf(os.Stderr, "grpc: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		a := ""
		if f[1] == "call" {
			a = callAnswerLine(in)
		} else if res := rcc.ParseServiceConfig(string(in)); res.Err == nil {
			a = "ok\n" + canon(res.Config.(*grpc.ServiceConfig))
		}
		if a == "" {
			a = "err"
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

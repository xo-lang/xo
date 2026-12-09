// Command grpchealth is std/grpchealth's reference program (task #1449):
// each request `ID ops HEX` in, where HEX is the hex of a space separated
// operation sequence, answered `ID ok:<answers>`:
//
//	s:NAME:N   SetServingStatus(NAME, N)
//	d          Shutdown
//	r          Resume
//	c:NAME     Check(NAME), answered st:<N> or err:<grpc-go's status text>
//	l          List, answered ok:<NAME=N,...> in name order, or err:<...>
//
// A KIND `response`, `list` or `request` reads the bytes itself with
// protobuf-go instead (task #1519, the grpchealth fuzz harness's cases):
// a HealthCheckResponse answers "ok N" (its status) or "err"; a
// HealthListResponse answers "ok NAME=N,..." in name order or "err"; a
// HealthCheckRequest answers the status the property's server gives the
// service Go read, "ok N" for "" as SERVING, "a.proto" as NOT_SERVING and
// "x" as SERVING and "err 5" (NOT_FOUND) for any other, or "err 13"
// (INTERNAL) when Go refuses the bytes.
//
// The server is google.golang.org/grpc v1.83.2's health.Server.
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/grpc/health"
	"google.golang.org/protobuf/proto"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func answer(kind string, b []byte) string {
	switch kind {
	case "response":
		var m healthpb.HealthCheckResponse
		if err := proto.Unmarshal(b, &m); err != nil {
			return "err"
		}
		return fmt.Sprintf("ok %d", m.GetStatus())
	case "list":
		var m healthpb.HealthListResponse
		if err := proto.Unmarshal(b, &m); err != nil {
			return "err"
		}
		var ks []string
		// a name in hex: a hostile one may hold a newline, and an answer
		// is one line (task #1832, fuzzrot seed 203)
		for k, v := range m.GetStatuses() {
			ks = append(ks, fmt.Sprintf("%x=%d", k, v.GetStatus()))
		}
		sort.Strings(ks)
		return "ok " + strings.Join(ks, ",")
	case "request":
		var m healthpb.HealthCheckRequest
		if err := proto.Unmarshal(b, &m); err != nil {
			return "err 13"
		}
		switch m.GetService() {
		case "":
			return "ok 1"
		case "a.proto":
			return "ok 2"
		case "x":
			return "ok 1"
		default:
			return "err 5"
		}
	}
	ops := string(b)
	s := health.NewServer()
	ctx := context.Background()
	var parts []string
	for _, op := range strings.Fields(ops) {
		f := strings.SplitN(op, ":", 3)
		switch f[0] {
		case "s":
			if len(f) != 3 {
				return "err:bad op " + op
			}
			n, err := strconv.Atoi(f[2])
			if err != nil {
				return "err:bad status " + op
			}
			s.SetServingStatus(f[1], healthpb.HealthCheckResponse_ServingStatus(n))
		case "d":
			s.Shutdown()
		case "r":
			s.Resume()
		case "c":
			name := ""
			if len(f) > 1 {
				name = f[1]
			}
			resp, err := s.Check(ctx, &healthpb.HealthCheckRequest{Service: name})
			if err != nil {
				parts = append(parts, "err:"+err.Error())
				continue
			}
			parts = append(parts, fmt.Sprintf("st:%d", resp.Status))
		case "l":
			resp, err := s.List(ctx, &healthpb.HealthListRequest{})
			if err != nil {
				parts = append(parts, "err:"+err.Error())
				continue
			}
			var names []string
			for k := range resp.Statuses {
				names = append(names, k)
			}
			sort.Strings(names)
			var ss []string
			for _, k := range names {
				ss = append(ss, fmt.Sprintf("%s=%d", k, resp.Statuses[k].Status))
			}
			parts = append(parts, "ok:"+strings.Join(ss, ","))
		default:
			return "err:bad op " + op
		}
	}
	return "ok:" + strings.Join(parts, " ")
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
			fmt.Fprintf(os.Stderr, "grpchealth: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], answer(f[1], b))
	}
}

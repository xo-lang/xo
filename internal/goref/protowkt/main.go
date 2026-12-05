// Command protowkt is std/protowkt's reference program (decision 0764 item
// 7, task #1539, the port of the protowkt corpus fuzz,
// scripts/stdcorpus/protowktoracle): each `ID KIND HEX` line in,
// protobuf-go v1.36.12's answer out as `ID ANSWER`, the answer the hex of
// its text. The input is its fields, each in hex, joined by commas. Kinds:
//
//   - val: wire of a Value: proto.Unmarshal, then the value rendered as
//     the corpus renders it (n<bits hex>, s<len>:text, b0/b1, z, u,
//     {len:key=val,...} in key order, [val,...]), "|" and the
//     deterministic Marshal's hex;
//   - tof, dof: nanoseconds: the hex of timestamppb.New(time.Unix(0, n))
//     and durationpb.New(time.Duration(n));
//   - pack: s, i or b and a value: anypb.New of that wrapper, its hex;
//   - union, inter: masks (paths joined by |): fieldmaskpb.Union and
//     Intersect's paths joined by |;
//   - json: JSON text: the rendered structpb.NewValue of what
//     encoding/json decodes, or err;
//   - tsc, duc: seconds and nanos: IsValid, CheckValid == nil, and AsTime's
//     Unix nanoseconds (none past int64) or AsDuration's nanoseconds;
//   - norm: paths: fieldmaskpb's Normalize, paths joined by |;
//   - ai: wire of a Value: its AsInterface rendered as val renders.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func enc(m proto.Message) string {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		return "err"
	}
	return hex.EncodeToString(b)
}

func val(v *structpb.Value) string {
	switch k := v.GetKind().(type) {
	case *structpb.Value_NullValue:
		return "z"
	case *structpb.Value_NumberValue:
		return fmt.Sprintf("n%x", math.Float64bits(k.NumberValue))
	case *structpb.Value_StringValue:
		return fmt.Sprintf("s%d:%s", len(k.StringValue), k.StringValue)
	case *structpb.Value_BoolValue:
		if k.BoolValue {
			return "b1"
		}
		return "b0"
	case *structpb.Value_StructValue:
		var keys, p []string
		for key := range k.StructValue.GetFields() {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			p = append(p, fmt.Sprintf("%d:%s=%s", len(key), key, val(k.StructValue.Fields[key])))
		}
		return "{" + strings.Join(p, ",") + "}"
	case *structpb.Value_ListValue:
		var p []string
		for _, e := range k.ListValue.GetValues() {
			p = append(p, val(e))
		}
		return "[" + strings.Join(p, ",") + "]"
	}
	return "u"
}

func ai(x any) string {
	switch y := x.(type) {
	case bool:
		if y {
			return "b1"
		}
		return "b0"
	case float64:
		return fmt.Sprintf("n%x", math.Float64bits(y))
	case string:
		return fmt.Sprintf("s%d:%s", len(y), y)
	case map[string]any:
		var keys, p []string
		for k := range y {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p = append(p, fmt.Sprintf("%d:%s=%s", len(k), k, ai(y[k])))
		}
		return "{" + strings.Join(p, ",") + "}"
	case []any:
		var p []string
		for _, e := range y {
			p = append(p, ai(e))
		}
		return "[" + strings.Join(p, ",") + "]"
	}
	return "z"
}

func masks(f []string) []*fieldmaskpb.FieldMask {
	var ms []*fieldmaskpb.FieldMask
	for _, m := range f {
		fm := &fieldmaskpb.FieldMask{}
		if m != "" {
			fm.Paths = strings.Split(m, "|")
		}
		ms = append(ms, fm)
	}
	return ms
}

func answer(kind string, f []string) (string, bool) {
	switch {
	case kind == "val" && len(f) == 1:
		v := &structpb.Value{}
		if err := proto.Unmarshal([]byte(f[0]), v); err != nil {
			return "err", true
		}
		return val(v) + "|" + enc(v), true
	case (kind == "tof" || kind == "dof") && len(f) == 1:
		n, err := strconv.ParseInt(f[0], 10, 64)
		if kind == "tof" {
			return enc(timestamppb.New(time.Unix(0, n))), err == nil
		}
		return enc(durationpb.New(time.Duration(n))), err == nil
	case kind == "pack" && len(f) == 2:
		var m proto.Message
		switch f[0] {
		case "s":
			m = wrapperspb.String(f[1])
		case "i":
			n, _ := strconv.ParseInt(f[1], 10, 64)
			m = wrapperspb.Int64(n)
		default:
			m = wrapperspb.Bool(f[1] == "true")
		}
		a, err := anypb.New(m)
		if err != nil {
			return "err", true
		}
		return enc(a), true
	case (kind == "union" || kind == "inter") && len(f) >= 2:
		ms := masks(f)
		if kind == "union" {
			return strings.Join(fieldmaskpb.Union(ms[0], ms[1], ms[2:]...).GetPaths(), "|"), true
		}
		return strings.Join(fieldmaskpb.Intersect(ms[0], ms[1], ms[2:]...).GetPaths(), "|"), true
	case (kind == "tsc" || kind == "duc") && len(f) == 2:
		s, e1 := strconv.ParseInt(f[0], 10, 64)
		n, e2 := strconv.ParseInt(f[1], 10, 32)
		if kind == "duc" {
			du := &durationpb.Duration{Seconds: s, Nanos: int32(n)}
			return fmt.Sprintf("%t,%t,%d", du.IsValid(), du.CheckValid() == nil, int64(du.AsDuration())), e1 == nil && e2 == nil
		}
		ts := &timestamppb.Timestamp{Seconds: s, Nanos: int32(n)}
		at := "none"
		if b := new(big.Int).Add(new(big.Int).Mul(big.NewInt(s), big.NewInt(1e9)), big.NewInt(n)); b.IsInt64() {
			at = fmt.Sprint(ts.AsTime().UnixNano())
		}
		return fmt.Sprintf("%t,%t,%s", ts.IsValid(), ts.CheckValid() == nil, at), e1 == nil && e2 == nil
	case kind == "norm" && len(f) == 1:
		m := masks(f)[0]
		m.Normalize()
		return strings.Join(m.GetPaths(), "|"), true
	case kind == "ai" && len(f) == 1:
		v := &structpb.Value{}
		if err := proto.Unmarshal([]byte(f[0]), v); err != nil {
			return "err", true
		}
		return ai(v.AsInterface()), true
	case kind == "json" && len(f) == 1:
		var x any
		if err := json.Unmarshal([]byte(f[0]), &x); err != nil {
			return "err", true
		}
		v, err := structpb.NewValue(x)
		if err != nil {
			return "err", true
		}
		return val(v), true
	}
	return "", false
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		var a string
		ok := len(f) >= 2 && err == nil
		if ok {
			fs := strings.Split(string(b), ",")
			for i := range fs {
				v, e := hex.DecodeString(fs[i])
				fs[i], ok = string(v), ok && e == nil
			}
			if ok {
				a, ok = answer(f[1], fs)
			}
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "protowkt: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

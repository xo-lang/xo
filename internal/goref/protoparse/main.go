// Command protoparse is std/protoparse's reference program (decision 0764
// item 7, task #1433): each `ID KIND HEX` line in, the FileDescriptorProto
// github.com/bufbuild/protocompile makes of the source out as `ID ANSWER`,
// the answer the hex of its deterministic marshaling, or "err" when the
// source does not compile.
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
)

func answer(kind, src string) (string, bool) {
	m := &protocompile.SourceResolver{Accessor: protocompile.SourceAccessorFromMap(map[string]string{"a.proto": src})}
	c := protocompile.Compiler{Resolver: protocompile.WithStandardImports(m)}
	fs, err := c.Compile(context.Background(), "a.proto")
	if err != nil || len(fs) != 1 {
		return hex.EncodeToString([]byte("err")), true
	}
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(protodesc.ToFileDescriptorProto(fs[0]))
	if err != nil {
		return "", false
	}
	return hex.EncodeToString(b), true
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
			fmt.Fprintf(os.Stderr, "protoparse: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}

// Command bcrypt is std/bcrypt's reference program (decision 0764 item 7,
// task #1416): each `ID KIND HEX` line in, `ID HEX` out.
//
// Kinds:
//   - hash: the input is 32 seed bytes, a cost byte, then the password;
//     GenerateFromPassword with crypto/rand.Reader replaced by Xo's
//     random.seeded stream over the seed (one low byte a ChaCha8 word), so
//     both make the same hash: "ok" and the 60 characters, or "err" and
//     the error text (a password over 72 bytes);
//   - compare: the input is the hash, a "\n", then the password;
//     CompareHashAndPassword: "ok" or "err" and the error text;
//   - cost: Cost of the input: "ok" and the number, or "err" and the
//     error text.
package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	mrand "math/rand/v2"
	"os"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// lowBytes is the stream Xo's random.seeded bytes(n) gives: one low byte
// of each ChaCha8 word (the runtime Rand's bytes, spec/std.md 3.4), not
// math/rand/v2's full 8 bytes a word.
type lowBytes struct{ c *mrand.ChaCha8 }

func (l lowBytes) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(l.c.Uint64() & 0xff)
	}
	return len(p), nil
}

func hashAnswer(in []byte) string {
	if len(in) < 33 {
		return "err short input"
	}
	var seed [32]byte
	copy(seed[:], in[:32])
	cost := int(in[32])
	pw := in[33:]
	old := rand.Reader
	rand.Reader = lowBytes{c: mrand.NewChaCha8(seed)}
	h, err := bcrypt.GenerateFromPassword(pw, cost)
	rand.Reader = old
	if err != nil {
		return "err " + err.Error()
	}
	return "ok " + string(h)
}

func compareAnswer(in []byte) string {
	h, pw, ok := strings.Cut(string(in), "\n")
	if !ok {
		return "err short input"
	}
	if err := bcrypt.CompareHashAndPassword([]byte(h), []byte(pw)); err != nil {
		return "err " + err.Error()
	}
	return "ok"
}

func costAnswer(in []byte) string {
	c, err := bcrypt.Cost(in)
	if err != nil {
		return "err " + err.Error()
	}
	return "ok " + strconv.Itoa(c)
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "hash":
		return hashAnswer(in), true
	case "compare":
		return compareAnswer(in), true
	case "cost":
		return costAnswer(in), true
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
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bcrypt: bad hex: %v\n", err)
			os.Exit(2)
		}
		a, ok := answer(f[1], b)
		if !ok {
			fmt.Fprintf(os.Stderr, "bcrypt: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

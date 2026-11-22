// A fuzz harness for std/pty against creack/pty's semantics (decision 0616's
// fuzz kind; task #705). std/pty parses nothing, so its fuzz feeds the
// terminal what a hostile caller or child could: random sizes and random
// bytes through a real pseudo-terminal, with /bin/cat on the slave.
//
//   - size: set_size with any Int, hostile ones included (internal/hostile),
//     then size gives each field's low 16 bits, as creack's Winsize takes
//     uint16(x) and the kernel keeps struct winsize;
//   - raw: in raw mode (cfmakeraw, golang.org/x/term's MakeRaw) any bytes,
//     every byte value, 0 to 2,048 of them, written in one write come back
//     from cat unchanged, read with a random max (1 byte to 1 MiB);
//   - cooked: in cooked mode a printable line written with its newline is
//     echoed by the line discipline and then printed by cat, each as the
//     line and CR LF (ICANON, ECHO, OPOST with ONLCR, the defaults).
//
// The modes change between cases as the generator orders them, so set_raw
// is fuzzed both ways on one terminal. TestPtyFuzz runs XO_PTYFUZZ_SEED
// (default 2) with XO_PTYFUZZ_N cases (default 2000) on
// XO_PTYFUZZ_BACKENDS (default arm64 and llvm), with xo test --real (the
// program starts a process). TestPtyFuzzCases checks the generator's
// coverage without xo.
package stdtest

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/hostile"
)

// ptyCase is one case: kind 0 a size (in, and Go's want), 1 a raw echo,
// 2 a cooked line (data, read with at most max a read).
type ptyCase struct {
	kind int
	in   [4]int64
	want [4]uint16
	data []byte
	max  int
}

const ptyRawMax = 2048

func ptyCases(r *rand.Rand, n int) []ptyCase {
	ints := hostile.Ints()
	edges := []int64{0, 1, 24, 80, 65535, 65536, 65537, -1, -65536}
	maxes := []int{1, 2, 7, 64, 255, 256, 4096, 65536, 1 << 20}
	cs := make([]ptyCase, 0, n)
	for len(cs) < n {
		c := ptyCase{}
		switch k := r.Intn(8); {
		case k < 2:
			c.kind = 0
			for i := range c.in {
				switch r.Intn(4) {
				case 0:
					c.in[i] = ints[r.Intn(len(ints))]
				case 1:
					c.in[i] = edges[r.Intn(len(edges))]
				case 2:
					c.in[i] = r.Int63n(1 << 17)
				default:
					c.in[i] = r.Int63() - r.Int63()
				}
				c.want[i] = uint16(c.in[i])
			}
		case k < 6:
			c.kind = 1
			m := r.Intn(257)
			switch r.Intn(10) {
			case 0:
				m = 256 + r.Intn(ptyRawMax-256+1)
			case 1:
				m = 0
			}
			c.data = make([]byte, m)
			for i := range c.data {
				c.data[i] = byte(r.Intn(256))
			}
			if r.Intn(12) == 0 {
				// every byte value in one write
				c.data = make([]byte, 256)
				for i := range c.data {
					c.data[i] = byte(i)
				}
			}
			c.max = maxes[r.Intn(len(maxes))]
		default:
			c.kind = 2
			m := r.Intn(201)
			c.data = make([]byte, m)
			for i := range c.data {
				c.data[i] = byte(0x20 + r.Intn(0x7f-0x20))
			}
			c.max = maxes[r.Intn(len(maxes))]
		}
		cs = append(cs, c)
	}
	return cs
}

const ptyCheckXo = `use std/pty

test "std/pty set_size and size keep each field's low 16 bits, as creack's Winsize" uses proc {
  let (p, _path) = pty.open(os.proc)?
  var bad: List[Str] = []
  for (r, c, x, y, wr, wc, wx, wy) in SIZES {
    p.set_size(pty.Size{rows: r, cols: c, x_pixels: x, y_pixels: y})?
    let got = p.size()?
    if got != (pty.Size{rows: wr, cols: wc, x_pixels: wx, y_pixels: wy}) {
      bad.push("${r} ${c} ${x} ${y}: got ${got.rows} ${got.cols} ${got.x_pixels} ${got.y_pixels}")
    }
  }
  p.close()
  if !bad.is_empty() {
    fault("${bad.len()} of ${SIZES.len()} sizes differ, first: ${bad[0]}")
  }
}

/// Reads until n bytes came (or the end): what came.
fn read_n(p: pty.Pty, n: Int, max: Int) -> Bytes ! ProcErr uses proc {
  var b = BytesBuilder.new()
  while b.len() < n {
    match p.read(max)? {
      Some(x) => b.write(x)
      None => return b.freeze()
    }
  }
  b.freeze()
}

test "std/pty carries raw bytes and cooked lines through cat as the line discipline does" uses proc {
  let (p, c) = pty.start(os.proc, os.proc.cmd("/bin/cat"), pty.Attach.All, Some(pty.Size{rows: 24, cols: 80}))?
  var raw = false
  var bad: List[Str] = []
  for i in 0..OPS.len() {
    let (kind, h, max) = OPS[i]
    let d = Bytes.from_hex(h).or_fault("hex")
    if (kind == 1) != raw {
      raw = kind == 1
      p.set_raw(raw)?
    }
    if kind == 1 {
      if d.len() == 0 {
        continue
      }
      p.write(d)?
      let got = read_n(p, d.len(), max)?
      if got != d {
        bad.push("case ${i}: raw ${d.len()} bytes, max ${max}: got ${got.len()} bytes ${got.to_hex()}, want ${h}")
      }
    } else {
      let line = d.to_str_lossy()
      p.write((line + "\n").bytes())?
      let want = line + "\r\n" + line + "\r\n"
      let got = read_n(p, want.len(), max)?
      if got.to_str_lossy() != want {
        bad.push("case ${i}: cooked ${d.len()} bytes, max ${max}: got ${got.to_hex()}, want the line twice with CR LF: ${h}")
      }
    }
    if bad.len() > 0 {
      break
    }
  }
  p.close()
  c.kill()
  let _w = c.wait().ignore_err("killed: its status is not the point")
  if !bad.is_empty() {
    fault("${bad[0]}")
  }
}
`

func ptyXoFile(seed int64, cases []ptyCase) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Generated by internal/stdtest/ptyfuzz_test.go (seed %d, %d cases); do not edit.\n", seed, len(cases))
	b.WriteString(ptyCheckXo)
	b.WriteString("\n/// (rows, cols, x_pixels, y_pixels, and each one's low 16 bits)\nconst SIZES: List[(Int, Int, Int, Int, Int, Int, Int, Int)] = [\n")
	for _, c := range cases {
		if c.kind == 0 {
			fmt.Fprintf(&b, "  (%d, %d, %d, %d, %d, %d, %d, %d),\n", c.in[0], c.in[1], c.in[2], c.in[3], c.want[0], c.want[1], c.want[2], c.want[3])
		}
	}
	b.WriteString("]\n\n/// (1 raw, 2 cooked; the bytes in hex; a read's max)\nconst OPS: List[(Int, Str, Int)] = [\n")
	for _, c := range cases {
		if c.kind != 0 {
			fmt.Fprintf(&b, "  (%d, %q, %d),\n", c.kind, hex.EncodeToString(c.data), c.max)
		}
	}
	b.WriteString("]\n")
	return b.String()
}

// ptyCoverage fails when the cases stop reaching hostile and out of range
// sizes, empty, long and every-byte raw writes, one byte reads, both mode
// changes and empty cooked lines.
func ptyCoverage(t *testing.T, cases []ptyCase) {
	t.Helper()
	var sizes, wrapped, raws, emptyRaw, longRaw, allBytes, oneByte, cooked, emptyLine, toRaw, toCooked int
	raw := false
	for _, c := range cases {
		switch c.kind {
		case 0:
			sizes++
			for i := range c.in {
				if c.in[i] != int64(c.want[i]) {
					wrapped++
					break
				}
			}
			continue
		case 1:
			raws++
			if len(c.data) == 0 {
				emptyRaw++
			}
			if len(c.data) > 256 {
				longRaw++
			}
			if len(c.data) == 256 && c.data[255] == 255 && c.data[0] == 0 {
				allBytes++
			}
		case 2:
			cooked++
			if len(c.data) == 0 {
				emptyLine++
			}
		}
		if c.max == 1 {
			oneByte++
		}
		if (c.kind == 1) != raw {
			raw = c.kind == 1
			if raw {
				toRaw++
			} else {
				toCooked++
			}
		}
	}
	n := len(cases)
	if sizes < n/8 || wrapped < sizes/4 || raws < n/4 || emptyRaw < raws/50 || longRaw < raws/20 || allBytes < raws/50 || oneByte < n/30 || cooked < n/8 || emptyLine < cooked/400 || toRaw < n/20 || toCooked < n/20 {
		t.Fatalf("coverage fell: %d sizes (%d out of 16 bits), %d raw (%d empty, %d long, %d every byte), %d one byte reads, %d cooked (%d empty), %d to raw, %d to cooked, of %d", sizes, wrapped, raws, emptyRaw, longRaw, allBytes, oneByte, cooked, emptyLine, toRaw, toCooked, n)
	}
}

// TestPtyFuzzCases: the generator reaches what the harness is for.
func TestPtyFuzzCases(t *testing.T) {
	ptyCoverage(t, ptyCases(rand.New(rand.NewSource(1)), 2000))
}

// TestPtyFuzz runs a fresh seed's cases on a real terminal.
func TestPtyFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("the pty fuzz starts /bin/cat on a pseudo-terminal per backend")
	}
	if runtime.GOOS == "windows" {
		t.Skip("std/pty's fuzz runs on a Unix pty (a ConPTY has no line discipline to set)")
	}
	seed := int64(envInt(t, "XO_PTYFUZZ_SEED", 2))
	n := envInt(t, "XO_PTYFUZZ_N", 2000)
	cases := ptyCases(rand.New(rand.NewSource(seed)), n)
	runFuzzDir(t, "ptyfuzz_test.xo", ptyXoFile(seed, cases), envBackends("XO_PTYFUZZ_BACKENDS", []string{"arm64", "llvm"}), len(cases), "--real")
}

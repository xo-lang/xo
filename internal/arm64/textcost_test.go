package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// atoiCostProg parses 3,000,000 signed decimal Strs of up to 8 digits.
const atoiCostProg = `fn main(os: Os) {
  var xs: List[Str] = []
  var seed = 7
  for _ in 0..1000 {
    seed = (seed * 1103515245 + 12345) % 2147483648
    xs.push("${seed % 100000000 - 50000000}")
  }
  var h = 0
  for i in 0..3000000 {
    h = (h + (Int.parse(xs[i % 1000]) ?? 0)) % 1000000007
  }
  os.stdio.println("${h}")
}
`

// trimCostProg trims 6,000,000 short ASCII Strs by ASCII cutsets of one to
// three bytes.
const trimCostProg = `fn main(os: Os) {
  let texts = ["  the quick brown fox  ", "***  a  ***", "abcabcabcabc", " \t mixed \t ", "   "]
  let cuts = [" ", " \t", "abc", "*", "xyz"]
  var h = 0
  for i in 0..3000000 {
    h += texts[i % 5].trim_chars(cuts[i % 5]).len() + texts[(i + 2) % 5].trim_chars(cuts[i % 5]).len()
  }
  os.stdio.println("${h}")
}
`

// matchCostProg matches 2,000,000 paths against patterns with byte
// classes and `?`.
const matchCostProg = `use std/path

fn main(os: Os) {
  let pats = ["[a-z]*.gz", "file.[tc]*", "a/?/c[0-9]", "[^x]?[a-c]*"]
  let names = ["ls.1.gz", "file.tar", "a/b/c7", "abc.txt", "zz"]
  var h = 0
  for i in 0..2000000 {
    if path.is_match(pats[i % 4], names[i % 5]).ok() ?? false {
      h += 1
    }
  }
  os.stdio.println("${h}")
}
`

// tpWalkCostProg reads a 12 field MIME header 2,000,000 times and walks it
// with Header.entries(). Task #2215: the walk was keys() then values(key)
// per key, which canonicalizes and scans the keys again (71.2G instructions
// on the Mac, 3.18 s); entries() is one pass (65.3G, 2.88 s).
const tpWalkCostProg = `use std/textproto

fn main(os: Os) {
  let head = "Host: example.com\r\nuser-agent: xo-bench/1.0\r\nAccept: text/html,application/xhtml+xml\r\naccept-encoding: gzip, deflate\r\nAccept-Language: en-US,en;q=0.9\r\nCache-Control: no-cache\r\nX-Request-Id: 7f3a9c2e-1b4d-4e8f-a6b0-3c5d7e9f1a2b\r\nX-Forwarded-For: 10.0.0.1\r\nx-forwarded-for: 10.0.0.2\r\nCookie: session=abc123; theme=dark\r\nX-Long: first part\r\n second part\r\nConnection: keep-alive\r\n\r\n".bytes()
  var sum = 0
  for _ in 0..2000000 {
    var r = textproto.reader(head)
    let h = match r.read_header() {
      Ok(h) => h
      Err(_) => return
    }
    for (k, vs) in h.entries() {
      sum += k.len()
      for v in vs {
        sum += v.len()
      }
    }
  }
  os.stdio.println("${sum}")
}
`

// tpWalkTwoPassProg is the two-pass walk tpWalkCostProg's guard compares
// against: keys() then values(k) per key, what entries() did before its
// one-pass form (task #2215: 71.2G instructions against 65.3G, 3.10 s of
// user CPU time against 2.72 s on the Mac). The ratio of the two programs
// on one machine cancels the machine's speed (task #2256: the fixed 3.1 s
// CPU-time budget failed on a slower shared CI runner at 4.2 s).
const tpWalkTwoPassProg = `use std/textproto

fn main(os: Os) {
  let head = "Host: example.com\r\nuser-agent: xo-bench/1.0\r\nAccept: text/html,application/xhtml+xml\r\naccept-encoding: gzip, deflate\r\nAccept-Language: en-US,en;q=0.9\r\nCache-Control: no-cache\r\nX-Request-Id: 7f3a9c2e-1b4d-4e8f-a6b0-3c5d7e9f1a2b\r\nX-Forwarded-For: 10.0.0.1\r\nx-forwarded-for: 10.0.0.2\r\nCookie: session=abc123; theme=dark\r\nX-Long: first part\r\n second part\r\nConnection: keep-alive\r\n\r\n".bytes()
  var sum = 0
  for _ in 0..2000000 {
    var r = textproto.reader(head)
    let h = match r.read_header() {
      Ok(h) => h
      Err(_) => return
    }
    for k in h.keys() {
      sum += k.len()
      for v in h.values(k) {
        sum += v.len()
      }
    }
  }
  os.stdio.println("${sum}")
}
`

// tlsCostProg runs 4,000 TLS 1.2 ChaCha20-Poly1305 records of 256 bytes
// each way on one loopback connection (task #2271). Every server read and
// write used to copy the whole Conn, whose s field held the 34 field
// tls13srv.Server inline, and push a new list of it: 1,013M instructions
// on the Mac against 838M with the server in a list of one (ss, as s12
// already was), and tlschacha's --ab 0.894.
const tlsCostProg = `use std/tls

const N: Int = 4000
const SIZE: Int = 256

const SUITE: Int = tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256

	const CERT = "-----BEGIN CERTIFICATE-----\nMIIBejCCAR+gAwIBAgIBZDAKBggqhkjOPQQDAjAbMRkwFwYDVQQDExBiZW5jaCB0\nbHNsb29wIENBMCAXDTI2MTEwNDAwMDAwMFoYDzIxMjAwMTAxMDAwMDAwWjAUMRIw\nEAYDVQQDEwkxMjcuMC4wLjEwWTATBgcqhkjOPQIBBggqhkjOPQMBBwNCAATDnTMS\nih/6jLsdkvKHqOoYmvkugbEZhipzPggCyJ4YZOczlzgvJtssY1+bXNBk2oZ0qoBS\nZAd7GzYBeMoVmgZOo1kwVzAOBgNVHQ8BAf8EBAMCB4AwEwYDVR0lBAwwCgYIKwYB\nBQUHAwEwHwYDVR0jBBgwFoAUK7wiBhUu96HDtrNH3pSTpWLnHcUwDwYDVR0RBAgw\nBocEfwAAATAKBggqhkjOPQQDAgNJADBGAiEAsoS91SihVWlGizgy6IpzllssKWat\nNEme/NLQWhpfxnoCIQCG5ol8GfXsuYbXb44nVwZkvLo+ErMZnkAGqLoEDByWuA==\n-----END CERTIFICATE-----\n-----BEGIN CERTIFICATE-----\nMIIBajCCAQ+gAwIBAgIBATAKBggqhkjOPQQDAjAbMRkwFwYDVQQDExBiZW5jaCB0\nbHNsb29wIENBMCAXDTI2MTEwNDAwMDAwMFoYDzIxMjAwMTAxMDAwMDAwWjAbMRkw\nFwYDVQQDExBiZW5jaCB0bHNsb29wIENBMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcD\nQgAE21AvmivkkcFA5xzF8nSyerutArhNPhDdjUbZaxKz8TzkQpYskt+JgDQfnNrt\n5ovVqsdggi9+KAhbl3YzzJfJl6NCMEAwDgYDVR0PAQH/BAQDAgIEMA8GA1UdEwEB\n/wQFMAMBAf8wHQYDVR0OBBYEFCu8IgYVLvehw7azR96Uk6Vi5x3FMAoGCCqGSM49\nBAMCA0kAMEYCIQDMDl7iu1s6oOPU0/xj63W0VmdISTUQlMUm5hQSbAZ36wIhAN+k\nuGMQ5TkdKcgPI+S0uIXGlL3KO0JZxnoJq1Co5mC1\n-----END CERTIFICATE-----\n".bytes()
	const KEY = "-----BEGIN PRIVATE KEY-----\nMIGHAgEAMBMGByqGSM49AgEGCCqGSM49AwEHBG0wawIBAQQg7Jam6KFVgZk7XyB1\nRAtRIzQCrOmWCWrmg3pFgc4dqSKhRANCAATDnTMSih/6jLsdkvKHqOoYmvkugbEZ\nhipzPggCyJ4YZOczlzgvJtssY1+bXNBk2oZ0qoBSZAd7GzYBeMoVmgZO\n-----END PRIVATE KEY-----\n".bytes()
	const CA = "-----BEGIN CERTIFICATE-----\nMIIBajCCAQ+gAwIBAgIBATAKBggqhkjOPQQDAjAbMRkwFwYDVQQDExBiZW5jaCB0\nbHNsb29wIENBMCAXDTI2MTEwNDAwMDAwMFoYDzIxMjAwMTAxMDAwMDAwWjAbMRkw\nFwYDVQQDExBiZW5jaCB0bHNsb29wIENBMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcD\nQgAE21AvmivkkcFA5xzF8nSyerutArhNPhDdjUbZaxKz8TzkQpYskt+JgDQfnNrt\n5ovVqsdggi9+KAhbl3YzzJfJl6NCMEAwDgYDVR0PAQH/BAQDAgIEMA8GA1UdEwEB\n/wQFMAMBAf8wHQYDVR0OBBYEFCu8IgYVLvehw7azR96Uk6Vi5x3FMAoGCCqGSM49\nBAMCA0kAMEYCIQDMDl7iu1s6oOPU0/xj63W0VmdISTUQlMUm5hQSbAZ36wIhAN+k\nuGMQ5TkdKcgPI+S0uIXGlL3KO0JZxnoJq1Co5mC1\n-----END CERTIFICATE-----\n".bytes()

fn echo(c: tls.TlsServerConn, n: Int) uses net {
  c.handshake().ignore_err("server handshake")
  var got = 0
  while got < n {
    match c.read(65536) {
      Ok(Some(d)) => {
        got += 1
        c.write(d).ignore_err("write")
      }
      _ => break
    }
  }
  c.close()
}

fn main(os: Os) ! uses (net, stdio) {
  let body = "x".repeat(SIZE)
  let tc = tls.cert(CERT, KEY)?
  let l = tls.listen(os.net, "127.0.0.1:0", tls.ServerConfig{
    certificates: [tc],
    min_version: tls.VERSION_TLS12,
    max_version: tls.VERSION_TLS12,
    cipher_suites: [SUITE],
  })?
  let addr = l.addr()
  var total = 0
  scope s {
    s.spawn_background(fn() {
      let sc = l.accept()
      match sc {
        Ok(c) => echo(c, N)
        Err(_) => ()
      }
      l.close()
    })
    let c = tls.dial_config(os.net, addr, tls.ClientConfig{
      server_name: "127.0.0.1",
      roots: Some(tls.roots(CA)?),
      min_version: tls.VERSION_TLS12,
      max_version: tls.VERSION_TLS12,
      cipher_suites: [SUITE],
    })?
    let bb = body.bytes()
    for _ in 0..N {
      c.write(bb)?
      match c.read(65536)? {
        Some(d) => total += d.len()
        None => break
      }
    }
    c.close()
    s.cancel()
  }
  os.stdio.println("${total}")
}
`

// tlsTwinProg is tlsCostProg without TLS (task #2301): the same 4,000 records of
// 256 bytes each way over plain TCP, each side sealing and opening its record
// with std/crypto's ChaCha20-Poly1305, so it has the TLS loop's kernel and AEAD
// work and none of the Conn's record handling. The guard divides by it so the
// machine cancels: the plain TCP loop it replaced does its work in the kernel,
// which scaled differently across hosts (its ratio was 4.23 on host 2 and 3.73
// on host 4 for the same build). 533M instructions on the Mac.
const tlsTwinProg = `use std/crypto

const N: Int = 4000
const SIZE: Int = 256

// a fixed nonce: a cost twin of the TLS loop, never a protocol
fn main(os: Os) ! uses (net, stdio) {
  let body = "x".repeat(SIZE)
  let k = crypto.aead_key(crypto.Aead.ChaCha20Poly1305, "k".repeat(32).bytes())?
  let nonce = "n".repeat(12).bytes()
  let l = os.net.listen("127.0.0.1:0")?
  let addr = l.addr()
  var total = 0
  scope s {
    s.spawn_background(fn() {
      match l.accept() {
        Ok(c) => {
          var got = 0
          while got < N {
            match c.read(65536) {
              Ok(Some(d)) => {
                got += 1
                match k.open(nonce, d) {
                  Ok(p) => c.write(k.seal(nonce, p)).ignore_err("write")
                  Err(_) => break
                }
              }
              _ => break
            }
          }
          c.close()
        }
        Err(_) => ()
      }
      l.close()
    })
    let c = os.net.dial(addr)?
    let bb = body.bytes()
    for _ in 0..N {
      c.write(k.seal(nonce, bb))?
      match c.read(65536)? {
        Some(d) => total += k.open(nonce, d)?.len()
        None => break
      }
    }
    c.close()
    s.cancel()
  }
  os.stdio.println("${total}")
}
`

// TestTextCost guards the cost of Int.parse and Str.trim_chars (task
// #302). On the Mac (2026-11-17) the atoi program ran 540M instructions
// with the overflow checked loop alone and 370M with strconv.Atoi's fast
// path for fewer than 19 digits (bench/perf/strconv atoi 1.46 of Go
// before); the trim program ran 801M with trim_chars an end trim then a
// start trim, two calls and two views, and 774M with both ends in one
// frame and one view (bench/perf/trimchars 1.62 of Go before). Since
// 76247dc1f (2026-11-18, scan.in_set with no branch on the byte: faster,
// host 1 --ab 0.938, with more instructions) the one pass form runs 801M
// and the two call form 901M (the Mac, 2026-11-21, task #581), so the
// trim ceiling is 850M. Each ceiling sits between the two. On darwin the ceiling is /usr/bin/time's
// instruction count, elsewhere user CPU time; a case with baseProg compares the two forms' costs
// on the same machine (task #2256: the textproto case's fixed user CPU budget failed on a slower
// shared CI runner, while the one-pass to two-pass ratio is about 0.91 on every CPU).
// The tls case divides by tlsTwinProg, and off darwin compares user plus system CPU
// time, the least of 3 runs (task #2301: its user time ratio against a plain TCP loop,
// whose work is in the kernel, was 5.2 on host 2 and 7.7 on host 4 with the fix in;
// against the twin, user plus system was 2.59 to 2.81 with the list of one and 3.22
// and up with the Conn copy back on hosts 2 and 4, so 3.0; on the Mac its instructions
// were 1.685 of the twin's with the list of one and 1.907 with the copy back, so 1.80).
func TestTextCost(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	cases := []struct {
		name, prog, want string
		maxInsn          int64
		maxUser          time.Duration
		what             string
		// baseProg, when set, is the slower form of the same program:
		// prog must cost at most maxRatio of it on the same machine
		// (darwin: instructions, elsewhere user CPU time).
		baseProg string
		maxRatio float64
		// maxCPURatio, when set, is the ceiling elsewhere than darwin on
		// prog's user plus system CPU time over baseProg's, the least of 3
		// runs each, in place of maxRatio on user CPU time: for a base
		// whose work is mostly in the kernel (task #2301: a plain TCP loop
		// spent 2 to 7 ms of user and 5 to 10 ms of system time, so a user
		// time ratio divided by noise)
		maxCPURatio float64
	}{
		{"atoi", atoiCostProg, "-948823852", 450_000_000, 120 * time.Millisecond, "Int.parse lost strconv.Atoi's fast path", "", 0, 0},
		{"match", matchCostProg, "400000", 1_600_000_000, 400 * time.Millisecond, "path.is_match decodes an ASCII byte of a class or `?` with a call (Go inlines utf8.DecodeRuneInString's ASCII test)", "", 0, 0},
		{"trim", trimCostProg, "58800000", 850_000_000, 250 * time.Millisecond, "Str.trim_chars no longer trims both ends of an ASCII cutset in one pass", "", 0, 0},
		{"textproto", tpWalkCostProg, "622000000", 68_000_000_000, 0, "Header.entries() lost its one pass (keys() then values(key) per key canonicalizes and scans twice)", tpWalkTwoPassProg, 0.96, 0},
		{"tls", tlsCostProg, "1024000", 950_000_000, 0, "a server TLS record copies the whole Conn again (the TLS 1.3 server inline in it, task #2271: 1,013M instructions against 838M with ss a list of one, tlschacha --ab 0.894)", tlsTwinProg, 1.80, 3.0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// run builds prog, runs it n times checking its stdout, and
			// returns the least of the runs' instruction counts (darwin) or
			// user CPU times and user plus system CPU times (elsewhere).
			run := func(prog string, n int) (insn int64, user, total time.Duration) {
				dir := t.TempDir()
				if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module "+c.name+"cost\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(prog), 0o644); err != nil {
					t.Fatal(err)
				}
				res, err := sharedBuild(dir, xotool.Options{Backend: xotool.BackendArm64})
				if err != nil {
					t.Fatal(err)
				}
				if res.Failed {
					t.Fatalf("build failed:\n%s", res.Output)
				}
				bin := res.Binaries[xotool.Host()]
				for range n {
					var cmd *exec.Cmd
					if runtime.GOOS == "darwin" {
						cmd = exec.Command("/usr/bin/time", "-l", bin)
					} else {
						cmd = exec.Command(bin)
					}
					cmd = testtmp.Guard(cmd)
					var stdout, stderr bytes.Buffer
					cmd.Stdout, cmd.Stderr = &stdout, &stderr
					if err := cmd.Run(); err != nil {
						t.Fatalf("%v\n%s", err, stderr.String())
					}
					if got := strings.TrimSpace(stdout.String()); got != c.want {
						t.Fatalf("stdout %q, want %q", got, c.want)
					}
					if runtime.GOOS == "darwin" {
						m := instrRE.FindStringSubmatch(stderr.String())
						if m == nil {
							t.Skipf("no instruction count from /usr/bin/time -l:\n%s", stderr.String())
						}
						if v, _ := strconv.ParseInt(m[1], 10, 64); insn == 0 || v < insn {
							insn = v
						}
						continue
					}
					ps := cmd.ProcessState
					if u := ps.UserTime(); user == 0 || u < user {
						user = u
					}
					if u := ps.UserTime() + ps.SystemTime(); total == 0 || u < total {
						total = u
					}
				}
				return insn, user, total
			}
			// the CPU time cases run each program 3 times and keep the
			// least, so a scheduler hiccup in one run does not fail them
			runs := 1
			if c.maxCPURatio > 0 && runtime.GOOS != "darwin" {
				runs = 3
			}
			insn, user, total := run(c.prog, runs)
			if runtime.GOOS == "darwin" {
				t.Logf("%d instructions (ceiling %d)", insn, c.maxInsn)
				if insn > c.maxInsn {
					t.Errorf("%d instructions, over the %d ceiling: %s", insn, c.maxInsn, c.what)
				}
			}
			if c.baseProg != "" {
				bInsn, bUser, bTotal := run(c.baseProg, runs)
				if runtime.GOOS == "darwin" {
					ratio := float64(insn) / float64(bInsn)
					t.Logf("%.3f of the two-pass form's instructions (ceiling %.2f)", ratio, c.maxRatio)
					if ratio > c.maxRatio {
						t.Errorf("%.3f of the two-pass form's instructions, over the %.2f ceiling: %s", ratio, c.maxRatio, c.what)
					}
					return
				}
				if c.maxCPURatio > 0 {
					if bTotal <= 0 {
						t.Fatalf("the base form reported no CPU time")
					}
					// a busy host inflates system time, and the two forms ran
					// one after the other: over the ceiling, more rounds of
					// both, each form keeping its least (ctier dc5b2e99d5
					// failed on a loaded host 4 and passed alone 3 of 3). A
					// real regression's least stays over it.
					for range 7 {
						if float64(total) <= c.maxCPURatio*float64(bTotal) {
							break
						}
						_, _, tot := run(c.prog, 1)
						_, _, bTot := run(c.baseProg, 1)
						total, bTotal = min(total, tot), min(bTotal, bTot)
						runs++
					}
					ratio := float64(total) / float64(bTotal)
					t.Logf("%v of user plus system CPU time (base %v, ratio %.3f, ceiling %.2f; least of %d runs)", total, bTotal, ratio, c.maxCPURatio, runs)
					if ratio > c.maxCPURatio {
						t.Errorf("%.3f of the base form's user plus system CPU time, over the %.2f ceiling: %s", ratio, c.maxCPURatio, c.what)
					}
					return
				}
				if bUser <= 0 {
					t.Fatalf("two-pass form reported no user CPU time")
				}
				// On a shared CI runner (e.g. GitHub Actions arm64-1, #2614), a
				// single run can suffer transient CPU jitter (0.963 vs 0.96
				// ceiling while the instruction ratio is 0.910). Retry both
				// forms keeping each form's least user CPU time, matching the
				// maxCPURatio retry loop above.
				for range 5 {
					if float64(user) <= c.maxRatio*float64(bUser) {
						break
					}
					_, u, _ := run(c.prog, 1)
					_, bu, _ := run(c.baseProg, 1)
					user, bUser = min(user, u), min(bUser, bu)
					runs++
				}
				ratio := float64(user) / float64(bUser)
				t.Logf("%v of user CPU time (two-pass %v, ratio %.3f, ceiling %.2f; least of %d runs)", user, bUser, ratio, c.maxRatio, runs)
				if ratio > c.maxRatio {
					t.Errorf("%.3f of the two-pass form's user CPU time, over the %.2f ceiling: %s", ratio, c.maxRatio, c.what)
				}
				return
			}
			if runtime.GOOS == "darwin" {
				return
			}
			if user > c.maxUser {
				t.Errorf("%v of user CPU time, over %v: %s", user, c.maxUser, c.what)
			}
		})
	}
}

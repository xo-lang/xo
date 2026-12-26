# std/testing changes

## 2026-12-26: fix: false data race reports for what a test's tasks share

- Kind: fix
- Commit: this commit
- Found by: every std test module and test golden run under `xo test --race`
- Go reference: none
- Change: tasks of one test that share its files, file locks, fake HTTP handlers or recorded requests are no longer reported as a data race inside `std/testing` or `std/http`; no change without `--race`
- Test: goldens test_world_race and test_fs_files in TestGoldenRace
- Shipped in: not yet released

## 2026-12-17: feature: FakeNet.dial_opts and FakeNet.listen_opts (task #2348, decision #945)

- Kind: feature
- Commit: this commit
- Found by: Net.dial_opts and Net.listen_opts (decision #945, task #2348)
- Go reference: none
- Change: FakeNet implements Net's new methods: `dial_opts` validates a bad local_addr as InvalidAddr and dials the fake listener as `dial` does; `listen_opts` creates a fake listener, ignoring keep-alive options as a fake has no sockets
- Test: std/testing_test.xo "go net: FakeNet answers dial_opts and listen_opts"
- Shipped in: not yet released

## 2026-12-16: feature: FakeProc.detach (task #2340, decision 0829)

- Kind: feature
- Commit: this commit
- Found by: Proc.detach (decision 0829, task #2340)
- Go reference: none
- Change: `FakeProc.detach()` implements Proc's new detach: it records the call no error, as a fake process is already in its own session
- Test: std/proctree_test.xo "detach on a FakeProc is a no-op"
- Shipped in: not yet released

## 2026-12-14: feature: FakeStdio.mouse_mode and pause_modes (task #2232)

- Kind: feature
- Commit: this commit
- Found by: Stdio.mouse_mode and Stdio.pause_modes (decision 0822 stage 3)
- Go reference: none
- Change: FakeStdio implements Stdio's new methods: `mouse_mode` writes the mouse and focus sequences while the streams are terminals (set_tty or set_size), as `screen_mode` does; `pause_modes` returns false, since a test's fake terminals are never paused
- Measured: no speed claim
- Test: none drives FakeStdio.mouse_mode yet (std/term_test.xo's mouse and suspend tests use their own Stdio); cmd/xo/testdata/term_testworld builds FakeStdio with both methods
- Shipped in: not yet released

## 2026-12-14: feature: FakeStdio.screen_mode writes its sequences while the streams are terminals (task #2231)

- Kind: feature
- Commit: this commit
- Found by: Stdio.screen_mode (decision 0822 stage 2)
- Go reference: none
- Measured: no speed claim
- Test: cmd/xo/testdata/term_testworld's screen_mode case

## 2026-12-14: feature: a test's MemFs takes write_ranges, start_write_ranges and clone_file (task #2225)

- Kind: feature
- Commit: this commit
- Found by: task #2225 (the prelude's new disk writes and clones reach a test's MemFs, never the real file system)
- Go reference: none
- Change: in a test, `write_ranges` writes each window into the MemFs file at its offset, `start_write_ranges` is done at once with any error at its join, and `clone_file` copies the MemFs file (an existing destination is `Exists`)
- Test: cmd/xo TestWriteRangesTestWorld (testdata/write_ranges_testworld, 3 tests)
- Shipped in: not yet released

## 2026-12-14: feature: FakeStdio.set_size, hold_input, size and set_read_deadline (task #2226)

- Kind: feature
- Commit: this commit
- Found by: task #2226 (terminal batch 1: each new Stdio form has a fake, so tests need no terminal)
- Go reference: none
- Change: `set_size(rows, cols)` makes the fake streams terminals of that size, and a change of size while they are sends `Signal.WindowChange` to the channels `Proc.notify` gave; `set_tty(width)` gives 24 rows; `hold_input()` keeps standard input open after its text, so a read with none left is `IoErr.Timeout` while a read deadline is set (at once: the virtual clock does not move) and the end of input otherwise
- Test: cmd/xo TestStdioTermTestWorld (testdata/term_testworld, 4 tests)
- Shipped in: not yet released

## 2026-12-13: behavior: peer_listen's backoff and its helpers are removed (task #2151)

- Kind: behavior
- Commit: this push
- Found by: lead review, 2026-12-13 (task #2151)
- Go reference: none (Go's testing has no peer helpers)
- Change: peer_retryable, peer_backoff and peer_out_of_ports, and peer_listen's backoff and retry while the host was out of ports (task #2140: 3bcd4bf670, 0f18bf6196, 1c18ef527f, 1dcf00d0aa), are removed: they landed without the lead's approval and could not help, since the ports ran out because each fuzz case restarted its test binary and lost peer_listen's port, fixed at the cause (task #2144, 047ae1de41). peer_listen falls back to 127.0.0.1:0 once, as before
- Test: none new (the removed helpers' tests go with them; std/http's hostile server row keeps one port, task #2144)
- Shipped in: not yet released (the helpers never shipped)

## 2026-12-12: feature: XO_TEST_GUARDS=off turns scaling guards' timing off (task #2078)

- Kind: feature
- Commit: this push
- Found by: task #2078 (internal/arm64 TestFrontCacheAcrossPrograms failed on std/base32's guard, growth 77.3 against 24, under its first pass's 8 module test runs: ctier ce92bc0bf0 on host 4)
- Go reference: none (Go's testing has no scaling guard)
- Change: with XO_TEST_GUARDS=off in the process's environment, testing.growth runs f(n) once and answers 0.0, which every guard passes; the front cache test's std pass sets it
- Test: cmd/xo TestScalingGuardsOff (a guard forced over its limit fails without the variable and passes with it; fails at the base)
- Shipped in: not yet released

## 2026-12-12: fix: growth runs up to 8 rounds on a loaded host (task #2050)

- Kind: fix
- Commit: this commit
- Found by: the lead's continuous tier at ce92bc0bf0 on host 4 (TestFrontCacheAcrossPrograms's std pass: std/base32's scaling guard measured 77.27 while a gate's 3 jobs and other leases shared the host)
- Go reference: none (std/testing's own scaling guard measure)
- Fixed: testing.growth ran at most 3 rounds of each size, so a host slowed through all 3 failed a linear scaling guard; it now runs up to 8 while a round is over the limit, keeping the fastest time of each size. A linear guard on a quiet host still ends after its first round.
- Test: std/native/testing_test.xo "growth keeps a quiet round of a host loaded in bursts (task #2050)", over scripted times (before, with 3 rounds: 32.0 over the limit of 24)
- Timing: none
- Shipped in: not yet released

## 2026-12-11: fix: peer_listen listens on one port for a whole property row (task #2034)

- Kind: fix
- Commit: this commit
- Found by: ds-3's std/tls and std/websocket fuzz rows (task #2003): "bind: address already in use" from peer_listen after about 730,000 cases; std/http's row hung 62 min
- Go reference: none (std's peer helpers, decision 0764 item 9)
- Test: 5000 peer listeners, each served one connection and closed, listen on one port (4999 of 5000 took another port before; --real on the Mac)
- Shipped in: not yet released

Each case of a network property listened on 127.0.0.1:0 and closed, so a
5000-case row took 5000 ports while each case's closed connection waited
in TIME_WAIT (30 s on the Mac, whose ephemeral range is 16,384 ports).
`peer_listen` now listens on the port the case before it used (a process
wide word, std/native/llrt/peerport.xo), which SO_REUSEADDR lets it bind
again; a port taken since falls back to a new one. The API and its
callers are unchanged.

## 2026-12-11: feature: testing.growth, a scaling guard's measure that holds under --race and --check (task #1976)

- Kind: feature
- Commit: this commit
- Found by: task #1976 (racelong rotation: the archive, asn1 and amqptest scaling guards failed their 2 s and 100 ms budgets under --race; tasks #1910, #1928, #1929; ds-3's #1971 the same under --check)
- Go reference: none (Go's own scaling tests are benchmarks; this is std's guard of decision 0769)
- Test: a planted quadratic workload measured 61.7 (8x n), a linear one under 24; every converted guard passes with --real and under --race on the Mac; cmd/xo TestWallBudgetLines
- Shipped in: not yet released

`testing.growth(n, f)` times `f(n)` against `f(n / 8)`, the fastest of up
to 3 rounds each, on the monotonic clock. 119 std scaling guards (103 test
files) move from a fixed `task.budget(cpu: 2s)` and a 2 s wall check, and
from the `XO_RACE` 30 s escape (task #1585), to `growth < 24`. While
the runs of `f(n / 8)` take under 5 ms in all, each size runs twice as
many times, up to 64, at the same sizes: one small run of a few hundred
microseconds timed mostly noise (base64's guard measured 32.9 on a busy
arm64 host, and 0.0, too short to tell, on the Mac). Growing `n` instead
broke guards sized near an input limit (url's query parameters).
TestStdChecks refuses a new fixed budget in a std test unless it carries
`// wall budget: REASON`; 17 budgets that are their test's point carry
one (a blocked call ends promptly, a speed guard at one size).

## 2026-12-08: test: Go's testing, httptest, fstest, quick and synctest tests are parity rows (task #1744)

- Kind: test
- Commit: this commit
- Found by: task #1744 (gotestparity -module testing: 9 of 81 named before)
- Go reference: go1.26.11 testing, net/http/httptest, testing/fstest, testing/quick, testing/synctest
- Test: internal/stdtest/testdata/corpus/testinggotests (1 case; llvm, arm64), generated by scripts/testinggotests, the answer through internal/goref/testing: TestMapFSFileInfoName (a MapFS entry's FileInfo.Name is the base name, against MemFs)
- Shipped in: not yet released

The rest are Go's testing.T/B framework (Cleanup, Setenv, Chdir, TempDir,
Run and Parallel, benchmarks, output capture, Attr, ArtifactDir,
TestMain), the race detector, quick.Check, or synctest.Wait; each is
cited in the generated header with its std equivalent (defer, FakeEnv,
MemFs, a scope, FakeStdio, testing.Gen, FakeClock). gotestparity -module
testing: 83 of 83 named, 0 missing.

## 2026-12-05: feature: FakeProc has ignore, ignored and reset (task #1554)

- Kind: feature
- Commit: this push
- Found by: task #1554 (Proc gains Go's signal.Ignore, Ignored and Reset; FakeProc implements Proc)
- Go reference: os/signal Ignore, Ignored, Reset
- Test: internal/llvm/testdata/golden/signal_ignore (llvm and arm64)
- Shipped in: not yet released

FakeProc declares `ignore`, `ignored` and `reset` as Proc does; they act on
the test process's own signals, as `notify` does.

## 2026-12-05: fix: MemFs keeps a backslash in a name off Windows (task #1555)

- Kind: fix
- Commit: this push
- Found by: task #1554's check_fs probe of MemFs against the real Fs (xo-lang-2)
- Go reference: path/filepath Glob on unix (\ escapes), os on unix (\ is a name character)
- Test: std/testing_test.xo "MemFs and glob keep a backslash in a name off Windows" fails at the base (52 of 53) and passes
- Shipped in: not yet released

A test's MemFs read every `\` in a path as `/` on every OS, so
`read("a\b/c.txt")` opened `a/b/c.txt` where the real Fs answers
NotFound; off Windows it is now a name character, as spec 3.1 says.

## 2026-12-05: feature: check_fs, Go's fstest.TestFS (task #1554)

- Kind: feature
- Commit: this push
- Found by: task #1554 (stdaudit gap fstest.TestFS)
- Go reference: go1.26 testing/fstest TestFS (testfs.go) and testfs_test.go
- Test: std/testing_test.xo, four check_fs tests (TestDash and TestShuffledFS's layouts, TestSymlink, missing and empty, TestTestFSWrappedErrors through MemFs.fail_next); 56 module tests pass
- Shipped in: not yet released

`testing.check_fs(fs, expected)` walks an Fs and checks that read_dir,
read_dir_entries, stat, glob, read and a handle's reads agree, and that the
expected paths are there; it returns every error found. Go's bad-path
checks are left out, since Xo's Fs cleans a path as the OS does.

## 2026-12-05: FakeNet routing in a Go reference property (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the fakenet corpus fuzz retired)
- Go reference: net/http's ServeMux (internal/goref/fakenet, new)
- Test: std/testing_test.xo "FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539)": 3000 cases on each of seeds 1 to 4 pass; a {rest...} value with its slashes dropped fails on seed 1
- Timing: none
- Shipped in: not yet released

The property ports the corpus generator: random Go 1.22 pattern sets on a
host of their own and GET requests from the patterns' pieces. A set
ServeMux refuses (Go's conflict rule from net/http/pattern.go, ported in
the test) is answered "refused", and a request ServeMux redirects to its
trailing-slash path is "none", as the corpus left both out.
TestFakenetFuzz and its stdproven line are removed.

## 2026-12-05: feature: peer_listen and peer_serve, a loopback server for peer-reference properties

- Kind: feature (decision 0764 item 9, task #1519)
- Commit: this push
- Found by: the ported harness work (decision 0764): a property that
  compares a module's client with Go's needs the same server both connect
  to, and nothing in std offered one
- Go reference: none (the reference client is each module's goref, decided
  by the lead 2026-12-05)
- Test: std/testing_test.xo "the peer helpers answer each connection and
  the script keeps what it sent"; the first user is std/websocket's
  "std/websocket's client reads the message gorilla's does from one
  hostile server"
- Timing: none
- Shipped in: not yet released

`peer_listen(net)` listens on a loopback port and `peer_serve(n, l,
script)` answers each of n connections in turn through the script, which
reads the client's request, writes the answer and returns what the test
keeps (the property closes over its own Mutex). The property runs its
client against it, then hands the served bytes to `g.expect`: xo serves
the reference only after the test process exits, so the reference's KIND
`client` replays those bytes on a listener of its own (decision 0764's
addendum) and both clients' results are compared. The script shape lets
a server-first protocol and one whose client speaks first share the
helper.

## 2026-11-26: fix: read_ranges, start_ranges and open_direct read a test's MemFs

- Kind: fix (decision 0771 "Test worlds", task #980)
- Commit: this push
- Found by: cmd/xo TestReadRangesTestWorld, written for task #977: under `xo test` read_ranges answered "bad file descriptor" and open_direct opened the path on the real file system, then both an error naming the limit
- Go reference: none
- Test: cmd/xo TestReadRangesTestWorld (testdata/read_ranges_testworld)

Under `xo test` a program's `fs` is a `MemFs`, which `Fs` and `File` methods reach; the prelude functions `read_ranges`,
`start_ranges` and `open_direct` now reach it too. A range of a `MemFs` file is read into its window, a started
read is done at once and its error comes at `join`, and `open_direct` opens the `MemFs` file (there is no cache to
bypass; the real file system is not reached). With `xo test --real` they are the real ones.

## 2026-11-23: feature: testing.Gen and the hostile value lists

- Kind: feature
- Commit: this push
- Found by: decision 0764 stage A (task #816)
- Go reference: none (internal/hostile's lists, ported)
- Test: cmd/xo TestPropertyGen (Go, arm64, LLVM: shrinks a hand built input to the shortlex smallest, reports an expect failure and a fault with the choices drawn); std/testing_test.xo "the hostile lists hold internal/hostile's values" and "Gen draws a hand built input in its ranges"
- Timing: none
- Shipped in: not yet released

A property test parameter of type `testing.Gen` is the case's generator: the body draws with `int`, `int_in`, `bool`, `chance`, `bytes`, `str`, `pick` and `value[T]`, and the draws replay and shrink with the case. `hostile_ints`, `hostile_uints`, `hostile_lengths`, `hostile_digits`, `hostile_hex`, `hostile_utf8`, `hostile_cut_utf8`, `hostile_depths` and `hostile_nest` return the values that break parsers and arithmetic.

## 2026-11-19: fix: MemFs keeps nothing of a closed file natively

- Kind: fix (memory)
- Commit: this push
- Found by: std/evidence/testing/stress (task #389, Proven evidence): the resident set grew about 190 bytes per append
- Go reference: none (the Go backend's handle is collected with the File)
- Test: std/testing_test.xo "MemFs keeps nothing of a closed file" on arm64 and LLVM (fails before: 203 MB for 200 files of 1 MB); the stress program's "MemFs and FakeEnv hold their memory" (35 MB to 50 MB in a minute before, level after)
- Timing: none
- Shipped in: not yet released

On the native backends a closed MemFs file's record stayed in the test's file table, so every `open`, `create`, `append` and `write` through a File kept some memory for the rest of the test, and a file opened for reading kept its bytes alive after it was removed. Closing a file now drops its record; a closed file still answers "file already closed".

## 2026-11-18: fix: FakeEnv.hostname and FakeProc.pid and ppid answer the fake's values natively

- Kind: fix (behavior change)
- Commit: this push
- Found by: std/testing's module tests (task #389, Proven evidence)
- Go reference: none (std/testing.xo: "test" or HOSTNAME, pid 1, ppid 0; the Go backend already did)
- Test: std/testing_test.xo "FakeEnv answers what was set and nothing else", "FakeProc runs only what on_run answers, and records runs and kills" on arm64 and LLVM (fail before)
- Timing: none
- Shipped in: not yet released

On the native backends a test's `os.env.hostname()` gave the machine's host name and `os.proc.pid()` and `ppid()` the test process's, so a test that printed them passed on one machine only. They now answer as std/testing.xo says: "test", or the FakeEnv's HOSTNAME; 1; 0.

## 2026-11-17: fix: of the FakeNet patterns a request matches, ServeMux's most specific wins

- Kind: fix (behavior change)
- Commit: this push
- Found by: the new FakeNet fuzz harness (fakenetfuzz, task #233), against net/http's ServeMux
- Go reference: net/http ServeMux (Go 1.22): the most specific of the patterns that match
- Test: cmd/xo TestFakeNetRestRoot "of the fake patterns a request matches, ServeMux's most specific wins" on Go, arm64 and LLVM (fails before); corpus fakenetfuzz; TestFakenetFuzz (XO_FAKENETFUZZ_SEED) for fresh seeds
- Timing: none
- Shipped in: not yet released

FakeNet picked the matching pattern with the most literal segments and, on a tie, the first registered. It now ranks as ServeMux: more literal segments, then more segments before a rest (`/{a}/` over `/{rest...}`), then an exact path over a subtree (`/{$}` over `/`), then a method over none (`GET /` over `/{rest...}`). Natively and on the Go backend.

## 2026-11-15: behavior: FakeNet handlers may use shared state

- Kind: behavior
- Commit: this push
- Found by: decision 0662 (a closure that captures shared state performs `sync`)
- Go reference: none
- Test: test/errorcheck/effect_sync_capture; the module's own tests check clean
- Shipped in: not yet released

`FakeNet.handle` and `handle_tls` take `fn(http.Request) -> http.Response uses sync`: a test handler that counts requests in an Atomic, or records them behind a Mutex, captures shared state, which a pure function type now refuses (decision 0662). Callers change nothing.

## 2026-11-11: fix: the test world in a WASI test module (os.env, the virtual clock, sleeps)

- Kind: fix
- Commit: this push
- Found by: decision 0610's first wasm run of std's tests (look_path's FakeEnv test, native/time's tickers, uuid's v7 order)
- Go reference: none (Go's tests do not run as wasip1 modules under a test world)
- Test: internal/selfhost TestWasmStdTests; all 65 std test modules under `xo test --backend=wasm` (594 pass, 0 fail, 109 listed skips)
- Timing: none (test-only paths)
- Shipped in: not yet released

Under `xo test --backend=wasm`, `os.env` read the runner's environment and `set` did not stick, and `os.clock.now()` did not move with `advance`, `sleep` or a ticker's `wait`: the wasm backend lowered those calls to its own runtime, around the test world. A wasm test build now goes through the test world as the native backends do (decision 0610).

## 2026-11-11: fix: FakeNet patterns match natively as on the Go backend (a trailing slash, `{$}`, `{rest...}` on `/`)

- Kind: fix
- Commit: this commit
- Found by: data/aztables' tracing test (Xo Azure) failed natively since v0.46.0: `os.net.handle("GET https://acct.table.example.test/{rest...}", ...)` answered the service's `GET /?restype=service&comp=properties` with "no fake handler", where the Go backend matched it (aws-43, 2026-11-11)
- Go reference: net/http ServeMux's patterns (Go 1.22), less its redirects: a fake answers or fails, it never redirects
- Test: cmd/xo TestFakeNetRestRoot on Go, arm64 and LLVM; natively before this change `https://rest.example.test/` gets "no fake handler"
- Timing: none (test only)
- Shipped in: not yet released

Since aaef8a248 (v0.46.0) the native FakeNet split a request's path with
the slashes at both ends dropped and turned a pattern's trailing slash
into an exact path, where the Router and the Go backend's FakeNet keep
the empty last piece of a trailing slash. Natively a `{rest...}` pattern
did not match `/` or a path ending in a slash before it, a pattern ending
in `/` (`POST https://sts.test/`) answered only that path, `{$}` was
dropped, and `/users/{id}` also answered `/users/7/`. A FakeNet pattern
now matches on every backend as the Router's does: a trailing slash is a
subtree, `{$}` the exact path with a trailing slash, a rest takes the
empty piece after a trailing slash (`""` on `/`), and a pattern without
a trailing slash is an exact path. A test that registered `https://h/`
for one call now answers every path on `h` there, as it already did on
the Go backend.

## 2026-11-11: docs: the header says what the module is for

- Kind: docs
- Commit: this commit
- Found by: pkg.xolang.org and xolang.dev showed `xo doc std`'s summary of std/testing as a spec reference or a note about the file (the Xo Lead, 2026-11-11)
- Go reference: none
- Test: cmd/xo TestDocStdSummaries
- Shipped in: not yet released

The header comment of std/testing.xo opens with a sentence that says what the module is for, which `xo doc std` lists as its summary. No declaration changed.

## 2026-11-10: feature: TestOs.secrets, a test keyring

- Kind: feature
- Commit: this push
- Found by: decision 0584 stage C (Azure 1's token cache needs tests that do not touch the user's keyring)
- Go reference: none
- Test: cmd/xo TestFakeSecrets (testdata/secrets) on Go, arm64 and LLVM
- Timing: none (test only)
- Shipped in: not yet released

`os.secrets.keyring()` in a test is an in-memory keyring on every OS,
empty when each test starts, shared with `testing.run_main`'s Os.

## 2026-11-09: feature: FakeProc.runs() lists the commands the code asked to run

- Kind: feature
- Commit: this commit
- Found by: Xo Azure 1 (azidentity's developer-tool credentials need to see what a program would have run, with its arguments)
- Go reference: none (a test double's recorder; the quoting is strconv.Quote)
- Test: golden test_proc_cmd, "runs lists every command asked to run" (go and native `xo test`)
- Shipped in: not yet released

`os.proc.runs()` returns one entry per command asked to run (`Proc.run`, `Cmd.output`, `Cmd.run`, `Cmd.spawn`, each command of a
pipeline), in order, found by `on_run` or not (an unanswered one is listed and fails with NotFound). An entry is the program and
each argument after a space; an empty program or argument, one with a space, or one `strconv.Quote` writes differently, is written
with `strconv.Quote` (`az account show --name "my sub"`). Real processes (`--real`) record nothing. Both backends: std/rt's
fakeProc and the native test world (std/native/llrt/testworld.xo, `proc_note`).

## 2026-11-07: feature: FakeNet.handle_tls runs the client's TLS checks, and a FakeNet handler's host() is the URL's authority

- Kind: feature
- Commit: this commit
- Found by: Xo Azure 1 (azidentity's Service Fabric wrong-pin case needs the client's pin to run against a FakeNet server), decision 0544
- Go reference: httptest.NewTLSServer with tls.Config.ServerName, VerifyConnection, InsecureSkipVerify; http.Request.Host
- Test: golden test_fakenet_tls (go and native `xo test`)
- Shipped in: not yet released

`os.net.handle_tls(pattern, cert, h)` registers an https handler with the certificate its server presents. A request first
runs the client's roots, server name, `with_verify` and `with_verify_conn` checks against `cert` with the handshake's error
texts and fails before the handler when one refuses; the handler's `tls_state()` shows the server name sent. A FakeNet
handler's `host()` was "" unless the client called `with_host`; it is now the URL's host and port as written.

## 2026-10-26: fix: timers due at the same instant fire in scheduled order on the Go backend (FakeClock.advance, FakeClock.sleep)

- Kind: fix
- Commit: this commit
- Found by: three tasks sleeping 20s, 10s and 10s then `advance(10s)` woke the two 10s tasks in the reverse of the order they called `sleep` on the Go backend, where arm64 and LLVM woke them in the scheduled order std.md 8.2 names (reported by DS-2, 2026-10-26)
- Go reference: n/a (FakeClock is Xo's; the Go world's timers only)
- Test: the third test of the fakeclock corpus (internal/stdtest/testdata/corpus/fakeclock, generated by scripts/stdcorpus), which now checks the order, on the Go, arm64 and LLVM backends; it fails on the Go backend before this change with `left: "c,b"`

`std/rt/world.go`'s `fireNextLocked` fired every timer of the earliest
instant in one call, so both woken threads were ready together and the
deterministic scheduler's seeded pick could run the later timer's task
first. It fires one timer per call now: the callers loop, so the woken
task runs and blocks again before the next same-instant timer fires.

## 2026-10-20: feature: FakeNet raw connections

- Kind: feature
- Commit: 5a6d15fa
- Found by: survey (raw protocol drivers could not be unit tested: std/sql's Postgres driver, std/smtp)
- Go reference: net.Pipe and net/http/httptest's in process listeners (the idea; the buffering is Xo's)
- Test: internal/gen/testdata/golden/test_fakenet_raw (Go, arm64, LLVM; cmd/xo TestNoGCTests), std/rt TestMemConn

Decision 0292: a test's `os.net.dial(addr)` reaches the in memory
listener at `addr` (Refused without one) and `accept()` returns the other
end; `listen` takes host names and refuses a busy address; 64 KiB per
direction with task waits; close ends the peer's stream and fails its
writes; closing the listener resets its backlog; `tls.client` passes the
bytes through. Before, a dial in a test always failed with Refused.

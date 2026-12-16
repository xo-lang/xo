# 0350: Deterministic runs in the native runtime

Status: Accepted (owner, 2026-10-22). Stages 1 and 2 follow the release;
stage 3 (det by default for native `xo test`) returns to the owner with
`xo bench --ab` numbers.

## Context

Core 7.4 promises a deterministic scheduler: one task runs at a time and
a seeded generator picks the next at every scheduling point, so a seed
reproduces an interleaving. `xo test --explore=N` reruns a passing
concurrent test under N more seeds, `xo run --seed=N` (and `XO_SEED`)
runs a program on that scheduler with the real clock, and `xo run
--record` (toolchain 11.3) logs every pick and effect result for `xo replay`.

All three exist only on the Go backend (std/rt sched.go, replay.go,
gosched.go: about 2,800 lines). Since decisions 0248 and 0270 native is
the default, so these flags silently pick `--backend=go`, and core 7.4
says a native program "may print differently from run to run". This is
the audit's item 5 of what still needs the Go backend. It matters more
than its size suggests:

- `xo test` natively runs on the real scheduler on a pool of threads, so
  a racy test passes or fails by luck, and the seed printed for a failure
  means nothing natively.
- The Go backend lags native on the workloads that need concurrency
  testing most (bench/results/go-backend-gap-2026-10-22.md: median 2x,
  up to 24x before that day's fixes), and its runtime is a different
  implementation: a Go-backend `--explore` tests std/rt's channels and
  Mutex, not std/native's.
- Contract fuzzing and `xo dump` are the other Go-only pieces; this
  decision covers only the scheduler and recording.

The native runtime already has most of the parts:

- the test world (decision 0083; std/native/llrt testworld.xo, twrun.xo)
  with a virtual clock that moves when every context waits (twrun.xo
  kick), a seeded PCG (testworld.xo W_TWRNG), and FakeNet's in-memory
  listeners;
- fibers with park and wake as the only ways a task stops and resumes
  (sched.xo fiber_park, fiber_wake; pool.xo push, find_work);
- `XO_THREADS=1` (poolsetup.xo) and `--no-preempt` (decision 0286 step 3);
- the deadlock check (pool.xo dl_check) and its XO-F001 report.

What is missing is a picker: today the next fiber is whatever the
worker's ring, the inject queue, a steal, or the poller yields, and a
fiber keeps running until it parks.

## Decision

### 1. A det build flavor, not a runtime switch

Deterministic runs are a build flavor, like `--race`:

- `xo test` (stage 3), `xo test --explore`, `xo test --seed`, `xo run
  --seed` and `xo run --record` build the program with det on;
- every other build is unchanged and pays nothing: no flag test, no hook
  call, no extra code;
- the flavor is part of the build and cache keys, so a det build and a
  normal build of one program are separate entries.

With det on, the compiler (compiler/ssa) emits a call of
`rt.det_point(kind)` at each scheduling point core 7.4 lists that has an
inline fast path:
- uncontended `Mutex.with` and `with_read`;
- `Atomic` operations;
- channel operations that do not block;
- `task.is_canceled()` and `task.stop_requested()`;
- effect calls (before the call).

The points that already go through the runtime's slow path (a park,
`spawn`, `await`, `sleep`, `Once.get`, a blocking channel operation) call
the picker from the runtime itself. A det build also turns off the
preemption loop polls and asynchronous preemption, as `--no-preempt`
does: under core 7.4 a CPU-bound loop keeps the turn, as on the Go
backend.

`XO_SEED=N` on a binary built without det has no effect natively, as
today; core 7.4 says so. Section "Alternatives" covers the runtime switch.

### 2. The picker: one worker, a ready set, the seeded generator

A det program runs on one worker thread with the main fiber (the pool
starts no other workers; roots other than main are refused, see 5):

- **ready set.** pool.xo `push` (every wake: channel, Mutex grant, scope
  end, timer, poller) appends the fiber to a det ready list instead of
  the ring or the run-next slot. The list keeps arrival order, so the
  pick depends only on the seed and the program.
- **pick.** `det_point` puts the running fiber at the end of the ready
  list and draws `pcg % n` (the test world's PCG, seeded by `--seed`,
  default 1, as on the Go backend); if the draw is the running fiber, it
  returns at once with no switch. `find_work` in det mode is that draw:
  no steal, no inject queue (the poller's results go through `push`), no
  spinning.
- **nothing ready.** In a test world the virtual clock moves to the next
  timer (twrun.xo kick), and that timer's wakes enter the ready list in
  timer order. With the real clock (`xo run --seed`) the worker blocks in
  the poller until a timer, I/O or signal wakes a fiber. Those wakes enter
  the ready list in the poller's order. That order is reproducible only as
  far as the timing is, which is the Go backend's rule ("as long as timer
  and I/O timing does not decide them").
- **deadlock.** No ready fiber, no timer, and no I/O or signal wait means
  every task waits for good: dl_check's XO-F001 report, as today.

The Go backend picks among threads by `rng.Uint64() % n` over a list in
the same arrival order, so with the same generator a test that touches
only scheduling points sees the same sequence of choices on both
backends. Byte-equal schedules across backends are not promised: the
Go backend's points include Go callbacks (gosched.go), which native does
not have. The goal is the same guarantee, not the same trace.

### 3. Explore and seeds in `xo test`

`xo test --explore=N` reruns each concurrent test that passed (one that
spawned or awaited) under seeds 2 to N+1, in the test binary's own
process, resetting the test world between runs as `testing.run_main`
does. The first failing seed is printed with `test "x" seed S` for
pinning, as core 7.4 says. `--seed=S` and a pinned seed run that seed
only.

### 4. Recording and replay

`xo run --record=FILE` on a det build logs:
- each pick (by task id: ids are given in spawn order, and only the
  running task or an outside event spawns, so they match between runs);
- each outside event at the decision that admitted it (a timer firing, a
  socket ready, a signal);
- each effect call's operation, encoded arguments and encoded result,
  with its Xo location.

The effect boundary is the capability methods' native implementations
(std/native's os, fs, net, http, proc, time modules). The compiler
generates an encoder and a decoder for each effect result type, as derive
Json does, and the trace uses replay.go's format and version, so `xo
replay` reads either backend's trace for the same program. Replay
returns the recorded results without doing the I/O and delivers the
events at the same decisions. `use c` calls follow toolchain 11.3's rule
(boundary values replayed, a C handle reruns), which native has never
recorded (10.1).

### 5. What det mode refuses

- threads that C code starts and that call back into Xo (`use c`
  callbacks on foreign threads): det mode reports them as an
  unsupported fault naming the callback, since they cannot be admitted
  at a decision without Go's settle step (gosched.go has one for Go);
- `--race` together with det (ThreadSanitizer needs real threads;
  one-thread det has no data races to find);
- `--no-gc` keeps working (det changes scheduling, not memory).

## Stages

1. **Picker and `xo run --seed`.** The det flavor (build key, the
   flag), `det_point` emitted at the inline points, the ready list and
   draw in pool.xo, one worker, preemption off, the real clock path.
   Proof: a new golden whose output depends on the interleaving (two
   tasks appending to a shared list through a Mutex) prints the same
   bytes 20 times for one seed and differs between some two seeds; the
   existing goldens run under `--seed=1` and still match want.txt
   (output independent of interleaving must not change). core 7.4's
   native paragraph and 0248's flag list change.
2. **`xo test --seed` and `--explore` natively.** The test world's
   clock drives the picker; explore reruns in process. Proof:
   internal/gen's concurrent goldens (test_explore, test_deadlock,
   test_mutex_read, test_once, ...) and TestTestSeedReproduces run on
   the native backend: test_explore's planted race fails under some seed
   of `--explore`, the printed seed reproduces it, and a pinned good seed
   passes.
3. **Native `xo test` on the det scheduler by default**, as core 7.4
   says for every `xo test`, with `--real` (decision 0120) choosing the
   thread pool. Owner decision at that stage: it changes how native tests
   run (one thread) and may slow CPU-heavy tests; the stage measures the
   repository's test suites before and after with `xo bench --ab`.
4. **`--record` and `xo replay` natively.** The effect codecs, the
   trace writer and reader shared in format with replay.go, crash
   bundles' effect rings (`XO_RING`). Proof: every record/replay test of
   cmd/xo passes with the native backend, and a trace recorded natively
   replays to the same output.
5. **Remove the Go-backend selection** for `--explore`, `--seed` and
   `--record` (0248's list keeps `--hybrid` and `--holes`), with the
   spec and the website updated.

### Stage 1 as built (2026-10-23)

- The flavor: `xo run --seed=N` and `xo build --seed=N` set the checker's
  `det`, the SSA module's `det` (which implies `no_preempt`: no loop
  polls, no async preemption), and `det=` in the front end, fn and part
  cache keys. `native/llrt/det.built()` is folded by the SSA builder, as
  `tracerec.built()` is. A det binary reads its seed from `XO_SEED`
  (`xo run` sets it), 1 when unset or 0.
- std/native/llrt/det.xo: the ready list (arrival order, behind a lock
  for the poller and signal threads) and splitmix64 instead of PCG (one
  word of state, no multiply by a 128-bit constant); `pick` removes a
  uniformly drawn item and keeps the order of the rest.
- pool.xo: `push`, `rq_put`, `inject_add` and `pin_push` add to the ready
  list, `wakep` starts no worker, `find_work` polls and then picks, so
  the root runs every fiber on the main thread.
- Scheduling points (`pool.det_point`, a yield when the ready list is
  not empty): channel send, receive, try forms and close, `select`'s
  wait, Mutex lock and RwLock read lock, spawn, await,
  `task.is_canceled()`, and every Atomic operation (the SSA builder
  emits the call in a det build). Effect calls are not yet points (the
  Go backend's are); core 7.4 says so.
- Proof: TestRunSeedNative (six tasks through a Mutex, a Chan and an
  Atomic: one seed gives the same order three times, seeds 2 to 6 the
  same values in at least two orders), TestRunSeedNativeManyTasks (200
  ready tasks: the list grows), every internal/llvm golden built with
  `--seed=1` against its want.txt (306), no det symbol in a normal build
  (nm), and scripts/identity of normal builds against the parent (every
  4th golden and compiler/xo). The planned 20 runs and a golden became the
  cmd/xo test, since a golden's want.txt cannot hold one output per
  seed.

### Stage 4, part 1 as built (2026-11-22, task #725)

Opt in: `xo run --backend=native --record=FILE`; no backend given still
means the Go backend until every effect is recorded.

- std/native/llrt/fxtrace.xo: the trace's lines (header, effect, picks,
  end) in replay.go's layout and key order, and the reader. Unit tests
  check them against lines the Go backend wrote for the same run.
- std/native/llrt/fxrec.xo: the state (rt.static_word 111 to 115) and
  the two modes. Recording writes each effect to the file as it happens,
  so a killed run leaves a readable prefix; a replay keeps the trace's
  effects and answers each call in order, and a call that is not the
  next recorded one (operation or arguments) ends the process with
  status 3 and both calls. Both ends are hooked: os.proc.exit
  (process.xo) and main returning (entry.xo), through cabi.xo.
- The boundary is this section's: the native implementations in
  std/native/prelude.xo, each branch behind `fxrec.recording()` or
  `fxrec.replaying()`, which are false at compile time outside a det
  build. A wrapper written as a user capability (decision 0307) was
  tried first on paper and dropped: a Conn's and a Child's I/O never
  pass through the capability that made them.
- Differs from this section: the codecs are written by hand in
  fxrec.xo (j_ and r_ functions), not generated by the compiler; the
  results are a closed set. A file system error is recorded as the
  system's status and rebuilt by the prelude's fs_err in the replay; a
  Float as its 64 bits; bytes as base64.
- `xo run` passes XO_RECORD and XO_RECORD_BUILD (the header's "build":
  backend native, the program's directory); `xo replay` builds a native
  det program when the header says native. A native header has no
  source hashes yet, so a changed source is not reported.
- A native trace is its own: the operations are the native
  runtime's (home is env.get, shuffle is rand.int, a directory walk is
  fs.read_dir and fs.stat), so it does not replay on the Go backend, nor
  a Go trace natively. The header's build.backend says which.
- Measured on darwin/arm64 and linux/arm64: record then replay prints
  the same output with the same status; a file the program wrote is not
  written again; a changed trace and a trace cut short exit 3
  (cmd/xo TestRecordReplayNative).
- Part 2 (2026-11-22): open files (fs.open and ten file. operations;
  a replay opens the null device so the program holds a real handle
  that closes as one does, and every call on it is answered from the
  trace); the end line keeps the error main returned (compiler/ssa
  build.xo calls llrt_fx_main_error in a det build) and a replay says
  and checks it; every effect carries its place (compiler/ssa call.xo
  io_call calls llrt_fx_at with the position's constant before a
  capability call of a det build; fxrec.xo keeps the constant's bytes'
  address, no count taken). 41 operations.
- A replay runs on the recording's seed (2026-11-22, a fix of parts 1
  and 2: the header's seed was written and never read, so a program
  with tasks recorded under `--seed=N` replayed as seed 1, another
  interleaving, and still said "identical run"; fxrec.xo start_replay
  now reseeds det.xo from the header; cmd/xo
  TestRecordReplayNativeSeed). With the seed, a program whose tasks
  meet only through channels, mutexes and atomics replays its picks
  with nothing more logged, since det.pick draws from a ready list kept
  in arrival order. Outside events (a timer, a socket) still need the
  picks logged.
- Part 3a (2026-11-22): the picks. det.xo numbers each task as it
  first joins the ready list (a table from a task record's address to
  its number, kept only while a recording or a replay is on); pool.xo
  find_work hands each pick's number to fxrec.xo (through cabi.xo: the
  recorder imports the pool by way of stdio.xo), which writes runs of
  one task as replay.go's tokens and, in a replay, checks each pick
  against the recording's and that every recorded one was made. Each
  effect carries its task's number. Checked, not yet forced: a pick
  that depends on when the world outside answered (a timer, a socket)
  diverges instead of waiting for the recorded task.
- Part 3b (2026-11-22): the picks are forced. Checking was not
  enough, and neither was picking the recorded task: a replay answers
  effects at once, so a worker that the recording's sleeper interrupted
  is done before the sleeper's timer fires and never reaches a point
  where it would switch (8 of 8 replays of such a program ended two
  decisions short). A pick's line now says where it fell: its place
  among the effects, and for a pick that follows a yield at a
  scheduling point (pool.xo det_point marks it; a task that waited or
  ended has none) the points the task had passed since the last effect
  or pick. In a replay det_point yields exactly there and nowhere else,
  and find_work takes the recorded task from the ready list
  (det.pick_id), finding no work until it is there. One line a pick, no
  runs (the reader still takes replay.go's runs). A fiber with no task
  record is numbered by its own address.
- Part 4 (2026-11-22): the network. It needed no compiler change: the
  native network is Xo (std/native/llrt netconn.xo), so listen,
  listener_accept, dial_timeout, conn_read and conn_write are wrappers
  there over their old bodies; a failure's status and message are read
  from the context, where fail and ok put them, and a read's bytes where
  they pass (read_list). A replay hands the program the test world's in
  memory listener and, for a connection, an in memory end with no peer
  (twrun.orphan), and answers every call before the stand-in is touched.
  What it took beyond that: a call that parked in the recording has its
  effect kept when it ENDS, but the scheduler switched away when it
  began, so a replayed call gives way (pool.yield_now through cabi.xo)
  while the trace's next effect is another task's or the recording made
  a pick first; the forced picks then say who runs. Such a call's "at" was the
  place of the last capability call made before it ended (fixed
  2026-11-23, below).
- Part 5a (2026-11-22): commands run to their end. They all pass one
  function of the native prelude (proc_exec: Cmd.output, Cmd.run, a
  pipeline; Proc.run has its own, proc_run, recorded as `proc.run`
  since task #759: left out, a replay ran its command again and
  diverged about once in 600 replays), so one hook records `proc.exec` with the
  runtime's whole answer (status, exit code, stdout, stderr, usage; each
  as base64, a command's output is any bytes) and a replay returns it
  and starts no process. The call parks, so its replay rests on part
  4's waiting.
- Part 5b (2026-11-22): a spawned Child. Each call on one returns the
  runtime's list of texts, so one helper in the prelude (child_fx)
  records and replays write, read, read_err, read_line and wait, with
  spawn, pid and kill_group beside it. A replay's Child is the handle
  proc.xo spawn makes for no command: a real handle, no process.
  close_stdin, kill and a read deadline are skipped in a replay.
- Parts 4c and 5c (2026-11-22): net.lookup_host (its addresses or its
  failure, set on the context through netconn.fx_put), a connection's
  addresses and close_write; a deadline is not armed in a replay. The
  process's pid, ppid, usage and children_usage, and Proc.kill, which a
  replay does not send.
- Part 3c (2026-11-22): file locks (whether the lock was got, or the
  failure; a replay's FileLock is fsops.no_lock and its unlock does
  nothing) and net.interfaces (each interface as a row of texts).
- Datagrams (2026-11-22): std/udp's four runtime calls (netconn.xo
  udp_open, udp_read, udp_write, udp_local_addr) are `udp.open`,
  `udp.read` (the datagram and its sender, or the failure), `udp.write`
  and `udp.addr`; a replay's handle is an in memory end with no peer
  (TestRecordReplayNativeUdp).
- The header's sources (2026-11-22): `xo run --record` hashes the
  program's `.xo` files and xo.mod (compiler/cli/core sources.xo) into
  the header's build information with an id, and `xo replay` hashes
  them again and names the changed, added and removed ones, as it did
  from the Go backend's embedded build information.
- Signals (2026-11-23): sigsub.xo deliver, in a recording, only notes
  the signal (fxrec.sig_note) and wakes the root (pool.det_kick, task
  #759's det_wake); the root hands it to the channels between two tasks
  (pool.xo find_work, sigsub.drain) and keeps the effect `proc.signal`
  [signal index, picks made so far]. A replay ignores its own signals
  and hands over the trace's at the same pick count; a replayed call
  whose next effect is a signal gives way first (fxrec.next)
  (TestRecordReplayNativeSignals, the signal_notify golden's program).
- Secrets (2026-11-23; owner decision 2026-11-22, xw #320: redact as
  the lines are written and again at the end, with a header flag).
  compiler/ssa call.xo calls the prelude's llrt_fx_secret at
  `Secret.new` of a Str or Bytes in a deterministic build;
  fxrec.secret keeps the value's JSON text and writes
  `{"secret":K,"src":"env:NAME","at":...}` when an earlier env.get
  gave it; put redacts every line written from then on; finish rewrites
  the file (every line redacted, the secrets' lines after the header,
  `"redacted":true`; with no Secret the header's member is overwritten
  in place, nothing is read back). start_replay puts the values back
  from the environment (XO_REPLAY_SECRET_K or the variable) or ends
  with status 3, in replay.go's words, and warns on a header that still
  says false. Gaps, stated in spec toolchain 11.3: a killed run (the lines
  written before the value became a Secret hold it, the env.get line
  always; TestRecordNativeKilledRunSecrets pins what is and is not
  there), and a value inside base64 (a read's or a command's bytes).
  The second is the Go backend's too wherever it writes bytes as
  base64: unverified, check before closing it.
- `use c` calls (2026-11-23; decision 0116's first step left):
  compiler/ssa json.xo c_call, in a deterministic build, wraps a call
  that crosses by value (c_by_value; no parameter a C handle) in
  c_call_fx: a hash of the name and the arguments threaded through
  values (fxrec.ffi_h_int, ffi_h_str: FNV-1a), then a replay takes the
  results from the effect `ffi.call` [name, hash] and does not call C,
  and a recording keeps them (integers and float bits as numbers, text
  and bytes as base64). A handle call runs again and is not written
  (replay.go writes a `go.call` line for those; not done here)
  (TestRecordReplayNativeUseC: every answer carries the recording's
  process id).
- The place of a call that waited (2026-11-23): fxrec.at kept one
  place for the program, so an effect written when a waiting call
  ended carried the place of another task's last call; the place is
  kept a task now (a table of two words a task number)
  (TestRecordNativeAtOfWaitingCall: an accept's effect said main.xo:13,
  the dial's line, before).
- std/http's server and the stop (2026-11-23), found by running the Go
  backend's replay programs (internal/gen/testdata/replay) through the
  native recorder: std/http does its socket I/O in llrt (hconn.xo,
  hclient.xo, tlsio.xo, tlssrv.xo), below the Conn calls the recorder
  hooks, so a recorded server's trace held listen and accept only and
  its replay crashed in hserve.hc_new (a stand-in connection with no
  poll descriptor). Now: hconn.xo recv_raw is `hc.read` (the bytes, the
  end, a failure, a passed deadline) and send_at and send_until are
  `hc.write`; conn_me serves a replay's stand-in as it serves a test
  world's in memory end; park_ready refuses in a recording (a parked
  connection has no task, and both runs must have the same tasks). The
  stop: stop.signal (SIGINT, SIGTERM from the poller) is noted and
  handed over between two tasks as `proc.signal` 7, as Proc.notify's
  signals; Proc.request_stop acts at once (stop.signal_now)
  (TestRecordReplayNativeServerStop: a server through two requests and
  SIGTERM, replayed with no listener, 40 of 40).
- std/http's client, plain HTTP/1.1 (2026-11-23), at the byte level
  like the server and not as replay.go's one `http.send` an exchange:
  the client has a pool and tasks of its own (HTTP/2's reader, idle
  pings), and a replay has to run the same client with the same tasks.
  hclient.xo fill is `hc.fill`, recv_at `hc.recv`, read_direct
  `hc.direct`, send `hc.send`, and a pooled connection's liveness peek
  `hc.idle`. A replay's record holds a poll descriptor on a socket of
  its own connected to nothing (netconn.fx_stand_in_pd), so the client's
  waits, kicks and closes work untouched
  (TestRecordReplayNativeHttpClient: three exchanges, one kept
  connection, a refused dial; the server is closed before the replay).
- TLS and HTTP/2 in std/http (2026-11-23). The plaintext already
  passed the hooks above the TLS layer; a replay ran a real handshake
  on its stand-in and failed. Client: hclient.xo start keeps the
  handshake's outcome as `hc.tls` (status, kind, message, version, the
  protocol ALPN chose, the failure's verify flag, code, hint and host)
  and a replay holds no session (C_TLS 0). Server: cabi_tls.xo
  srvtls_h2 keeps `hc.accept_tls` (whether it ended well, whether ALPN
  chose HTTP/2, the cipher's refusal). HTTP/2: the client needed
  nothing more (its reader runs on fill's bytes); the server's
  hconn.h2_read is `hc.h2read` (with "nothing there now") and
  H2Conn.wait `hc.h2wait`. Not recorded on purpose: tlsneg.Negotiated
  (it holds the exporter secret), so tls_state is empty in a replay
  (TestRecordReplayNativeHttpsClient with an untrusted server,
  TestRecordReplayNativeH2Client, TestRecordReplayNativeTlsServer over
  HTTP/1.1 and HTTP/2; 20 of 20 each).
- The goldens as the coverage test (2026-11-23): a sample of 136 of
  internal/llvm's goldens recorded and replayed natively
  (notes: p725/sweep1.sh) found 34 that did not come back identical;
  17 after these three fixes. (1) A fault or a deadlock ended the
  process past the recorder: fault.xo and cabi.xo deadlock end the
  recording with status 70 (TestRecordReplayNativeFault). (2) A call
  still waiting when the recording ended has no effect; a replay's
  task reaching it waits too, on a socket of its own (fxrec.at_end,
  poll.wait_end), instead of "the trace has no more effects"
  (TestRecordReplayNativeCallWaitingAtEnd). (3) A bug of part 4:
  netconn.conn_read asked whether its read had written an effect by
  the program's effect count before and after, which other tasks
  change while the read waits, so a read that waited and then ended
  with the stream's end, a failure or a cancel wrote nothing; the count
  is the task's own now (fxrec.made, the tasks' table)
  (TestRecordReplayNativeReadEndsAfterWait: no conn.read effect
  before).
- More from the sweep (2026-11-23; a second sample of 138 goldens: 121
  identical, p725/sweepB-result.txt):
  - The recorder's own variables. A child that was an Xo program built
    to record opened the same XO_RECORD file and emptied it (two
    goldens: "not an Xo trace", a run of NUL bytes), and env.vars showed
    XO_RECORD in a recording and XO_REPLAY in its replay, so a command
    given the program's environment differed. fxrec hides XO_RECORD,
    XO_RECORD_BUILD and XO_REPLAY from the process's environment once
    it has read them (process.env_hide), and proc.xo start drops them
    from a child's (TestRecordNativeChildEnv).
  - The runtime's own entropy where a peer or the program sees it: a
    WebSocket's handshake key and masks, a multipart boundary, a SCRAM
    nonce draw through fxrec.rand_bytes (`rand.bytes`). A replayed
    WebSocket dial failed with "bad handshake": its new key did not
    match the recorded accept. A TLS handshake's draws are not recorded.
  - Fs: read_mapped (`fs.read_mapped`), hard_link (`fs.hard_link`),
    same_file (`fs.file_id`), create_temp_dir, write_atomic's sync
    (`fs.sync_path`); and the system's text of an Io failure goes with
    its effect (member "m": a replay showed "s.txt: " for "s.txt:
    invalid argument") (TestRecordReplayNativeFsMore, its directory
    removed before the replay).
  - A failed TLS verification's certificates are part of `hc.tls`.
- TLS by engine replay (2026-11-23; owner, xw decision #321),
  replacing the handshake outcomes of "TLS and HTTP/2 in std/http"
  above (`hc.tls`, `hc.accept_tls`, removed). Recording above the
  engines left a replay without a session: std/tls's own connections
  crashed in a replay (13 goldens), tls_state was empty, a verify hook
  was not called. Now the engines' raw socket I/O is recorded: tlsio.xo
  and tlssrv.xo fill is `tls.in` (the bytes, the end, or 100 plus the
  failure's status) and send_all `tls.out`; their entropy draws
  through fxrec.rand_bytes (tls13, tls12, tls13srv, tls12srv, tlssrv,
  nistec, mlkem, rsa, rsagen, and std/native tls.xo's ticket keys), so
  a replay's handshake and record layer run on the recording's input
  and derive the recording's keys. hclient.xo's and hconn.xo's hooks
  apply to plain connections only (a TLS one passes through to its
  engine). For this a replay's connection has to be a real descriptor
  everywhere: netconn.xo's replayed dial, accept and datagram socket
  are a socket of the replay's own connected to nothing
  (fx_stand_in_conn), not twrun's in memory end, and hconn.conn_me's
  replay case is gone; the server's peer address is `hc.peer`. Whether
  a deadline the program set has passed is `conn.past` (a replay's
  connection holds only that one is set). Measured on the Mac: of 49
  TLS and HTTP/2 goldens 47 replay identically (jobs l1-725-q2, q3);
  of all 870 goldens 851 (job l1-725-sweepAll, notes
  p725/sweepAll-result.txt). The trace holds the session's randomness
  (it held the plaintext before). Also: std/dns's lookups
  (netconn.lookup_records `dns.records`, the hosts file `dns.hosts`,
  the SRV order's draw), and a failed listen keeps its message
  (TestRecordReplayNativeGoldens: ten goldens).
- Stage 5, the default (2026-11-23; owner, xw decision #321): `xo run
  --record` with no backend given records natively on linux and darwin
  for a program with no `use go` line in its sources (compiler/cli/core
  sources.xo uses_go; compiler/xo main.xo), and with the Go backend
  elsewhere, for a program that uses Go packages, and with
  `--backend=go`. Crash bundles and XO_RING stay the Go backend's until
  task #738. A native recording's build information keeps the --stamp
  values, so a replay rebuilds the stamped program (it printed the
  declared default before: TestRecordReplayStamp). Tests:
  TestRecordDefaultBackend; TestRecordReplayCLI names `--backend=go`
  for its crash bundle.
- With stage 5 (2026-11-23), four more of the sweep's 19: a binding of
  std's own (std/sqlite) passes its C handles as integers, which differ
  from run to run, so its `ffi.call` effects carry no argument hash and
  are matched by name and order (compiler/ssa json.xo c_call_fx); a
  dial's client trace events are `net.trace` and a replay delivers them
  before the dial's effect (netconn.xo tr_emit, fxrec.next_if); the
  wall clock the runtime stamps for the program (a trace event's time,
  a log record's, the server's Date header, whose coded length over
  HTTP/2 changed a replay's writes) reads through fxrec.clock_now
  (`clock.now`). TestRecordReplayNativeGoldens has 14 goldens.
- More of the 19 (2026-11-23): the monotonic clock of std/http's own
  decisions reads through fxrec.mono_ns (`clock.mono`): the client's
  pool (whether an idle connection is fresh, whether its PING is due:
  hclient.xo's 11 reads) and an HTTP/2 server connection's timers
  (h2srv.xo now); a replay sent no PING where the recording had.
  std/pty (pty.open, pty.slave, pty.read, pty.write, pty.size,
  pty.set_size, pty.set_raw, pty.fd_size; a replay holds a
  pseudo-terminal of its own in the handle's place) and the terminal's
  answers about the standard streams (stdio.is_tty, stdio.width,
  stdio.raw_input). The picks' lines are buffered (64 KiB, written
  before any other line): the fair_pairs golden's two tasks record 14.3
  million picks in 170 s where they recorded 2 million in 60 s, and
  still pass the sweep's 60 s (a 212 MB trace by then).
  TestRecordReplayNativeGoldens has 19 goldens.
- Inherited child output (2026-11-23, task #769): a command run on the
  program's own streams (Cmd.run, proc.exec mode 1) wrote past the
  recorder, so its lines were in the recording's output and missing
  from a replay's (cmd_inherit, proc_cmd). A recording whose standard
  output and standard error are both no terminal runs it collected
  (the child's standard input still the program's), writes what it
  wrote to the two streams when it has ended (standard output first)
  and keeps it in the `proc.exec` effect; a replay writes it again
  (prelude.xo proc_inherited_out). On a terminal nothing changes: the
  child keeps the terminal and its output is in no trace, as a spawned
  Child's that inherits the streams. cmd/xo
  TestRecordReplayNativeInheritedOutput; the 11 command and process
  goldens replay identically (job l1-769-run1).
- A WebSocket server's passed deadline (2026-11-23, task #774): the
  server side of a WebSocket answers a read or a write Timeout with no
  call when its deadline has passed before the call
  (std/native/websocket.xo upgrade's recv and send), and asked the real
  clock. A replay's deadline is another one and its calls and sleeps
  take no time, so by its clock the answer was no: it made a write the
  recording never made, which the trace has no effect for, and the
  recorded picks never came ready (golden websocket_deadline: 13
  recordings of 300 on linux/arm64 could not be replayed, the ones
  whose write deadline passed between two writes and not inside one;
  p768/lx768n-main.out). The answer is the effect `hc.past` now
  (hconn.xo past), as a connection's own is `conn.past`. cmd/xo
  TestRecordReplayNativeWebsocketDeadlinePassed (a deadline that passes
  during a sleep: fails before, a replay diverged at effect 17);
  websocket_deadline joins TestRecordReplayNativeGoldens.
- A command's environment (2026-11-23, task #769): a command with a
  working directory or an added variable carries the whole environment
  (procspec.xo spec), and `proc.exec` and `proc.spawn` kept and
  compared all of it, so `xo replay` after `xo run` (or in another
  shell, on another day) diverged at the command's arguments, and the
  trace held every variable's value (proc_cmd; the sweep ran each
  binary twice in one environment and did not see it). The recorded
  commands leave out the variables inherited unchanged (prelude.xo
  proc_fx_spec); what the program set, changed or added stays.
- Virtual time for timers (2026-11-23, task #768): a replay answers
  its effects at once, so by the real clock its timers fired at other
  places than the recording's: a wait that a deadline ended in the
  recording was ended by its wake in a replay or the reverse, and the
  recorded pick never came ready (grpc_calls). In a recording and in a
  replay the poller's loops fire no timer (poll.xo timers_now). A
  recording's root fires the timers due by the real clock at a
  scheduling point (pool.xo det_point and find_work) or at a budgeted
  loop's check (budget.xo tick_slow, pool.xo det_timers_point) and
  keeps each as the effect `clock.timer` [picks made, the running
  task's points or -1 between two tasks, the budgeted loop's check or
  0, the timer's number]; a replay fires the numbered timer at that
  place (fxrec.xo timer_due, poll.xo fire_seq). What it took:
  - The number. A replay's deadlines are not the recording's, so its
    earliest timer may be another one: a timer is named by its place
    in the order the program armed its timers (poll.xo T_SEQ, static
    word 129), which a deterministic run repeats.
  - Timers with no number. A connection's deadline timers and the
    runtime's own polling waits (sleep_until: a child's exit, a
    pseudo-terminal, SQLite's busy wait, the HTTP client's) are armed
    only when a wait blocks, which is the run's timing, and a replay
    skips most of them. They get no number, are in no trace (what the
    wait was for is), and fire by the real clock in both: a
    recording's with the others, a replay's when its poller finds one
    due (poll.xo fire_own).
  - A budgeted loop's checks are counted apart from scheduling points
    (static word 128, from 0 at each budget): how many checks a loop
    under a running time ceiling makes is the run's timing, and
    counted as points they moved every later pick of a replay.
  - A trace made before timers were kept has no `clock.timer`: its
    replay fires the earliest timer when the recorded pick is not
    ready (cabi.xo fxrec_vtime).
  Tried first: firing the earliest timer on a stall alone (a deadline
  around a budgeted loop hung); places without numbers (4 of 8 timer
  goldens diverged); numbers for every timer (grpc_calls and
  http_idle_pings diverged on linux).
- Left after the sweep of all 870 (19 differed; 7 after the entries
  above: 4 Secrets with no variable, by design; 2 inherited outputs;
  grpc_calls; and fair_pairs' cost and std/internal's dir_names): what a child writes to
  an inherited standard output (cmd_inherit, proc_cmd), a Secret made
  of a value with no variable behind it (4: a replay asks for
  XO_REPLAY_SECRET_N, as designed), std/pty, the HTTP client's idle
  pings and a stream window's timing (http_idle_pings, http_h2_config,
  http_stream_body_h2), the client trace's events (2), grpc_calls (a
  pick that never comes ready), std/sqlite's C calls (a handle passed
  as an integer makes the argument hash differ), fair_pairs (2 million
  picks: the recording passed 60 s), std/internal's dir_names (the
  toolchain's own); then the default (stage 5; owner, xw decision
  #321: linux and darwin, programs with no `use go`).
- (The earlier list:) std/tls's own connections (tlsio's handle
  API; 13 goldens crash in a replay, and a verify hook is not called),
  a child that writes to the inherited standard output (not in a
  replay's output), std/dns's record lookups, std/pty, http's
  tls_state, the client trace's events, two HTTP/2 timings
  (http_h2_config, http_idle_ping_dead); then the whole 866 on a host,
  then the default (stage 5). Crash bundles, XO_RING,
  `xo replay FILE.xocrash` and `xo why` are task #738.

### Stage 2 as built (2026-10-23)

- A test build takes the det flavor for `--seed`, `--explore`, or any
  root test with `seed N` (compiler/xo main.xo after fuzz_check;
  test.xo tests_seeded). The test run cache's key carries it: `--seed`
  was left out of the key as a run-only flag, and a seeded run after a
  plain one reused the thread pool binary.
- The seed: the harness's per test `XO_TEST_SEED` when `XO_SEED` is
  unset (poolsetup), and twrun.next reseeds the generator for each run
  of a batch (det.reseed).
- `--explore`: the harness runs each test without its own seed under
  seeds 1 to N, one process per seed (no batches while exploring),
  stopping at the first failure; the message is the Go backend's with
  the native reproduce line. The planned in process reruns became a
  process per seed: a batch ends at a failing run anyway, so it would
  save only process starts.
- pool.xo any_work counts the deterministic ready list: the fibers a
  virtual clock's kick wakes go there, and an idle root that looked only
  at the rings parked for good (every fake clock test hit the 60 s real
  time limit under `--seed`).
- Proof: TestTestExploreNative (internal/gen's test_explore natively: a
  seed of `--explore=40` fails `lost update`, `--seed=S` after a plain
  run reproduces it five times with identical output, the race free
  test passes all 40), TestTestSeedFakeClock, and every internal/gen
  golden with tests under `--seed=1` natively with the run cache off
  exits as its want.txt (but the two `use go` ones, which need the Go
  backend).

### Stage 3: owner decision (2026-10-23)

Deterministic `xo test` stays opt in on the native backends (`--seed`,
`--explore`, or a test's `seed N`); the default remains the thread pool.
The data the decision used (~/xo-lead/notes/xo-publish/0350/stage3-data.md):
every std module test suite and internal/gen test golden has the same
outcome either way and the same time within hundredths of a second, but
a test whose tasks do CPU-bound work in parallel takes 3.6 times the wall
time on the one thread (0.30 s against 1.10 s, the same CPU).

## Cost when off

None at run time: a program built without det has no `det_point`
calls, no ready list, and the pool's code paths are unchanged (the det
branches in `push` and `find_work` are behind a constant the det flavor
sets, folded at build time, as `tracerec.built()` is for a release
build's trace recorder, decision 0240). The compiler
gains one flag in its build key. Stage 1 proves "no output change" for
normal builds with scripts/identity over the goldens and compiler/xo.

In a det build, each inline point costs a call (det_point returns at
once when the ready list is empty, the common case in a single task
program) and one PCG step when it is not. Det builds run on one thread,
so a CPU-parallel program runs at single-thread speed, as on the Go
backend's deterministic scheduler today.

## Consequences

- The Go-only flags' last scheduling users go native; the Go backend is
  then needed for `use go`, `--hybrid` and `--holes` only (with contract
  fuzzing and `xo dump` as separate items).
- Native tests become reproducible by seed (stage 3), and a failing
  seed printed by CI reproduces on the Mac.
- Two runtime modes to keep correct: det runs exercise a different
  `find_work`. The golden runs under `--seed=1` (stage 1) keep the det
  path tested on every change to the scheduler.
- Det builds are separate cache entries: a first `xo test --seed` of a
  program builds it again.

## Alternatives

- **A runtime switch (`XO_SEED` honored by every native binary).** It
  matches the Go backend's "any built binary" wording. But every inline
  scheduling point (uncontended Mutex, Atomic get) would carry a load and
  a branch in every program, on the paths decision 0286 and the Mutex
  work spent the most effort to shorten. Rejected unless the owner wants
  `XO_SEED` on release binaries; the flavor can still be built with
  `xo build --seed-support` (a later flag) for that use.
- **Keep the Go backend for these flags.** Today's state: tests explore
  a different runtime than the one that ships, and the Go backend's gap
  grows with each native-only optimization.
- **Systematic exploration (all interleavings, partial order reduction)
  instead of random seeds.** Stronger for small tests, but core 7.4
  specifies seeds, and seeded random exploration finds most bugs at a
  far lower cost. It can come later on top of the same picker (the
  picker is the only part that changes).
- **Record by syscall (rr style) instead of at capability methods.**
  Records everything, including C libraries' syscalls, but its traces
  are tied to the binary and the kernel, and it cannot replay on another
  machine or under a debugger of our own. Capability methods are the
  boundary toolchain 11.3 already defines.

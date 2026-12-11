# LLVM golden builds timed out at 480 s on a loaded host, with nothing slower than before

Status: Observed (2026-11-20 and 2026-11-21, task #583; 2026-12-02, task #1158)

Symptom: the main tier's devllvm step (internal/devgoldens
TestDevGoldensLLVM, `xo dev goldens --backend=llvm --timeout=480 -j 8`)
failed with 14 and then 23 of 888 programs "build: timed out after 480.0
s" on host 4 (ctier 491faaf07, bcbb0667d). Eight goldens were in both
lists (amqp_tls_hostname, grpc_hooks, http_brotli_responses,
tls_close_write and others), which looked like slow programs and not
load; small ones such as fs_cwd_path were in one list too.

Cause: load, on programs whose clang step is long already. Measured at
1a933d78b:

- alone on the Mac the clang step (`xo build --phase-times`, phase cc)
  is nearly all of a build: amqp_tls_hostname 53 of 55 s, otlp_export
  40 of 43 s, pass_const_edges (one function of 1,600 lines of checked
  arithmetic) 108 s; fs_cwd_path builds in 5 s;
- with the 0.54.0 compiler (ab4fb8dfc) the same three took 100, 46 and
  40 s on the Mac: no compile-time regression;
- the whole step alone on host 3 (no other gate, the Mac busy) passed,
  890 of 890 in 2591 s, with 24 builds between 150 and 269 s, each 40
  to 50 s alone there; pass_const_edges takes 235 s alone on that host;
- hosts 3 and 4 are containers on the Mac, so a tier step beside two
  gates and the Mac's own jobs runs the same builds several times
  slower again, and the ones nearest the limit pass it: the same
  goldens each time.

Fix: `xo dev goldens --timeout-load=N` (compiler/cli/dev goldens.xo
scaled_ms, limit): a child's limit is the timeout times the 1 minute
load per CPU as it starts, never under the timeout and at most N times
it. TestDevGoldensLLVM passes `--timeout-load=4`. A hung build still
fails, after at most 4 times the timeout. Unit tests: goldens_test.xo
"scaled_ms" and "milli".

Avoid: before reading a list of timed out builds as slow programs,
build two of them alone with `--phase-times` and compare with the last
release's xo; and look at what else ran on the Mac in that hour.

## A container on the Mac reads the Docker VM's load (2026-12-02, task #1158)

Symptom: ctier 84d90b6007's devllvm on host 4 (Mac load 27 at the
preflight, 38% memory free) failed 26 of 1032 programs: 24 builds timed
out, 13 of them at the plain 480 s and others at 690 to 795 s, and 2
were SIGKILLed for memory, while heavyd had scaled the gate's own lease
for the Mac's load (90 to 122 minutes).

Cause: `--timeout-load` reads the load where xo runs, once as each child
starts. In a container on the Mac (hosts 3 and 4) that is the Docker
VM's load over its 20 CPUs, which says nothing of the Mac's other work,
so a build that started in a quiet moment of the VM kept 480 s.

Fix: offload-gate.sh sends heavyd's scale (HEAVY_LEASE_MAX_MIN over
OFF_MAX_MIN, in thousandths) to the host as XO_GATE_LOAD_SCALE, and
devgoldens_test.go's loadScaled multiplies `--timeout` by it (at most 4
times) before `--timeout-load` applies the VM's own load. Tests:
offload_gate_test.sh "a lease scaled for the Mac's load sends
XO_GATE_LOAD_SCALE" and TestLoadScaled. The memory kills are not a
timeout: they need the Mac's headroom (heavyd admission), not a longer
limit: since task #1159 heavyd holds a memory lease (-mem, OFF_MEM) on a
lane on the Mac while the Mac has under 55% free
(Admission.MemLeaseWhy, HEAVY_MAC_MEM_LEASE_MIN_FREE overrides; test
TestAdmissionMemLeaseWaitsForMacHeadroom). 1357 of 1522 heavy.sh job
starts from 2026-11-29 to 2026-12-02 saw 55% or more (a lease seldom waits;
its wait times are unmeasured). Since task #1954 (2026-12-10) a memory lease
whose family (its name less commit hashes) has 3 or more recorded peaks
starts under 55% when the largest of its last 10 peaks fits the Mac's free
memory less the policy's reserve and the expected peaks of memory leases
started on the Mac's lanes in the last 15 minutes (memFits,
heavyd-peaks.json "family" keys; tests memfit_test.go): ctier's steps peak
8 to 14 GB, and the 55% bar (53 GB free) had moved them to host 2's whole
lane. A lease with no peak history still waits for 55%.

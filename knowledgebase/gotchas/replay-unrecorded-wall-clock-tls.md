# A replay diverges where the runtime read an unrecorded wall clock

Status: Observed (2026-12-10, task #1908).

Symptom: `TestRecordReplayNativeGoldens/tls_resume` failed about 1 run
in 2 with the goldens in parallel on a loaded Mac, never alone (40 of 40
passed): `xo replay: diverged ... the program calls tls.out(30) ... the
trace recorded tls.out(64) at std/native/tls.xo:708`.

Cause: std/native/llrt/tlsio.xo (the client's `conf.now`: a resumed
ClientHello's obfuscated ticket age) and tlssrv.xo (the server's ticket
keys and age checks) read `sysio.real_ns()` directly. A replay runs the
real handshake on the recorded peer bytes, so a ticket age a second
apart (the recording and the replay reaching the resumption in
different seconds) changed the ClientHello, the transcript and the keys,
and the client answered the recorded server with an alert.

Fix: every runtime read of the clock whose value reaches the effects
goes through a recorded effect: `fxrec.tls_now()` (`tls.now`), like
`fxrec.clock_now()` (`clock.now`). Test:
cmd/xo/record_native_tls_test.go TestRecordReplayTlsResumeClock sleeps
2 s between two connections (a replay does not wait), so without the
fix the replay always diverges.

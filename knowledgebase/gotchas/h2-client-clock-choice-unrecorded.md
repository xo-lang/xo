# An HTTP/2 client's clock comparisons after a read were not recorded

Status: Observed and fixed (2026-12-08, task #1822)

Symptom: `xo replay` of an HTTP/2 client program diverged: "effect 48
differs: the program calls hc.fill() at main.xo:101 / the trace recorded
hc.send(17)" (cmd/xo TestRecordReplayNativeGoldens: grpc_calls,
http_h2_config, http_idle_pings). 30 of 30 replays failed on the Mac at
main 2026-12-08, and on the public full run 48169871027.

Cause: when a read of the connection ends by time (CC_TIMEOUT), the
client decides why by reading the clock against its own deadlines
(http1.xo h2_sh_loop: the keepalive's PING is due, or another stream's
kick, or the stream's deadline passed; the unshared loop and
reset_is_deadline the same). That clock is hconn.deadline(0), the
system's monotonic time, which no effect records. In the recording the
read waited until the keepalive time, so the PING branch ran and sent
17 bytes (a PING frame); in a replay the read's recorded TIMEOUT comes
back at once, the clock is still before the keepalive time, and the
kick branch read again. Recording the clock reading alone would not do:
the deadlines it is compared with are set from the replay's own clock.

Fix: each such choice is recorded as it came out (hclient.fx_choice and
fx_flag: `hc.h2due`, `hc.h2rst`), and a replay takes the recorded one.
A first attempt recorded the shared connection's queued frames
(`hc.h2out`); it only moved the divergence to a scheduling decision,
because the trace showed task 2 alone making the three effects. Read the
trace's effects and picks around the divergence before guessing
(t.xotrace is JSON lines: {"n","t","op","a","r","at"} and {"s"} picks).
Rule: a branch that compares the real clock with a deadline after a
recorded read needs its outcome recorded.

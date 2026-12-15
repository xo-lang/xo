# A recorded signal is its position in Signal: renumbering needs a trace version

Status: Observed (2026-12-15, task #2285)

Symptom: a trace recorded by xo 0.61.0 of a program stopped by SIGTERM
(`{"op":"proc.signal","a":[7,0],...}`) replayed under 0.62.0 and 0.62.1
as Signal.Continue: the replay diverged after 30 s ("the recording
picked task 1, which is not ready") or said "identical run" and then
never ended.

Cause: the effect `proc.signal` records the signal's index (fxrec.xo
sig_pending), and the stop request's index is llrt stop.xo STOP_SIG.
acae7266c7 added Signal.Continue and Signal.TerminalStop as indexes 7
and 8 and moved STOP_SIG from 7 to 15, while the trace header still said
`"xotrace":1`, so an old 7 and a new 7 could not be told apart.

Fix: a change to what a recorded value means bumps
`fxtrace.VERSION` (the header's "xotrace"; 2 since task #2285) and
teaches fxtrace.read and `replay_refusal` the older versions: map them,
or refuse with the reason. Never wrong silently. cmd/xo
TestReplayOldStopRefused replays a committed 0.61.0 trace
(testdata/replay061).

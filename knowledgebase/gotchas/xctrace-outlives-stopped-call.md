# An xctrace recording can hang past its time limit and outlive the call that started it

Status: Observed (2026-11-27, the Mac Studio, task #1041).

## Symptom

`xcrun xctrace record --template 'Game Performance' --all-processes --no-prompt --time-limit 6s --output X.trace`
printed "Reached specified time limit, ending recording..." and never returned. The agent's command timed out
at 300 s and was stopped from the app side; the agent's check for a leftover recorder printed nothing and it
went on. The xctrace process (pid 95427) was still there, recording every process: 3 hours 49 minutes later the
owner reported the Mac hanging, and it answered again the second that process died. The trace it left was
2.2 GB.

Two recordings just before it, with the `Metal System Trace` template (8 s with no workload, 60 s around a
model read), ended and saved normally (427 MB for the 60 s one).

## Cause

`--time-limit` bounds the recording, not the save that follows it, and a system-wide recording (kernel
tracing of all processes) stays on while xctrace is stuck ending it. Stopping the shell that started xctrace
does not stop xctrace: it is another process, and a tool call "stopped" by the harness says nothing about its
children. The leftover check was a `ps | awk` on a field that did not hold what it was matched against; an
empty answer from a wrong check reads as "clear".

## Fix

- No `--all-processes` recording on a shared machine. Record only the process under study: `--attach PID` of a
  process the session started, or `--launch`.
- Run the recorder under heavy.sh with a hard timeout, capture its pid when starting it, and after it should
  have ended look for it by executable name: `ps -axo pid,etime,comm | grep '[x]ctrace'`. Only a pid the
  session captured itself is ever stopped (`kill PID`); if one is found that was not captured, report it.
- After any stopped or timed-out call that started a recorder, tracer or server, do that check before
  the next step, and say in the report what was started and what was verified gone.
- A new Instruments template is tried only with the owner's word (xw ask #498).
- The command line's `Metal GPU Counters` instrument records one counter ("RT Unit Active"); the Performance
  Limiters set (ALU, memory bandwidth) is chosen in Instruments' recording options, for which xctrace has no
  flag. A template saved from the Instruments app carries the choice (`--template PATH`).

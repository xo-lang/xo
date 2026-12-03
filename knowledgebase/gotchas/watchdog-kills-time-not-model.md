# A watchdog that killed /usr/bin/time left the model running (the Mac's panic of 2026-11-25)

Status: Observed (2026-11-25 18:55, task #952)

## Symptom

The Mac Studio's kernel panicked (watchdogd timeout; the compressor at 100% of its segment limit, 100 swap
files). The panic report lists six live `q284mg` processes (Qwen3-235B runs of xo-lang/llm:engine/metal, 18 to 48 GiB
resident each). The run script's log shows `WATCHDOG: ... stopping the run` six times in a row, each with an
empty result line, the lowest free memory falling from 24 GB to 6 GB. One run at a time was the rule, and
heavy.sh's `max_gb` never stopped anything.

## Cause

Two faults in the run scripts' own watchdog (`one()` in the agent's scratch scripts, q257 to q284):

1. The model was started as `env ... /usr/bin/time -l perl -e 'alarm shift; exec @ARGV' N MODEL ... &`, and `$!`
   was taken for the model's process id. It is `time`'s: env and perl exec, but time forks its child. `kill $pid`
   stopped time; the model went on with no parent, outside heavy.sh's process tree (so `max_gb` did not see it),
   and `wait $pid` returned at once, so the script started the next run beside it. With memory already low,
   each new run tripped the watchdog on its first sample and was orphaned the same way. (`/usr/bin/time` had
   been added on 2026-11-25 to print the peak footprint; the scripts before it started perl directly.)
2. Even with the right id, plain `kill` (TERM) does not stop an Xo program at once while it is in a GPU run:
   Qwen3.5-35B went on for more than 2 s after TERM and ended only on KILL (d952).

## Fix

`xo-lang/llm:bench/qwen-lowbit/guard.sh` (`guard_run TAG OUT SECONDS CMD...`), which every model run script now sources:

- the model is started through exec only (perl, then env, then the binary), so `$!` is the model's id; never a
  program that forks in that chain (`time`, a shell function, a pipeline);
- a stop is TERM, then KILL 3 s later; the run's seconds are counted by the guard, not by an alarm;
- before a run starts and after it ends, no model binary (`qNNNmg`, `gNNNmg`, `qserve35`) may be alive
  (`ps -axo comm`); after a watchdog stop, or when one is found alive, the script ends with status 1: no next run;
- `xo-lang/llm:bench/qwen-lowbit/guard_test.sh` runs a stand-in model through it: stopped runs leave nothing 5 s later, a
  stand-in that ignores TERM is stopped all the same, a run does not start beside a live one, and the old form
  (time's id killed) is shown to leave its child alive.

The proving run (p953): a 35 s Qwen3.5-35B run stopped by the guard left no model process 5 s later and wrote no
output line. The scratch scripts with a watchdog of their own were made to exit at their first line.

A peak footprint is not read from `/usr/bin/time` any more: the guard prints the lowest free memory, the swap
growth and the process's rss (which leaves out a Metal program's GPU buffers and mapped files).

## heavy's side (task #951, 2026-12-02)

heavy counted a job by its parent chain from the group leader, so a process reparented to launchd left the job:
its memory was outside `max_gb` and nothing stopped it when the job ended. heavyd's `Tree` (probe.go) now also
takes every member of the job's process group (heavy starts each job with Setpgid; `ps -o pgid`) and their
descendants, so a double-forked or orphaned run still counts toward the cap, and when the job's leader exits
heavy stops what is left of its group (`=== ... the job left N process(es) in group G: stopping them`; TERM,
KILL 5 s later). A group ID is not reused while a member lives, so the match cannot take another program.
Still outside: a process that leaves the group as well (setsid, or a lifeline-led group whose parent died).
Test: scripts/lead/heavyd straggler_test.go (TestHeavyStopsDoubleForkedHolder: a 1 GB holder started as
`( holder & )` shows in the peak and is gone after the job; it outlived the job before).

Kept at the job's end (lead, 2026-12-02, so a model server a job forks outlives it): nothing when the job's
command or `HEAVY_KEEP_GROUP=1` says so, and any straggler whose executable or script is under a prefix of
`~/xo-lead/runaway-ok.txt` (task #1071's list, xw's matcher; default the llm checkout and ~/xo-ai/), with its
descendants. The log says `... under runaway-ok.txt: kept (pids ...)`; KILL goes only to PIDs still in the
job's tree after the 5 s. Test: keep_test.go (TestHeavyKeepsExemptServer: the exempt server lives, the
holder in the same job is stopped).

## Also learned

- A copy of a system binary (`cp /bin/sleep stand-in`) is killed at exec (status 137): its signature is no longer
  its own. The test's stand-in is a symbolic link to it.
- The agent's notes for the night were stamped with times it had guessed, a day ahead: the results file was
  first pushed as `qwen35-moe-2026-11-26.md`. Times and dates come from `date`.

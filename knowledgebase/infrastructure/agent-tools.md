# Agent tools: the topic index

Start at [agent-workflow.md](agent-workflow.md): it holds the everyday
loop (heavy.sh, gates, pushes) and the symptom to first tool table. This
page indexes the detail, one topic file under [tools/](tools/README.md)
per area; read only the file you need.
Last verified: 2026-12-16.

## Topics

- Finding and changing code, [tools/code.md](tools/code.md): lookups and name forms, `xo api-diff MODULE REV`, `xo dev edges`, `xo dev deprecations`, `xo edit rename|add-field|change-sig`, `xo check --wip|--support`, `xo vet`, the gate's code guards (evidence programs, public tree, Mac step, `targetbr`), Int word methods.
- Debugging, [tools/debugging.md](tools/debugging.md): `xo debug` (breakpoints, attach, tasks, batch), crash reports, pass and lowering switches, `reduce-diff.py --crash`, `XO_POISON_FRAMES=1`, `XO_DCE=off|debug|list`, `XO_TRACEBACK=locals`.
- Testing and gates, [tools/testing.md](tools/testing.md): goldens (`xo dev new-golden`; check the `-run` actually ran), `xo test --std-module=M`, `--since=REV`, `--watch`, `scripts/gate.sh WT STEP...`, the tier (`tier.sh`, `tier-check.py`), a stale `XO_CLI`, output identity, fuzzers and Docker.
- Std tooling, [tools/std-tools.md](tools/std-tools.md): `scripts/stdsync`, `stdaudit`, `stdcov`, `stdcoverage`, `stdfuzz`, `stdadvisories`, the private-module probes, the protoc and vt differential oracles.
- Std evidence, [tools/std-evidence.md](tools/std-evidence.md): `stdproven` (units, gotests, stress, race, racelong, fuzz, interop) and `stdproven-offload.sh`.
- Measuring, [tools/measuring.md](tools/measuring.md): `xo bench --ab` rules (both sides built first, three rounds, one at a time), profiles, code size (`xo dev size --by-cause`, `scripts/sizebreak`, `codesize.py`), bench twins, signing scripts.
- Runs and hosts, [tools/runs.md](tools/runs.md): heavy.sh classes (`HEAVY_CLASS=gate|bulk`, `HEAVY_DARWIN=1`), heavyd leases and lanes, offload hosts, `scripts/go-test-host.sh`.
- Pushing, [tools/push.md](tools/push.md): `pushq.sh` (`--needs`, `PUSHQ_RAN`, the gate record, `--done`), `gatelib.sh`, `resolve-addadd.py` for add/add conflicts.
- xw, [tools/xw.md](tools/xw.md): queue and tasks, decisions and owner questions, alerts, `xw search`, `xw isdone`, `xw preflight`, `adr-claim.sh SLUG WHO`, `scripts/shipped-in.sh`, ccguard (what it blocks and what to run instead).

## Coming

- `heavy.sh --show NAME [PATTERN]`: a job's summary or matching lines in one step (task #2376).
- `dbg` in pure and no-GC code (0265), vet hints for copy-modify-store (0266).

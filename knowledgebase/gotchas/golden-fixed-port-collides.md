# A golden on a fixed port fails when two golden runs share a host

Status: Observed 2026-12-13, fixed (task #1716).

Symptom: a program golden fails now and then with `listen tcp
127.0.0.1:18737: bind: address already in use` and an empty output,
on a host where another golden run (the other backend's suite, or a
second job) ran at the same time. task #1716's amd64 repro, two full
golden runs at once, failed http_raw_path once in 6 runs.

Cause: the golden listened on a fixed port (`const PORT = 18737`), so
two copies of it running at once raced for the port.

Fix: listen on `127.0.0.1:0` and dial `l.addr()`. internal/repotest
TestGoldensListenOnPortZero fails on a program golden under
internal/*/testdata/golden that listens on a fixed, bindable port. Test
goldens (testdata/testgolden) run on FakeNet and bind no real port.

Observed 2026-12-13 (fixing it): moving lines in a golden's main.xo also
moves the line numbers in a frames.txt beside it (internal/llvm
TestErrorTracesNative): fb37be45c3 left arena_frames/frames.txt at
36/56/86 for 35/55/88 and turned main red. A golden source edit reruns
every test of that golden (TestGolden, TestGoldenRun, and
TestErrorTracesNative where a frames.txt exists); `-golden-update`
rewrites frames.txt.

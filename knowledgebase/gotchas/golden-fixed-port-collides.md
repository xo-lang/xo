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

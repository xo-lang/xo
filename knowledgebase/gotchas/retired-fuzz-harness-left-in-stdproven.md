# A retired fuzz harness left its line in stdproven

Status: Observed (2026-12-05, task #1535)

Symptom: main's `go test -short` failed TestEveryFuzzHasHarness
(scripts/stdproven): "harness test TestYamlFuzz is in no
internal/stdtest/*_test.go file", with TestTextprotoFuzz and TestX509Fuzz.

Cause: decision 0764 item 7 retires Go-reference fuzz harnesses one module
at a time (#1505 deleted yamlfuzz, textprotofuzz and x509fuzz test files),
but each module's line in scripts/stdproven/main.go's `harnesses` stayed.
The test that compares the two runs only in main's -short checks, which no
push gate runs, so it surfaced hours later.

Fix: a retirement removes the module's harness line in the same commit.
internal/repotest TestFuzzHarnessesExist checks the same thing in every
push's fast checks, so a push that forgets it is refused.

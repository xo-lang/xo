package stdtest

// Shared by the Go fuzz harnesses that remain (moved from the removed
// base64fuzz_test.go, decision 0764 stage F, 2026-11-24).

import (
	"os"
	"path/filepath"
	"testing"
)

// bxCorpusCurrent checks (or with XO_<NAME>FUZZ_WRITE=1 writes) the
// committed seed 1 corpus.
func bxCorpusCurrent(t *testing.T, path, env, text string) {
	t.Helper()
	if os.Getenv(env) == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != text {
		t.Fatalf("%s is not what seed 1 writes (Go's package or the generator changed): %s=1 go test ./internal/stdtest -run %s", path, env, t.Name())
	}
}

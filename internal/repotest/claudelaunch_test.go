package repotest

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestClaudeCodeLauncher: editors/claude-code/xo-lsp/launch/xo-lsp, the
// Claude Code plugin's launcher, starts the first xo of XO_LSP_XO, bin/xo
// and .tools/bin/xo with nothing else on stdout, names it on stderr, and
// warns when the project's bin/xo was built from a commit whose compiler/
// or std/ differs from HEAD's (task #2464: agents' Claude Code sessions
// ran the main checkout's bin/xo, 0.63.0, two releases behind, and hit a
// references bug main had fixed). editors/claude-code/launch_test.sh
// holds the cases, against a fake xo in a scratch git checkout.
func TestClaudeCodeLauncher(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	out, err := exec.Command("sh", filepath.Join(root, "editors", "claude-code", "launch_test.sh")).CombinedOutput()
	if err != nil {
		t.Fatalf("launch_test.sh: %v\n%s", err, out)
	}
}

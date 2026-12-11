# A std test on the real file system leaves a bare-name file in the worktree

Status: Observed 2026-12-08 (removed from main in 539860608a) and 2026-12-11 (task #1976).

**Symptom.** `many_kv.gguf` (4 MB) appeared at the repository root: once
on main (removed in 539860608a), and again in task #1976's commit, where
pushq refused the push ("the push adds many_kv.gguf at the repository
root, which scripts/lead/root-entries.txt does not list").

**Cause.** A test that `uses clock` runs only with `xo test --real`, on
the real file system, with the caller's directory as its working
directory. std/gguf's scaling guard wrote its input with a bare name,
so every `--real` run from a worktree left the file there, and
`git add -A` committed it. pushq's check covers the root only; the same
file under std/ would have landed.

**Fix.** A test that writes files makes a temp directory first
(`create_temp_dir(os.fs, os.env.get("TMPDIR") ?? "/tmp", "xoNAME")`,
then `defer` a `remove_all`), as std/csv_test.xo and std/gguf_test.xo
do. After running tests in a worktree, read
`git status --short --untracked-files=all` and add files by name.

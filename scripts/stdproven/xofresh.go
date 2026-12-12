package main

// The xo an evidence run compiles with is this tree's (task #2054): ds-3's
// websocket interop row was recorded "fail" on 2026-12-12 because the
// checkout's bin/xo was from 2026-12-08 and could not compile main's
// std/native/log.xo ("uses caller", XO0702), so the row ran nothing.

import (
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/xo-lang/xo/internal/xotool"
)

// xoKinds: the subcommands that compile or run Xo code.
var xoKinds = map[string]bool{
	"reach": true, "fuzz": true, "race": true, "stress": true, "perf": true,
	"gotests": true, "scaling": true, "interop": true, "invariants": true,
	"serverperf": true,
}

// Variables for tests.
var (
	treeKey     = xotool.Key
	ensureXo    = xotool.Ensure
	verifyBuilt = xotool.VerifyBuilt
)

// freshXo makes the xo of the tree at root current before a run: a set
// $XO_CLI must have been built from the tree's sources (its source key),
// else the run is refused; bin/xo, which most runs use, is rebuilt when
// its key is not the tree's, as scripts/xobuild does (the offload runs
// already call xobuild, stdproven-remote.sh). Both are toolchain errors,
// never a row result.
func freshXo(root string, log io.Writer) error {
	key, err := treeKey(root)
	if err != nil {
		return fmt.Errorf("toolchain: the source key of %s: %v", root, err)
	}
	if x := os.Getenv("XO_CLI"); x != "" {
		if err := verifyBuilt(x, key); err != nil {
			return fmt.Errorf("toolchain: XO_CLI is stale: %v (unset XO_CLI, or build the tree's xo: go run ./scripts/xobuild); no evidence was written", err)
		}
	}
	if _, err := ensureXo(root, log); err != nil {
		return fmt.Errorf("toolchain: bin/xo of %s is not its sources' and could not be rebuilt: %v; no evidence was written", root, err)
	}
	return nil
}

// stdCompileErr matches xo's diagnostic for a file of std itself
// (std/native/log.xo:12:3: error XO0702: ...), as a kind script's output
// prints it when xo cannot compile std.
var stdCompileErr = regexp.MustCompile(`(?m)^\s*(\S*/)?std/\S+\.xo:\d+:\d+: error XO\d{4}\b.*$`)

// toolchainFailure: the first line of out saying xo could not compile std
// itself, "" for none. Such a run tested no module: it is an error of the
// toolchain or the tree, not the row's result (task #2054).
func toolchainFailure(out string) string {
	return stdCompileErr.FindString(out)
}

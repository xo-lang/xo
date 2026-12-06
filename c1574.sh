#!/bin/bash
# c1574.sh (scratch, task #1574, never for main): test/codegen/bitrange
# on arm64 and amd64 with this tree's xo, then with the base's ranges.xo
exec </dev/null
top=$(git rev-parse --show-toplevel); cd "$top" || exit 2
D=$(mktemp -d /tmp/c1574.XXXXXX) || exit 3
trap 'rm -rf "$D"' EXIT
go run ./scripts/xobuild > "$D/xb.txt" 2>&1 || { tail -5 "$D/xb.txt"; exit 3; }
"$top/bin/xo" dev codegen --backend=arm64,amd64 test/codegen/bitrange > "$D/new.txt" 2>&1; echo "new rc=$?"; tail -8 "$D/new.txt" | cut -c1-200
cp compiler/arm64/ranges.xo "$D/ranges.new"
git show 0171c7bb9b0ea4c0a5abe66ba4e0e97322529cff:compiler/arm64/ranges.xo > compiler/arm64/ranges.xo
go run ./scripts/xobuild > "$D/xb2.txt" 2>&1 || { tail -5 "$D/xb2.txt"; cp "$D/ranges.new" compiler/arm64/ranges.xo; exit 3; }
"$top/bin/xo" dev codegen --backend=arm64,amd64 test/codegen/bitrange > "$D/base.txt" 2>&1; echo "base rc=$?"; tail -8 "$D/base.txt" | cut -c1-200
cp "$D/ranges.new" compiler/arm64/ranges.xo

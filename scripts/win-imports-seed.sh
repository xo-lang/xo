#!/bin/sh
# win-imports-seed.sh VERSION [REV]: write scripts/win-imports-seed.txt,
# the PE imports of release vVERSION (internal/repotest TestPEImportsInSeed),
# from compiler/macho/peimports.xo at REV, or in the working tree without
# REV. seed-cut.sh runs it inside the version commit, from the tree it
# tags, so the cut never leaves main without the new release's list (task
# #1162: 0.56.0 and 0.57.0 left main red on TestPEImportsInSeed until a
# separate push regenerated it). Run from the repository's top directory.
set -eu
[ $# -ge 1 ] && [ $# -le 2 ] || { echo "usage: win-imports-seed.sh VERSION [REV]" >&2; exit 2; }
version=${1#v}
echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || { echo "win-imports-seed.sh: version $1: want X.Y.Z" >&2; exit 2; }
src=compiler/macho/peimports.xo
if [ $# -eq 2 ]; then
  imports=$(git show "$2:$src")
  at=$(git rev-parse --short=10 "$2^{commit}")
else
  [ -f "$src" ] || { echo "win-imports-seed.sh: no $src here: run from the repository's top directory" >&2; exit 2; }
  imports=$(cat "$src")
  at="its version commit"
fi
names=$(printf '%s\n' "$imports" | sed -n 's/^    "\([A-Za-z0-9_]*\)": "[^"]*",$/\1/p')
[ -n "$names" ] || { echo "win-imports-seed.sh: no imports found in $src" >&2; exit 1; }
out=scripts/win-imports-seed.txt
{
  echo "# The PE imports of the seed's release (v$version, $at), one name per line:"
  echo "# TestPEImportsInSeed (internal/repotest) checks compiler/macho/peimports.xo adds none."
  echo "# seed-cut.sh writes it in the version commit (scripts/win-imports-seed.sh VERSION);"
  echo "# by hand: scripts/win-imports-seed.sh X.Y.Z vX.Y.Z"
  echo "release v$version"
  printf '%s\n' "$names"
} > "$out.new"
mv "$out.new" "$out"

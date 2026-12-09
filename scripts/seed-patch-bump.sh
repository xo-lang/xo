#!/bin/sh
# seed-patch-bump.sh VERSION: in the checkout it runs from (its top
# directory, clean), make patch release VERSION's version commit, as
# seed-cut.sh's X.Y.0 bump does (task #1654; the lead made 0.59.1's by
# hand, an unpublished version commit): VERSION in compiler/cli/core/cli.xo,
# compiler/cli/servers/servers.xo and std/VERSION, CHANGELOG.md's
# "## Unreleased" entries under a new "## vVERSION (DATE)" heading, and
# scripts/win-imports-seed.txt regenerated (scripts/win-imports-seed.sh),
# and the public CI's seed default (the `seed:` input of
# .github/actions/xo-setup/action.yml and .github/workflows/full.yml) set
# to vVERSION: the CHANGELOG heading makes VERSION the newest public
# release, and repotest TestPublicCISeedIsLatestRelease (task #1803)
# fails at the tag until both name it (task #1855: 0.60.1's version
# commit, on the v0.60.1 tag only, kept v0.60.0).
# The spec drafts stay: a patch release keeps its minor's draft. Then one
# commit, "Version VERSION (seed VERSION, decision 0216; tag vVERSION)".
# seed-cut.sh runs it with XO_SEED_PATCH_FROM=SHA on a worktree of SHA.
#
# VERSION is X.Y.Z with Z above 0, and the tree's version X.Y.W with W
# below Z. XO_PATCH_DATE (YYYY-MM-DD, default today) dates the heading.
set -eu
die() { echo "seed-patch-bump: $*" >&2; exit 1; }
[ $# -eq 1 ] || die "usage: seed-patch-bump.sh VERSION"
version=$1
echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[1-9][0-9]*$' || die "version $version: want X.Y.Z with Z above 0"
[ -f compiler/cli/core/cli.xo ] || die "run from the repository's top directory"
[ -z "$(git status --porcelain)" ] || die "the tree is not clean"
cur=$(sed -n 's/^pub const VERSION = "\(.*\)"$/\1/p' compiler/cli/core/cli.xo)
[ -n "$cur" ] || die "no VERSION in compiler/cli/core/cli.xo"
[ "${cur%.*}" = "${version%.*}" ] || die "version $version: the tree is at $cur, another minor (a patch release keeps X.Y)"
[ "${cur##*.}" -lt "${version##*.}" ] || die "version $version is not above the tree's $cur"
grep -qx "pub const XO_VERSION = \"$cur\"" compiler/cli/servers/servers.xo || die "compiler/cli/servers/servers.xo does not say $cur"
[ "$(cat std/VERSION)" = "$cur" ] || die "std/VERSION does not say $cur"
date=${XO_PATCH_DATE:-$(date +%Y-%m-%d)}
echo "$date" | grep -Eq '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' || die "XO_PATCH_DATE $date: want YYYY-MM-DD"
grep -q "^## v$version " CHANGELOG.md && die "CHANGELOG.md already has a v$version heading"
[ "$(grep -c '^## Unreleased$' CHANGELOG.md)" = 1 ] || die "CHANGELOG.md needs exactly one \"## Unreleased\" heading"
# pin FILE: FILE with the `default:` line within two lines under its
# `seed:` input (the one TestPublicCISeedIsLatestRelease reads) set to
# vVERSION, whatever release it named; status 1 unless exactly one
pin() {
  awk -v v="v$version" '
    /^[ ]+seed:[ ]*$/ { n = 3 }
    n > 0 && /^[ ]+default:[ ]*v[0-9]+\.[0-9]+\.[0-9]+[ ]*$/ { sub(/v[0-9]+\.[0-9]+\.[0-9]+/, v); c++; n = 0 }
    n > 0 { n-- }
    { print }
    END { if (c != 1) exit 1 }
  ' "$1"
}
ci_pins=".github/actions/xo-setup/action.yml .github/workflows/full.yml"
for f in $ci_pins; do
  [ -f "$f" ] || die "no $f (the public CI's seed default)"
  pin "$f" >/dev/null || die "$f: want one \`default: vX.Y.Z\` under its \`seed:\` input"
done

sed -i.bak "s/^pub const VERSION = \"$cur\"$/pub const VERSION = \"$version\"/" compiler/cli/core/cli.xo
sed -i.bak "s/^pub const XO_VERSION = \"$cur\"$/pub const XO_VERSION = \"$version\"/" compiler/cli/servers/servers.xo
rm -f compiler/cli/core/cli.xo.bak compiler/cli/servers/servers.xo.bak
echo "$version" > std/VERSION
# the Unreleased entries become the release's: its heading goes right
# under "## Unreleased" and its blank line, as 0.59.1's
awk -v h="## v$version ($date)" '
  { print }
  /^## Unreleased$/ { u = 1; next }
  u == 1 && /^$/ { print h; print ""; u = 2 }
' CHANGELOG.md > CHANGELOG.md.new && mv CHANGELOG.md.new CHANGELOG.md
grep -qx "## v$version ($date)" CHANGELOG.md || die "CHANGELOG.md: no blank line after \"## Unreleased\" to put the heading under"
sh scripts/win-imports-seed.sh "$version" || die "scripts/win-imports-seed.sh $version failed"
grep -qx "release v$version" scripts/win-imports-seed.txt || die "scripts/win-imports-seed.txt does not say release v$version"
for f in $ci_pins; do
  pin "$f" > "$f.new" && mv "$f.new" "$f" || die "$f: the seed default was not set"
done
[ "$(git diff --name-only | LC_ALL=C sort | tr '\n' ' ')" = ".github/actions/xo-setup/action.yml .github/workflows/full.yml CHANGELOG.md compiler/cli/core/cli.xo compiler/cli/servers/servers.xo scripts/win-imports-seed.txt std/VERSION " ] ||
  die "the bump changed $(git diff --name-only | tr '\n' ' ')(want the two CI seed pins, CHANGELOG.md, cli.xo, servers.xo, win-imports-seed.txt and std/VERSION)"
git commit -qam "Version $version (seed $version, decision 0216; tag v$version)"

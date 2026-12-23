#!/usr/bin/env bash
# Build the release archives of xo (decisions 0157 and 0178) into dist/:
#
#   scripts/release.sh [version]
#
# Since switch point B (decision 0178, 2026-10-12) bin/xo is xo1, the self
# hosted toolchain (compiler/xo); since decision 0215 (2026-10-13) the Go
# implementation of the compiler is gone, so the first xo1 is built by an
# existing xo (the seed), and it builds the other targets' xo1 (no
# runtime packs since decision 0234: there is no C runtime):
#
#   seed         $XO_SEED, else the checkout's bin/xo made current by
#                `go run ./scripts/xobuild` (built by an earlier xo, or
#                by the xo1 of the go-compiler-final tag:
#                internal/xotool)
#   darwin/arm64 the seed: xo build --backend=arm64 compiler/xo
#   darwin/amd64 the darwin xo1: --backend=amd64 --target=darwin/amd64
#                (decision 0254 stage 6a; runs on an Intel Mac only)
#   linux/arm64  the darwin xo1: --backend=arm64 --target=linux/arm64
#                --ld=macho (decision 0182 stage 3: compiler/macho's ELF
#                writer and linker)
#   linux/amd64  the darwin xo1: --backend=amd64 --targets=linux/amd64
#                (decision 0362: compiler/macho's ELF writer and linker,
#                no C library, as linux/arm64; it was --backend=go)
#   windows/amd64 the darwin xo1: --backend=amd64 --targets=windows/amd64,
#                linked by Xo's PE linker with no C runtime (decision 0254
#                6b step 4; owner 2026-10-22: no Microsoft SDK); with
#                XO_RELEASE_WINDOWS=llvm instead (decision 0197) the
#                darwin xo1: --backend=llvm --targets=windows/amd64, split
#                modules ($XO_RELEASE_WIN_SPLIT, default 16; LTO
#                $XO_RELEASE_WIN_LTO, default thin; jobs
#                $XO_RELEASE_WIN_JOBS, default 4), compiled by an upstream
#                clang and linked by its lld-link ($XO_WIN_CLANG; Apple's
#                clang has no lld-link) against a Windows sysroot
#                ($XO_WINSYSROOT: MSVC's C library and the Windows SDK in
#                clang's /winsysroot layout, made by `xwin --accept-license
#                splat --use-winsysroot-style --preserve-ms-arch-notation`,
#                which accepts Microsoft's license for the build tools);
#                bin/xo.exe. Not published yet: the
#                archive is built for trying.
#
# Each archive holds
#
#   xo-<version>-<os>-<arch>/bin/xo                      xo1
#   xo-<version>-<os>-<arch>/lib/xo/std/                 std (with llrt and rt, and
#                                                        std/tzdata: the IANA zone
#                                                        database std/time embeds,
#                                                        decision 0094's addendum)
#   xo-<version>-<os>-<arch>/lib/xo/race/                ThreadSanitizer's runtime for
#                                                        native --race and its license
#                                                        (decision 0273; darwin/arm64
#                                                        and linux/arm64, built first;
#                                                        freebsd-arm64 and freebsd-amd64
#                                                        in every archive, since any
#                                                        host cross builds FreeBSD,
#                                                        task #1168)
#   xo-<version>-<os>-<arch>/lib/xo/stdstore/            std's prebuilt store and facts (XO_RELEASE_STDSTORES=1 only)
#                                                        (decision 0388; darwin/arm64)
#   xo-<version>-<os>-<arch>/README.md (getting started from scripts/release-readme.md, then the repository README.md), CHANGELOG.md, LICENSE,
#                                                        THIRD_PARTY_NOTICES (the binaries
#                                                        carry Go's and musl's code, whose
#                                                        licenses ask for their notices)
#
# xo1 finds std beside itself (bin/../lib/xo), so
# bin/xo does not work copied alone (gotchas/xo1-outside-release-layout.md).
# Every xo1 is stamped (decision 0264, `xo version -v` and `--json`)
# with the commit it was built from, so a release is built from the
# published tree (../xo-publish after publish.sh prepare, decision 0249):
# its commits are the public ones, and its std and docs are the scrubbed
# ones. A private checkout (it has scripts/lead) is refused unless
# XO_RELEASE_PRIVATE=1 (trials; its archives name a private commit).
#
# The darwin executables (bin/xo, the race dylib) are
# signed with the Developer ID whose identity (a SHA-1 hash or the full
# name) is in $XO_SIGN_ID, never in this file, and notarized in one
# submission: with the keychain profile $XO_NOTARY_PROFILE (made once by
# the owner: xcrun notarytool store-credentials NAME), else the App Store
# Connect key in APPLE_API_KEY, APPLE_API_KEY_ID, APPLE_API_ISSUER
# (scripts/sign-macos.sh, code-signing.md). A bare Mach-O and a tar.gz
# cannot carry a stapled ticket: Gatekeeper looks the notarization up
# online on first run. XO_RELEASE_UNSIGNED=1 skips signing (trials), and
# XO_RELEASE_NO_NOTARIZE=1 signs without notarizing.
#
# The windows executables (bin/xo.exe) are signed
# with Azure Artifact Signing (scripts/sign-windows.sh, code-signing.md
# "Windows"; each signature is billed): the five AZURE_* settings come
# from the environment or the mode 600 file $XO_AZURE_ENV (default
# ~/Library/Application Support/xo/azure-signing.env), the client secret
# from AZURE_CLIENT_SECRET or the login keychain, all read by
# sign-windows.sh and nowhere else; JSIGN_JAR names jsign's jar
# and JAVA a Java runtime. The credentials are checked before the build
# (sign-windows.sh --check-auth, a token only). XO_RELEASE_UNSIGNED=1
# skips this too; XO_RELEASE_WIN_UNSIGNED=1 skips only Windows signing.
#
# The script then writes dist/xo-<version>-<os>-<arch>.tar.gz
# (scripts/disttar: the same bytes for the same inputs) and
# dist/SHA256SUMS. It never tags, pushes, or uploads
# (scripts/release-publish.sh, the owner's, uploads).
#
# Compilers: the host's Apple clang (run this script on a Mac; no C
# runtime is compiled since decision 0234, so no zig for linux/arm64)
# and Go (building the seed when there is no xo yet). bin/xo-gobind,
# the `use go` binder, went with `use go` in 0.56 (decision 0746).
#
# ThreadSanitizer's runtime (decision 0273 part 3) is built first, from
# the pinned LLVM sources, into the checkout's lib/xo/race (git ignored):
# darwin-arm64 on the host and linux-arm64 in Docker
# (scripts/race-runtime.sh WORK <checkout> linux-arm64), so the script
# refuses to start when Docker is not running. Work files go to
# $XO_RELEASE_RACE_WORK (default $TMPDIR/xo-release-race);
# XO_RELEASE_RACE=reuse keeps a runtime lib/xo/race already has.
#
# Environment: XO_SEED (the xo that builds the first
# xo1), XO_RELEASE_ALLOW_DIRTY=1 (build from a
# modified tree, for trying the script), XO_RELEASE_WINDOWS=0 (no
# windows/amd64 archive) or llvm with XO_WIN_CLANG and XO_WINSYSROOT
# (above), XO_RELEASE_WINDOWS_ARM64=1 (a sixth default archive,
# windows/arm64: the darwin xo1 with the arm64 backend,
# --targets=windows/arm64, Xo's COFF writer and PE linker, no C runtime
# and no Microsoft SDK, as windows/amd64; decision 0569 stage 4, off
# until the owner's stage 6 go; no race runtime, since ThreadSanitizer
# has no windows/aarch64 platform, and no prebuilt sqlite object yet: a
# windows/arm64 std/sqlite build compiles sqlite3.c with clang against
# the installed SDK or XO_WINSYSROOT),
# XO_RELEASE_NO_WIN_SQLITE=1 (no prebuilt std/sqlite object for
# windows/amd64; without it the script stops when XO_CLANG or
# XO_WINSYSROOT is unset),
# XO_RELEASE_DRY_RUN=1 (run the checks, then print each step's command
# instead of running it: nothing is built, written, or deleted).
set -euo pipefail

dry="${XO_RELEASE_DRY_RUN:-}"
# On the development Mac a release build runs under the lead's heavy.sh,
# which sets HEAVY_JOB (its xo builds take several GB; scripts/xobuild
# refuses a build outside it there too). A dry run builds nothing.
# XO_UNGUARDED=1 skips the check.
if [ "$(uname -s)" = Darwin ] && [ "$dry" != 1 ] && [ -z "${HEAVY_JOB:-}" ] && [ "${XO_UNGUARDED:-}" != 1 ]; then
	echo "release.sh: not under heavy.sh; run it as:" >&2
	echo "  HEAVY_CLASS=bulk HEAVY_DARWIN=1 HEAVY_MAX_GB=20 ~/xo-lead/agents/heavy.sh release scripts/release.sh ${1:-}" >&2
	echo "  (XO_UNGUARDED=1 builds anyway)" >&2
	exit 64
fi
# run CMD...: runs it, or under XO_RELEASE_DRY_RUN=1 prints it
run() {
	if [ "$dry" = 1 ]; then
		printf '+'
		printf ' %q' "$@"
		printf '\n'
	else
		"$@"
	fi
}
# step NAME: the '==' line of a step, with the time it starts; the step
# before it ends there. step_table (on exit, so a failed build has one
# too) prints each step's seconds and the whole run's (task #2320).
release_t0=$(date +%s)
step_name=
step_t=$release_t0
step_rows=()
step() {
	local now
	now=$(date +%s)
	[ -n "$step_name" ] && step_rows+=("$((now - step_t))	$step_name")
	step_name=$1
	step_t=$now
	printf '== %s %s\n' "$(date +%H:%M:%S)" "$1" >&2
}
step_table() {
	local rc=$? now row
	# a subshell's exit (a background build) prints none; macOS's bash 3.2
	# has no BASHPID, so a child sh names this shell's process
	[ "$(exec sh -c 'echo "$PPID"')" = "$$" ] || return 0
	now=$(date +%s)
	[ -n "$step_name" ] && step_rows+=("$((now - step_t))	$step_name")
	step_name=
	{
		echo "== step times (s)$([ "$rc" != 0 ] && echo ", exit $rc")"
		for row in "${step_rows[@]}"; do
			printf '%6s  %s\n' "${row%%	*}" "${row#*	}"
		done
		printf '%6s  %s\n' "$((now - release_t0))" "total"
	} >&2
}
trap step_table EXIT

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"
# the version xo1 prints (compiler/cli/core VERSION)
version="${1:-v$(sed -n 's/^pub const VERSION = "\(.*\)"$/\1/p' compiler/cli/core/cli.xo)}"

# the version the release is named for must be the one xo prints and std
# names (gotchas/release-version-not-bumped.md: a 0.51 dry run at main built
# an xo that said 0.50.1): its leading v and any -suffix (v0.51.0-dry)
# dropped, it must equal compiler/cli/core VERSION, compiler/cli/servers
# XO_VERSION and std/VERSION; xo1's `xo version --json` is checked after it
# is built
want_version="${version#v}"
want_version="${want_version%%-*}"
src_cli="$(sed -n 's/^pub const VERSION = "\(.*\)"$/\1/p' compiler/cli/core/cli.xo)"
src_srv="$(sed -n 's/^pub const XO_VERSION = "\(.*\)"$/\1/p' compiler/cli/servers/servers.xo)"
src_std="$(tr -d '[:space:]' < std/VERSION)"
if [ "$src_cli" != "$want_version" ] || [ "$src_srv" != "$want_version" ] || [ "$src_std" != "$want_version" ]; then
	echo "release.sh: release $version wants version $want_version, but compiler/cli/core/cli.xo VERSION is '$src_cli', compiler/cli/servers/servers.xo XO_VERSION is '$src_srv' and std/VERSION is '$src_std'; bump all three in the release commit first" >&2
	exit 1
fi

if [ "$(uname -s)/$(uname -m)" != "Darwin/arm64" ]; then
	echo "release.sh: run on darwin/arm64 (the darwin xo1 is built by the host)" >&2
	exit 1
fi
if [ -n "$(git status --porcelain)" ] && [ "${XO_RELEASE_ALLOW_DIRTY:-}" != 1 ]; then
	echo "release.sh: the tree has changes; commit them (or set XO_RELEASE_ALLOW_DIRTY=1)" >&2
	exit 1
fi
if [ -d scripts/lead ] && [ "${XO_RELEASE_PRIVATE:-}" != 1 ]; then
	echo "release.sh: this is the private checkout; build from the published tree (publish.sh prepare, then scripts/release.sh in ../xo-publish) so xo version names a public commit, or set XO_RELEASE_PRIVATE=1 for a trial" >&2
	exit 1
fi
sign=1
if [ "${XO_RELEASE_UNSIGNED:-}" = 1 ]; then
	sign=0
elif [ -z "${XO_SIGN_ID:-}" ]; then
	echo "release.sh: set XO_SIGN_ID to the Developer ID Application identity (its SHA-1 from security find-identity -v -p codesigning), or XO_RELEASE_UNSIGNED=1 for a trial" >&2
	exit 1
elif [ "${XO_RELEASE_NO_NOTARIZE:-}" != 1 ] && [ -z "${XO_NOTARY_PROFILE:-}" ] && [ -z "${APPLE_API_KEY:-}" ]; then
	echo "release.sh: notarizing needs XO_NOTARY_PROFILE (xcrun notarytool store-credentials NAME, the owner) or APPLE_API_KEY, APPLE_API_KEY_ID, APPLE_API_ISSUER; XO_RELEASE_NO_NOTARIZE=1 signs only" >&2
	exit 1
elif [ "${XO_RELEASE_NO_NOTARIZE:-}" != 1 ] && [ -n "${XO_NOTARY_PROFILE:-}" ] &&
	! xcrun notarytool history --keychain-profile "$XO_NOTARY_PROFILE" > /dev/null 2>&1; then
	# before the build, not after it: 0.36.0's build ran about 40 minutes and
	# then stopped at notarizing because the profile was gone from the
	# keychain (gotchas/notary-profile-missing.md)
	echo "release.sh: the notary profile $XO_NOTARY_PROFILE does not work (xcrun notarytool history failed); the owner runs xcrun notarytool store-credentials $XO_NOTARY_PROFILE, or XO_RELEASE_NO_NOTARIZE=1 signs only" >&2
	exit 1
fi
win=${XO_RELEASE_WINDOWS:-native}
winarm=${XO_RELEASE_WINDOWS_ARM64:-0}
case $winarm in 0|1) ;; *) echo "release.sh: XO_RELEASE_WINDOWS_ARM64 is 0 (the default) or 1" >&2; exit 1 ;; esac
[ "$win" = 1 ] && win=native
case $win in native|llvm|0) ;; *) echo "release.sh: XO_RELEASE_WINDOWS is native (the default), llvm, or 0" >&2; exit 1 ;; esac
# win_sign ARGS...: scripts/sign-windows.sh, which reads the Azure
# settings (the environment, else $XO_AZURE_ENV or its default file) and
# the client secret (AZURE_CLIENT_SECRET, else the login keychain)
win_sign() {
	bash scripts/sign-windows.sh "$@"
}
winsign=0
if { [ "$win" != 0 ] || [ "$winarm" = 1 ]; } && [ "$sign" = 1 ] && [ "${XO_RELEASE_WIN_UNSIGNED:-}" != 1 ]; then
	winsign=1
	if ! win_sign --check-auth >&2; then
		echo "release.sh: Windows signing needs working Azure Artifact Signing credentials: the five AZURE_* settings (the environment or XO_AZURE_ENV's file) and the client secret (AZURE_CLIENT_SECRET or the keychain item xo-azure-signing), JSIGN_JAR and JAVA (code-signing.md \"Windows\"); XO_RELEASE_WIN_UNSIGNED=1 builds unsigned Windows executables" >&2
		exit 1
	fi
fi
if [ "$win" = llvm ]; then
	win_clang="${XO_WIN_CLANG:-}"
	if [ -z "$win_clang" ] || ! "$win_clang" --version >/dev/null 2>&1 || [ ! -x "$(dirname "$win_clang")/lld-link" ]; then
		echo "release.sh: XO_RELEASE_WINDOWS=llvm needs XO_WIN_CLANG, an upstream clang with lld-link beside it (LLVM 23.1.3 was measured)" >&2
		exit 1
	fi
	if [ ! -d "${XO_WINSYSROOT:-}/Windows Kits/10/Lib" ]; then
		echo "release.sh: XO_RELEASE_WINDOWS=llvm needs XO_WINSYSROOT, a Windows sysroot (xwin --accept-license splat --use-winsysroot-style --preserve-ms-arch-notation --output DIR)" >&2
		exit 1
	fi
fi
# the linux/arm64 race runtime and the linux sqlite objects build in
# scripts/docker-linux.sh's Linux: a Visor sandbox, or Docker (below)
race_reuse() { [ "${XO_RELEASE_RACE:-}" = reuse ] && [ -d "lib/xo/race/$1" ] && [ -f lib/xo/race/LICENSE.TXT ]; }
if [ ! -x "${VISOR_BIN:-$HOME/xo-lead/visor/bin/visor}" ] && ! command -v visor >/dev/null 2>&1 && ! docker info >/dev/null 2>&1; then
	echo "release.sh: no Visor, and Docker is not running: std/sqlite's linux objects (scripts/sqlite-prebuilt.sh) and the linux/arm64 race runtime (scripts/race-runtime.sh ... linux-arm64, unless XO_RELEASE_RACE=reuse) build in one of them; install Visor or start Docker" >&2
	exit 1
fi

dist="$repo/dist"
run rm -rf "$dist"
run mkdir -p "$dist"
unset XO_STD XO_RTPACK XO_CLI
# a release's inlined module must verify; no silent slower build
# (decision 0342)
export XO_INLINE_STRICT=1
# whole program builds: a separately compiled darwin build (decision 0388's
# default once std's variants are cached) carries a debug map (decision
# 0401) naming objects in the builder's back-end cache, under $HOME, which
# the path check below refuses (the 0.44.0 build's first try,
# gotchas/debug-map-names-cache-paths.md); a release must not depend on
# what the cache holds
export XO_SEPCOMP=0
# cold builds (lead, 2026-11-12, after 0.50.0's kit): no cache feeds a
# release binary. Every xo build here runs with the back-end, front-end,
# module check and binary caches off, and xobuild's host xo is built from
# the seed in an empty checkout cache rather than taken from a cached
# checkout build (a build from the shared cache once differed from a
# cache-off one; the cause was separate compilation, which XO_SEPCOMP=0
# above already rules out, but nothing a release ships should depend on
# what a cache holds). XO_RELEASE_WARM=1 keeps the caches (a dry run or a
# rehearsal).
if [ "${XO_RELEASE_WARM:-0}" != 1 ]; then
	export XO_BACKEND_CACHE=off XO_FE_CACHE=off XO_CHK_CACHE=off XO_BIN_CACHE=off
	if [ -z "${XO_CHECKOUT_CACHE:-}" ]; then
		XO_CHECKOUT_CACHE=$(mktemp -d "${TMPDIR:-/tmp}/xo-release-checkout.XXXXXX") || exit 1
		export XO_CHECKOUT_CACHE
	fi
fi
# the seed: an existing xo (decision 0215: no Go compiler to build one)
if [ -n "${XO_SEED:-}" ]; then
	host_xo="$XO_SEED"
elif [ "$dry" = 1 ]; then
	run go run ./scripts/xobuild
	host_xo='$(go run ./scripts/xobuild)'
else
	host_xo="$(go run ./scripts/xobuild)"
fi

# ThreadSanitizer's runtime for native --race (decision 0273 part 3) into
# the checkout's lib/xo/race, which layout copies: the host's dylib and
# linux/arm64's static archive (built in Docker), and FreeBSD's two
# static archives (cross built in Docker against a FreeBSD 14.5
# sysroot's headers, scripts/freebsd-sysroot.sh into the work directory
# unless XO_FREEBSDSYSROOT names one; task #1168, owner 2026-12-02, xw
# #589), which every archive carries since FreeBSD is only cross built
race_work="${XO_RELEASE_RACE_WORK:-${TMPDIR:-/tmp}/xo-release-race}"
race_plats="darwin-arm64 darwin-amd64 linux-arm64 freebsd-arm64 freebsd-amd64"
[ "$win" != 0 ] && race_plats="$race_plats windows-amd64"
for plat in $race_plats; do
	if race_reuse "$plat"; then
		step "race runtime $plat: kept lib/xo/race/$plat (XO_RELEASE_RACE=reuse)"
		continue
	fi
	step "race runtime $plat: scripts/race-runtime.sh (LLVM compiler-rt, several minutes)"
	if [ "$plat" = darwin-arm64 ]; then
		run bash scripts/race-runtime.sh "$race_work/$plat" "$repo" >&2
	elif [ "${plat%-*}" = freebsd ]; then
		fsr="${XO_FREEBSDSYSROOT:-$race_work/freebsd-sysroot-${plat#*-}}"
		if [ ! -f "$fsr/usr/include/pthread.h" ]; then
			run bash scripts/freebsd-sysroot.sh "${plat#*-}" "$fsr" >&2
		fi
		run env XO_FREEBSDSYSROOT="$fsr" bash scripts/race-runtime.sh "$race_work/$plat" "$repo" "$plat" >&2
	else
		run bash scripts/race-runtime.sh "$race_work/$plat" "$repo" "$plat" >&2
	fi
done

# std/sqlite's prebuilt objects (decision 0534 stage 2) into the
# checkout's lib/xo/sqlite, which layout copies: darwin's on the Mac, and
# windows/amd64's (no C runtime, Xo's PE linker) when XO_CLANG and
# XO_WINSYSROOT are set, and linux/arm64's and linux/amd64's in Docker
# (Debian's clang in the linux/arm64 image, --target for each; task #622:
# before 0.56.0 a linux archive compiled sqlite3.c on a std/sqlite
# program's first build)
sq_plats="darwin-arm64 darwin-amd64 linux-arm64 linux-amd64"
if [ -n "${XO_CLANG:-}" ] && [ -n "${XO_WINSYSROOT:-}" ]; then
	sq_plats="$sq_plats windows-amd64"
	# windows/arm64's too with its archive (decision 0569 stage 6)
	[ "$winarm" = 1 ] && sq_plats="$sq_plats windows-arm64"
elif [ "${XO_RELEASE_NO_WIN_SQLITE:-}" = 1 ] || [ "${XO_RELEASE_WINDOWS:-}" = 0 ]; then
	step "sqlite prebuilt: no windows-amd64 object (XO_RELEASE_NO_WIN_SQLITE=1 or no windows archive): a windows/amd64 std/sqlite build then needs clang, and release-verify.sh fails the windows archive without XO_VERIFY_NO_SQLITE=1"
else
	# a release without it shipped (0.51.1, the owner's Windows
	# evaluation, bug 24, task #244): this was a warning in a long log
	echo "release.sh: std/sqlite's prebuilt windows-amd64 object needs XO_CLANG and XO_WINSYSROOT (scripts/sqlite-prebuilt.sh); set them, or XO_RELEASE_NO_WIN_SQLITE=1 to release without it" >&2
	exit 1
fi
run bash scripts/sqlite-prebuilt.sh "$repo" "$host_xo" $sq_plats >&2

stage_of() { echo "$dist/xo-$version-${1%/*}-${1#*/}"; }

# the layout around bin/xo: lib/xo (the tracked files of std), the docs
layout() {
	local target=$1 stage
	stage=$(stage_of "$target")
	if [ "$dry" = 1 ]; then
		echo "+ layout $stage: lib/xo/std (git ls-files std), README.md, CHANGELOG.md, LICENSE, THIRD_PARTY_NOTICES, lib/xo/race/{${target%/*}-${target#*/},freebsd-arm64,freebsd-amd64} when built, lib/xo/sqlite/{${target%/*}-${target#*/},windows-amd64} when built, then scripts/release-licenses.sh (decision 0302)" >&2
		return
	fi
	mkdir -p "$stage/bin" "$stage/lib/xo"
	git ls-files -z std | rsync -a --from0 --files-from=- ./ "$stage/lib/xo/"
	# the zone database std/time embeds is std/tzdata/zoneinfo.zip, a
	# tracked file of std (decision 0094's addendum), copied above
	cp CHANGELOG.md LICENSE THIRD_PARTY_NOTICES "$stage/"
	# the archive's README: getting started for this archive
	# (scripts/release-readme.md, plain text that reads as Markdown too),
	# then the repository's README
	{
		sed -e "s/@VERSION@/$version/g" -e "s/@PLATFORM@/${target%/*}-${target#*/}/g" scripts/release-readme.md
		cat README.md
	} > "$stage/README.md"
	# ThreadSanitizer's runtime for native --race (decision 0273 part 3),
	# when scripts/race-runtime.sh built it for this target into the
	# checkout's lib/xo/race, with its license; and FreeBSD's in every
	# archive, since any host cross builds a FreeBSD --race program
	# (Xo's ELF linker, no C compiler; task #1168)
	local plat="${target%/*}-${target#*/}"
	for rp in "$plat" freebsd-arm64 freebsd-amd64; do
		if [ -d "lib/xo/race/$rp" ] && [ ! -d "$stage/lib/xo/race/$rp" ]; then
			mkdir -p "$stage/lib/xo/race"
			cp -R "lib/xo/race/$rp" "$stage/lib/xo/race/"
			cp lib/xo/race/LICENSE.TXT "$stage/lib/xo/race/"
		fi
	done
	# std/sqlite's binding (decision 0534 stage 2, compiler/cli/bind
	# std_key: named by std relative paths and the header's bytes), so a
	# build binds the header with no clang; sqlite-prebuilt.sh wrote it
	mkdir -p "$stage/lib/xo/std/native/.xo/cbind"
	cp std/native/.xo/cbind/c_xo_sqlite_*.xo std/native/.xo/cbind/c_xo_sqlite_*.c "$stage/lib/xo/std/native/.xo/cbind/"
	# std/sqlite's prebuilt objects (decision 0534 stage 2): this
	# target's, and windows/amd64's (and windows/arm64's with its archive)
	# in every archive, since any host cross builds them with no C compiler
	for sq in "$plat" windows-amd64 $([ "$winarm" = 1 ] && echo windows-arm64); do
		if [ -d "lib/xo/sqlite/$sq" ] && [ ! -d "$stage/lib/xo/sqlite/$sq" ]; then
			mkdir -p "$stage/lib/xo/sqlite"
			cp -R "lib/xo/sqlite/$sq" "$stage/lib/xo/sqlite/"
		fi
	done
	# every [binary] item's license file beside what was staged (decision
	# 0302, point 4)
	scripts/release-licenses.sh "$stage" || exit 1
}

targets="darwin/arm64 darwin/amd64 linux/arm64 linux/amd64"
[ "$win" != 0 ] && targets="$targets windows/amd64"
[ "$winarm" = 1 ] && targets="$targets windows/arm64"
for target in $targets; do
	layout "$target"
done

# xo built for wasip1/wasm (decision 0405), shipped with XO_RELEASE_WASI=1
# once its module loads (a function over V8's 7,654,321 bytes did not
# until Lang 1's wide values): a launcher for Node, the runner it uses,
# std, and the docs. No race runtime, no stdstore here
# (a WASI build uses a release's stores from the native archives' build
# only through the whole program build; see the decision's Consequences).
wasi=${XO_RELEASE_WASI:-0}
layout_wasi() {
	local stage
	stage=$(stage_of wasip1/wasm)
	if [ "$dry" = 1 ]; then
		echo "+ layout $stage: bin/xo.wasm (xo1 build --targets=wasip1/wasm compiler/xo), bin/xo (Node launcher), lib/xo/wasi/run.mjs, lib/xo/std, docs" >&2
		return
	fi
	mkdir -p "$stage/bin" "$stage/lib/xo/wasi"
	git ls-files -z std | rsync -a --from0 --files-from=- ./ "$stage/lib/xo/"
	cp compiler/wasm/run.mjs "$stage/lib/xo/wasi/run.mjs"
	cat > "$stage/bin/xo" <<'LAUNCH'
#!/bin/sh
# xo built for WASI preview1, run by Node (decision 0405): `bin/xo build ...`
here=$(cd "$(dirname "$0")" && pwd)
XO_STD=${XO_STD:-$here/../lib/xo/std} exec node --no-warnings "$here/../lib/xo/wasi/run.mjs" "$here/xo.wasm" "$@"
LAUNCH
	chmod +x "$stage/bin/xo"
	cp CHANGELOG.md LICENSE THIRD_PARTY_NOTICES "$stage/"
	{
		sed -e "s/@VERSION@/$version/g" -e "s/@PLATFORM@/wasip1-wasm/g" scripts/release-readme.md
		cat README.md
	} > "$stage/README.md"
}
[ "$wasi" = 1 ] && layout_wasi
darwin=$(stage_of darwin/arm64)
darwin_amd64=$(stage_of darwin/amd64)
linux_arm64=$(stage_of linux/arm64)
linux_amd64=$(stage_of linux/amd64)

# the provenance stamps (decision 0264): this tree's commit, source key,
# and code generation key, the same for every target
stamp=()
if [ "$dry" = 1 ]; then
	stamp=(--stamp 'XO_COMMIT=...' --stamp 'XO_SOURCE_KEY=...')
else
	while IFS= read -r a; do stamp+=("$a"); done < <(go run ./scripts/xobuild --stamp-args="$host_xo")
	[ ${#stamp[@]} -gt 0 ] || { echo "release.sh: no provenance stamp (go run ./scripts/xobuild --stamp-args)" >&2; exit 1; }
fi

step "darwin/arm64: the seed builds xo1"
run "$host_xo" build --backend=arm64 --std="$repo/std" "${stamp[@]}" -o "$darwin/bin/xo" compiler/xo >&2
xo1="$darwin/bin/xo"
run "$xo1" version >&2
# the compiler builds below need only xo1, so they run at once (task
# #2320): xo1 builds the shipped darwin/arm64 xo again and cross builds
# the other targets' xo. A cross build's xo is the same whether the xo
# that builds it was built by the seed or by itself (the fixed point;
# release.sh compares nothing here, the archives' SHA256SUMS against a
# serial build's showed it, task #2320). Each build's output is in
# $plog/K.log, printed in start order once all end;
# XO_RELEASE_SERIAL=1 runs them one after another.
plog=$(mktemp -d "${TMPDIR:-/tmp}/xo-release-builds.XXXXXX")
par_names=()
par_pids=()
# par NAME CMD...: CMD, in the background unless XO_RELEASE_SERIAL=1; its
# output, seconds and exit status in $plog/K.{log,time,rc}
par() {
	local k=${#par_names[@]}
	par_names+=("$1")
	if [ "${XO_RELEASE_SERIAL:-}" = 1 ]; then
		par_one "$k" "$@"
		par_pids+=(0)
	else
		par_one "$k" "$@" &
		par_pids+=($!)
	fi
}
par_one() {
	local k=$1 name=$2 t rc=0
	shift 2
	t=$(date +%s)
	echo "== $(date +%H:%M:%S) $name" > "$plog/$k.log"
	"$@" >> "$plog/$k.log" 2>&1 || rc=$?
	echo "$(($(date +%s) - t))" > "$plog/$k.time"
	echo "$rc" > "$plog/$k.rc"
}
# win_llvm_build: windows/amd64's xo with the LLVM backend
# (bench/results/windows-2026-10-12.md, "xo1 built by Xo for Windows")
win_llvm_build() {
	XO_CLANG="$win_clang" XO_AR="$(dirname "$win_clang")/llvm-ar" XO_WINSYSROOT="$XO_WINSYSROOT" 		XO_LLVM_SPLIT="${XO_RELEASE_WIN_SPLIT:-16}" XO_LLVM_LTO="${XO_RELEASE_WIN_LTO:-thin}" 		XO_LLVM_JOBS="${XO_RELEASE_WIN_JOBS:-4}" XO_LLVM_OPT=O2 		run "$xo1" build --backend=llvm "${stamp[@]}" --targets=windows/amd64 		-o "$(stage_of windows/amd64)/bin/xo.exe" compiler/xo
}
step "compiler builds from xo1, at once"
# the seed that built xo1 may predate --trimpath (decision 0354's addendum):
# xo1 builds the shipped darwin/arm64 xo again, so no binary of the release
# carries the paths of this checkout or of the home directory
par "darwin-arm64: xo1 builds xo again (--trimpath, on by default)" \
	run "$xo1" build --backend=arm64 --std="$repo/std" "${stamp[@]}" -o "$darwin/bin/xo.next" compiler/xo
par "linux-arm64: xo1 cross builds xo (compiler/macho's ELF link, no cc)" \
	run "$xo1" build --backend=arm64 "${stamp[@]}" --target=linux/arm64 --ld=macho -o "$linux_arm64/bin/xo" compiler/xo
par "darwin-amd64: xo1 cross builds xo with the amd64 backend" \
	run "$xo1" build --backend=amd64 "${stamp[@]}" --target=darwin/amd64 -o "$darwin_amd64/bin/xo" compiler/xo
par "linux-amd64: xo1 cross builds xo with the amd64 backend (compiler/macho's ELF link, no cc)" \
	run "$xo1" build --backend=amd64 "${stamp[@]}" --targets=linux/amd64 -o "$linux_amd64/bin/xo" compiler/xo
if [ "$win" = native ]; then
	par "windows-amd64: xo1 cross builds xo with the amd64 backend and Xo's PE linker" \
		run "$xo1" build --backend=amd64 "${stamp[@]}" --targets=windows/amd64 -o "$(stage_of windows/amd64)/bin/xo.exe" compiler/xo
elif [ "$win" = llvm ]; then
	par "windows-amd64: xo1 cross builds xo with the LLVM backend" win_llvm_build
fi
if [ "$winarm" = 1 ]; then
	par "windows-arm64: xo1 cross builds xo with the arm64 backend and Xo's PE linker (decision 0569)" \
		run "$xo1" build --backend=arm64 "${stamp[@]}" --targets=windows/arm64 -o "$(stage_of windows/arm64)/bin/xo.exe" compiler/xo
fi
if [ "$wasi" = 1 ]; then
	par "wasip1-wasm: xo1 builds xo for WASI (decision 0405)" \
		run "$xo1" build "${stamp[@]}" --targets=wasip1/wasm -o "$(stage_of wasip1/wasm)/bin/xo.wasm" compiler/xo
fi
par_failed=()
for k in "${!par_names[@]}"; do
	[ "${par_pids[$k]}" = 0 ] || wait "${par_pids[$k]}" || true
done
# the group's row, then each build's
step_rows+=("$(($(date +%s) - step_t))	$step_name")
step_name=
step_t=$(date +%s)
for k in "${!par_names[@]}"; do
	[ "$(cat "$plog/$k.rc" 2>/dev/null)" = 0 ] || par_failed+=("${par_names[$k]}")
	cat "$plog/$k.log" >&2
	step_rows+=("$(cat "$plog/$k.time" 2>/dev/null || echo '?')	  ${par_names[$k]}")
done
rm -rf "${plog:?}"
if [ ${#par_failed[@]} -gt 0 ]; then
	printf 'release.sh: the build failed: %s\n' "${par_failed[@]}" >&2
	exit 1
fi
run mv "$darwin/bin/xo.next" "$darwin/bin/xo"
xo1="$darwin/bin/xo"
if [ "$dry" != 1 ]; then
	built_version="$("$xo1" version --json | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')"
	if [ "$built_version" != "$want_version" ]; then
		echo "release.sh: the built xo says version '$built_version', release $version wants $want_version" >&2
		exit 1
	fi
fi
# no runtime packs since decision 0234: a program has no C runtime

# no executable of the release holds the path of this checkout or of the
# home directory (the build information's dir, the DWARF directories)
if [ "$dry" != 1 ]; then
	trim_check=("$darwin/bin/xo" "$darwin_amd64/bin/xo" "$linux_arm64/bin/xo" "$linux_amd64/bin/xo")
	[ "$win" != 0 ] && trim_check+=("$(stage_of windows/amd64)/bin/xo.exe")
	[ "$winarm" = 1 ] && trim_check+=("$(stage_of windows/arm64)/bin/xo.exe")
	for f in "${trim_check[@]}"; do
		for p in "$repo" "$HOME"; do
			if grep -aqF -- "$p" "$f"; then
				echo "release.sh: $f holds the path $p (--trimpath)" >&2
				exit 1
			fi
		done
	done
fi

# decision 0388: std's prebuilt stores for the targets that have a store
# adapter (Mach-O and ELF arm64, COFF amd64 and, with
# XO_RELEASE_WINDOWS_ARM64=1, COFF arm64, with its PDB parts beside the
# store), both concurrency variants, built by the
# release's xo from the staged std into lib/xo/stdstore with the code
# generation key they belong to, so a user's first separately compiled
# build skips building them (compiler/xo stdcache.xo std_released)
# Off by default (2026-10-28): the stores roughly double an archive
# (about 8.5 MB gzipped per darwin store, 11.3 per linux store, two
# variants each), and a user's first build makes them in the background
# instead (stdcache.xo std_variant_peek), going whole program meanwhile.
# XO_RELEASE_STDSTORES=1 ships them.
if [ "${XO_RELEASE_STDSTORES:-0}" != 1 ]; then
	echo "+ lib/xo/stdstore: not shipped (XO_RELEASE_STDSTORES=1 ships them)" >&2
elif [ "$dry" = 1 ]; then
	echo "+ lib/xo/stdstore/{darwin,linux}-arm64-conc{0,1}.{store,stdf,id}, windows-amd64-conc{0,1}.{store,store.pdb,stdf,id}$([ "$winarm" = 1 ] && echo ", windows-arm64-conc{0,1}.{store,store.pdb,stdf,id}"): $xo1 dev stdcache --target=darwin/arm64|linux/arm64|windows/amd64 --conc=0|1" >&2
else
	codegen="" driver=""
	for a in "${stamp[@]}"; do
		case "$a" in XO_CODEGEN_KEY=*) codegen="${a#XO_CODEGEN_KEY=}" ;; XO_DRIVER_KEY=*) driver="${a#XO_DRIVER_KEY=}" ;; esac
	done
	[ -n "$codegen" ] || { echo "release.sh: no XO_CODEGEN_KEY in the stamps: no std stores" >&2; exit 1; }
	st_targets="darwin/arm64 linux/arm64 windows/amd64"
	[ "$winarm" = 1 ] && st_targets="$st_targets windows/arm64"
	for st_t in $st_targets; do
		st=$(stage_of "$st_t")
		name="${st_t%/*}-${st_t#*/}"
		mkdir -p "$st/lib/xo/stdstore"
		sc=$(mktemp -d)
		for c in 0 1; do
			# its own empty cache directory: the store is made in it, so the
			# cache is on for this one command
			paths=$(XO_STD="$st/lib/xo/std" XO_BACKEND_CACHE=on XO_BACKEND_CACHE_DIR="$sc/cache" "$xo1" dev stdcache --conc=$c --target="$st_t") ||
				{ echo "release.sh: no std store for $st_t conc$c" >&2; exit 1; }
			cp "$(echo "$paths" | sed -n 1p)" "$st/lib/xo/stdstore/$name-conc$c.store"
			# windows: the store's PDB parts beside it (pe_link reads
			# STORE.pdb)
			if [ -f "$(echo "$paths" | sed -n 1p).pdb" ]; then
				cp "$(echo "$paths" | sed -n 1p).pdb" "$st/lib/xo/stdstore/$name-conc$c.store.pdb"
			fi
			cp "$(echo "$paths" | sed -n 2p)" "$st/lib/xo/stdstore/$name-conc$c.stdf"
			# the identity std_released compares (stdcache.xo std_release_id)
			if [ -n "$driver" ]; then printf '%s\n%s\n' "$codegen" "$driver"; else printf '%s\n' "$codegen"; fi > "$st/lib/xo/stdstore/$name-conc$c.id"
		done
		rm -rf "${sc:?}"
	done
fi

# sign the darwin executables with the Developer ID and notarize them in
# one submission, before they are archived
if [ "$sign" = 1 ]; then
	signed=()
	for st in "$darwin" "$darwin_amd64"; do
		signed+=("$st/bin/xo")
		for d in "$st"/lib/xo/race/darwin-*/*.dylib; do
			[ -e "$d" ] && signed+=("$d")
		done
	done
	notarize=--notarize
	[ "${XO_RELEASE_NO_NOTARIZE:-}" = 1 ] && notarize=
	step "darwin: sign ${#signed[@]} files${notarize:+ and notarize them}"
	XO_SIGN_IDENTITY="$XO_SIGN_ID" run bash scripts/sign-macos.sh $notarize "${signed[@]}" >&2
fi
# sign the windows executables (Authenticode, RFC 3161 timestamp), before
# they are archived; sign-windows.sh checks each signature it made
if [ "$winsign" = 1 ]; then
	wsigned=()
	[ "$win" != 0 ] && wsigned+=("$(stage_of windows/amd64)/bin/xo.exe")
	[ "$winarm" = 1 ] && wsigned+=("$(stage_of windows/arm64)/bin/xo.exe")
	if [ ${#wsigned[@]} -gt 0 ]; then
		step "windows: sign ${#wsigned[@]} executables, bin/xo.exe of each windows archive (Azure Artifact Signing)"
		run win_sign "${wsigned[@]}" >&2
	fi
fi

[ "$wasi" = 1 ] && targets="$targets wasip1/wasm"
# no file of any archive holds this checkout's or the home directory's
# path, not only the executables: the 0.44.0 build's prebuilt SQLite
# objects named the checkout in their DWARF (gotchas/debug-map-names-cache-paths.md)
if [ "$dry" != 1 ]; then
	for target in $targets; do
		for p in "$repo" "$HOME"; do
			if hit=$(grep -rlaF -- "$p" "$(stage_of "$target")"); then
				echo "release.sh: these files hold the path $p:" >&2
				echo "$hit" >&2
				exit 1
			fi
		done
	done
fi
for target in $targets; do
	stage=$(stage_of "$target")
	run go run ./scripts/disttar -o "$stage.tar.gz" "$stage"
done
if [ "$dry" = 1 ]; then
	echo "+ SHA256SUMS of $dist/*.tar.gz" >&2
	exit 0
fi
(cd "$dist" && shasum -a 256 ./*.tar.gz | sed 's| \./| |' >SHA256SUMS)
cat "$dist/SHA256SUMS"

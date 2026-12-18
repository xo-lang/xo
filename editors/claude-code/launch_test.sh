#!/bin/sh
# launch_test.sh: the xo-lsp launcher (xo-lsp/launch/xo-lsp) against a
# fake xo in a scratch git checkout (task #2464). It starts the first xo
# of XO_LSP_XO, bin/xo, .tools/bin/xo; writes nothing but the server's own
# output to stdout; names the xo it started on stderr; and warns when
# bin/xo was built from a commit whose compiler/ or std/ differs from
# HEAD's, not when only other files changed. Prints PASS or FAIL per case;
# exit 1 on any FAIL.
here=$(cd "$(dirname "$0")" && pwd)
launcher=$here/xo-lsp/launch/xo-lsp
T=$(mktemp -d "${TMPDIR:-/tmp}/xo-lsp-launch.XXXXXX") || exit 1
trap 'rm -rf "$T"' EXIT
fails=0

# fake XO COMMIT: an xo whose version names COMMIT and whose lsp prints its
# own path to stdout
fake() {
	mkdir -p "$(dirname "$1")"
	cat >"$1" <<EOF
#!/bin/sh
case \$1 in
version) echo '{"version":"0.0.1","goos":"x","goarch":"y","commit":"$2","dirty":false}' ;;
lsp) echo "lsp of $1" ;;
esac
EOF
	chmod +x "$1"
}

# run NAME WANT_STDOUT WANT_STDERR_GREP NO_STDERR_GREP [ENV...]
run() {
	name=$1 want=$2 has=$3 hasnot=$4
	shift 4
	# the caller's XO_LSP_XO (an agent's environment sets one) is cleared:
	# a case that wants one passes it
	out=$(env -u XO_LSP_XO "$@" CLAUDE_PROJECT_DIR="$P" sh "$launcher" 2>"$T/err" </dev/null)
	ok=1
	[ "$out" = "$want" ] || ok=0
	[ -z "$has" ] || grep -q -- "$has" "$T/err" || ok=0
	[ -z "$hasnot" ] || ! grep -q -- "$hasnot" "$T/err" || ok=0
	if [ $ok = 1 ]; then
		echo "PASS $name"
	else
		echo "FAIL $name: stdout '$out' (want '$want'), stderr:"
		sed 's/^/    /' "$T/err"
		fails=1
	fi
}

P=$T/proj
mkdir -p "$P/compiler" "$P/docs"
git -C "$P" init -q
git -C "$P" config user.email t@example.com
git -C "$P" config user.name t
echo a >"$P/compiler/x.xo"
echo a >"$P/docs/x.md"
git -C "$P" add -A
git -C "$P" commit -q -m a
A=$(git -C "$P" rev-parse HEAD)
fake "$P/bin/xo" "$A"

run "bin/xo at HEAD: started and named, no warning" "lsp of $P/bin/xo" "xo-lsp: $P/bin/xo (xo 0.0.1, commit $(printf '%.10s' "$A"))" "warning"

echo b >"$P/docs/x.md"
git -C "$P" commit -q -am docs
run "only docs changed since the build: no warning" "lsp of $P/bin/xo" "xo-lsp: $P/bin/xo" "warning"

echo b >"$P/compiler/x.xo"
git -C "$P" commit -q -am compiler
run "compiler/ changed since the build: a warning" "lsp of $P/bin/xo" "warning: $P/bin/xo was built at $(printf '%.10s' "$A")" ""

fake "$T/other/xo" "$A"
run "XO_LSP_XO first, no stale check of it" "lsp of $T/other/xo" "xo-lsp: $T/other/xo" "warning" XO_LSP_XO="$T/other/xo"

fake "$P/bin/xo" "0123456789abcdef0123456789abcdef01234567"
run "a commit the checkout does not have: no warning" "lsp of $P/bin/xo" "commit 0123456789" "warning"

rm -f "$P/bin/xo"
fake "$P/.tools/bin/xo" "$A"
run ".tools/bin/xo when there is no bin/xo" "lsp of $P/.tools/bin/xo" "xo-lsp: $P/.tools/bin/xo" "warning"

exit $fails

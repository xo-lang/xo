#!/bin/bash
# check-proxy.sh [--proxy=URL] MODULE...: every version a module's @v/list
# names on the proxy must serve its .mod, or a proxy client that resolves
# @latest to it gets a 404 (task #1242: aws/service/s3's list named v0.3.0
# to v0.5.0 for weeks with no files). Prints each missing version and
# exits 1 when there is one; needs only curl.
#
#   scripts/modservices/check-proxy.sh github.com/xo-lang/aws/service/s3
#
# MODULE is a module path. Upper case letters are escaped as the proxy
# protocol says (!x for X).
set -u
proxy=https://proxy.xolang.org
mods=()
for a in "$@"; do
  case $a in
    --proxy=*) proxy=${a#--proxy=} ;;
    -*) echo "check-proxy.sh: unknown flag $a" >&2; exit 2 ;;
    *) mods+=("$a") ;;
  esac
done
if [ ${#mods[@]} -eq 0 ]; then
  echo "usage: check-proxy.sh [--proxy=URL] MODULE..." >&2
  exit 2
fi
esc() { printf '%s' "$1" | sed -E 's/([A-Z])/!\1/g' | tr 'A-Z' 'a-z'; }
bad=0
for m in "${mods[@]}"; do
  e=$(esc "$m")
  list=$(curl -sf "$proxy/$e/@v/list") || { echo "$m: @v/list unreadable"; bad=1; continue; }
  n=0
  for v in $list; do
    n=$((n + 1))
    code=$(curl -s -o /dev/null -w '%{http_code}' "$proxy/$e/@v/$(esc "$v").mod")
    if [ "$code" != 200 ]; then
      echo "$m@$v: .mod $code"
      bad=1
    fi
  done
  echo "$m: $n listed"
done
exit $bad

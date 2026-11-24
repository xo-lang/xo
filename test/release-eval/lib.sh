# Sourced by the stages that time a program or show a hex case: what the
# owner's darwin scripts did with BSD tools, on Linux too (task #875).

# rtime CMD...: runs CMD; its stderr, then BSD `time -l`'s two lines the
# stages read: "S real ..." (seconds) and "B maximum resident set size"
# (bytes). Exits with CMD's status.
rtime() {
  if [ "$(uname)" = Darwin ]; then
    /usr/bin/time -l "$@"
    return
  fi
  local f rc
  f=$(mktemp)
  /usr/bin/time -f '%e real\n%M kb' -o "$f" "$@"
  rc=$?
  awk '/ real$/ {print "        " $1 " real         0.00 user"} / kb$/ {print $1 * 1024 "  maximum resident set size"}' "$f" >&2
  rm -f "$f"
  return $rc
}

# unhex: hex digits on stdin to their bytes (xxd -r -p, which Debian's
# hosts lack)
unhex() { perl -ne 's/[^0-9a-fA-F]//g; print pack("H*", $_)'; }

# guard.sh: one model run at a time under a memory watchdog (sourced by
# the run scripts of bench/results/qwen35-moe-*.md and
# qwen3-lowbit-experts-*.md; task #952). POSIX sh.
#
#   . bench/qwen-lowbit/guard.sh
#   guard_run TAG OUT SECONDS CMD ARG...
#
# CMD is the model's binary, or `env VAR=VALUE ... BINARY ARGS`: it is
# started through exec only (perl, then env, then the binary), so
# the process id the watchdog holds IS the model's. Never put a program
# that forks its child in that chain (/usr/bin/time, a shell function, a
# pipeline): the id is then the wrapper's, a kill stops the wrapper and
# the model runs on with no parent (the Mac's panic of 2026-11-25,
# knowledgebase/gotchas/watchdog-kills-time-not-model.md).
#
# The run is stopped when free memory (the lower of memory_pressure's
# free share and vm_stat's free, inactive and speculative pages) is under
# GUARD_MIN_FREE_GB (15) or swap used has grown by over
# GUARD_MAX_SWAP_MB (1024) since it started, or when it has run over
# SECONDS; it is sent TERM, and KILL 3 s later if it is still there (a
# model in a GPU run went on through TERM). After a stop, and whenever a
# model process is found alive where none should be, the SCRIPT ends (exit
# 1): no next run starts on top of one that may still hold memory.
#
# GUARD_NAMES: an extended regex of the model binaries' base names
# (default: qNNNmg, gNNNmg, qserve35).
# Prints one line: TAG (lowest free N GB, swap growth N MB, peak rss N
# GiB[, peak footprint N GiB][, STOPPED: why]). rss is not a Metal
# program's footprint (its GPU buffers are not in it): the footprint is
# the model's own `peak footprint N MB` line, which examples/llm/metal's
# runs print at their end (xg_peak_footprint), read from OUT. A run that
# was stopped did not print it.

guard_alive() {
  ps -axo comm | grep -cE "/(${GUARD_NAMES:-[qg][0-9]+mg|qserve35})\$"
}

guard_free_gb() {
  a=$(memory_pressure 2>/dev/null | awk '/free percentage/{gsub("%","",$5); print int($5 * 103 / 100)}')
  b=$(vm_stat | awk '/page size of/{ps=$8} /Pages free/{f=$3} /Pages inactive/{i=$3} /Pages speculative/{s=$3} END{print int((f+i+s)*ps/1073741824)}')
  if [ -n "$a" ] && [ -n "$b" ] && [ "$b" -lt "$a" ]; then echo "$b"; else echo "$a"; fi
}

guard_swap_mb() {
  sysctl -n vm.swapusage | awk '{u=$6; sub("M","",u); print int(u)}'
}

# Waits up to $1 seconds for no model process to be alive; 0 when none is.
guard_gone() {
  n=$1
  while [ "$n" -gt 0 ]; do
    [ "$(guard_alive)" = 0 ] && return 0
    perl -e 'select(undef,undef,undef,1)'
    n=$((n - 1))
  done
  [ "$(guard_alive)" = 0 ]
}

guard_run() {
  g_tag=$1; g_out=$2; g_secs=$3; shift 3
  if [ "$(guard_alive)" != 0 ]; then
    echo "GUARD: a model process is alive before $g_tag: not starting, the script ends"
    exit 1
  fi
  g_s0=$(guard_swap_mb)
  perl -e 'exec @ARGV or die "exec: $!"' "$@" > "$g_out" 2>&1 &
  g_pid=$!
  trap 'kill -KILL $g_pid 2>/dev/null' EXIT
  g_low=999; g_smax=0; g_peak=0; g_why=""; g_t=0
  while kill -0 $g_pid 2>/dev/null; do
    perl -e 'select(undef,undef,undef,2)'
    g_f=$(guard_free_gb)
    g_g=$(( $(guard_swap_mb) - g_s0 ))
    g_r=$(ps -o rss= -p $g_pid 2>/dev/null | awk '{print int($1)}')
    [ -n "$g_r" ] && [ "$g_r" -gt "$g_peak" ] && g_peak=$g_r
    [ "$g_g" -gt "$g_smax" ] && g_smax=$g_g
    [ -n "$g_f" ] && [ "$g_f" -lt "$g_low" ] && g_low=$g_f
    if [ -n "$g_f" ] && [ "$g_f" -lt "${GUARD_MIN_FREE_GB:-15}" ]; then g_why="free memory $g_f GB, under ${GUARD_MIN_FREE_GB:-15}"; fi
    if [ "$g_g" -gt "${GUARD_MAX_SWAP_MB:-1024}" ]; then g_why="swap grew by $g_g MB"; fi
    g_t=$((g_t + 2))
    if [ "$g_t" -gt "$g_secs" ]; then g_why="ran over $g_secs s"; fi
    if [ -n "$g_why" ]; then
      # (TERM, then KILL: an Xo program in a GPU run went on through TERM
      # for seconds, d952, and a model that is to be stopped holds memory)
      kill -TERM $g_pid 2>/dev/null
      g_w=0
      while kill -0 $g_pid 2>/dev/null && [ $g_w -lt 3 ]; do
        perl -e 'select(undef,undef,undef,1)'
        g_w=$((g_w + 1))
      done
      kill -KILL $g_pid 2>/dev/null
      break
    fi
  done
  wait $g_pid 2>/dev/null
  trap - EXIT
  # (the model's own last word on its footprint, when it ended by itself: task #953)
  g_fp=$(awk '/^peak footprint [0-9]+ MB/{v=$3} END{if (v != "") printf "%.1f", v/1024}' "$g_out" 2>/dev/null)
  echo "$g_tag (lowest free $g_low GB, swap growth $g_smax MB, peak rss $(awk -v k="$g_peak" 'BEGIN{printf "%.1f", k/1048576}') GiB${g_fp:+, peak footprint $g_fp GiB}${g_why:+, STOPPED: $g_why})"
  if [ -n "$g_why" ]; then
    if guard_gone 10; then
      echo "GUARD: the run was stopped and its process is gone; the script ends"
    else
      echo "GUARD: the run was stopped but a model process is STILL ALIVE; the script ends (find it with: ps -axo pid,rss,comm)"
    fi
    exit 1
  fi
  if ! guard_gone 10; then
    echo "GUARD: a model process is alive after $g_tag ended; the script ends"
    exit 1
  fi
}

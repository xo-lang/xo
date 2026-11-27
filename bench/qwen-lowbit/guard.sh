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
# GiB[, peak footprint N GiB], load N, others N% CPU[, over 200% in K of N samples, mean M%][, TIMING VOID: ...][, STOPPED: why]). rss
# is not a Metal program's footprint (its GPU buffers count in rss only
# while they are resident): the footprint is the model's own `peak
# footprint N MB` line, which examples/llm/metal's runs print at their
# end (xg_peak_footprint), read from OUT. A run that was stopped did not
# print it. TIMING VOID: the peak rss was under GUARD_MIN_RSS_PCT (95)
# percent of the footprint, so the weights were paged in at each use
# and the run's speed is not the engine's (its tokens are still right).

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
# (every variable here is g_ or guard_: the file is sourced, and a caller's own n was once overwritten by this one)
guard_gone() {
  g_left=$1
  while [ "$g_left" -gt 0 ]; do
    [ "$(guard_alive)" = 0 ] && return 0
    perl -e 'select(undef,undef,undef,1)'
    g_left=$((g_left - 1))
  done
  [ "$(guard_alive)" = 0 ]
}

# How many other heavy jobs run on the machine: GUARD_JOBS's word (a command), or 0.
guard_jobs() {
  if [ -n "${GUARD_JOBS:-}" ]; then sh -c "$GUARD_JOBS" 2>/dev/null | awk 'NR==1{printf "%d", $1}'; else echo 0; fi
}

# The pool for a run (owner, 2026-11-26, xw #431): the large one ($1) when no other heavy job runs on the machine
# (GUARD_JOBS says 0), the small one ($2) beside another job or when GUARD_JOBS is not set (nothing is known
# then). The large pools are run under a job tree line of 60 GB, the small under 56.
guard_pool() {
  if [ -n "${GUARD_JOBS:-}" ] && [ "$(guard_jobs)" = 0 ]; then echo "$1"; else echo "$2"; fi
}

# The footprint a run printed, in GiB: the last "peak footprint N MB" of FILE (N in MiB), wherever in a line it
# stands; nothing when the run printed none.
guard_footprint() {
  awk '{ if (match($0, /peak footprint [0-9]+ MB/)) { split(substr($0, RSTART, RLENGTH), g_a, " "); g_v = g_a[3] } } END{if (g_v != "") printf "%.1f", g_v/1024}' "$1" 2>/dev/null
}

# The GPU buffers' resident share from a `vmmap --summary` text FILE: "PCT SWAPPED_KB" over its IOAccelerator
# rows (size, resident, dirty, swapped are the first four sizes of a row), then the resident KB; nothing when it
# has no such row.
guard_gpu_share() {
  awk 'function kb(v,  n) { n = v + 0; if (v ~ /G$/) return n * 1048576; if (v ~ /M$/) return n * 1024; if (v ~ /T$/) return n * 1073741824; return n }
    /^IOAccelerator/ { for (i = 2; i <= NF; i++) if ($i ~ /^[0-9.]+[KMGT]$/) { sz += kb($i); rs += kb($(i + 1)); sw += kb($(i + 3)); break } }
    END { if (sz > 0) printf "%d %d %d", rs / sz * 100, sw, rs }' "$1" 2>/dev/null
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
  g_low=999; g_smax=0; g_peak=0; g_why=""; g_t=0; g_load=0; g_cpu=0; g_vm=0; g_cn=0; g_cover=0; g_csum=0
  g_j0=$(guard_jobs)
  while kill -0 $g_pid 2>/dev/null; do
    perl -e 'select(undef,undef,undef,2)'
    # (GUARD_VMMAP_AT: a pattern of the run's output, the lines it prints where it waits outside its timed parts
    # (the Inkling engine with XO_INK_HOLD_MS: "hold: loaded" before the prompt's clock, "hold: done" after its
    # last line); at each a vmmap --summary of the run's own process is kept beside its output for the
    # residency check below. vmmap stops the process while it looks: never inside a timed part.)
    if [ -n "${GUARD_VMMAP_AT:-}" ]; then
      g_vn=$(grep -c "$GUARD_VMMAP_AT" "$g_out" 2>/dev/null)
      if [ "${g_vn:-0}" -gt "$g_vm" ]; then
        g_vm=$g_vn
        ${GUARD_VMMAP_CMD:-vmmap --summary} $g_pid > "$g_out.vmmap.$g_vm" 2>&1
      fi
    fi
    g_f=$(guard_free_gb)
    g_g=$(( $(guard_swap_mb) - g_s0 ))
    g_r=$(ps -o rss= -p $g_pid 2>/dev/null | awk '{print int($1)}')
    [ -n "$g_r" ] && [ "$g_r" -gt "$g_peak" ] && g_peak=$g_r
    [ "$g_g" -gt "$g_smax" ] && g_smax=$g_g
    [ -n "$g_f" ] && [ "$g_f" -lt "$g_low" ] && g_low=$g_f
    g_l=$(sysctl -n vm.loadavg 2>/dev/null | awk '{printf "%d", $2 * 100}')
    [ -n "$g_l" ] && [ "$g_l" -gt "$g_load" ] && g_load=$g_l
    # (GUARD_OTHER_CMD: a command that prints the other processes' summed CPU percent in place of ps, for the
    # test of the rule below)
    if [ -n "${GUARD_OTHER_CMD:-}" ]; then
      g_c=$($GUARD_OTHER_CMD 2>/dev/null)
    else
      g_c=$(ps -axo pid=,ppid=,pcpu= 2>/dev/null | awk -v me="$g_pid" -v sh="$$" '$1 != me && $1 != sh && $2 != sh && $1 != 0 {c += $3} END{printf "%d", c}')
    fi
    [ -n "$g_c" ] && [ "$g_c" -gt "$g_cpu" ] && g_cpu=$g_c
    # (the samples, those over the line and their sum, for the sustained-load rule)
    if [ -n "$g_c" ]; then
      g_cn=$((g_cn + 1)); g_csum=$((g_csum + g_c))
      [ "$g_c" -gt "${GUARD_MAX_OTHER_CPU:-200}" ] && g_cover=$((g_cover + 1))
    fi
    # (the first sample over the line names its three busiest other processes, pid and command name only, in
    # OUT.others: on 2026-11-26 three rows were void at 234 to 252% and nothing recorded said what had run)
    if [ -n "$g_c" ] && [ "$g_c" -gt "${GUARD_MAX_OTHER_CPU:-200}" ] && [ ! -s "$g_out.others" ]; then
      ps -axo pid=,ppid=,pcpu=,comm= 2>/dev/null | awk -v me="$g_pid" -v sh="$$" '$1 != me && $1 != sh && $2 != sh && $1 != 0 {print $3, $1, $4}' | sort -rn | head -3 | awk '{n = split($3, a, "/"); printf "%s%s(%s)", (NR > 1 ? " " : ""), a[n], $2} END{print ""}' > "$g_out.others"
    fi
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
  g_fp=$(guard_footprint "$g_out")
  # (a run whose peak rss is well under its footprint did not have its GPU buffers resident: the system paged
  # the weights in at each use and the run's timing means nothing; a flag, not a stop. Task #975, gotcha
  # gpu-weights-not-resident.md. A run of a few seconds can be flagged by the 2 s sampling alone.)
  g_void=""; g_spike=""
  # (no figure at all: the check cannot be made, and a row is not to pass for want of it. On 2026-11-26 the
  # Inkling engine printed its footprint in the middle of a line, the guard found none and three timing rows at
  # 94% went unmarked. GUARD_MIN_RSS_PCT=0 says the caller does not want the check.)
  # (with GUARD_VMMAP_AT the test is the GPU buffers' own resident share, not ps's rss: the Inkling engine's rss
  # is 0.8 GiB short of what it has resident, 94% of its footprint with every buffer resident and none swapped,
  # vmmap 2026-11-26. A row counts when at least 95% of the IOAccelerator regions is resident and none of it is
  # swapped, in the sample before the timed parts and in the one after; a sample short, no row. The lead's rule of 2026-11-26; every other runtime keeps the rss test.)
  if [ -n "${GUARD_VMMAP_AT:-}" ] && [ -z "$g_why" ]; then
    # (a row needs every sample asked for, GUARD_VMMAP_N of them, 2: before and after the timed parts)
    g_vi=1
    [ "$g_vm" -lt "${GUARD_VMMAP_N:-2}" ] && g_void=", TIMING VOID: $g_vm of ${GUARD_VMMAP_N:-2} vmmap samples of the GPU buffers"
    while [ $g_vi -le "$g_vm" ] && [ -z "$g_void" ]; do
      g_sh=$(guard_gpu_share "$g_out.vmmap.$g_vi")
      g_pc=${g_sh%% *}; g_rk=${g_sh##* }; g_sw=${g_sh#* }; g_sw=${g_sw% *}
      # (the first sample is taken before the read, when the caches for every position are allocated and not yet
      # touched: at 34,000 positions that alone held the share at 84% with every weight resident. Its test is the
      # weights': what is resident is at least 95% of the weight total the run printed at load ("loaded N MB",
      # N in 10^6 bytes), and nothing swapped. A run that prints no such line keeps the share's test.)
      g_wk=$(awk '/^loaded [0-9]+ MB/{print int($2 * 1000000 / 1024); exit}' "$g_out" 2>/dev/null)
      if [ -z "$g_sh" ]; then
        g_void=", TIMING VOID: vmmap sample $g_vi shows no GPU buffers"
      elif [ "$g_sw" -gt 0 ]; then
        g_void=", TIMING VOID: GPU buffers ${g_sw} KB swapped (sample $g_vi)"
      elif [ $g_vi = 1 ] && [ -n "$g_wk" ]; then
        [ "$g_rk" -lt $((g_wk / 100 * 95)) ] && g_void=", TIMING VOID: GPU buffers resident $((g_rk / 1024)) MiB, under 95% of the weights' $((g_wk / 1024)) MiB (sample 1)"
      elif [ "$g_pc" -lt 95 ]; then
        g_void=", TIMING VOID: GPU buffers $g_pc% resident, 0 KB swapped (sample $g_vi)"
      fi
      g_vi=$((g_vi + 1))
    done
    g_fp_keep=$g_fp; g_fp=""
  elif [ -z "$g_fp" ] && [ -z "$g_why" ] && [ "${GUARD_MIN_RSS_PCT:-95}" != 0 ]; then
    g_void=", TIMING VOID: no footprint figure in the run's output (peak rss not checked)"
  fi
  if [ -n "$g_fp" ] && [ -z "$g_why" ]; then
    g_pct=$(awk -v k="$g_peak" -v f="$g_fp" 'BEGIN{if (f > 0) printf "%d", k / 1048576 / f * 100; else print 100}')
    [ "$g_pct" -lt "${GUARD_MIN_RSS_PCT:-95}" ] && g_void=", TIMING VOID: peak rss is $g_pct% of the footprint"
  fi
  if [ -n "${GUARD_VMMAP_AT:-}" ]; then g_fp=$g_fp_keep; fi
  # (and a run beside other work is no timing either: with the CPU busy the host side between a token's GPU runs
  # slows, the GPU clocks down between them, and the same kernels took 1,020 to 1,500 us a run where 620 were
  # measured quiet. The test is the CPU of every OTHER process, summed (ps; not the run, this script or its
  # children, nor the kernel's own row), against GUARD_MAX_OTHER_CPU percent, 200, by the rule below.
  # The load average is printed but is no test: a run's own disk threads lift it. GUARD_JOBS: a command that
  # prints how many other heavy jobs run on the machine, asked before and after the run.)
  g_j1=$(guard_jobs)
  g_lmax=$(awk -v l="$g_load" 'BEGIN{printf "%.1f", l / 100}')
  if [ -z "$g_why" ]; then
    # (the owner's rule of 2026-11-27, xw decision #502: a row is void for other processes only when they are
    # over the line in more than a tenth of the samples, or their mean over the run is over it; a single spike
    # is printed on the row and voids nothing. Before, any one sample over the line voided the row: Spotlight's
    # query bursts of a few seconds marked every 4 minute row, which agreed with clean rows within 0.3%.)
    g_cmean=0
    [ "$g_cn" -gt 0 ] && g_cmean=$((g_csum / g_cn))
    if [ "$g_cover" -gt 0 ]; then
      g_spike=", over ${GUARD_MAX_OTHER_CPU:-200}% in $g_cover of $g_cn samples, mean $g_cmean%$([ -s "$g_out.others" ] && echo " (busiest: $(cat "$g_out.others"))")"
    else
      g_spike=""
    fi
    # (the lead's ruling of 2026-11-27 on the same decision: in a run of under 20 samples one sample is already
    # more than a tenth, so there the count needs at least 2 samples over the line; a 2,782-token row of 8
    # samples was void five times for one burst each, its read 988 to 990 ms every time)
    g_cmin=1
    [ "$g_cn" -lt 20 ] && g_cmin=2
    if [ "$g_cover" -gt 0 ] && { { [ $((g_cover * 10)) -gt "$g_cn" ] && [ "$g_cover" -ge "$g_cmin" ]; } || [ "$g_cmean" -gt "${GUARD_MAX_OTHER_CPU:-200}" ]; }; then
      g_void="$g_void, TIMING VOID: other processes at $g_cpu% CPU$([ -s "$g_out.others" ] && echo " (busiest: $(cat "$g_out.others"))"), over the line in $g_cover of $g_cn samples, mean $g_cmean%"
      g_spike=""
    elif [ "${g_j0:-0}" -gt 0 ] || [ "${g_j1:-0}" -gt 0 ]; then
      g_void="$g_void, TIMING VOID: other jobs ran (${g_j0:-0} before, ${g_j1:-0} after)"
    fi
  fi
  echo "$g_tag (lowest free $g_low GB, swap growth $g_smax MB, peak rss $(awk -v k="$g_peak" 'BEGIN{printf "%.1f", k/1048576}') GiB${g_fp:+, peak footprint $g_fp GiB}, load $g_lmax, others $g_cpu% CPU$g_spike$g_void${g_why:+, STOPPED: $g_why})"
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

# A server run (task #954):
#
#   guard_serve TAG LOG SECONDS URL CLIENT -- CMD ARG...
#
# CMD (the server's binary, or env ... BINARY ARGS: exec only, as above)
# is started with its output in LOG; when it answers (GUARD_UP, a
# command, by default `curl -sf -m 2 URL/v1/models`; tried for
# GUARD_UP_SECONDS, 120) CLIENT (a string for sh -c, the requests) runs
# beside it under the same watchdog. When CLIENT ends, the server's
# footprint is asked of URL/stats (peak_footprint_mb) and the server is
# stopped: TERM, then KILL 3 s later, as a model's run is (a server in a
# request went on through TERM too), and none may be alive after. A
# watchdog stop ends CLIENT and the server the same way and then the
# script (exit 1); so does a server that never answers or ends early.
# Prints: TAG (lowest free N GB, swap growth N MB[, peak footprint N GiB][, STOPPED: why]).
# The status of CLIENT is in guard_client_rc.

# Stops the process $1: TERM, then KILL when it is still there 3 s later.
guard_stop() {
  kill -TERM "$1" 2>/dev/null
  g_w=0
  while kill -0 "$1" 2>/dev/null && [ $g_w -lt 3 ]; do
    perl -e 'select(undef,undef,undef,1)'
    g_w=$((g_w + 1))
  done
  kill -KILL "$1" 2>/dev/null
  wait "$1" 2>/dev/null
}

guard_serve() {
  g_tag=$1; g_out=$2; g_secs=$3; g_url=$4; g_client=$5; shift 5
  [ "$1" = "--" ] && shift
  if [ "$(guard_alive)" != 0 ]; then
    echo "GUARD: a model process is alive before $g_tag: not starting, the script ends"
    exit 1
  fi
  g_s0=$(guard_swap_mb)
  perl -e 'exec @ARGV or die "exec: $!"' "$@" > "$g_out" 2>&1 &
  g_pid=$!
  g_cpid=""
  trap 'kill -KILL $g_pid $g_cpid 2>/dev/null' EXIT
  g_low=999; g_smax=0; g_why=""; g_t=0; g_up=0; g_fp=""
  guard_client_rc=1
  while [ -z "$g_why" ]; do
    if ! kill -0 $g_pid 2>/dev/null; then g_why="the server ended by itself"; break; fi
    if [ $g_up = 0 ]; then
      if sh -c "${GUARD_UP:-curl -sf -m 2 $g_url/v1/models}" > /dev/null 2>&1; then
        g_up=1
        sh -c "$g_client" &
        g_cpid=$!
      elif [ "$g_t" -gt "${GUARD_UP_SECONDS:-120}" ]; then
        g_why="the server did not answer in ${GUARD_UP_SECONDS:-120} s"
      fi
    elif ! kill -0 $g_cpid 2>/dev/null; then
      wait $g_cpid 2>/dev/null
      guard_client_rc=$?
      break
    fi
    perl -e 'select(undef,undef,undef,2)'
    g_t=$((g_t + 2))
    g_f=$(guard_free_gb)
    g_g=$(( $(guard_swap_mb) - g_s0 ))
    [ "$g_g" -gt "$g_smax" ] && g_smax=$g_g
    [ -n "$g_f" ] && [ "$g_f" -lt "$g_low" ] && g_low=$g_f
    if [ -n "$g_f" ] && [ "$g_f" -lt "${GUARD_MIN_FREE_GB:-15}" ]; then g_why="free memory $g_f GB, under ${GUARD_MIN_FREE_GB:-15}"; fi
    if [ "$g_g" -gt "${GUARD_MAX_SWAP_MB:-1024}" ]; then g_why="swap grew by $g_g MB"; fi
    if [ "$g_t" -gt "$g_secs" ]; then g_why="ran over $g_secs s"; fi
  done
  if [ -z "$g_why" ]; then
    g_fp=$(curl -s -m 5 "$g_url/stats" 2>/dev/null | sed -n 's/.*"peak_footprint_mb":\([0-9][0-9]*\).*/\1/p' | awk '{printf "%.1f", $1/1024}')
  fi
  [ -n "$g_cpid" ] && kill -0 $g_cpid 2>/dev/null && guard_stop $g_cpid
  guard_stop $g_pid
  trap - EXIT
  echo "$g_tag (lowest free $g_low GB, swap growth $g_smax MB${g_fp:+, peak footprint $g_fp GiB}${g_why:+, STOPPED: $g_why})"
  if ! guard_gone 10; then
    echo "GUARD: the server was stopped but a model process is STILL ALIVE; the script ends (find it with: ps -axo pid,rss,comm)"
    exit 1
  fi
  if [ -n "$g_why" ]; then
    echo "GUARD: the server run was stopped and its process is gone; the script ends"
    exit 1
  fi
}

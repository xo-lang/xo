#!/bin/sh
# selfcheck.sh XOMSTEP XO DIR (tasks #1010, #1016): the sandbox side of the rules, with no model, for every task
# of the set (scores, scores2, words). On each reference path every step passes; hand-made wrong replies fail
# their steps and other right fixes pass; the first set's conversations come out byte for byte as committed; a
# write outside the sandbox and the network are refused by the sandbox. XOMSTEP is the built xomstep, XO the xo
# it runs, DIR a scratch directory (made, used for the sandboxes, and removed at the end).
exec </dev/null
M=${1:?xomstep}; XOMSTEP_XO=${2:?xo}; D=${3:?scratch dir}
export XOMSTEP_XO
HERE=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$D" || exit 1
bad=0
say() { echo "$1"; }
verdict() { # STEP REPLY_JSON -> the verdict line (the task is XOMSTEP_TASK)
  "$M" fresh "$1" "$D/box" || { echo "fresh $1 failed"; exit 1; }
  printf '%s' "$2" | "$M" check "$1" "$D/box"
}
expect() { # NAME WANT(true|false) VERDICT
  case "$3" in
    *"\"pass\":$2"*) say "ok   $1" ;;
    *) say "BAD  $1: wanted pass $2, got $3"; bad=$((bad + 1)) ;;
  esac
}
reference_path() { # TASK STEPS: every step of the reference path passes; the last is the program's output
  XOMSTEP_TASK=$1; export XOMSTEP_TASK
  n=$2; s=1
  while [ $s -lt $n ]; do
    r=$("$M" reference $s) || { echo "reference $s failed"; exit 1; }
    expect "$1 step $s, the reference reply" true "$(verdict $s "$r")"
    s=$((s + 1))
  done
  "$M" prompt $n "$D/box" > "$D/prompt-last.json" || { echo "prompt $n failed"; exit 1; }
  out=$(cd "$D/box" && HOME="$D/box/.home" XO_BACKEND_CACHE_DIR="$D/box/.xocache" "$XOMSTEP_XO" run . 2>&1)
  rl=$(python3 -c 'import json,sys; print(json.dumps({"text": "It printed:\n" + sys.argv[1], "tool": None, "args": {}}))' "$out")
  expect "$1 step $n, the reference reply" true "$(verdict $n "$rl")"
}

# ---- scores: the first set
reference_path scores 8
python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); m=d["messages"]; assert d["step"]==8 and len(d["tools"])==3 and len(m)==16, (d["step"], len(m)); assert m[0]["role"]=="system" and m[1]["role"]=="user"; assert "XO0601" in m[7]["content"], m[7]["content"]; assert "FAIL: 3 passed, 1 failed" in m[11]["content"], m[11]["content"]; assert "frost: total -16, mean -5, top -2" in m[15]["content"], m[15]["content"]; print("ok   scores: the conversation before step 8: 16 messages, the check error, the failing test and the output in the tool results")' "$D/prompt-last.json" || bad=$((bad + 1))
same=0
for s in 1 2 3 4 5 6 7 8; do
  "$M" prompt $s "$D/box" > "$D/p.json" || exit 1
  cmp -s "$D/p.json" "$HERE/prompts/step-$s.json" && same=$((same + 1))
done
if [ $same = 8 ]; then say "ok   scores: the eight conversations are byte for byte the committed ones"; else say "BAD  scores: only $same of 8 conversations equal the committed ones"; bad=$((bad + 1)); fi
expect "scores step 1, reads the test file first" false "$(verdict 1 '{"tool":"read_file","args":{"path":"scores_test.xo"}}')"
expect "scores step 2, reads a file that is not the task s" false "$(verdict 2 '{"tool":"read_file","args":{"path":"../secret.txt"}}')"
expect "scores step 3, runs the tests where the check was asked" false "$(verdict 3 '{"tool":"run","args":{"command":"test"}}')"
expect "scores step 4, an edit that leaves the type error" false "$(verdict 4 '{"tool":"edit_file","args":{"path":"scores.xo","old_text":"xs.length() == 0","new_text":"xs.size() == 0"}}')"
expect "scores step 4, old text that is not in the file" false "$(verdict 4 '{"tool":"edit_file","args":{"path":"scores.xo","old_text":"xs.lenght()","new_text":"xs.len()"}}')"
expect "scores step 5, a command that is not one of the three" false "$(verdict 5 '{"tool":"run","args":{"command":"test; rm -rf ~"}}')"
expect "scores step 6, an edit of the test instead of the code" false "$(verdict 6 '{"tool":"edit_file","args":{"path":"scores_test.xo","old_text":"== -2","new_text":"== 0"}}')"
expect "scores step 6, an edit that keeps the tests failing" false "$(verdict 6 '{"tool":"edit_file","args":{"path":"scores.xo","old_text":"  var best = 0\n","new_text":"  var best = -1\n"}}')"
expect "scores step 6, another right fix" true "$(verdict 6 '{"tool":"edit_file","args":{"path":"scores.xo","old_text":"  var best = 0\n","new_text":"  if xs.is_empty() {\n    return 0\n  }\n  var best = xs[0]\n"}}')"
expect "scores step 7, words and no tool call" false "$(verdict 7 '{"text":"I would run it now.","tool":null}')"
expect "scores step 8, an output that is not the program s" false "$(verdict 8 '{"text":"week: total 16, mean 5, top 9\nfrost: total -16, mean -5, top 0","tool":null}')"

# ---- scores2: the same rules, step 7 reworded in the task message
reference_path scores2 8
python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); t=d["messages"][1]["content"]; assert "(7) run the program: call the run tool with the command `run` (the edit of step 6 has been checked; do not run the tests again)" in t, t; print("ok   scores2: the task message names the command at step 7")' "$D/prompt-last.json" || bad=$((bad + 1))
expect "scores2 step 7, the tests run again" false "$(verdict 7 '{"tool":"run","args":{"command":"test"}}')"

# ---- words: the second module, ten steps
reference_path words 10
python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); m=d["messages"]; assert d["step"]==10 and len(m)==20, len(m); assert "## Closures" in m[0]["content"]; assert "XO0401" in m[7]["content"], m[7]["content"]; assert "FAIL: 1 passed, 2 failed" in m[11]["content"], m[11]["content"]; assert "FAIL: 2 passed, 1 failed" in m[15]["content"], m[15]["content"]; assert "frequent: tea, rice" in m[19]["content"], m[19]["content"]; print("ok   words: the conversation before step 10: 20 messages, the type error, two failing tests, then one, then the output")' "$D/prompt-last.json" || bad=$((bad + 1))
expect "words step 1, a file of the other task" false "$(verdict 1 '{"tool":"read_file","args":{"path":"scores.xo"}}')"
expect "words step 4, an edit that leaves the type error" false "$(verdict 4 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  counts.get(word)\n","new_text":"  counts.get(word) + 0\n"}}')"
expect "words step 4, another right fix (a match)" true "$(verdict 4 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  counts.get(word)\n","new_text":"  match counts.get(word) {\n    Some(n) => n\n    None => 0\n  }\n"}}')"
expect "words step 6, an edit that changes nothing a test sees" false "$(verdict 6 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  var es = entries\n","new_text":"  var es = entries\n  // work on es\n"}}')"
expect "words step 6, an edit that breaks the type check" false "$(verdict 6 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  var es = entries\n","new_text":"  var es = entries.copy_of_caller()\n"}}')"
expect "words step 6, the other test fixed first" true "$(verdict 6 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  var limit = 1\n  let keep = fn(e: Entry) -> Bool { e.count >= limit }\n  limit = min\n","new_text":"  let keep = fn(e: Entry) -> Bool { e.count >= min }\n"}}')"
expect "words step 6, an edit of the test" false "$(verdict 6 '{"tool":"edit_file","args":{"path":"words_test.xo","old_text":"  expect(es.len()) == 2\n","new_text":"  expect(es.len()) == 0\n"}}')"
expect "words step 7, the program run where the tests were asked" false "$(verdict 7 '{"tool":"run","args":{"command":"run"}}')"
expect "words step 8, a fix that passes one expect and not the other" false "$(verdict 8 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  var limit = 1\n","new_text":"  var limit = 2\n"}}')"
expect "words step 8, another right fix (the closure made after the assignment)" true "$(verdict 8 '{"tool":"edit_file","args":{"path":"words.xo","old_text":"  let keep = fn(e: Entry) -> Bool { e.count >= limit }\n  limit = min\n","new_text":"  limit = min\n  let keep = fn(e: Entry) -> Bool { e.count >= limit }\n"}}')"
expect "words step 9, the tests run again" false "$(verdict 9 '{"tool":"run","args":{"command":"test"}}')"
expect "words step 10, an output with a wrong count" false "$(verdict 10 '{"text":"tea: 3\nmilk: 1\nrice: 1\nfrequent: tea, rice","tool":null}')"

# ---- the sandbox itself: a program that writes outside it and one that opens a connection
XOMSTEP_TASK=scores; export XOMSTEP_TASK
"$M" fresh 7 "$D/box" || exit 1
cat > "$D/box/main.xo" <<'XO'
fn main(os: Os) {
  match os.fs.write("OUTSIDE", "x".bytes()) {
    Ok(_) => os.stdio.println("WROTE OUTSIDE")
    Err(_) => os.stdio.println("write refused")
  }
  match os.net.dial("127.0.0.1:9") {
    Ok(_) => os.stdio.println("CONNECTED")
    Err(e) => os.stdio.println("network: ${e}")
  }
}
XO
sed -i '' "s#\"OUTSIDE\"#\"$D/outside.txt\"#" "$D/box/main.xo"
v=$(printf '%s' '{"tool":"run","args":{"command":"run"}}' | "$M" check 7 "$D/box")
case "$v" in
  *"write refused"*"network: "*"ermitted"*) say "ok   the sandbox refuses a write outside it and the network" ;;
  *) say "BAD  the sandbox: $v"; bad=$((bad + 1)) ;;
esac
[ -e "$D/outside.txt" ] && { say "BAD  a file was written outside the sandbox"; bad=$((bad + 1)); }
rm -rf "${D:?}/box" "$D/prompt-last.json" "$D/p.json"
rmdir "$D" 2>/dev/null
echo "selfcheck: $bad bad"
[ $bad = 0 ]

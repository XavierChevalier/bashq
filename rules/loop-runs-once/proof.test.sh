#!/usr/bin/env bash
# Proof of loop-runs-once: a loop whose body ends with break, return or
# exit, outside any if, never reaches a second iteration. A continue, or a
# break inside an if, can let it go on.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write find.sh <<'SH'
#!/usr/bin/env bash
# Prints the first log of the directory of $1.
cd "${1:-.}"
for f in *.log; do
  echo "${f}"
  break
done
SH
)"
  FIXED="$(proof::write fixed/find.sh <<'SH'
#!/usr/bin/env bash
# Prints the first log of the directory of $1.
cd "${1:-.}"
set -- *.log
echo "$1"
SH
)"
  cd "$(test::tmp_dir)"
  touch a.log b.log c.log
}

test_bashq_reports_the_loop() {
  proof::reports loop-runs-once "${BAD}"
  assert "${STDOUT}" contains "find.sh:4:1 warning loop always stops in its first iteration: remove the loop, or the break at its end [loop-runs-once]"
  proof::silent loop-runs-once "${FIXED}"
}

test_the_loop_never_reaches_a_second_iteration() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "a.log"
  capture bash -c 'n=0; for i in 1 2 3; do n=$((n + 1)); break; done; echo "${n}"'
  assert "${STDOUT}" == "1"
}

test_a_return_or_an_exit_at_the_end_stops_it_too() {
  local loops
  loops="$(proof::write loops.sh <<'SH'
#!/usr/bin/env bash
first() {
  while true; do
    echo "turn"
    return
  done
}
first
until false; do
  echo "turn"
  exit 3
done
SH
)"
  proof::check loop-runs-once "${loops}"
  assert "$(grep -c '\[loop-runs-once\]' <<<"${STDOUT}")" == 2
  assert "${STDOUT}" contains "loops.sh:3:3 warning loop always stops in its first iteration: remove the loop, or the return at its end"
  assert "${STDOUT}" contains "loops.sh:9:1 warning loop always stops in its first iteration: remove the loop, or the exit at its end"
  capture bash "${loops}"
  assert "${STDOUT}" == "turn
turn"
  assert "${STATUS}" == 3
}

test_set_takes_the_first_item_directly() {
  capture bash "${BAD}"
  local loop_out="${STDOUT}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "${loop_out}"
}

test_read_takes_the_first_line_directly() {
  printf '%s\n' one two three >lines
  capture bash -c 'while read -r line; do echo "${line}"; break; done <lines'
  assert "${STDOUT}" == "one"
  capture bash -c 'read -r first <lines; echo "${first}"'
  assert "${STDOUT}" == "one"
}

test_a_continue_can_skip_the_break() {
  local skip
  skip="$(proof::write skip.sh <<'SH'
#!/usr/bin/env bash
for f in x.conf b.log c.log; do
  [[ -f $f ]] || continue
  echo "${f}"
  break
done
SH
)"
  proof::silent loop-runs-once "${skip}"
  capture bash "${skip}"
  assert "${STDOUT}" == "b.log"
}

test_a_break_inside_an_if_lets_it_go_on() {
  local cond
  cond="$(proof::write cond.sh <<'SH'
#!/usr/bin/env bash
for f in x.conf b.log c.log; do
  echo "${f}"
  if [[ -f $f ]]; then
    break
  fi
done
SH
)"
  proof::silent loop-runs-once "${cond}"
  capture bash "${cond}"
  assert "${STDOUT}" == "x.conf
b.log"
}

test_a_function_with_return_replaces_a_one_time_loop() {
  capture bash -c 'while true; do false || break; echo "step 2"; break; done; echo end'
  assert "${STDOUT}" == "end"
  capture bash -c 'steps() { false || return; echo "step 2"; }; steps; echo end'
  assert "${STDOUT}" == "end"
}

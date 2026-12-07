#!/usr/bin/env bash
# Proof of infinite-recursion: a function that calls itself with no return
# before the call makes calls until bash runs out of stack and dies of a
# segmentation fault; a guard before the call, even a conditional one, stops
# it. The runs lower the stack limit to 1 MiB (ulimit -s) so the crash comes
# in a few milliseconds instead of a second or two. The call in the
# background, which bashq does not report, is not run: with no guard, it
# would start processes without end.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
retry() {
  echo "try $1"
  : "copy the backup"
  retry "$(( $1 + 1 ))"
}
retry 1
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
retry() {
  [[ $1 -le 0 ]] && return
  echo "try $1"
  retry "$(( $1 - 1 ))"
}
retry 3
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
walk() {
  if [[ -d $1 ]]; then walk "$1/.."; fi
  case $1 in /*) walk "${1%/*}" ;; esac
  for d in "$1"/*/; do walk "$d"; done
  [[ $1 == / ]] || walk "${1%/*}"
}
spawn() {
  spawn &
}
SH
)"
}

test_bashq_reports_the_unconditional_call() {
  proof::reports infinite-recursion "${BAD}"
  assert "${STDOUT}" contains "backup.sh:5:3 error retry calls itself on every path: it never stops; return before the call when the work is done [infinite-recursion]"
  proof::silent infinite-recursion "${FIXED}"
}

test_bashq_leaves_calls_under_a_condition_and_in_the_background() {
  proof::silent infinite-recursion "${NOT_REPORTED}"
}

test_the_function_calls_itself_until_bash_runs_out_of_stack() {
  capture bash -c 'ulimit -s 1024 && exec bash "$1"' _ "${BAD}"
  assert "${STATUS}" == 139 # 128 + SIGSEGV
  assert "$(wc -l <<<"${STDOUT}")" -gt 100
}

test_a_conditional_guard_before_the_call_stops_it() {
  capture bash -c 'ulimit -s 1024 && exec bash "$1"' _ "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'try 3\ntry 2\ntry 1'
}

test_each_call_tries_again_with_the_next_number() {
  capture bash -c 'ulimit -s 1024 && exec bash "$1"' _ "${BAD}"
  assert "$(head -n 3 <<<"${STDOUT}")" == $'try 1\ntry 2\ntry 3'
}

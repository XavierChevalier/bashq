#!/usr/bin/env bash
# Proof of trap-overwritten: a trap on a signal drops the handler the
# signal had, without a word: the first cleanup never runs. One trap that
# cleans everything runs both. The cases of the "Not reported" list keep
# or restore the first handler, or set a trap that ends with its subshell.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write serve.sh <<'SH'
#!/usr/bin/env bash
# Serves a temporary directory.
tmp="$(mktemp -d)"
echo "${tmp}" >tmp.path
trap 'rm -rf "${tmp}"' EXIT

start_server() {
  ./server --dir "${tmp}" &
  server_pid=$!
  trap 'kill "${server_pid}"' EXIT
}

start_server
sleep 0.2 # serves for a while
echo "serving"
SH
)"
  FIXED="$(proof::write fixed/serve.sh <<'SH'
#!/usr/bin/env bash
# Serves a temporary directory.
tmp="$(mktemp -d)"
echo "${tmp}" >tmp.path
cleanup() {
  [[ -z "${server_pid:-}" ]] || kill "${server_pid}"
  rm -rf "${tmp}"
}
trap cleanup EXIT

start_server() {
  ./server --dir "${tmp}" &
  server_pid=$!
}

start_server
sleep 0.2 # serves for a while
echo "serving"
SH
)"
  # A server that runs until it is stopped (or 5 s).
  local dir
  for dir in "${BAD%/*}" "${FIXED%/*}"; do
    printf '#!/bin/sh\nexec >/dev/null 2>&1\nsleep 5\n' >"${dir}/server"
    chmod +x "${dir}/server"
  done
  # mktemp -d makes the directory in the case's own.
  TMPDIR="$(test::tmp_dir)"
  export TMPDIR
}

# _stopped <tmp>: waits up to a second for the server of <tmp> to be gone.
_stopped() {
  local i
  for i in 1 2 3 4 5 6 7 8 9 10; do
    pgrep -f -- "--dir $1" >/dev/null || return 0
    sleep 0.1
  done
  return 1
}

test_bashq_reports_the_trap_that_replaces_the_cleanup() {
  proof::check trap-overwritten "${BAD}"
  assert "${STDOUT}" contains "serve.sh:10:3 warning this trap on EXIT replaces the one at line 5: its handler never runs"
  proof::silent trap-overwritten "${FIXED}"
}

test_the_second_trap_drops_the_cleanup_and_the_directory_stays() {
  proof::requires pgrep
  cd "${BAD%/*}"
  capture bash "${BAD}"
  assert "${STDOUT}" == "serving"
  assert "${STDERR}" empty
  # The server was stopped, but nothing removed the directory.
  assert "$(cat tmp.path)" exists
  _stopped "$(cat tmp.path)"
}

test_one_trap_that_cleans_everything_stops_the_server_and_removes_the_directory() {
  proof::requires pgrep
  cd "${FIXED%/*}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "serving"
  assert "$(cat tmp.path)" !exists
  _stopped "$(cat tmp.path)"
}

test_two_functions_each_run_their_own_return_trap() {
  SCRIPT="$(proof::write return.sh <<'SH'
#!/usr/bin/env bash
first() {
  trap 'echo "first cleans"' RETURN
  echo "first works"
}
second() {
  trap 'echo "second cleans"' RETURN
  echo "second works"
}
first
second
first
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "first works
first cleans
second works
second cleans
first works
first cleans"
}

test_a_reset_or_an_ignore_is_not_a_replacement() {
  SCRIPT="$(proof::write reset.sh <<'SH'
#!/usr/bin/env bash
trap 'echo "exit handler"' EXIT
trap - EXIT
trap 'echo "int handler"' INT
trap '' INT
kill -INT $$
echo "INT ignored"
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "INT ignored"
}

test_a_handler_that_holds_the_other_one_runs_both() {
  SCRIPT="$(proof::write chain.sh <<'SH'
#!/usr/bin/env bash
cleanup() { echo "cleanup"; }
stop_server() { echo "stop server"; }
trap cleanup EXIT
trap 'stop_server; cleanup' EXIT
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "stop server
cleanup"
}

test_a_handler_put_back_runs_at_the_exit() {
  SCRIPT="$(proof::write back.sh <<'SH'
#!/usr/bin/env bash
cleanup() { echo "cleanup"; }
trap cleanup EXIT
trap 'echo "step failed"' EXIT
echo "step"
trap cleanup EXIT
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "step
cleanup"
}

test_trap_p_reads_the_handler_in_force_to_chain_it() {
  SCRIPT="$(proof::write chain-p.sh <<'SH'
#!/usr/bin/env bash
trap 'echo "first cleanup"' EXIT
trap -p EXIT
old="$(trap -p EXIT)"
old="${old#"trap -- '"}"
old="${old%"' EXIT"}"
trap "echo 'second cleanup'; ${old}" EXIT
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "trap -- 'echo \"first cleanup\"' EXIT
second cleanup
first cleanup"
}

test_a_trap_in_a_subshell_ends_with_it() {
  SCRIPT="$(proof::write subshell.sh <<'SH'
#!/usr/bin/env bash
trap 'echo "main cleanup"' EXIT
( trap 'echo "subshell cleanup"' EXIT; echo "in subshell" )
out="$(trap 'echo "substitution cleanup"' EXIT; echo "in substitution")"
echo "${out}"
echo x | { trap 'echo "pipeline cleanup"' EXIT; cat >/dev/null; }
{ trap 'echo "background cleanup"' EXIT; } &
wait
echo "main goes on"
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "in subshell
subshell cleanup
in substitution
substitution cleanup
pipeline cleanup
background cleanup
main goes on
main cleanup"
}

test_traps_in_two_branches_do_not_both_run() {
  SCRIPT="$(proof::write branches.sh <<'SH'
#!/usr/bin/env bash
if [[ ${1:-} == serve ]]; then
  trap 'echo "stop server"' EXIT
else
  trap 'echo "remove files"' EXIT
fi
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}" serve
  assert "${STDOUT}" == "stop server"
}

test_a_reset_first_says_the_replacement_is_on_purpose() {
  SCRIPT="$(proof::write reset-first.sh <<'SH'
#!/usr/bin/env bash
trap 'echo "build failed" >&2' ERR
trap - ERR
trap 'echo "deploy failed" >&2' ERR
false
SH
)"
  proof::silent trap-overwritten "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDERR}" == "deploy failed"
}

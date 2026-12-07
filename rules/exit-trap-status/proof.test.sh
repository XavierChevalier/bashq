#!/usr/bin/env bash
# Proof of exit-trap-status: the table of the section, run row by row with
# bash on a set -e script that fails with 3. bash ends the script with the
# status it was exiting with, unless the EXIT trap exits with a status of
# its own: exit 0 turns the failure into a success.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
set -e
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"; exit 0' EXIT
echo "building"
false
echo "built"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
set -e
tmp="$(mktemp -d)"
cleanup() {
  local rc=$?
  rm -rf "${tmp}"
  exit "${rc}"
}
trap cleanup EXIT
echo "building"
false
echo "built"
SH
)"
  TMPDIR="$(test::tmp_dir)"
  export TMPDIR
}

test_bashq_reports_the_exit_0_in_the_trap() {
  proof::check exit-trap-status "${BAD}"
  assert "${STDOUT}" contains "build.sh:4:24 warning exit 0 in the EXIT trap replaces the script's status: a failed run exits 0"
  proof::silent exit-trap-status "${FIXED}"
}

test_the_exit_0_turns_the_failure_into_a_success() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "building"
  assert "${STATUS}" == 0
}

test_the_saved_status_keeps_the_failure() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == "building"
  assert "${STATUS}" == 1
}

# _script <setup> [<last>]: writes a set -e script that runs <setup>, then
# exits with the status of fail, 3 (or of <last>), and prints its path.
_script() {
  proof::write "trap-$RANDOM.sh" <<SH
#!/usr/bin/env bash
set -e
lock="\$(mktemp)"
fail() { return 3; }
$1
${2:-fail} || exit
echo "not reached"
SH
}

# One row of the section's table: what the EXIT trap does, the status the
# script exits with, whether bashq reports it, and the last command when
# it is not fail.
test_the_trap_ends_the_failed_script_with() {
  local script
  script="$(_script "$1" "${4:-}")"
  capture bash "${script}"
  assert "${STATUS}" == "$2"
  [[ -n ${4:-} ]] || assert "${STDOUT}" !contains "not reached"
  if [[ $3 == reported ]]; then
    proof::reports exit-trap-status "${script}"
  else
    proof::silent exit-trap-status "${script}"
  fi
}
test::cases test_the_trap_ends_the_failed_script_with <<'EOF'
# no exit: bash restores the status, whatever the last command returned
'trap '\''rm -f "$lock"'\'' EXIT'                                 3  silent
'trap '\''rm -f "$lock"; true'\'' EXIT'                           3  silent
'trap '\''v=$(exit 0)'\'' EXIT'                                   3  silent
# under set -e, a command that fails in the trap ends it with its status
'trap '\''rm -f "$lock"; false'\'' EXIT'                          1  silent
'set +e; trap '\''rm -f "$lock"; false'\'' EXIT'                  3  silent
# exit alone, in the trap or in a function it calls
'trap '\''rm -f "$lock"; exit'\'' EXIT'                           3  silent
'cleanup() { rm -f "$lock"; exit; }; trap cleanup EXIT'           3  silent
# exit 0, also written exit "0" or exit 256
'trap '\''rm -f "$lock"; exit 0'\'' EXIT'                         0  reported
'trap '\''rm -f "$lock"; exit "0"'\'' EXIT'                       0  reported
'trap '\''rm -f "$lock"; exit 256'\'' EXIT'                       0  reported
'cleanup() { rm -f "$lock"; exit 0; }; trap cleanup EXIT'         0  reported
# exit 1
'trap '\''rm -f "$lock"; exit 1'\'' EXIT'                         1  silent
# exit $? first, after another command, in double quotes
'trap '\''exit $?'\'' EXIT'                                       3  silent
'trap '\''rm -f "$lock"; exit $?'\'' EXIT'                        0  reported
'trap "rm -f $lock; exit $?" EXIT'                                0  reported
'trap "rm -f \$lock; exit \$?" EXIT'                              0  reported
'trap "exit \$?" EXIT'                                            3  silent
# the status saved first
'trap '\''rc=$?; rm -f "$lock"; exit "$rc"'\'' EXIT'              3  silent
'cleanup() { local rc=$?; rm -f "$lock"; exit "$rc"; }; trap cleanup EXIT' 3 silent
# return leaves the function, not the script
'cleanup() { rm -f "$lock"; return 0; }; trap cleanup EXIT'       3  silent
# return 1 fails the call in the trap: under set -e, that ends it with 1
'cleanup() { rm -f "$lock"; return 1; }; trap cleanup EXIT'       1  silent
'set +e; cleanup() { rm -f "$lock"; return 1; }; trap cleanup EXIT' 3 silent
# exit 0 in a subshell, a substitution, a pipeline, the background
'trap '\''rm -f "$lock"; (exit 0)'\'' EXIT'                       3  silent
'trap '\''rm -f "$lock"; v=$(exit 0)'\'' EXIT'                    3  silent
'trap '\''rm -f "$lock"; exit 0 | cat'\'' EXIT'                   3  silent
'trap '\''rm -f "$lock"; exit 0 & wait'\'' EXIT'                  3  silent
# exit 0 under a condition that reads the status
# (the function returns the status of its test, 1: set -e ends it with 1)
'cleanup() { rm -f "$lock"; (( $1 == 0 )) && exit 0; }; trap '\''cleanup $?'\'' EXIT' 1 silent
'cleanup() { rm -f "$lock"; (( $1 == 0 )) && exit 0; }; trap '\''cleanup $?'\'' EXIT' 0 silent true
# exit $? only when the cleanup fails
'trap '\''rm -f "$lock" || exit $?'\'' EXIT'                      3  silent
# exit $? after wait hands on the job's status
'(exit 5) & pid=$!; trap '\''wait "$pid"; exit $?'\'' EXIT'       5  silent
EOF

test_exit_1_in_the_trap_fails_a_run_that_succeeded_too() {
  local script
  script="$(_script "trap 'rm -f \"\$lock\"; exit 1' EXIT" true)"
  proof::silent exit-trap-status "${script}"
  capture bash "${script}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" == "not reached"
}

test_the_fix_keeps_the_success_of_a_run_that_succeeded() {
  local script
  script="$(_script 'cleanup() { local rc=$?; rm -f "$lock"; exit "$rc"; }; trap cleanup EXIT' true)"
  proof::silent exit-trap-status "${script}"
  capture bash "${script}"
  assert "${STATUS}" == 0
}

test_bash_refuses_sigexit_and_never_sets_the_trap() {
  local script
  script="$(_script "trap 'echo trap ran; exit 0' SIGEXIT || echo refused")"
  proof::silent exit-trap-status "${script}"
  capture bash "${script}"
  assert "${STDERR}" contains "trap: SIGEXIT: invalid signal specification"
  assert "${STDOUT}" == "refused"
  assert "${STATUS}" == 3
}

test_an_int_trap_that_exits_130_is_not_reported() {
  SCRIPT="$(proof::write int.sh <<'SH'
#!/usr/bin/env bash
trap 'rm -f lock; exit 130' INT
kill -INT $$
SH
)"
  proof::silent exit-trap-status "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 130
}

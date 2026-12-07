#!/usr/bin/env bash
# Proof of unused-function: a function no analysed file names is never run.
# The cases check what bashq reports and not, and that the uses the section
# lists do run the function (a trap string, a callback, a command name
# built at run time, export -f for bash -c, bashx for the cases and hooks
# of a test file), while xargs and timeout run a program, never a function.
# Not run: complete -F, which calls its function only in an interactive
# shell, on <Tab>.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _write <path> writes standard input to <path> in WORK, the case's
# directory, and prints the file's path: the files of a project must share
# one directory, and proof::write makes a new one each time.
_write() {
  mkdir -p "$(dirname "${WORK}/$1")"
  cat >"${WORK}/$1"
  printf '%s\n' "${WORK}/$1"
}

before_each() {
  WORK="$(test::tmp_dir)"
  BAD="$(_write project/run.sh <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
fetch https://example.org
SH
)"
  _write project/lib/net.sh >/dev/null <<'SH'
# Network helpers.
fetch() {
  echo "fetch $1"
}
fetch_retry() {
  fetch "$1" || fetch "$1"
}
SH
  FIXED="$(_write fixed/run.sh <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
fetch https://example.org
SH
)"
  _write fixed/lib/net.sh >/dev/null <<'SH'
# Network helpers.
fetch() {
  echo "fetch $1"
}
SH
  cd "${WORK}"
}

test_bashq_reports_the_function_no_file_calls() {
  proof::reports unused-function "${BAD%/*}"
  assert "${STDOUT}" contains "lib/net.sh:5:1 warning fetch_retry is never called, in any file: remove it [unused-function]"
  assert "$(grep -c '\[unused-function\]' <<<"${STDOUT}")" == 1
  proof::silent unused-function "${FIXED%/*}"
}

test_the_removed_function_changes_nothing() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "fetch https://example.org"
  assert "$(bash "${FIXED}")" == "${STDOUT}"
}

test_a_trap_string_calls_the_function() {
  local file
  file="$(_write trap.sh <<'SH'
#!/usr/bin/env bash
cleanup() {
  touch cleaned
}
trap 'cleanup; echo done' EXIT
SH
)"
  proof::silent unused-function "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "done"
  assert cleaned exists
}

test_a_callback_passed_as_an_argument_is_called() {
  local file
  file="$(_write callback.sh <<'SH'
#!/usr/bin/env bash
ping_host() {
  echo "ping $1"
}
with_retry() {
  "$@" || "$@"
}
with_retry ping_host example.org
SH
)"
  proof::silent unused-function "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "ping example.org"
}

test_export_f_lets_bash_c_call_the_function() {
  local file
  file="$(_write exported.sh <<'SH'
#!/usr/bin/env bash
work() {
  echo "work $1"
}
export -f work
printf '%s\n' a b | xargs -n1 bash -c 'work "$1"' _
SH
)"
  proof::silent unused-function "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == $'work a\nwork b'
}

test_xargs_and_timeout_run_a_program_never_the_function() {
  local file
  file="$(_write program.sh <<'SH'
#!/usr/bin/env bash
work() {
  echo "work $1"
}
export -f work
echo a | xargs -n1 work
timeout 5 work a
SH
)"
  proof::silent unused-function "${file}" # the name is a use for bashq
  capture bash "${file}"
  assert "${STATUS}" == 127
  assert "${STDOUT}" empty
  assert "${STDERR}" contains "xargs: work: No such file or directory"
  # GNU: "failed to run command 'work'"; uutils: "failed to execute process"
  assert "${STDERR}" contains "timeout: failed to"
}

test_xargs_and_timeout_each_exit_127_on_the_function_name() {
  local bash_c='work() { echo "work $1"; }; export -f work; '
  capture bash -c "${bash_c}"'echo a | xargs -n1 work'
  assert "${STATUS}" == 127
  assert "${STDOUT}" empty
  capture bash -c "${bash_c}"'timeout 5 work a'
  assert "${STATUS}" == 127
  assert "${STDOUT}" empty
}

test_main_at_the_bottom_is_a_call() {
  local file
  file="$(_write main.sh <<'SH'
#!/usr/bin/env bash
main() {
  echo "main $#"
}
main "$@"
SH
)"
  proof::silent unused-function "${file}"
}

test_recursion_and_a_comment_are_no_use() {
  local file
  file="$(_write recursion.sh <<'SH'
#!/usr/bin/env bash
# countdown() was the old loop.
countdown() {
  (( $1 > 0 )) || return 0
  countdown $(( $1 - 1 ))
}
SH
)"
  proof::reports unused-function "${file}"
  assert "${STDOUT}" contains "recursion.sh:3:1 warning countdown is never called, in any file: remove it [unused-function]"
}

test_a_command_name_built_at_run_time_may_call_any_function() {
  local file
  file="$(_write dispatch.sh <<'SH'
#!/usr/bin/env bash
cmd_start() {
  echo started
}
cmd_stop() {
  echo stopped
}
"cmd_$1"
SH
)"
  proof::silent unused-function "${file}"
  capture bash "${file}" stop
  assert "${STDOUT}" == "stopped"
}

test_a_library_no_file_sources_is_not_reported() {
  local file
  file="$(_write api/strings.sh <<'SH'
# String helpers, for scripts of other projects.
strings::upper() {
  tr '[:lower:]' '[:upper:]' <<<"$1"
}
SH
)"
  proof::silent unused-function "${file}"
}

test_a_function_called_only_from_a_file_left_out_looks_unused() {
  local common deploy
  common="$(_write split/common.sh <<'SH'
#!/usr/bin/env bash
log() {
  echo "deploy: $*"
}
SH
)"
  deploy="$(_write split/deploy.sh <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"
log "done"
SH
)"
  proof::reports unused-function "${common}"
  assert "${STDOUT}" contains "split/common.sh:2:1 warning log is never called, in any file: remove it [unused-function]"
  proof::silent unused-function "${common}" "${deploy}"
  capture bash "${deploy}"
  assert "${STDOUT}" == "deploy: done"
}

test_bashx_runs_the_cases_and_hooks_of_a_test_file() {
  local file
  file="$(_write calc.test.sh <<'SH'
#!/usr/bin/env bash
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
before_all() { echo before_all >>"${RAN}"; }
before_each() { echo before_each >>"${RAN}"; }
after_each() { echo after_each >>"${RAN}"; }
test_should_add() {
  echo test_should_add >>"${RAN}"
  assert "$(( 2 + 3 ))" == 5
}
SH
)"
  proof::silent unused-function "${file}"
  RAN="${PWD}/ran" capture bash "${file}"
  assert "${STATUS}" == 0
  assert "$(<ran)" == $'before_all\nbefore_each\ntest_should_add\nafter_each'
}

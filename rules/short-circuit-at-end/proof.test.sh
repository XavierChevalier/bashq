#!/usr/bin/env bash
# Proof of short-circuit-at-end: a function, or a file, that ends with
# test && command returns 1 when the test is false, and its caller takes
# that for a failure. Not run: completion functions, whose status readline
# ignores, need an interactive shell.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib/log.sh <<'SH'
log::debug() {
  [[ ${DEBUG:-} == 1 ]] && echo "debug: $*" >&2
}
SH
)"
  FIXED="$(proof::write fixed/lib/log.sh <<'SH'
log::debug() {
  if [[ ${DEBUG:-} == 1 ]]; then
    echo "debug: $*" >&2
  fi
}
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_list_at_the_end() {
  proof::reports short-circuit-at-end "${BAD}"
  proof::silent short-circuit-at-end "${FIXED}"
}

test_bashq_reports_the_last_line_of_a_file() {
  local file
  file="$(proof::write main.sh <<'SH'
main() { echo "main"; }
[[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@"
SH
)"
  proof::reports short-circuit-at-end "${file}"
}

test_bashq_does_not_report_a_predicate_a_return_nor_a_leading_action() {
  local file
  file="$(proof::write ok.sh <<'SH'
is_ready() { [[ -f ready ]] && grep -q yes ready; }
quit_if_done() { [[ -f done ]] && return 0; }
build() { cd "$1" && [[ -f Makefile ]] && make; }
show() { [[ -n ${x:-} ]] && echo "$x" || true; }
branch() { [[ -n ${b:-} ]] && echo "(${b})"; }
SH
)"
  proof::silent short-circuit-at-end "${file}"
}

test_bashq_reports_a_cleanup_function_run_by_trap_exit() {
  local file
  file="$(proof::write cleanup.sh <<'SH'
#!/usr/bin/env bash
set -e
cleanup() {
  [[ -n ${tmp:-} ]] && rm -f "${tmp}"
}
trap cleanup EXIT
echo "built"
SH
)"
  proof::reports short-circuit-at-end "${file}"
}

test_bashq_reports_the_last_line_of_a_script_without_functions() {
  local file
  file="$(proof::write run.sh <<'SH'
#!/usr/bin/env bash
echo "done"
[[ -n ${VERBOSE:-} ]] && echo "verbose"
SH
)"
  proof::reports short-circuit-at-end "${file}"
  assert "${STDOUT}" contains "the script ends with a test && command"
}

test_bashq_reports_the_last_line_of_a_library() {
  local file
  file="$(proof::write lib/defaults.sh <<'SH'
defaults::level() { echo "${LEVEL}"; }
LEVEL=info
[[ -n ${VERBOSE:-} ]] && LEVEL=debug
SH
)"
  proof::reports short-circuit-at-end "${file}"
  assert "${STDOUT}" contains "the library ends with a test && command"
}

test_the_function_returns_1_when_the_test_is_false() {
  capture bash -c 'source "$1"; log::debug "x"' _ "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDERR}" empty
}

test_under_set_e_the_caller_stops() {
  capture bash -c 'set -e; source "$1"; log::debug "x"; echo "built"' _ "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_if_f_takes_the_wrong_branch() {
  capture bash -c 'source "$1"; if log::debug "x"; then echo then; else echo else; fi' _ "${BAD}"
  assert "${STDOUT}" == else
}

test_f_or_die_dies() {
  capture bash -c 'source "$1"; log::debug "x" || { echo "died" >&2; exit 2; }' _ "${BAD}"
  assert "${STATUS}" == 2
  assert "${STDERR}" == died
}

test_a_cleanup_run_by_trap_exit_under_set_e_turns_success_into_1() {
  local script
  script="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
set -e
cleanup() {
  [[ -n ${tmp:-} ]] && rm -f "${tmp}"
}
trap cleanup EXIT
echo "built"
SH
)"
  capture bash "${script}"
  assert "${STDOUT}" == built
  assert "${STATUS}" == 1
}

test_the_last_line_of_a_file_makes_the_script_exit_1() {
  local script
  script="$(proof::write run.sh <<'SH'
echo "done"
[[ -n ${VERBOSE:-} ]] && echo "verbose"
SH
)"
  capture bash "${script}"
  assert "${STDOUT}" == done
  assert "${STATUS}" == 1
}

test_a_source_of_it_returns_1_and_stops_a_set_e_script() {
  local lib
  lib="$(proof::write defaults.sh <<'SH'
LEVEL=info
[[ -n ${VERBOSE:-} ]] && LEVEL=debug
SH
)"
  capture bash -c 'source "$1"; echo "source: $?"' _ "${lib}"
  assert "${STDOUT}" == "source: 1"
  capture bash -c 'set -e; source "$1"; echo "after"' _ "${lib}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_the_bash_source_guard_runs_main_but_fails_every_source() {
  local script
  script="$(proof::write main.sh <<'SH'
main() { echo "main"; }
[[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@"
SH
)"
  capture bash "${script}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == main
  capture bash -c 'source "$1"; echo "source: $?"' _ "${script}"
  assert "${STDOUT}" == "source: 1"
}

test_the_if_returns_0_when_the_test_is_false() {
  capture bash -c 'set -e; source "$1"; log::debug "x"; echo "built"' _ "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == built
}

test_the_if_still_runs_the_command_when_the_test_holds() {
  capture bash -c 'source "$1"; DEBUG=1 log::debug "x"' _ "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDERR}" == "debug: x"
}

test_return_0_at_the_end_returns_0() {
  capture bash -c 'f() { [[ -n ${x:-} ]] && echo "$x"; return 0; }; f'
  assert "${STATUS}" == 0
}

test_or_return_1_fails_on_purpose() {
  capture bash -c 'f() { [[ -f $1 ]] || return 1; }; f /nonexistent'
  assert "${STATUS}" == 1
}

test_a_list_that_starts_with_an_action_fails_when_a_step_fails() {
  capture bash -c 'f() { cd "$1" && [[ -f Makefile ]] && echo make; }; f /nonexistent'
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_and_or_true_returns_0() {
  capture bash -c 'f() { [[ -n ${x:-} ]] && echo "$x" || true; }; f'
  assert "${STATUS}" == 0
}

test_a_list_that_prints_fails_when_there_is_nothing_like_grep() {
  capture bash -c 'f() { [[ -n ${branch:-} ]] && echo "(${branch})"; }; f'
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
  capture bash -c 'f() { [[ -n ${branch:-} ]] && echo "(${branch})"; }; branch=main; f'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "(main)"
}

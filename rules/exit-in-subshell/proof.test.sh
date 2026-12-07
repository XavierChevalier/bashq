#!/usr/bin/env bash
# Proof of exit-in-subshell: an exit or a return in a pipeline stage,
# ( … ), $( … ) or <( … ) only ends that subshell; the script, or the
# function, goes on. Each row of the section's "What bash 5.2 does" table
# is a case.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
find . -name '*.lock' | while read -r f; do
  echo "locked: $f" >&2
  exit 1
done
echo "make release"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
while read -r f; do
  echo "locked: $f" >&2
  exit 1
done < <(find . -name '*.lock')
echo "make release"
SH
)"
  cd "$(test::tmp_dir)"
  touch db.lock
}

# _run <code>: runs the code with bash, from a file.
_run() {
  local file
  file="$(proof::write "run-$RANDOM.sh" <<<"$1")"
  capture bash "${file}"
}

test_bashq_reports_the_exit_in_the_loop() {
  proof::reports exit-in-subshell "${BAD}"
  proof::silent exit-in-subshell "${FIXED}"
}

test_bashq_does_not_report_the_guard_nor_exit_0_nor_lastpipe() {
  local file
  file="$(proof::write ok.sh <<'SH'
( cd "$1" || exit; make )
x=$( [[ -f $1 ]] || exit 0; cat "$1" )
( exit 3 )
(return 0 2>/dev/null) && sourced=1
SH
)"
  proof::silent exit-in-subshell "${file}"
}

test_the_exit_in_the_loop_ends_only_the_loop_and_the_script_goes_on() {
  capture bash "${BAD}"
  assert "${STDERR}" == "locked: ./db.lock"
  assert "${STDOUT}" == "make release"
  assert "${STATUS}" == 0
}

test_the_loop_fed_by_a_process_substitution_exits_the_script() {
  capture bash "${FIXED}"
  assert "${STDERR}" == "locked: ./db.lock"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_with_set_e_the_pipeline_fails_and_the_script_stops_with_1() {
  _run 'set -e
echo x | while read -r l; do exit 1; done
echo next'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_with_set_e_exit_0_never_stops_it() {
  _run 'set -e
echo x | while read -r l; do exit 0; done
echo next'
  assert "${STDOUT}" == next
  assert "${STATUS}" == 0
}

test_with_lastpipe_the_exit_ends_the_script() {
  _run 'shopt -s lastpipe
echo x | while read -r l; do exit 1; done
echo next'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_an_exit_in_an_earlier_stage_is_lost_under_set_e() {
  _run 'set -e
{ echo log; exit 1; } | cat >/dev/null
echo next'
  assert "${STDOUT}" == next
  assert "${STATUS}" == 0
}

test_with_pipefail_an_earlier_stage_stops_the_script() {
  _run 'set -eo pipefail
{ echo log; exit 1; } | cat >/dev/null
echo next'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_a_return_in_the_loop_lets_the_function_go_on() {
  _run 'f() {
  echo x | while read -r l; do return 1; done
  echo next
}
f
echo "f: $?"'
  assert "${STDOUT}" == "next
f: 0"
}

test_with_set_e_the_script_stops_instead_of_f_returning_1() {
  _run 'set -e
f() {
  echo x | while read -r l; do return 1; done
  echo next
}
f
echo "after f"'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_with_set_e_in_a_condition_the_function_goes_on() {
  _run 'set -e
f() {
  echo x | while read -r l; do return 1; done
  echo next
}
if f; then echo "f: 0"; fi'
  assert "${STDOUT}" == "next
f: 0"
}

test_an_assignment_from_a_failing_substitution_stops_set_e() {
  _run 'set -e
x=$(false || exit 1)
echo next'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_local_returns_0_and_the_script_goes_on_with_x_empty() {
  _run 'set -e
f() {
  local x=$(false || exit 1)
  echo "next x=${x}"
}
f'
  assert "${STDOUT}" == "next x="
  assert "${STATUS}" == 0
}

test_the_status_of_a_substitution_is_lost_in_an_argument_and_a_for_list() {
  _run 'echo "got [$(exit 3)]"
echo "echo: $?"
for w in $(exit 3); do :; done
echo "for: $?"'
  assert "${STDOUT}" == "got []
echo: 0
for: 0"
}

test_the_status_of_a_process_substitution_is_lost() {
  _run 'set -eo pipefail
cat <(exit 1)
echo next'
  assert "${STDOUT}" == next
  assert "${STATUS}" == 0
}

test_a_subshell_status_becomes_the_status_of_the_subshell_command() {
  _run '( echo "no file" >&2; exit 1 )
echo "status: $?"'
  assert "${STDOUT}" == "status: 1"
  assert "${STDERR}" == "no file"
}

test_the_guard_skips_the_rest_of_the_subshell() {
  _run '( cd /nonexistent 2>/dev/null || exit; echo make )
echo "status: $?"'
  assert "${STDOUT}" == "status: 1"
}

test_a_lone_exit_3_in_a_subshell_sets_the_status() {
  _run '( exit 3 )
echo "status: $?"'
  assert "${STDOUT}" == "status: 3"
}

test_return_in_a_subshell_tells_whether_the_file_is_sourced() {
  local file
  file="$(proof::write sourced.sh <<'SH'
if (return 0 2>/dev/null); then echo sourced; else echo run; fi
SH
)"
  capture bash "${file}"
  assert "${STDOUT}" == run
  capture bash -c 'source "$1"' _ "${file}"
  assert "${STDOUT}" == sourced
}

test_a_group_instead_of_a_subshell_exits_the_script() {
  _run '[[ -f /nonexistent ]] || { echo "no file" >&2; exit 1; }
echo next'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_the_status_tested_where_it_lands_exits_the_script() {
  _run 'x=$(false) || exit 4
echo next'
  assert "${STATUS}" == 4
  _run 'echo x | while read -r l; do exit 5; done || exit
echo next'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 5
}

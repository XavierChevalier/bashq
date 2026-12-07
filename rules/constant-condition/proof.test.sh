#!/usr/bin/env bash
# Proof of constant-condition: a condition made only of literals gives the
# same answer whatever the script is given, and a loop on a false one never
# runs. The loops left to unbounded-loop never end, a file test reads the
# disk, and a literal next to an expansion is ShellCheck's SC2157.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
name=$1
if [[ -n name ]]; then echo "named"; fi
if [[ yes ]]; then echo "yes"; fi
if [[ 1 -eq 1 ]]; then echo "one"; fi
if [ a = b ]; then echo "a is b"; fi
if (( 2 > 1 )); then echo "two"; fi
if test "no" = yes; then echo "configured"; fi
if true; then echo "true"; fi
if false; then echo "false"; fi
while false; do echo "while false"; break; done
until true; do echo "until true"; break; done
while (( 0 )); do echo "while 0"; break; done
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
name=$1
if [[ -n $name ]]; then echo "named"; fi
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
x=$1
while true; do break; done
until false; do break; done
while (( 1 )); do break; done
if [[ true ]]; then echo "true"; fi
if [ -d /tmp ]; then echo "tmp"; fi
if [[ -n "$x " ]]; then echo "x"; fi
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_literal_conditions() {
  proof::reports constant-condition "${BAD}"
  assert "${STDOUT}" contains "backup.sh:3:4 warning this condition is made of literals: its answer never changes [constant-condition]"
  assert "$(grep -c '\[constant-condition\]' <<<"${STDOUT}")" == 11
  proof::silent constant-condition "${FIXED}"
}

test_bashq_reports_each_literal_condition_at_its_place() {
  proof::reports constant-condition "${BAD}"
  local place
  for place in 3:4 4:4 5:4 6:4 7:4 8:4 9:4 10:4 11:7 12:7 13:7; do
    assert "${STDOUT}" contains "backup.sh:${place} warning this condition is made of literals"
  done
}

test_bashq_leaves_endless_loops_boolean_words_file_tests_and_expansions() {
  proof::silent constant-condition "${NOT_REPORTED}"
}

test_the_answers_never_change_and_the_loops_never_run() {
  local expected=$'named\nyes\none\ntwo\ntrue'
  capture bash "${BAD}" ""
  assert "${STDOUT}" == "${expected}"
  capture bash "${BAD}" "backup"
  assert "${STDOUT}" == "${expected}"
  capture env name= yes= bash "${BAD}" "1"
  assert "${STDOUT}" == "${expected}"
}

test_a_forgotten_dollar_tests_the_name_not_the_variable() {
  capture bash "${BAD}" ""
  assert "${STDOUT}" contains "named"
  capture bash "${FIXED}" ""
  assert "${STDOUT}" empty
  capture bash "${FIXED}" "backup"
  assert "${STDOUT}" == "named"
}

test_while_true_until_false_and_while_1_never_end() {
  proof::requires timeout
  local loop
  for loop in 'while true; do :; done' 'until false; do :; done' 'while (( 1 )); do :; done'; do
    capture timeout 0.2 bash -c "${loop}"
    echo "loop: ${loop}"
    assert "${STATUS}" == 124
  done
}

test_a_file_test_reads_the_disk() {
  capture bash -c '[ -d logs ]'
  assert "${STATUS}" == 1
  mkdir logs
  capture bash -c '[ -d logs ]'
  assert "${STATUS}" == 0
}

test_a_literal_next_to_an_expansion_is_always_true_and_shellcheck_reports_it() {
  capture bash -c 'x=; [[ -n "$x " ]]'
  assert "${STATUS}" == 0
  proof::requires shellcheck
  capture shellcheck --format=gcc "${NOT_REPORTED}"
  assert "${STDOUT}" contains "SC2157"
}

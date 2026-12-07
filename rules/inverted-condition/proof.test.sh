#!/usr/bin/env bash
# Proof of inverted-condition: a negated comparison gives the same answer as
# the opposite operator without the !, on numbers and strings, except on a
# value that is not a number, where the ! turns bash's error into a success.
# The string < and > of [[ ]] have no opposite: [[ a >= b ]] does not parse.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
n=$1
if ! [[ $n -le 3 ]]; then echo "more than 3"; fi
if [[ ! $n -lt 3 ]]; then echo "3 or more"; fi
if ! (( n < 3 )); then echo "not below 3"; fi
if ! [[ $1 != b ]]; then echo "b"; fi
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
n=$1
if [[ $n -gt 3 ]]; then echo "more than 3"; fi
if [[ $n -ge 3 ]]; then echo "3 or more"; fi
if (( n >= 3 )); then echo "not below 3"; fi
if [[ $1 == b ]]; then echo "b"; fi
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
f=$1
if ! [[ -f $f ]]; then echo "no file"; fi
if ! [[ $f == a && $f == b ]]; then echo "not both"; fi
if ! [[ $f < b ]]; then echo "not before b"; fi
if ! grep -q x -- "$f"; then echo "no x"; fi
SH
)"
}

test_bashq_reports_the_negated_comparisons() {
  proof::reports inverted-condition "${BAD}"
  assert "${STDOUT}" contains "backup.sh:3:4 note negated comparison: use -gt instead of the ! [inverted-condition]"
  assert "${STDOUT}" contains "backup.sh:4:7 note negated comparison: use -ge instead of the !"
  assert "${STDOUT}" contains "backup.sh:5:4 note negated comparison: use >= instead of the !"
  assert "${STDOUT}" contains "backup.sh:6:4 note negated comparison: use == instead of the !"
  proof::silent inverted-condition "${FIXED}"
}

test_bashq_leaves_file_tests_lists_string_order_and_commands() {
  proof::silent inverted-condition "${NOT_REPORTED}"
}

test_the_opposite_operator_gives_the_same_answer_on_numbers_and_strings() {
  local value bad
  for value in -1 0 2 3 4 10 a b "" x; do
    capture bash "${BAD}" "${value}"
    bad="${STDOUT}"
    capture bash "${FIXED}" "${value}"
    echo "value: [${value}]"
    assert "${bad}" == "${STDOUT}"
  done
}

test_both_scripts_answer_each_value_as_the_page_lists() {
  local -A expected=(
    [-1]="" [0]="" [2]="" [3]="3 or more,not below 3"
    [4]="more than 3,3 or more,not below 3" [10]="more than 3,3 or more,not below 3"
    [a]="" [b]="b" [x]=""
  )
  local value script
  for value in "${!expected[@]}"; do
    for script in "${BAD}" "${FIXED}"; do
      capture bash "${script}" "${value}"
      echo "value: [${value}] script: ${script}"
      assert "${STDOUT//$'\n'/,}" == "${expected[${value}]}"
    done
  done
  capture bash "${BAD}" ""
  assert "${STDOUT}" empty
}

test_on_a_non_number_the_bangs_run_the_branches_for_large_numbers() {
  capture bash "${BAD}" 1.5
  assert "${STDOUT}" == $'more than 3\n3 or more\nnot below 3'
  capture bash "${FIXED}" 1.5
  assert "${STDOUT}" empty
}

test_the_bang_turns_the_error_on_a_non_number_into_a_success() {
  capture bash -c '! [[ $1 -lt 3 ]]' _ 1.5
  assert "${STATUS}" == 0
  assert "${STDERR}" contains "syntax error"
  capture bash -c '[[ $1 -ge 3 ]]' _ 1.5
  assert "${STATUS}" == 1
  capture bash -c '! (( $1 < 3 ))' _ 1.5
  assert "${STATUS}" == 0
  capture bash -c '(( $1 >= 3 ))' _ 1.5
  assert "${STATUS}" == 1
}

test_string_order_has_no_opposite_operator_in_double_brackets() {
  capture bash -c '[[ a >= b ]]'
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "syntax error"
}

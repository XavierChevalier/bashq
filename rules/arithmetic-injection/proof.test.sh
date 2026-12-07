#!/usr/bin/env bash
# Proof of arithmetic-injection: bash evaluates a value used in arithmetic
# as an expression, and the subscript of a[...] in it runs $(...).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write count.sh <<'SH'
#!/usr/bin/env bash
if (( $1 > 0 )); then
  echo "positive"
fi
SH
)"
  FIXED="$(proof::write fixed/count.sh <<'SH'
#!/usr/bin/env bash
[[ $1 =~ ^[0-9]+$ ]] || { echo "not a number: $1" >&2; exit 2; }
if (( $1 > 0 )); then
  echo "positive"
fi
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_unchecked_argument() {
  proof::reports arithmetic-injection "${BAD}"
  proof::silent arithmetic-injection "${FIXED}"
}

test_a_subscript_in_the_argument_runs_a_command() {
  capture bash "${BAD}" 'a[$(touch injected)]'
  assert injected exists
}

test_the_same_value_in_test_brackets_runs_nothing() {
  capture bash -c '[ "$1" -gt 0 ]' _ 'a[$(touch injected)]'
  assert "${STATUS}" == 2
  assert injected !exists
}

test_the_checked_argument_runs_nothing() {
  capture bash "${FIXED}" 'a[$(touch injected)]'
  assert "${STATUS}" == 2
  assert injected !exists
}

test_bashq_points_at_the_argument_and_says_how_to_check_it() {
  proof::reports arithmetic-injection "${BAD}"
  assert "${STDOUT}" contains 'count.sh:2:7 warning $1 is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $1 =~ ^[0-9]+$ ]] || exit 1'
}

test_the_script_runs_the_command_and_succeeds() {
  capture bash "${BAD}" 'a[$(touch injected)]'
  assert "${STATUS}" == 0
  assert injected exists
}

test_the_checked_script_refuses_the_value_and_takes_a_number() {
  capture bash "${FIXED}" 'a[$(touch injected)]'
  assert "${STDERR}" == 'not a number: a[$(touch injected)]'
  capture bash "${FIXED}" 5
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "positive"
}

test_each_reported_form_runs_the_command_of_the_value() {
  local code
  # shellcheck disable=SC2016 # run by the inner bash
  for code in '(( $1 > 0 ))' 'echo $(( $1 * 2 ))' 'let "n = $1"' 'for (( i = 0; i < $1; i++ )); do :; done' \
    '[[ $1 -gt 0 ]]' 'declare -i n; n=$1' 'a=(x y); echo "${a[$1]}"' 's=abc; echo "${s:$1:1}"'; do
    rm -f ran
    capture bash -c "${code}" _ 'a[$(touch ran)]'
    echo "code: ${code}"
    assert ran exists
  done
}

test_no_form_of_the_not_reported_column_runs_the_command_of_the_value() {
  local code
  # shellcheck disable=SC2016 # run by the inner bash
  for code in '[ "$1" -eq 1 ]' 'test "$1" -gt 0' '[[ $1 == 1 ]]' 'shift "$1"' 'f() { return "$1"; }; f' \
    'exit "$1"' 'printf "%d\n" "$1"' 'declare -A m; echo "${m[$1]}"' 'echo "${#1}"'; do
    rm -f ran
    capture bash -c "${code}" _ 'a[$(touch ran)]'
    echo "code: ${code}"
    assert ran !exists
  done
}

test_the_test_builtin_shift_return_exit_and_printf_reject_the_value() {
  local code
  # shellcheck disable=SC2016 # run by the inner bash
  for code in '[ "$1" -eq 1 ]' 'test "$1" -gt 0' 'shift "$1"' 'f() { return "$1"; }; f' 'exit "$1"' \
    'printf "%d" "$1"'; do
    capture bash -c "${code}" _ 'a[$(touch ran)]'
    echo "code: ${code}"
    # 1 or 2, depending on the command and the bash version.
    assert "${STATUS}" != 0
  done
}

test_bashq_reports_each_form_once_per_value_and_function() {
  local file
  # shellcheck disable=SC2016 # the script's expansions
  file="$(proof::write forms.sh <<'SH'
#!/usr/bin/env bash
f1() { (( $1 > 0 )); }
f2() { echo $(( $1 * 2 )); }
f3() { let "n = $1 + 1"; }
f4() { [[ $1 -gt 0 ]]; }
f5() { local -i n; n=$1; }
f6() { local -a arr=(a b c); echo "${arr[$1]}"; }
f7() { local s=abcdef; echo "${s:$1:2}"; }
while getopts n: opt; do n=$OPTARG; done
(( n > 1 ))
read -r line
(( line > 1 ))
SH
)"
  proof::reports arithmetic-injection "${file}"
  # shellcheck disable=SC2016 # bashq's message
  local in_function='$1 is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $1 =~ ^[0-9]+$ ]] || return 1'
  assert "${STDOUT}" contains "forms.sh:2:11 warning ${in_function}"
  assert "${STDOUT}" contains "forms.sh:3:17 warning ${in_function}"
  assert "${STDOUT}" contains "forms.sh:4:17 warning ${in_function}"
  assert "${STDOUT}" contains "forms.sh:5:11 warning ${in_function}"
  assert "${STDOUT}" contains "forms.sh:6:22 warning ${in_function}"
  assert "${STDOUT}" contains "forms.sh:7:42 warning ${in_function}"
  assert "${STDOUT}" contains "forms.sh:8:34 warning ${in_function}"
  assert "${STDOUT}" contains 'forms.sh:10:4 warning $n is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $n =~ ^[0-9]+$ ]] || exit 1'
  assert "${STDOUT}" contains 'forms.sh:12:4 warning $line is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $line =~ ^[0-9]+$ ]] || exit 1'
  assert "$(grep -c '\[arithmetic-injection\]' <<<"${STDOUT}")" == 9
}

test_bashq_takes_the_checks_and_not_a_self_comparison_or_a_quoted_regex() {
  local file
  # shellcheck disable=SC2016 # the script's expansions
  file="$(proof::write checks.sh <<'SH'
#!/usr/bin/env bash
g1() { [[ $1 =~ ^[0-9]+$ ]] || return 1; (( $1 > 0 )); }
g2() { case $1 in ''|*[!0-9]*) return 1 ;; esac; (( $1 > 0 )); }
g3() { [ "$1" -eq "$1" ] || return 1; (( $1 > 0 )); }
g4() { [[ $1 == +([0-9]) ]] && (( $1 > 0 )); }
g5() { [[ $1 -eq $1 ]] && (( $1 > 0 )); }
g6() { [[ $1 =~ "^[0-9]+$" ]] && (( $1 > 0 )); }
SH
)"
  proof::reports arithmetic-injection "${file}"
  assert "${STDOUT}" contains "checks.sh:6:11 warning"
  assert "${STDOUT}" contains "checks.sh:7:37 warning"
  assert "$(grep -c '\[arithmetic-injection\]' <<<"${STDOUT}")" == 2
}

test_a_self_comparison_runs_the_command_once_per_side() {
  # shellcheck disable=SC2016 # run by the inner bash
  capture bash -c '[[ $1 -eq $1 ]]' _ 'a[$(echo "the command ran" >&2)]'
  assert "${STDERR}" == "the command ran"$'\n'"the command ran"
}

test_a_quoted_regex_matches_its_own_text_not_digits() {
  # shellcheck disable=SC2016 # run by the inner bash
  capture bash -c '[[ $1 =~ "^[0-9]+$" ]]' _ 5
  assert "${STATUS}" == 1
}

test_bashq_does_not_report_what_bash_rejects_or_the_script_computes() {
  local file
  # shellcheck disable=SC2016 # the script's expansions
  file="$(proof::write safe.sh <<'SH'
#!/usr/bin/env bash
g1() { [ "$1" -eq 1 ]; }
g2() { test "$1" -gt 0; }
g3() { [[ $1 == 1 ]]; }
g4() { shift "$1"; }
g5() { printf '%d\n' "$1"; }
g6() { declare -A map; echo "${map[$1]}"; }
g7() { echo "${#1}"; }
(( $# > 1 ))
progress() { (( $1 * 100 / $2 )); }
for i in 1 2 3; do progress "$i" 3; done
SH
)"
  proof::silent arithmetic-injection "${file}"
}

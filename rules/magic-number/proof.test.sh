#!/usr/bin/env bash
# Proof of magic-number. No claim about how bash behaves for the rule
# itself: naming a number is a convention, and the named number computes the
# same. The cases check that bashq reports the numbers where the section
# says it reads them, with the message of docs/rules.md, and not the ones it
# leaves alone. The claims about bash are run: $? holds statuses compared
# with 126, 127, 128…, $# is the count of arguments, and a quoted let
# expression is read as arithmetic (bashq missed its numbers before).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write retry.sh <<'SH'
#!/usr/bin/env bash
tries="$1"
if (( tries > 5 )); then
  echo "giving up" >&2
  exit 1
fi
SH
)"
  FIXED="$(proof::write fixed/retry.sh <<'SH'
#!/usr/bin/env bash
readonly MAX_TRIES=5
tries="$1"
if (( tries > MAX_TRIES )); then
  echo "giving up" >&2
  exit 1
fi
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_unnamed_number() {
  proof::reports magic-number "${BAD}"
  assert "${STDOUT}" contains "retry.sh:3:15 note 5 is a magic number: name it with a readonly constant [magic-number]"
  proof::silent magic-number "${FIXED}"
}

test_computations_and_numeric_comparisons_are_read() {
  local script
  script="$(proof::write read.sh <<'SH'
#!/usr/bin/env bash
(( n > 11 ))
echo "$(( secs / 12 ))"
let 'm = n * 13'
for (( i = 0; i < 14; i++ )); do :; done
[[ $n -ge 15 ]]
[ "$n" -lt 16 ]
test "$n" -ne 17
SH
)"
  proof::check magic-number "${script}"
  local found
  for found in 2:8:11 3:18:12 4:5:13 5:19:14 6:11:15 7:12:16 8:15:17; do
    assert "${STDOUT}" contains "read.sh:${found%:*} note ${found##*:} is a magic number: name it with a readonly constant [magic-number]"
  done
  assert "$(grep -c '\[magic-number\]' <<<"${STDOUT}")" -eq 7
}

test_small_numbers_names_counts_statuses_and_arguments_are_not_reported() {
  local script
  script="$(proof::write exempt.sh <<'SH'
#!/usr/bin/env bash
(( n > 0 )); (( n == 1 )); (( n < 2 )); (( n != -1 ))
(( max = 5 ))
let limit=40
[[ $# -gt 3 ]]
(( $# > 3 ))
[ "$?" -eq 127 ]
echo "${arr[5]}"
sleep 5
head -n 20 file
exit 3
SH
)"
  proof::silent magic-number "${script}"
}

test_bash_reads_a_quoted_let_as_an_expression() {
  capture bash -c "n=2; let 'm = n * 13'; echo \"\${m}\""
  assert "${STDOUT}" == 26
}

test_the_named_number_computes_the_same() {
  capture bash "${BAD}" 6
  assert "${STATUS}" == 1
  capture bash "${FIXED}" 6
  assert "${STATUS}" == 1
  capture bash "${BAD}" 5
  assert "${STATUS}" == 0
  capture bash "${FIXED}" 5
  assert "${STATUS}" == 0
}

test_dollar_hash_is_the_count_of_arguments() {
  capture bash -c 'echo "$#"' _ a 'b c' d
  assert "${STDOUT}" == 3
}

test_dollar_question_holds_126_127_and_128_plus_a_signal() {
  printf 'echo hi\n' >not-executable
  capture bash -c './not-executable; echo "$?"'
  assert "${STDOUT}" == 126
  capture bash -c 'no-such-command-here; echo "$?"'
  assert "${STDOUT}" == 127
  capture bash -c 'sleep 5 & kill -TERM "$!"; wait "$!"; echo "$?"'
  assert "${STDOUT}" == 143 # 128 + 15, SIGTERM
}

test_over_the_limit_the_script_gives_up() {
  capture bash "${BAD}" 6
  assert "${STDERR}" == "giving up"
  capture bash "${FIXED}" 6
  assert "${STDERR}" == "giving up"
}

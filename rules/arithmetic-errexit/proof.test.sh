#!/usr/bin/env bash
# Proof of arithmetic-errexit: an arithmetic command whose value is 0 has a
# status of 1, and set -e (or -e in the shebang) stops the script there, on
# the first iteration of a counter that starts at 0.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
set -e
count=0
for f in a b; do
  (( count++ ))
  echo "copied ${f}"
done
echo "copied ${count} files"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
set -e
count=0
for f in a b; do
  count=$((count + 1))
  echo "copied ${f}"
done
echo "copied ${count} files"
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
set -e
i=0
(( ++i ))
(( 1 ))
(( i < 5 ))
(( !done ))
(( n = 0 )) || true
if (( i - 1 )); then echo "not 1"; fi
echo "i=${i}"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_counter_under_set_e() {
  proof::reports arithmetic-errexit "${BAD}"
  assert "${STDOUT}" contains "backup.sh:5:3 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=\$((i + 1)), or add || true [arithmetic-errexit]"
  proof::silent arithmetic-errexit "${FIXED}"
}

test_bashq_leaves_comparisons_pre_increments_numbers_lists_and_conditions() {
  proof::silent arithmetic-errexit "${NOT_REPORTED}"
}

test_bashq_leaves_scripts_without_set_e_or_that_turn_it_off() {
  local script
  script="$(proof::write off.sh <<'SH'
#!/usr/bin/env bash
set -e
set +e
i=0
(( i++ ))
echo "i=${i}"
SH
)"
  proof::silent arithmetic-errexit "${script}"
  capture bash "${script}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "i=1"
}

test_bashq_counts_the_e_of_the_shebang_as_a_set_e() {
  local script
  script="$(proof::write shebang.sh <<'SH'
#!/bin/bash -e
total=1
(( total - 1 ))
echo "carried on"
SH
)"
  proof::reports arithmetic-errexit "${script}"
  assert "${STDOUT}" contains "shebang.sh:3:1 error this arithmetic command fails when its value is 0"
}

test_a_value_of_0_is_a_status_of_1() {
  capture bash -c 'i=0; (( i++ ))'
  assert "${STATUS}" == 1
  capture bash -c '(( n = 0 ))'
  assert "${STATUS}" == 1
  capture bash -c 'total=1; (( total - 1 ))'
  assert "${STATUS}" == 1
  capture bash -c 'count=0; let count--'
  assert "${STATUS}" == 1
  capture bash -c 'i=1; (( i++ ))'
  assert "${STATUS}" == 0
}

test_set_e_stops_the_script_on_the_first_iteration() {
  capture bash "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_the_fix_counts_every_file() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'copied a\ncopied b\ncopied 2 files'
}

test_a_pre_increment_from_0_succeeds_and_fails_only_from_minus_1() {
  capture bash -c 'set -e; i=0; (( ++i )); echo "i=$i"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "i=1"
  capture bash -c 'i=-1; (( ++i ))'
  assert "${STATUS}" == 1
}

test_the_e_of_the_shebang_stops_the_script_too() {
  [[ -x /bin/bash ]] || test::skip "no /bin/bash"
  local script
  script="$(proof::write shebang.sh <<'SH'
#!/bin/bash -e
total=1
(( total - 1 ))
echo "carried on"
SH
)"
  chmod +x "${script}"
  proof::reports arithmetic-errexit "${script}"
  capture "${script}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_comparisons_stop_the_script_and_lists_and_conditions_do_not() {
  capture bash "${NOT_REPORTED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "i=1"
  capture bash -c 'set -e; (( 3 < 2 )); echo "carried on"'
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

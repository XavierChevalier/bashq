#!/usr/bin/env bash
# Proof of duplication. No claim about how bash behaves: the rule measures
# copies (15 commands and keywords over 10 lines). The cases check the
# thresholds, where the finding goes, and that the fix (one function in a
# library both scripts source) prints what the copies printed.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _block <n> [<per line>]: prints n echo commands, <per line> on a line.
_block() {
  local i per="${2:-1}"
  for ((i = 1; i <= $1; i++)); do
    printf 'echo "step %d"' "${i}"
    if ((i % per == 0 || i == $1)); then printf '\n'; else printf '; '; fi
  done
}

before_each() {
  cd "$(test::tmp_dir)"
  { echo '#!/usr/bin/env bash'; echo 'echo deploy'; _block 15; } >deploy.sh
  { echo '#!/usr/bin/env bash'; echo 'echo rollback'; echo 'echo back'; _block 15; } >rollback.sh
  mkdir fixed
  { echo '# Steps shared by deploy and rollback: source this file.'; echo 'steps() {'; _block 15; echo '}'; } >fixed/lib.sh
  printf '#!/usr/bin/env bash\nsource "${0%%/*}/lib.sh"\necho deploy\nsteps\n' >fixed/deploy.sh
  printf '#!/usr/bin/env bash\nsource "${0%%/*}/lib.sh"\necho rollback\necho back\nsteps\n' >fixed/rollback.sh
}

test_bashq_reports_the_later_copy_and_names_the_earlier() {
  proof::reports duplication deploy.sh rollback.sh
  assert "${STDOUT}" contains "rollback.sh:4 warning 15 lines duplicate deploy.sh:3-17 [duplication]"
  assert "${STDOUT}" !contains "deploy.sh:3 warning"
  proof::silent duplication fixed
}

test_bashq_needs_15_commands() {
  { echo '#!/usr/bin/env bash'; _block 14; } >a.sh
  cp a.sh b.sh
  proof::silent duplication a.sh b.sh
}

test_bashq_needs_10_lines() {
  { echo '#!/usr/bin/env bash'; _block 15 3; } >a.sh
  cp a.sh b.sh
  proof::silent duplication a.sh b.sh
}

test_bashq_reports_three_copies_once_per_pair() {
  { echo '#!/usr/bin/env bash'; _block 15; } >restore.sh
  proof::check duplication deploy.sh rollback.sh restore.sh
  assert "$(grep -c '\[duplication\]' <<<"${STDOUT}")" == 3
  assert "${STDOUT}" contains "restore.sh:2 warning 15 lines duplicate deploy.sh:3-17"
  assert "${STDOUT}" contains "rollback.sh:4 warning 15 lines duplicate deploy.sh:3-17"
  assert "${STDOUT}" contains "rollback.sh:4 warning 15 lines duplicate restore.sh:2-16"
}

test_bashq_duplicates_lists_every_block() {
  { echo '#!/usr/bin/env bash'; _block 15; } >restore.sh
  capture "${BASHQ}" duplicates deploy.sh rollback.sh restore.sh
  assert "${STDOUT}" contains "deploy.sh:3-17 = restore.sh:2-16"
  assert "${STDOUT}" contains "deploy.sh:3-17 = rollback.sh:4-18"
  assert "${STDOUT}" contains "restore.sh:2-16 = rollback.sh:4-18"
  assert "$(grep -c '^15 lines, 15 units: ' <<<"${STDOUT}")" == 3
  assert "${STDOUT}" contains "3 duplicated blocks, 45 duplicated lines in 3 files"
}

test_sarif_carries_the_earlier_copy_as_a_related_location() {
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule duplication --format sarif -- deploy.sh rollback.sh
  assert "${STDOUT}" contains '"relatedLocations"'
  local related
  related="$(grep -A10 '"relatedLocations"' <<<"${STDOUT}")"
  assert "${related}" contains '"uri": "deploy.sh"'
  assert "${related}" contains '"startLine": 3,'
  assert "${related}" contains '"endLine": 17'
}

test_the_shared_function_prints_what_the_copies_printed() {
  local name copy shared
  for name in deploy rollback; do
    copy="$(bash "${name}.sh")"
    shared="$(bash "fixed/${name}.sh")"
    assert "${shared}" == "${copy}"
  done
}

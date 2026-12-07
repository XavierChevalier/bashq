#!/usr/bin/env bash
# Proof of identical-branches: two branches of an if chain, or two items of
# a case, that do the same can be merged with || or a|b without changing
# what the script does. A case item that falls through (;& or ;;&) runs
# more than its own body, and is not the same as another.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database, or says what the command of $1 does.
set -euo pipefail

# Prints a step.
say() {
  echo "$*"
}

if [[ $1 == full ]]; then
  say "dump the database"
elif [[ $1 == help ]]; then
  say "usage: backup.sh full|daily|help"
elif [[ $1 == daily ]]; then
  say "dump the database"
fi
case $1 in
  full) say "upload" ;;
  help) ;;
  daily) say "upload" ;;
esac
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database, or says what the command of $1 does.
set -euo pipefail

# Prints a step.
say() {
  echo "$*"
}

if [[ $1 == full ]] || [[ $1 == daily ]]; then
  say "dump the database"
elif [[ $1 == help ]]; then
  say "usage: backup.sh full|daily|help"
fi
case $1 in
  full|daily) say "upload" ;;
  help) ;;
esac
SH
)"
}

test_bashq_reports_the_copied_branches() {
  proof::reports identical-branches "${BAD}"
  assert "${STDOUT}" contains "backup.sh:14:1 warning this branch does the same as an earlier one: merge their conditions [identical-branches]"
  assert "${STDOUT}" contains "backup.sh:20:3 warning this branch does the same as an earlier one: join their patterns (a|b) [identical-branches]"
  proof::silent identical-branches "${FIXED}"
}

test_the_merged_conditions_and_patterns_do_the_same() {
  local arg bad_out
  for arg in full daily help other; do
    capture bash "${BAD}" "${arg}"
    bad_out="${STDOUT}"
    capture bash "${FIXED}" "${arg}"
    assert "${STDOUT}" == "${bad_out}"
  done
  capture bash "${FIXED}" daily
  assert "${STDOUT}" == "dump the database
upload"
}

test_indentation_and_comments_do_not_matter() {
  local layout
  layout="$(proof::write layout.sh <<'SH'
if [[ $1 == a ]]; then
  echo "x"; echo "y"
elif [[ $1 == b ]]; then
  # the same steps
      echo "x"
      echo "y"
fi
SH
)"
  proof::reports identical-branches "${layout}"
  assert "${STDOUT}" contains "layout.sh:3:1 warning this branch does the same as an earlier one: merge their conditions"
}

test_quoting_counts_as_it_can_change_what_a_branch_does() {
  local quoted
  quoted="$(proof::write quoted.sh <<'SH'
if [[ $1 == a ]]; then
  echo "$2"
elif [[ $1 == b ]]; then
  echo $2
fi
SH
)"
  proof::silent identical-branches "${quoted}"
  capture bash "${quoted}" a '1  2'
  assert "${STDOUT}" == "1  2"
  capture bash "${quoted}" b '1  2'
  assert "${STDOUT}" == "1 2"
}

test_an_item_that_falls_through_runs_more_than_its_body() {
  local through
  through="$(proof::write through.sh <<'SH'
case $1 in
  a) echo "x" ;&
  b) echo "x" ;;
esac
case $1 in
  a*) echo "y" ;;&
  *a) echo "y" ;;
esac
SH
)"
  proof::silent identical-branches "${through}"
  capture bash "${through}" a
  assert "${STDOUT}" == "x
x
y
y"
  capture bash "${through}" b
  assert "${STDOUT}" == "x"
}

test_empty_items_are_not_compared() {
  local empty
  empty="$(proof::write empty.sh <<'SH'
case $1 in
  a) ;;
  b) ;;
  *) echo "other" ;;
esac
SH
)"
  proof::silent identical-branches "${empty}"
}

#!/usr/bin/env bash
# Proof of duplicate-condition: an elif that tests a condition made of
# tests already tested earlier in the chain never runs its branch. A
# condition that runs a command, reads $RANDOM or assigns may answer
# differently the second time, and its branch can run. ShellCheck finds
# the same pattern twice in a case (SC2221, SC2222).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Says what the backup of the mode of $1 keeps.
set -euo pipefail

# Prints a line.
say() {
  echo "$*"
}

# The modes.
readonly FULL=full
readonly DAILY=daily

# The default number of days.
days=7
readonly MONTH=30

say "mode: $1"
say "kept by default: ${days} days"
if [[ $1 == "${FULL}" ]]; then
  say "keeps ${MONTH} days"
elif [[ $1 == "${FULL}" ]]; then
  say "keeps 7 days"
fi
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Says what the backup of the mode of $1 keeps.
set -euo pipefail

# Prints a line.
say() {
  echo "$*"
}

# The modes.
readonly FULL=full
readonly DAILY=daily

# The default number of days.
days=7
readonly MONTH=30

say "mode: $1"
say "kept by default: ${days} days"
if [[ $1 == "${FULL}" ]]; then
  say "keeps ${MONTH} days"
elif [[ $1 == "${DAILY}" ]]; then
  say "keeps 7 days"
fi
SH
)"
}

test_bashq_reports_the_repeated_condition() {
  proof::reports duplicate-condition "${BAD}"
  assert "${STDOUT}" contains "backup.sh:22:1 warning this condition was already tested earlier in the chain: its branch never runs [duplicate-condition]"
  proof::silent duplicate-condition "${FIXED}"
}

test_the_repeated_branch_never_runs() {
  local arg
  for arg in full daily other ""; do
    capture bash "${BAD}" "${arg}"
    assert "${STATUS}" == 0
    assert "${STDOUT}" !contains "keeps 7 days"
  done
  capture bash "${FIXED}" daily
  assert "${STDOUT}" contains "keeps 7 days"
}

test_a_function_may_answer_differently_the_second_time() {
  local fn
  fn="$(proof::write fn.sh <<'SH'
#!/usr/bin/env bash
n=0
second() { n=$((n + 1)); ((n == 2)); }
if second; then
  echo "first"
elif second; then
  echo "second"
fi
SH
)"
  proof::silent duplicate-condition "${fn}"
  capture bash "${fn}"
  assert "${STDOUT}" == "second"
}

test_read_may_answer_differently_the_second_time() {
  local rd
  rd="$(proof::write read.sh <<'SH'
#!/usr/bin/env bash
if read -r line && [[ $line == yes ]]; then
  echo "first"
elif read -r line && [[ $line == yes ]]; then
  echo "second"
fi
SH
)"
  proof::silent duplicate-condition "${rd}"
  capture bash -c 'printf "no\nyes\n" | bash "$1"' _ "${rd}"
  assert "${STDOUT}" == "second"
}

test_an_assignment_or_random_may_answer_differently() {
  local changing
  changing="$(proof::write changing.sh <<'SH'
#!/usr/bin/env bash
n=0
if (( n++ == 1 )); then
  echo "first"
elif (( n++ == 1 )); then
  echo "second"
fi
RANDOM=1
if (( RANDOM % 2 == 0 )); then
  echo "even"
elif (( RANDOM % 2 == 0 )); then
  echo "even later"
fi
SH
)"
  proof::silent duplicate-condition "${changing}"
  capture bash "${changing}"
  assert "${STDOUT}" contains "second"
  capture bash -c 'RANDOM=1; a=$RANDOM; b=$RANDOM; [[ $a != "$b" ]]'
  assert "${STATUS}" == 0
}

test_a_command_substitution_may_answer_differently() {
  local subst
  subst="$(proof::write subst.sh <<'SH'
#!/usr/bin/env bash
tick() { echo x >>ticks; wc -l <ticks; }
if [[ $(tick) -eq 2 ]]; then
  echo "first"
elif [[ $(tick) -eq 2 ]]; then
  echo "second"
fi
SH
)"
  proof::silent duplicate-condition "${subst}"
  cd "$(test::tmp_dir)"
  capture bash "${subst}"
  assert "${STDOUT}" == "second"
}

test_the_same_pattern_twice_in_a_case_never_runs_and_shellcheck_finds_it() {
  local twice
  twice="$(proof::write twice.sh <<'SH'
#!/usr/bin/env bash
case $1 in
  full) echo "first" ;;
  full) echo "second" ;;
esac
SH
)"
  capture bash "${twice}" full
  assert "${STDOUT}" == "first"
  proof::requires shellcheck
  capture shellcheck "${twice}"
  assert "${STDOUT}" contains "SC2221"
  assert "${STDOUT}" contains "SC2222"
}

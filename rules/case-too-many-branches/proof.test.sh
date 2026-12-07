#!/usr/bin/env bash
# Proof of case-too-many-branches: no claim about how bash behaves but the
# fix's, that a dispatch to "cmd::$1" checked with declare -F runs the
# command of the value and rejects the others. The other cases check the
# count of its page: one branch per pattern list, over 30. One shows that a
# second branch for a value already handled never runs.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _case <branches> <lines before>
#   Prints a function cli whose case, at line <lines before> + 2, column 3,
#   has <branches> branches, the last one a|b|c).
_case() {
  local i
  for ((i = 0; i < $2; i++)); do echo "# line $((i + 1))"; done
  echo 'cli() {'
  echo '  case $1 in'
  for ((i = 1; i < $1; i++)); do echo "    c${i}) echo ${i} ;;"; done
  echo '    a | b | c) echo abc ;;'
  echo '  esac'
  echo '}'
}

before_each() {
  cd "$(test::tmp_dir)"
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
cmd::build() { echo "building"; }
cmd::test() { echo "testing"; }
cli() {
  declare -F "cmd::$1" >/dev/null || { echo "unknown command: $1" >&2; return 2; }
  "cmd::$1" "${@:2}"
}
cli "$@"
SH
}

test_bashq_reports_34_branches_on_the_case() {
  { echo '#!/usr/bin/env bash'; _case 34 0; echo 'cli "$@"'; } >cli.sh
  proof::reports case-too-many-branches cli.sh
  assert "${STDOUT}" contains "cli.sh:3:3 warning case has 34 branches (max 30) [case-too-many-branches]"
  # Further down the file, the finding follows the case.
  _case 34 38 >deep.sh
  proof::reports case-too-many-branches deep.sh
  assert "${STDOUT}" contains "deep.sh:40:3 warning case has 34 branches (max 30) [case-too-many-branches]"
  proof::silent case-too-many-branches fixed.sh
}

test_30_pass_and_31_are_reported() {
  _case 30 0 >at.sh
  proof::silent case-too-many-branches at.sh
  _case 31 0 >over.sh
  proof::reports case-too-many-branches over.sh
  assert "${STDOUT}" contains "over.sh:2:3 warning case has 31 branches (max 30)"
}

test_a_pattern_list_is_one_branch() {
  # 30 branches, the last a|b|c: 32 patterns.
  _case 30 0 >at.sh
  assert "$(grep -c 'a | b | c)' at.sh)" == 1
  proof::silent case-too-many-branches at.sh
}

test_a_second_branch_for_the_same_value_never_runs() {
  capture bash -c 'case $1 in build) echo "build 1" ;; test) echo test ;; build) echo "build 2" ;; esac' _ build
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "build 1"
}

test_the_dispatch_runs_the_command_of_the_value() {
  capture bash fixed.sh build
  assert "${STDOUT}" == building
  capture bash fixed.sh test
  assert "${STDOUT}" == testing
}

test_declare_f_rejects_a_value_with_no_function() {
  capture bash fixed.sh deploy
  assert "${STATUS}" == 2
  assert "${STDERR}" == "unknown command: deploy"
  # Not a command of the system either: rm is not run.
  mkdir build
  capture bash fixed.sh rm -rf build
  assert "${STATUS}" == 2
  assert "${STDERR}" == "unknown command: rm"
  assert build is_dir
}

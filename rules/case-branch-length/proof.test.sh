#!/usr/bin/env bash
# Proof of case-branch-length: no claim about how bash behaves but the
# fix's, that a branch moved to a function does what it did. The other cases
# check the length of docs/rules.md: from the pattern to the ;; (or to the
# last command when there is none), over 10 lines.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _branch <lines>
#   Prints a deploy) branch of <lines> lines, pattern and ;; included.
_branch() {
  local i
  echo '    deploy)'
  for ((i = 3; i <= $1; i++)); do echo "      echo \"step $((i - 2)) of \$2\""; done
  echo '      ;;'
}

before_each() {
  cd "$(test::tmp_dir)"
  {
    echo '#!/usr/bin/env bash'
    for i in {2..49}; do echo "# line ${i}"; done
    echo 'cli() {'
    echo '  case $1 in'
    _branch 18
    echo '    *) return 2 ;;'
    echo '  esac'
    echo '}'
    echo 'cli "$@"'
  } >cli.sh
  {
    echo '#!/usr/bin/env bash'
    echo 'cmd::deploy() {'
    for i in {1..16}; do echo "  echo \"step ${i} of \$1\""; done
    echo '}'
    echo 'cli() {'
    echo '  case $1 in'
    echo '    deploy) cmd::deploy "${@:2}" ;;'
    echo '    *) return 2 ;;'
    echo '  esac'
    echo '}'
    echo 'cli "$@"'
  } >fixed.sh
}

test_bashq_reports_the_18_line_branch() {
  proof::reports case-branch-length cli.sh
  assert "${STDOUT}" contains "cli.sh:52:5 warning case branch deploy) is 18 lines long (max 10) [case-branch-length]"
  proof::silent case-branch-length fixed.sh
}

test_the_branch_moved_to_a_function_does_the_same() {
  capture bash cli.sh deploy v1.2
  local long="${STDOUT}"
  assert "$(wc -l <<<"${long}")" -eq 16
  capture bash fixed.sh deploy v1.2
  assert "${STDOUT}" == "${long}"
}

test_10_lines_pass_and_11_are_reported() {
  { echo 'case $1 in'; _branch 10; echo 'esac'; } >at.sh
  proof::silent case-branch-length at.sh
  { echo 'case $1 in'; _branch 11; echo 'esac'; } >over.sh
  proof::reports case-branch-length over.sh
  assert "${STDOUT}" contains "case branch deploy) is 11 lines long (max 10)"
}

test_a_last_branch_without_its_double_semicolon_ends_at_its_last_command() {
  {
    echo 'case $1 in'
    echo '  deploy)'
    for i in {1..10}; do echo "    echo ${i}"; done
    echo ''
    echo ''
    echo 'esac'
  } >last.sh
  proof::reports case-branch-length last.sh
  assert "${STDOUT}" contains "case branch deploy) is 11 lines long (max 10)"
}

test_the_patterns_are_shown_as_written() {
  { echo 'case $1 in'; _branch 11 | sed 's/deploy)/deploy | ship)/'; echo 'esac'; } >two.sh
  proof::reports case-branch-length two.sh
  assert "${STDOUT}" contains "case branch deploy | ship) is 11 lines long"
}

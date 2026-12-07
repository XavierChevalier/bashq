#!/usr/bin/env bash
# Proof of function-length. No claim about how bash behaves: the rule
# measures a function in lines. The cases check the length its page and
# docs/metrics.md define: from the line of the name to the line of the
# closing brace, blank and comment lines included, over 70 reported.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _function <name> <lines>
#   Prints a function of <lines> lines: its name, steps announced by
#   comments and separated by blank lines, its closing brace.
_function() {
  local i
  echo "# Runs the steps."
  echo "$1() {"
  for ((i = 3; i <= $2; i++)); do
    case $((i % 3)) in
      0) echo "  # Step ${i}" ;;
      1) echo "  echo ${i}" ;;
      2) echo ;;
    esac
  done
  echo "}"
}

before_each() {
  cd "$(test::tmp_dir)"
}

test_bashq_reports_71_lines_and_not_70() {
  { echo '#!/usr/bin/env bash'; _function build 71; } >long.sh
  proof::reports function-length long.sh
  assert "${STDOUT}" contains "long.sh:3 warning build is 71 lines long (max 70) [function-length]"
  { echo '#!/usr/bin/env bash'; _function build 70; } >fixed.sh
  proof::silent function-length fixed.sh
}

test_blank_and_comment_lines_count() {
  # 71 lines, of which only 23 are commands.
  _function build 71 >long.sh
  assert "$(grep -c '^  echo' long.sh)" == 23
  proof::reports function-length long.sh
  assert "${STDOUT}" contains "long.sh:2 warning build is 71 lines long (max 70)"
}

test_the_comment_above_the_function_does_not_count() {
  { echo "# Line 1 of the comment."; _function build 70; } >f.sh
  assert "$(wc -l <f.sh)" -eq 72
  proof::silent function-length f.sh
}

test_the_length_runs_from_the_name_to_the_closing_brace() {
  # The brace on the line after the name: the name's line is the first.
  {
    echo 'build()'
    echo '{'
    for i in {1..68}; do echo "  echo ${i}"; done
    echo '}'
  } >f.sh
  proof::reports function-length f.sh
  assert "${STDOUT}" contains "f.sh:1 warning build is 71 lines long (max 70)"
}

test_splitting_along_the_comments_passes() {
  {
    _function build::compile 40
    _function build::package 40
    echo 'build() { build::compile; build::package; }'
  } >split.sh
  proof::silent function-length split.sh
}

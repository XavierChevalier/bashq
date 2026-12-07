#!/usr/bin/env bash
# Proof of parse-error: what bashq reports as a parse error, bash rejects
# too (bash -n fails at the same line), and a POSIX sh script parses as
# bash. zsh syntax is not bash: bash -n rejects it. The check fails on a
# parse error whatever the baseline or the comments say.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  cat >deploy.sh <<'SH'
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
}
deploy "$@"
SH
  mkdir fixed
  cat >fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
deploy() {
  if [[ -n "$1" ]]; then
    rm -rf /tmp/build
  fi
}
deploy "$@"
SH
}

test_bashq_reports_the_file_bash_cannot_parse() {
  proof::reports parse-error deploy.sh
  assert "${STDOUT}" contains "deploy.sh:5:1 error \`}\` can only be used to close a block [parse-error]"
  proof::silent parse-error fixed/deploy.sh
}

test_bash_rejects_it_at_the_same_line() {
  capture bash -n deploy.sh
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "deploy.sh: line 5: syntax error near unexpected token \`}'"
  capture bash -n fixed/deploy.sh
  assert "${STATUS}" == 0
}

test_bash_stops_with_status_2_without_running_the_function() {
  capture bash deploy.sh release
  assert "${STATUS}" == 2
  assert "${STDOUT}" empty
}

test_the_file_is_not_measured() {
  capture "${BASHQ}" check --shellcheck never --no-baseline --format json -- deploy.sh
  assert "${STDOUT}" contains '"functions": 0'
  assert "${STDOUT}" !contains '"rule": "hardcoded-tmp"'
  assert "$(grep -c '"rule":' <<<"${STDOUT}")" == 1
  assert "${STDOUT}" contains '"rule": "parse-error"'
  capture "${BASHQ}" check --shellcheck never --no-baseline --format json -- fixed/deploy.sh
  assert "${STDOUT}" contains '"functions": 1'
  assert "${STDOUT}" contains '"rule": "file-comment"'
  assert "${STDOUT}" contains '"rule": "strict-mode"'
  assert "${STDOUT}" contains '"rule": "hardcoded-tmp"'
}

test_a_baseline_cannot_tolerate_it() {
  capture "${BASHQ}" baseline --shellcheck never --baseline baseline.tsv -- deploy.sh
  assert baseline.tsv !has "parse-error"
  capture "${BASHQ}" check --shellcheck never --baseline baseline.tsv -- deploy.sh
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "[parse-error]"
}

test_a_disable_comment_cannot_tolerate_it() {
  sed -i.orig '5i\
# bashq-disable-next-line parse-error -- generated
' deploy.sh
  capture "${BASHQ}" check --shellcheck never --no-baseline -- deploy.sh
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "deploy.sh:6:1 error \`}\` can only be used to close a block [parse-error]"
  assert "${STDOUT}" contains "deploy.sh:5 error bashq-disable-next-line turns off parse-error, which no comment can turn off: remove it [disable-directive]"
}

test_a_posix_sh_script_parses_as_bash() {
  cat >posix <<'SH'
#!/bin/sh
for f in "$@"; do
  case "$f" in
    *.txt) printf '%s\n' "$(basename "$f")" ;;
  esac
done
SH
  proof::silent parse-error posix
  capture bash -n posix
  assert "${STATUS}" == 0
  capture bash posix notes/todo.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == todo.txt
}

test_a_posix_sh_script_parses_as_posix_sh_too() {
  proof::requires dash
  cat >posix <<'SH'
#!/bin/sh
for f in "$@"; do
  case "$f" in
    *.txt) printf '%s\n' "$(basename "$f")" ;;
  esac
done
SH
  capture dash -n posix
  assert "${STATUS}" == 0
  capture dash posix notes/todo.txt
  assert "${STATUS}" == 0
  assert "${STDOUT}" == todo.txt
}

test_bashq_parses_a_sh_script_as_bash() {
  printf '#!/bin/sh\nif [[ -n "$1" ]]; then echo "$1"; fi\n' >posix
  proof::silent parse-error posix
}

test_zsh_syntax_is_a_parse_error_for_bashq_and_bash() {
  printf '#!/usr/bin/env zsh\nfor f (*.txt) print -r -- $f\n' >list.sh
  proof::reports parse-error list.sh
  assert "${STDOUT}" contains "list.sh:2:1 error \`for foo\` must be followed by \`in\`, \`do\`, \`;\`, or a newline [parse-error]"
  capture bash -n list.sh
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "line 2: syntax error near unexpected token \`('"
}

test_zsh_accepts_its_own_syntax() {
  proof::requires zsh
  printf '#!/usr/bin/env zsh\nfor f (*.txt) print -r -- $f\n' >list.sh
  capture zsh -n list.sh
  assert "${STATUS}" == 0
}

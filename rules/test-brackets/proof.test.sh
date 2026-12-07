#!/usr/bin/env bash
# Proof of test-brackets: [ … ] splits an unquoted operand into words and
# expands its globs, so [ -n $x ] is true when $x is empty and fails when $x
# holds a space or a glob; [[ … ]] does neither, and knows &&, ||, pattern ==
# and =~, which [ rejects. dash, a POSIX sh, has no [[.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
x="$1"
if [ -n $x ]; then
  echo set
else
  echo empty
fi
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
x="$1"
if [[ -n $x ]]; then
  echo set
else
  echo empty
fi
SH
)"
  cd "$(test::tmp_dir)"
}

# _script <name> <first line>: writes a script that runs [ and prints its
# path.
_script() {
  printf '%s\n[ -n "$1" ]\n' "$2" | proof::write "$1"
}

test_bashq_reports_the_single_brackets() {
  proof::reports test-brackets "${BAD}"
  assert "${STDOUT}" contains "backup.sh:3:4 note [ in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]"
  proof::silent test-brackets "${FIXED}"
}

test_bashq_reports_test_too() {
  proof::reports test-brackets "$(printf '#!/bin/bash\ntest -n "$1"\n' | proof::write t.sh)"
  assert "${STDOUT}" contains "t.sh:2:1 note test in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]"
}

test_a_shebang_naming_bash_ksh_zsh_or_mksh_has_double_brackets() {
  local shebang i=0
  for shebang in '#!/bin/bash' '#!/usr/bin/env bash' '#!/usr/bin/env -S bash -e' '#!/bin/ksh' '#!/usr/bin/zsh' '#!/bin/mksh'; do
    i=$((i + 1))
    echo "shebang: ${shebang}"
    proof::reports test-brackets "$(_script "s${i}.sh" "${shebang}")"
  done
  proof::reports test-brackets "$(printf '[ -n "$1" ]\n' | proof::write lib.bash)"
}

test_sh_dash_and_a_sh_file_without_shebang_are_exempt() {
  proof::silent test-brackets "$(_script sh.sh '#!/bin/sh')"
  proof::silent test-brackets "$(_script dash.sh '#!/bin/dash')"
  proof::silent test-brackets "$(printf '[ -n "$1" ]\n' | proof::write lib.sh)"
}

test_dash_has_no_double_brackets() {
  proof::requires dash
  capture dash -c '[[ -n x ]]'
  assert "${STATUS}" == 127
  assert "${STDERR}" contains "[[: not found"
}

test_single_brackets_find_an_empty_value_set() {
  capture bash "${BAD}" ""
  assert "${STDOUT}" == "set"
  capture bash "${FIXED}" ""
  assert "${STDOUT}" == "empty"
}

test_single_brackets_split_a_value_with_spaces() {
  capture bash "${BAD}" "two words"
  assert "${STDERR}" contains "binary operator expected"
  assert "${STDOUT}" == "empty"
  capture bash "${FIXED}" "two words"
  assert "${STDERR}" empty
  assert "${STDOUT}" == "set"
}

test_single_brackets_expand_a_glob() {
  touch a.log b.log
  capture bash -c '[ $1 = "*.log" ]' _ '*.log'
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "too many arguments"
  capture bash -c '[[ $1 = "*.log" ]]' _ '*.log'
  assert "${STATUS}" == 0
}

test_double_brackets_know_and_and_or() {
  capture bash -c '[[ -n a && -z "" ]] && [[ -z a || -n b ]]'
  assert "${STATUS}" == 0
  capture bash -c '[ -n a && -z "" ]'
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "missing \`]'"
}

test_double_brackets_match_a_pattern_with_equals() {
  capture bash -c '[[ backup.tgz == *.tgz ]]'
  assert "${STATUS}" == 0
  capture bash -c '[ backup.tgz == "*.tgz" ]'
  assert "${STATUS}" == 1
}

test_double_brackets_match_a_regex() {
  capture bash -c '[[ v1.2 =~ ^v[0-9]+ ]]'
  assert "${STATUS}" == 0
  capture bash -c '[ v1.2 =~ "^v[0-9]+" ]'
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "binary operator expected"
}

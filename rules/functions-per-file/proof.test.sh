#!/usr/bin/env bash
# Proof of functions-per-file. No claim about how bash behaves: the rule
# counts the functions a file defines. The cases check the count of
# docs/rules.md: over 30, nested functions included, on line 1.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _functions <prefix> <from> <to>
#   Prints functions <prefix><from> to <prefix><to>.
_functions() {
  local i
  for ((i = $2; i <= $3; i++)); do echo "$1${i}() { echo ${i}; }"; done
}

before_each() {
  cd "$(test::tmp_dir)"
}

test_bashq_reports_31_functions_and_not_30() {
  { echo '#!/usr/bin/env bash'; _functions f 1 31; } >many.sh
  proof::reports functions-per-file many.sh
  assert "${STDOUT}" contains "many.sh:1 warning file defines 31 functions (max 30) [functions-per-file]"
  { echo '#!/usr/bin/env bash'; _functions f 1 30; } >at.sh
  proof::silent functions-per-file at.sh
}

test_nested_functions_count() {
  {
    echo '#!/usr/bin/env bash'
    _functions f 1 29
    echo 'outer() {'
    echo '  inner() { :; }'
    echo '}'
  } >nested.sh
  proof::reports functions-per-file nested.sh
  assert "${STDOUT}" contains "nested.sh:1 warning file defines 31 functions (max 30)"
}

test_one_library_per_group_passes() {
  mkdir lib
  _functions net:: 1 16 >lib/net.sh
  _functions fs:: 1 15 >lib/fs.sh
  proof::silent functions-per-file lib/net.sh lib/fs.sh
}

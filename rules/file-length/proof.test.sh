#!/usr/bin/env bash
# Proof of file-length: no claim about how bash behaves but the fix's, that
# a script that sources libraries runs their code as if it were its own. The
# other cases check the count: lines of the file, over 1000, on line 1.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _lines <n> <from>
#   Prints <n> lines of code, numbered from <from>.
_lines() {
  local i
  for ((i = $2; i < $2 + $1; i++)); do echo "echo ${i}"; done
}

before_each() {
  cd "$(test::tmp_dir)"
}

test_bashq_reports_1001_lines_and_not_1000() {
  { echo '#!/usr/bin/env bash'; _lines 1000 2; } >long.sh
  proof::reports file-length long.sh
  assert "${STDOUT}" contains "long.sh:1 warning file is 1001 lines long (max 1000) [file-length]"
  { echo '#!/usr/bin/env bash'; _lines 999 2; } >at.sh
  proof::silent file-length at.sh
}

test_blank_and_comment_lines_count() {
  { echo '#!/usr/bin/env bash'; for i in {1..500}; do echo "# step ${i}"; echo; done; } >long.sh
  proof::reports file-length long.sh
  assert "${STDOUT}" contains "long.sh:1 warning file is 1001 lines long (max 1000)"
}

test_the_split_into_sourced_libraries_passes_and_runs_the_same() {
  { echo '#!/usr/bin/env bash'; _lines 1000 2; } >long.sh
  mkdir lib
  _lines 500 2 >lib/first.sh
  _lines 500 502 >lib/second.sh
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/first.sh"
source "$(dirname "${BASH_SOURCE[0]}")/lib/second.sh"
SH
  proof::silent file-length fixed.sh lib/first.sh lib/second.sh
  capture bash long.sh
  local long="${STDOUT}"
  assert "${long}" starts_with $'2\n3\n'
  assert "${long}" ends_with $'\n1000\n1001'
  capture bash fixed.sh
  assert "${STDOUT}" == "${long}"
}

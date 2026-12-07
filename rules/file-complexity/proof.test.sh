#!/usr/bin/env bash
# Proof of file-complexity: no claim about how bash behaves but the fix's,
# that a script that sources libraries runs their functions. The other cases
# check the sum of its page: the cognitive complexity of the functions
# and of the top level added up, over 200, on line 1, while every function
# can stay under cognitive-complexity's max.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _functions <from> <to>
#   Prints functions step<from> to step<to>, each of cognitive complexity 15:
#   15 ifs in a row.
_functions() {
  local i j
  for ((i = $1; i <= $2; i++)); do
    echo "step${i}() {"
    for ((j = 1; j <= 15; j++)); do echo "  if [[ \${1:-} == ${j} ]]; then echo ${i}.${j}; fi"; done
    echo '}'
  done
}

before_each() {
  cd "$(test::tmp_dir)"
  # 16 functions of 15: 240.
  { echo '#!/usr/bin/env bash'; _functions 1 16; } >tool.sh
}

test_bashq_reports_240_on_line_1() {
  proof::reports file-complexity tool.sh
  assert "${STDOUT}" contains "tool.sh:1 warning file has a cognitive complexity of 240 in total: split it into libraries (max 200) [file-complexity]"
  mkdir lib
  _functions 1 8 >lib/first.sh
  _functions 9 16 >lib/second.sh
  proof::silent file-complexity lib/first.sh lib/second.sh
}

test_every_function_can_be_under_the_max_of_cognitive_complexity() {
  proof::silent cognitive-complexity tool.sh
  assert "$("${BASHQ}" metrics --format tsv -- tool.sh | awk -F'\t' 'NR > 1 { print $4 }' | sort -u)" == 15
}

test_the_top_level_counts_in_the_total() {
  { echo '#!/usr/bin/env bash'; _functions 1 13; echo 'if [[ -n ${1:-} ]]; then :; fi'; } >top.sh
  # 13 × 15 + 1
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule file-complexity \
    --max file-complexity=195 -- top.sh
  assert "${STDOUT}" contains "top.sh:1 warning file has a cognitive complexity of 196 in total: split it into libraries (max 195)"
}

test_200_passes() {
  { echo '#!/usr/bin/env bash'; _functions 1 13; echo 'f() {'; for i in {1..5}; do echo "  if [[ -n \$${i} ]]; then :; fi"; done; echo '}'; } >at.sh
  proof::silent file-complexity at.sh
  echo 'if [[ -n ${1:-} ]]; then :; fi' >>at.sh
  proof::reports file-complexity at.sh
  assert "${STDOUT}" contains "at.sh:1 warning file has a cognitive complexity of 201 in total: split it into libraries (max 200)"
}

test_the_libraries_sourced_by_the_script_run_the_same() {
  mkdir lib
  _functions 1 8 >lib/first.sh
  _functions 9 16 >lib/second.sh
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/lib/first.sh"
source "$(dirname "${BASH_SOURCE[0]}")/lib/second.sh"
SH
  echo 'step16 3; step1 15' >>tool.sh
  echo 'step16 3; step1 15' >>fixed.sh
  capture bash tool.sh
  assert "${STDOUT}" == $'16.3\n1.15'
  capture bash fixed.sh
  assert "${STDOUT}" == $'16.3\n1.15'
  proof::silent file-complexity fixed.sh lib/first.sh lib/second.sh
}

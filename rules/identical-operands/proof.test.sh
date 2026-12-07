#!/usr/bin/env bash
# Proof of identical-operands: an operator with the same value on both
# sides gives a known answer: "$a" == "$a" is true, n - n is 0, a test ||
# the same test is the test. Unquoted, the right side of == is a pattern,
# so [[ $a == $a ]] is false for a value like [ab]. a * a is a square, not
# a constant. A side with $( … ) or $RANDOM changes between the two sides.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Says whether the checksum of $1 is the one of $2.
set -euo pipefail

# The two checksums.
a="$1"
b="$2"

[[ "$a" == "$a" ]] && echo "match" || echo "differ"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Says whether the checksum of $1 is the one of $2.
set -euo pipefail

# The two checksums.
a="$1"
b="$2"

[[ $a == "$b" ]] && echo "match" || echo "differ"
SH
)"
}

test_bashq_reports_the_same_sides() {
  proof::reports identical-operands "${BAD}"
  assert "${STDOUT}" contains "backup.sh:9:9 warning both sides of == are the same: one of them is probably a typo [identical-operands]"
  proof::silent identical-operands "${FIXED}"
}

test_the_same_quoted_sides_are_always_equal() {
  capture bash "${BAD}" 1111 2222
  assert "${STDOUT}" == "match"
  capture bash "${FIXED}" 1111 2222
  assert "${STDOUT}" == "differ"
  capture bash "${FIXED}" 1111 1111
  assert "${STDOUT}" == "match"
}

test_unquoted_the_right_side_is_a_pattern() {
  local unquoted
  unquoted="$(proof::write unquoted.sh <<'SH'
#!/usr/bin/env bash
a="$1"
[[ $a == $a ]] && echo "equal" || echo "not equal"
SH
)"
  proof::reports identical-operands "${unquoted}"
  assert "${STDOUT}" contains "unquoted.sh:3:7 warning both sides of == are the same"
  capture bash "${unquoted}" abc
  assert "${STDOUT}" == "equal"
  capture bash "${unquoted}" '[ab]'
  assert "${STDOUT}" == "not equal"
}

test_n_minus_n_is_always_0() {
  local n
  for n in 0 7 -3 '1+1'; do
    capture bash -c 'n=$1; echo $(( n - n )); (( n - n ))' _ "${n}"
    assert "${STDOUT}" == "0"
    assert "${STATUS}" == 1
  done
  proof::reports identical-operands "$(printf '%s\n' 'n=$1' '(( n - n )) && echo nonzero' | proof::write minus.sh)"
  assert "${STDOUT}" contains "minus.sh:2:6 warning both sides of - are the same"
}

test_the_same_test_twice_is_one_test() {
  local f status
  cd "$(test::tmp_dir)"
  touch present
  for f in present missing; do
    capture bash -c '[[ -f $1 ]]' _ "${f}"
    status="${STATUS}"
    capture bash -c '[[ -f $1 ]] || [[ -f $1 ]]' _ "${f}"
    assert "${STATUS}" == "${status}"
  done
  proof::reports identical-operands "$(printf '%s\n' 'f=$1' '[[ -f $f ]] || [[ -f $f ]]' | proof::write twice.sh)"
  assert "${STDOUT}" contains "twice.sh:2:13 warning both sides of || are the same"
}

test_a_times_a_is_a_square() {
  capture bash -c 'a=3; echo $(( a * a )) $(( a + a ))'
  assert "${STDOUT}" == "9 6"
  proof::silent identical-operands "$(printf '%s\n' 'a=$1' 'echo $(( a * a )) $(( a + a ))' | proof::write square.sh)"
}

test_a_command_substitution_or_random_differs_between_the_sides() {
  local subst
  subst="$(proof::write subst.sh <<'SH'
#!/usr/bin/env bash
tick() { echo x >>ticks; wc -l <ticks; }
[[ $(tick) == $(tick) ]] && echo "equal" || echo "not equal"
RANDOM=1
(( RANDOM - RANDOM )) && echo "RANDOM - RANDOM is not 0"
SH
)"
  proof::silent identical-operands "${subst}"
  cd "$(test::tmp_dir)"
  capture bash "${subst}"
  assert "${STDOUT}" == "not equal
RANDOM - RANDOM is not 0"
}

test_two_literals_are_constant_condition() {
  local literals
  literals="$(printf '%s\n' 'if test yes = yes; then echo always; fi' | proof::write literals.sh)"
  proof::silent identical-operands "${literals}"
  proof::reports constant-condition "${literals}"
  assert "${STDOUT}" contains "literals.sh:1:4 warning this condition is made of literals"
  capture bash "${literals}"
  assert "${STDOUT}" == "always"
}

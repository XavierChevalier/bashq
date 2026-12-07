#!/usr/bin/env bash
# Proof of nested-ternary. No claim about how bash behaves: the rule
# enforces a style (no ?: inside a ?:). The cases check that bashq reports
# the section's two examples, a ?: in the condition, each inner ?: once, and
# not the fix (an if / elif); and that the fix gives the same values.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write calc.sh <<'SH'
#!/usr/bin/env bash
echo $(( $1 < 0 ? -1 : $1 == 0 ? 0 : 1 ))
SH
)"
  FIXED="$(proof::write fixed/calc.sh <<'SH'
#!/usr/bin/env bash
if (( $1 < 0 )); then
  echo -1
elif (( $1 == 0 )); then
  echo 0
else
  echo 1
fi
SH
)"
}

test_bashq_reports_the_inner_ternary() {
  proof::reports nested-ternary "${BAD}"
  assert "${STDOUT}" contains "calc.sh:2:32 warning nested ?: operators: use an if [nested-ternary]"
  proof::silent nested-ternary "${FIXED}"
}

test_a_ternary_in_either_value_or_in_the_condition_is_reported() {
  local file
  file="$(proof::write all.sh <<'SH'
#!/usr/bin/env bash
(( x = a ? b ? 1 : 2 : 3 ))
y=$(( a ? 1 : b ? 2 : 3 ))
(( z = (a ? b : c) ? 1 : 2 ))
echo "${x} ${y} ${z}"
SH
)"
  proof::reports nested-ternary "${file}"
  assert "$(grep -c '\[nested-ternary\]' <<<"${STDOUT}")" == 3
  assert "${STDOUT}" contains "all.sh:2:14 warning nested ?:"
  assert "${STDOUT}" contains "all.sh:3:17 warning nested ?:"
  assert "${STDOUT}" contains "all.sh:4:11 warning nested ?:"
}

test_each_inner_ternary_is_reported_once() {
  local file
  file="$(proof::write deep.sh <<'SH'
#!/usr/bin/env bash
echo $(( a ? 1 : b ? 2 : c ? 3 : 4 ))
SH
)"
  proof::reports nested-ternary "${file}"
  assert "$(grep -c '\[nested-ternary\]' <<<"${STDOUT}")" == 2
  assert "${STDOUT}" contains "deep.sh:2:20 warning nested ?:"
  assert "${STDOUT}" contains "deep.sh:2:28 warning nested ?:"
}

test_a_single_ternary_beside_another_is_not_reported() {
  local file
  file="$(proof::write single.sh <<'SH'
#!/usr/bin/env bash
echo $(( $1 < 0 ? -1 : 1 )) $(( $1 == 0 ? 0 : 1 ))
SH
)"
  proof::silent nested-ternary "${file}"
}

test_the_nested_ternary_gives_the_sign() {
  capture bash "${BAD}" -5
  assert "${STDOUT}" == "-1"
  capture bash "${BAD}" 0
  assert "${STDOUT}" == "0"
  capture bash "${BAD}" 7
  assert "${STDOUT}" == "1"
}

test_the_if_gives_the_values_of_the_nested_ternary() {
  local n
  for n in -5 0 7; do
    capture bash "${BAD}" "${n}"
    assert "$(bash "${FIXED}" "${n}")" == "${STDOUT}"
  done
}

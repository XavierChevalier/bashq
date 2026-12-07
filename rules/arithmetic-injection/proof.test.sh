#!/usr/bin/env bash
# Proof of arithmetic-injection: bash evaluates a value used in arithmetic
# as an expression, and the subscript of a[...] in it runs $(...).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write count.sh <<'SH'
#!/usr/bin/env bash
if (( $1 > 0 )); then
  echo "positive"
fi
SH
)"
  FIXED="$(proof::write fixed/count.sh <<'SH'
#!/usr/bin/env bash
[[ $1 =~ ^[0-9]+$ ]] || { echo "not a number: $1" >&2; exit 2; }
if (( $1 > 0 )); then
  echo "positive"
fi
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_unchecked_argument() {
  proof::reports arithmetic-injection "${BAD}"
  proof::silent arithmetic-injection "${FIXED}"
}

test_a_subscript_in_the_argument_runs_a_command() {
  capture bash "${BAD}" 'a[$(touch injected)]'
  assert injected exists
}

test_the_same_value_in_test_brackets_runs_nothing() {
  capture bash -c '[ "$1" -gt 0 ]' _ 'a[$(touch injected)]'
  assert "${STATUS}" == 2
  assert injected !exists
}

test_the_checked_argument_runs_nothing() {
  capture bash "${FIXED}" 'a[$(touch injected)]'
  assert "${STATUS}" == 2
  assert injected !exists
}

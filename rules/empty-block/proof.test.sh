#!/usr/bin/env bash
# Proof of empty-block: a then, else, loop body or last case branch that
# holds only : or true does nothing. The cases check that bashq reports
# them and not the fix; that `if ! a; then b; fi` does what
# `if a; then :; else b; fi` did, and that removing an empty else or last
# case branch changes nothing; that an empty case branch before others keeps
# its values out of them; and that a comment silences the rule.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write check.sh <<'SH'
#!/usr/bin/env bash
if [[ -f "$1" ]]; then :; else
  echo "missing: $1" >&2
  exit 1
fi
echo "found: $1"
SH
)"
  FIXED="$(proof::write fixed/check.sh <<'SH'
#!/usr/bin/env bash
if [[ ! -f "$1" ]]; then
  echo "missing: $1" >&2
  exit 1
fi
echo "found: $1"
SH
)"
  cd "$(test::tmp_dir)"
  touch present
}

test_bashq_reports_the_empty_then() {
  proof::reports empty-block "${BAD}"
  assert "${STDOUT}" contains "check.sh:2:19 warning then does nothing: remove it, or invert the condition [empty-block]"
  proof::silent empty-block "${FIXED}"
}

test_the_inverted_condition_does_what_the_empty_then_did() {
  local file bad
  for file in present absent; do
    echo "file: ${file}"
    capture bash "${BAD}" "${file}"
    bad="${STATUS}|${STDOUT}|${STDERR}"
    capture bash "${FIXED}" "${file}"
    assert "${STATUS}|${STDOUT}|${STDERR}" == "${bad}"
  done
  assert "${bad}" == "1||missing: absent"
}

test_the_empty_then_lets_a_present_file_through() {
  capture bash "${BAD}" present
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "found: present"
  assert "${STDERR}" empty
}

test_bashq_reports_an_empty_elif_else_loop_body_and_last_branch() {
  local file
  file="$(proof::write all.sh <<'SH'
#!/usr/bin/env bash
if [[ $1 == a ]]; then
  echo a
elif [[ $1 == b ]]; then
  :
else
  true
fi
for f in *; do :; done
case "$1" in
  a) echo a ;;
  *) ;;
esac
SH
)"
  proof::reports empty-block "${file}"
  assert "${STDOUT}" contains "then does nothing"
  assert "${STDOUT}" contains "else does nothing"
  assert "${STDOUT}" contains "loop body does nothing"
  assert "${STDOUT}" contains "case branch does nothing"
  assert "${STDOUT}" contains "all.sh:4:21 warning then does nothing: remove it, or invert the condition [empty-block]"
  assert "${STDOUT}" contains "all.sh:6:1 warning else does nothing: remove it [empty-block]"
  assert "${STDOUT}" contains "all.sh:9:1 warning loop body does nothing: remove the loop, or say in a comment that it waits on its condition [empty-block]"
  assert "${STDOUT}" contains "all.sh:12:3 warning case branch does nothing: remove it [empty-block]"
  assert "$(grep -c '\[empty-block\]' <<<"${STDOUT}")" == 4
}

test_removing_an_empty_else_or_last_branch_changes_nothing() {
  local with without
  with="$(bash -c 'if false; then echo then; else :; fi; echo "if: $?"; case x in a) echo a ;; *) ;; esac; echo "case: $?"')"
  without="$(bash -c 'if false; then echo then; fi; echo "if: $?"; case x in a) echo a ;; esac; echo "case: $?"')"
  assert "${with}" == $'if: 0\ncase: 0'
  assert "${without}" == "${with}"
}

test_an_empty_branch_before_others_keeps_its_values_out_of_them() {
  local file
  file="$(proof::write options.sh <<'SH'
#!/usr/bin/env bash
case "$1" in
  -v) ;;
  *) echo "usage: options.sh [-v]" >&2; exit 2 ;;
esac
echo "ok"
SH
)"
  proof::silent empty-block "${file}"
  capture bash "${file}" -v
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "ok"
  capture bash -c 'case "$1" in *) echo "usage" >&2; exit 2 ;; esac' _ -v
  assert "${STATUS}" == 2
}

test_without_the_empty_branch_v_falls_into_the_usage() {
  local file
  file="$(proof::write options.sh <<'SH'
#!/usr/bin/env bash
case "$1" in
  -v) ;;
  *) echo "usage: options.sh [-v]" >&2; exit 2 ;;
esac
echo "ok"
SH
)"
  sed -i '/^  -v) ;;$/d' "${file}"
  capture bash "${file}" -v
  assert "${STATUS}" == 2
  assert "${STDOUT}" empty
  assert "${STDERR}" == "usage: options.sh [-v]"
}

test_a_comment_in_the_block_says_it_is_deliberate() {
  local file
  file="$(proof::write lock.sh <<'SH'
#!/usr/bin/env bash
lock=/tmp/lock
if [[ -f $lock ]]; then
  : # another run holds the lock: nothing to do
fi
SH
)"
  proof::silent empty-block "${file}"
}

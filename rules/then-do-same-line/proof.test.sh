#!/usr/bin/env bash
# Proof of then-do-same-line. No claim about how bash behaves: where then
# and do stand is a layout convention (Google's shell style guide), and both
# layouts run the same. The cases check that bashq reports a then or a do
# alone on its line with the message of docs/rules.md, not the fix nor a
# condition over several lines, and that the `for x in …; { …; }` form,
# which has no do, runs in bash.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
file="$1"
if [[ -f "${file}" ]]
then
  echo "found ${file}"
fi
for host in a b
do
  echo "${host}"
done
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
file="$1"
if [[ -f "${file}" ]]; then
  echo "found ${file}"
fi
for host in a b; do
  echo "${host}"
done
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_then_and_do_alone_on_their_line() {
  proof::reports then-do-same-line "${BAD}"
  assert "${STDOUT}" contains "backup.sh:4:1 note then is alone on its line: put it after the condition, \`; then\` [then-do-same-line]"
  assert "${STDOUT}" contains "backup.sh:8:1 note do is alone on its line: put it after the condition, \`; do\` [then-do-same-line]"
  proof::silent then-do-same-line "${FIXED}"
}

test_a_condition_over_several_lines_ending_with_then_is_not_reported() {
  local script
  script="$(proof::write long.sh <<'SH'
#!/usr/bin/env bash
if [[ -n "$1" ]] &&
  [[ -n "$2" ]]; then
  echo both
fi
while [[ -n "$1" ]] &&
  [[ -z "$2" ]]; do
  shift
done
SH
)"
  proof::silent then-do-same-line "${script}"
}

test_the_brace_form_of_for_runs_without_do() {
  local script
  script="$(proof::write brace.sh <<'SH'
#!/usr/bin/env bash
for host in a b; { echo "${host}"; }
SH
)"
  proof::silent then-do-same-line "${script}"
  capture bash "${script}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'a\nb'
}

test_both_layouts_run_the_same() {
  touch present
  capture bash "${BAD}" present
  local bad="${STDOUT}"
  capture bash "${FIXED}" present
  assert "${STDOUT}" == "${bad}"
  assert "${STDOUT}" == $'found present\na\nb'
}

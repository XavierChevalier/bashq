#!/usr/bin/env bash
# Proof of read-without-ifs: while read into one variable, without IFS=,
# trims the blanks (spaces and tabs) at both ends of every line; IFS= keeps
# them. With several variables, or -a, read splits on IFS, which is the
# point. A missing -r, which eats backslashes, is ShellCheck's SC2162.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write import.sh <<'SH'
#!/usr/bin/env bash
while read -r line; do
  echo "[${line}]"
done <"$1"
SH
)"
  FIXED="$(proof::write fixed/import.sh <<'SH'
#!/usr/bin/env bash
while IFS= read -r line; do
  echo "[${line}]"
done <"$1"
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
while read -r key value; do
  echo "[${key}] [${value}]"
done <"$1"
while read -r -a words; do
  echo "${#words[@]}"
done <"$1"
SH
)"
  DATA="$(printf '  indented\t\ntab\tinside  \n' | proof::write data.txt)"
}

test_bashq_reports_while_read_into_one_variable() {
  proof::reports read-without-ifs "${BAD}"
  assert "${STDOUT}" contains "import.sh:2:7 warning read trims the blanks around each line: write while IFS= read -r line [read-without-ifs]"
  proof::silent read-without-ifs "${FIXED}"
}

test_bashq_leaves_several_variables_and_read_a() {
  proof::silent read-without-ifs "${NOT_REPORTED}"
}

test_read_trims_the_blanks_at_both_ends_of_every_line() {
  capture bash "${BAD}" "${DATA}"
  assert "${STDOUT}" == $'[indented]\n[tab\tinside]'
}

test_ifs_empty_keeps_the_lines_as_they_are() {
  capture bash "${FIXED}" "${DATA}"
  assert "${STDOUT}" == $'[  indented\t]\n[tab\tinside  ]'
}

test_several_variables_and_read_a_split_on_ifs() {
  capture bash "${NOT_REPORTED}" "${DATA}"
  assert "${STDOUT}" == $'[indented] []\n[tab] [inside]\n1\n2'
}

test_without_r_read_eats_backslashes_and_shellcheck_reports_it() {
  capture bash -c 'IFS= read line <<<"C:\\temp\\new"; echo "$line"'
  assert "${STDOUT}" == 'C:tempnew'
  proof::requires shellcheck
  local script
  script="$(proof::write no-r.sh <<'SH'
#!/usr/bin/env bash
while IFS= read line; do echo "$line"; done
SH
)"
  capture shellcheck --format=gcc "${script}"
  assert "${STDOUT}" contains "SC2162"
}

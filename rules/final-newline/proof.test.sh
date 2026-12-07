#!/usr/bin/env bash
# Proof of final-newline: a last line with no line feed is not counted by
# wc -l, is skipped by while read, and shows as changed in the next edit.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(printf '#!/usr/bin/env bash\necho "backing up"\ntar -czf backup.tgz data' | proof::write backup.sh)"
  FIXED="$(printf '#!/usr/bin/env bash\necho "backing up"\ntar -czf backup.tgz data\n' | proof::write fixed/backup.sh)"
  EMPTY="$(proof::write empty.sh </dev/null)"
}

# _lines <file>: prints the lines while read reads from the file.
_lines() {
  local line
  while IFS= read -r line; do
    printf '%s\n' "${line}"
  done <"$1"
}

test_bashq_reports_the_missing_line_feed() {
  proof::reports final-newline "${BAD}"
  assert "${STDOUT}" contains "backup.sh:1 note file does not end with a line feed: add one [final-newline]"
  proof::silent final-newline "${FIXED}"
}

test_an_empty_file_is_not_reported() {
  proof::silent final-newline "${EMPTY}"
}

test_wc_l_counts_one_line_fewer() {
  assert "$(wc -l <"${BAD}")" -eq 2
  assert "$(wc -l <"${FIXED}")" -eq 3
}

test_while_read_skips_the_last_line() {
  capture _lines "${BAD}"
  assert "${STDOUT}" contains 'echo "backing up"'
  assert "${STDOUT}" !contains "tar -czf"
  capture _lines "${FIXED}"
  assert "${STDOUT}" contains "tar -czf backup.tgz data"
}

test_the_next_edit_shows_a_change_on_a_line_nobody_touched() {
  proof::requires diff
  # The edit adds a line at the end: the editor ends the last line first.
  { cat "${BAD}"; printf '\necho done\n'; } >"${BAD}.new"
  capture diff "${BAD}" "${BAD}.new"
  assert "${STDOUT}" contains "< tar -czf backup.tgz data"
  assert "${STDOUT}" contains "> tar -czf backup.tgz data"
  { cat "${FIXED}"; printf 'echo done\n'; } >"${FIXED}.new"
  capture diff "${FIXED}" "${FIXED}.new"
  assert "${STDOUT}" !contains "tar -czf"
  assert "${STDOUT}" contains "> echo done"
}

test_the_file_stops_right_after_the_last_word() {
  assert "$(tail -c 4 "${BAD}")" == "data"
  assert "$(tail -c 1 "${BAD}" | wc -l)" -eq 0
  assert "$(tail -c 1 "${FIXED}" | wc -l)" -eq 1
}

test_one_finding_per_file_on_line_1() {
  proof::check final-newline "${BAD}" "${FIXED}" "${EMPTY}"
  assert "$(grep -c '\[final-newline\]' <<<"${STDOUT}")" -eq 1
  assert "${STDOUT}" contains "backup.sh:1 note"
}

test_an_empty_file_has_no_line() {
  assert "$(wc -l <"${EMPTY}")" -eq 0
}

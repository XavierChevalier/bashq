#!/usr/bin/env bash
# Proof of trailing-whitespace. No claim about how bash behaves for blanks at
# the end of code: bash ignores them, and the cases check that bashq reports
# them, once per line at the first blank, comments included, and not the
# fix. What the section says of bash and of the fix's command is proven: the
# blanks at the end of a heredoc line or of a line inside a quoted string
# are printed, so they are data, not reported; a carriage return is not a
# [[:blank:]]; the sed of "Fix it" removes the blanks, and run on a heredoc
# it changes what the script prints, hence "outside heredocs". Not run: the
# claim about editors that strip blanks on save. The sed -i form is GNU sed's
# (BSD sed wants -i '').
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(printf '%s\n' '#!/usr/bin/env bash' '# Backs up the database.  ' 'echo "backup done"   ' 'echo "bye"	' | proof::write backup.sh)"
  FIXED="$(printf '%s\n' '#!/usr/bin/env bash' '# Backs up the database.' 'echo "backup done"' 'echo "bye"' | proof::write fixed/backup.sh)"
  DATA="$(printf '%s\n' '#!/usr/bin/env bash' '# Prints a table whose cells end with blanks.' 'cat <<EOF' 'name  ' 'EOF' 'echo "first  ' 'second"' | proof::write data.sh)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_each_line_at_its_first_trailing_blank() {
  proof::check trailing-whitespace "${BAD}"
  assert "${STDOUT}" contains "backup.sh:2:25 note line ends with blanks: remove them [trailing-whitespace]"
  assert "${STDOUT}" contains "backup.sh:3:19 note line ends with blanks: remove them [trailing-whitespace]"
  assert "${STDOUT}" contains "backup.sh:4:11 note line ends with blanks: remove them [trailing-whitespace]"
  assert "$(grep -c '\[trailing-whitespace\]' <<<"${STDOUT}")" == 3
  proof::silent trailing-whitespace "${FIXED}"
}

test_bash_runs_the_code_alike_with_or_without_the_blanks() {
  capture bash "${BAD}"
  local bad="${STDOUT}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "${bad}"
  assert "${STDOUT}" == "backup done
bye"
}

test_the_blanks_of_heredocs_and_strings_are_printed_and_not_reported() {
  proof::silent trailing-whitespace "${DATA}"
  capture bash "${DATA}"
  assert "${STDOUT}" == $'name  \nfirst  \nsecond'
}

test_a_carriage_return_is_not_a_blank() {
  local script
  script="$(printf '#!/usr/bin/env bash\r\n# Says hi.\r\necho hi\r\n' | proof::write crlf.sh)"
  proof::silent trailing-whitespace "${script}"
  capture grep -c '[[:blank:]]$' "${script}"
  assert "${STDOUT}" == 0
  sed -i 's/[[:blank:]]*$//' "${script}"
  assert "$(od -An -c "${script}" | tr -d ' \n')" contains '\r\n'
}

test_the_sed_of_the_fix_removes_the_blanks() {
  cp "${BAD}" backup.sh
  sed -i 's/[[:blank:]]*$//' backup.sh
  assert backup.sh same_as "${FIXED}"
  proof::silent trailing-whitespace backup.sh
}

test_the_sed_run_on_a_heredoc_changes_what_the_script_prints() {
  cp "${DATA}" data.sh
  sed -i 's/[[:blank:]]*$//' data.sh
  capture bash data.sh
  assert "${STDOUT}" == "name
first
second"
}

#!/usr/bin/env bash
# Proof of indentation. No claim about how bash behaves for the layout of
# code: the width of an indent is a convention, and bash runs any width
# alike (a case checks it). The cases check that bashq reports, once per
# function and once for the top level, the lines not indented with the
# unit, with the documented message and count, and not the fix; and the
# reason the section gives for leaving data alone: bash prints the leading
# blanks of a heredoc body and of a quoted string over several lines, so
# reindenting them would change the output. When shfmt is installed, the fix
# (shfmt reindents) is run too.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database.
backup() {
   echo "dumping"
   if true; then
      echo "compressing"
   fi
}
if true; then
	backup
fi
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database.
backup() {
  echo "dumping"
  if true; then
    echo "compressing"
  fi
}
if true; then
  backup
fi
SH
)"
  DATA="$(proof::write data.sh <<'SH'
#!/usr/bin/env bash
# Prints a report whose lines start with blanks.
report() {
  cat <<EOF
   three spaces
	a tab
EOF
  echo "first line
   three spaces"
  tar -czf /dev/null \
     --exclude=cache . 2>/dev/null ||
     echo "no tar"
__BLANK__
  echo "end"
}
report
SH
)"
  sed -i 's/^__BLANK__$/   /' "${DATA}" # a blank line of 3 spaces
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_wrong_lines_once_per_function() {
  proof::check indentation "${BAD}"
  assert "${STDOUT}" contains "backup.sh:4:1 note 3 lines are not indented with 2 spaces [indentation]"
  assert "${STDOUT}" contains "backup.sh:10:1 note 1 line is not indented with 2 spaces [indentation]"
  assert "$(grep -c '\[indentation\]' <<<"${STDOUT}")" == 2
  proof::silent indentation "${FIXED}"
}

test_bashq_skips_data_continuations_and_blank_lines() {
  proof::silent indentation "${DATA}"
}

test_the_tab_option_asks_for_tabs() {
  printf '%s\n' 'rules:' '  indentation:' '    options: {indent: tab}' >.bashq.yaml
  proof::check indentation "${FIXED}"
  assert "${STDOUT}" contains "fixed/backup.sh:4:1 note 4 lines are not indented with tabs [indentation]"
  assert "${STDOUT}" contains "fixed/backup.sh:10:1 note 1 line is not indented with tabs [indentation]"
  assert "$(grep -c '\[indentation\]' <<<"${STDOUT}")" == 2
}

test_bash_runs_any_indentation_alike() {
  capture bash "${BAD}"
  local bad="${STDOUT}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "${bad}"
  assert "${STDOUT}" == "dumping
compressing"
}

test_the_blanks_of_heredocs_and_strings_are_printed() {
  capture bash "${DATA}"
  assert "${STDOUT}" == "   three spaces
	a tab
first line
   three spaces
end"
}

test_shfmt_reindents_the_code_and_keeps_the_data() {
  proof::requires shfmt
  cp "${BAD}" backup.sh
  cp "${DATA}" data.sh
  shfmt -i 2 -w backup.sh data.sh
  assert backup.sh same_as "${FIXED}"
  proof::silent indentation backup.sh
  capture bash data.sh
  assert "${STDOUT}" == "   three spaces
	a tab
first line
   three spaces
end"
}

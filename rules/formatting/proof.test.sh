#!/usr/bin/env bash
# Proof of formatting. No claim about how bash behaves: the layout shfmt
# prints is a convention, and bash runs both layouts alike (a case checks
# it). The cases check that bashq reports the file once, on the first line
# that differs, with the documented message and count, and not the fix;
# that a missing final line feed alone is left to final-newline; that the
# indent option switches to tabs; and, when shfmt is installed, that the
# command of the message produces a file bashq accepts.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database.
set -euo pipefail
if true
then
    echo "backing up"
fi
echo "done"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database.
set -euo pipefail
if true; then
  echo "backing up"
fi
echo "done"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_file_once_on_the_first_line_that_differs() {
  proof::reports formatting "${BAD}"
  assert "${STDOUT}" contains "backup.sh:4 note file is not formatted like shfmt formats it (3 lines differ from here): run shfmt -i 2 -w ${BAD} [formatting]"
  assert "$(grep -c '\[formatting\]' <<<"${STDOUT}")" == 1
  proof::silent formatting "${FIXED}"
}

test_both_layouts_run_alike() {
  capture bash "${BAD}"
  local bad="${STDOUT}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "${bad}"
  assert "${STDOUT}" == "backing up
done"
}

test_a_missing_final_line_feed_alone_is_not_reported() {
  local script
  script="$(printf '#!/usr/bin/env bash\n# Says hi.\necho hi' | proof::write no-newline.sh)"
  proof::silent formatting "${script}"
}

test_the_tab_option_asks_for_tabs() {
  printf '%s\n' 'rules:' '  formatting:' '    options: {indent: tab}' >.bashq.yaml
  proof::reports formatting "${FIXED}"
  assert "${STDOUT}" contains "backup.sh:5 note file is not formatted like shfmt formats it (1 line differs from here): run shfmt -w ${FIXED} [formatting]"
  local tabbed
  tabbed="$(printf '#!/usr/bin/env bash\n# Backs up the database.\nif true; then\n\techo "backing up"\nfi\n' | proof::write tabbed.sh)"
  proof::silent formatting "${tabbed}"
}

test_the_command_of_the_message_formats_the_file() {
  proof::requires shfmt
  cp "${BAD}" backup.sh
  shfmt -i 2 -w backup.sh
  proof::silent formatting backup.sh
  assert backup.sh same_as "${FIXED}"
}

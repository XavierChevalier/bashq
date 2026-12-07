#!/usr/bin/env bash
# Proof of one-statement-per-line: commands separated by ; run one after the
# other whatever the first returned, so `cd build; touch built` writes in the
# wrong directory when cd fails; joined with &&, the second does not run.
# Where the commands stand is otherwise a layout convention: the other cases
# check what bashq reports and what it leaves alone.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
cd build; touch built
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
cd build && touch built
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_two_commands_on_one_line() {
  proof::reports one-statement-per-line "${BAD}"
  assert "${STDOUT}" contains "backup.sh:2:11 note several commands on one line: put each on its own line [one-statement-per-line]"
  proof::silent one-statement-per-line "${FIXED}"
}

test_one_finding_per_line_on_its_second_command() {
  local script
  script="$(proof::write loop.sh <<'SH'
#!/usr/bin/env bash
a=1; b=2; c=3
for f in x; do echo "$f"; echo "$a$b$c"; done
SH
)"
  proof::check one-statement-per-line "${script}"
  assert "${STDOUT}" contains "loop.sh:2:6 note"
  assert "${STDOUT}" !contains "loop.sh:2:11"
  assert "${STDOUT}" contains "loop.sh:3:27 note"
  assert "$(grep -c '\[one-statement-per-line\]' <<<"${STDOUT}")" -eq 2
}

test_groups_on_one_line_are_not_reported() {
  local script
  script="$(proof::write groups.sh <<'SH'
#!/usr/bin/env bash
die() { echo "$*" >&2; exit 1; }
cd "$1" || { echo "no dir" >&2; return 1; }
(cd /; pwd; ls)
case "$1" in
  -h) echo usage; exit 0 ;;
esac
here="$(cd "$1"; pwd)"
make && make install
ls | wc -l
SH
)"
  proof::silent one-statement-per-line "${script}"
}

test_the_second_command_runs_after_the_first_failed() {
  capture bash "${BAD}"
  assert "${STDERR}" contains "build: No such file or directory"
  assert "${STATUS}" == 0
  assert built exists # written in the current directory, not in build
}

test_joined_with_and_the_second_does_not_run() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert built !exists
}

test_joined_with_and_both_run_when_the_first_succeeds() {
  mkdir build
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert build/built exists
  assert built !exists
}

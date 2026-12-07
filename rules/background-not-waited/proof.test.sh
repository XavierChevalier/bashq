#!/usr/bin/env bash
# Proof of background-not-waited: the failure of a command run with & that
# nothing waits for goes unnoticed, and the script ends, with success,
# while it still runs.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write fetch.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
fetch() { sleep 0.3; touch fetched; return 3; }
fetch &
echo "started"
SH
)"
  FIXED="$(proof::write fixed/fetch.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
fetch() { sleep 0.3; touch fetched; return 3; }
fetch & pid=$!
echo "started"
wait "${pid}"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_command_nothing_waits_for() {
  proof::reports background-not-waited "${BAD}"
  proof::silent background-not-waited "${FIXED}"
}

test_bashq_does_not_report_disown_nor_nohup() {
  local file
  file="$(proof::write daemon.sh <<'SH'
server &
disown
nohup worker &
SH
)"
  proof::silent background-not-waited "${file}"
}

test_its_failure_goes_unnoticed_even_under_set_e() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == started
}

test_the_script_ends_while_it_still_runs() {
  capture bash "${BAD}"
  assert fetched !exists
  sleep 0.6
  assert fetched exists
}

test_wait_pid_gets_its_status_and_waits_for_it() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 3
  assert "${STDOUT}" == started
  assert fetched exists
}

test_nohup_detaches_it_from_the_hangup_on_purpose() {
  capture nohup bash -c 'kill -HUP $$; echo "survived"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == survived
  capture bash -c 'kill -HUP $$; echo "survived"'
  assert "${STATUS}" == 129
  assert "${STDOUT}" empty
}

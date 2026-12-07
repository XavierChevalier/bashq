#!/usr/bin/env bash
# Proof of wait-without-status: wait "$pid" returns the status of the
# background command, which is lost when nobody reads it; wait without a
# pid always returns 0.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write fetch.sh <<'SH'
#!/usr/bin/env bash
sync_host() { [[ $1 != down ]]; }
for host in up down; do
  sync_host "${host}" &
done
wait
echo "synced"
SH
)"
  FIXED="$(proof::write fixed/fetch.sh <<'SH'
#!/usr/bin/env bash
sync_host() { [[ $1 != down ]]; }
pids=()
for host in up down; do
  sync_host "${host}" & pids+=("$!")
done
failed=0
for pid in "${pids[@]}"; do
  wait "${pid}" || failed=1
done
echo "failed=${failed}"
exit "${failed}"
SH
)"
  cd "$(test::tmp_dir)"
}

# _run <code>: runs the code with bash, from a file.
_run() {
  local file
  file="$(proof::write "run-$RANDOM.sh" <<<"$1")"
  capture bash "${file}"
}

test_bashq_reports_the_wait_without_a_pid() {
  proof::reports wait-without-status "${BAD}"
  proof::silent wait-without-status "${FIXED}"
}

test_bashq_reports_an_unchecked_wait_pid_without_set_e() {
  local file
  file="$(proof::write unchecked.sh <<'SH'
fetch & pid=$!
wait "$pid"
echo done
SH
)"
  proof::reports wait-without-status "${file}"
}

test_bashq_does_not_report_a_checked_wait_pid() {
  local file
  file="$(proof::write checked.sh <<'SH'
#!/bin/bash -e
fetch & pid=$!
wait "$pid"
other & pid=$!
wait "$pid"
echo "status: $?"
SH
)"
  proof::silent wait-without-status "${file}"
}

test_bashq_does_not_report_a_wait_pid_whose_status_is_read() {
  local file
  file="$(proof::write read.sh <<'SH'
#!/usr/bin/env bash
(exit 3) & pid=$!
wait "$pid"
echo "status: $?"
(exit 4) & pid=$!
wait "$pid" || echo "failed: $?"
SH
)"
  proof::silent wait-without-status "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "status: 3
failed: 4"
}

test_the_e_of_the_shebang_stops_the_script_run_as_a_command_only() {
  local file
  file="$(proof::write checked.sh <<'SH'
#!/bin/bash -e
(exit 0) & pid=$!
wait "$pid"
(exit 3) & pid=$!
wait "$pid"
echo "done"
SH
)"
  chmod 755 "${file}"
  capture "${file}"
  assert "${STATUS}" == 3
  assert "${STDOUT}" empty
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == done
}

test_wait_pid_returns_the_status_of_the_background_command() {
  _run '(exit 3) & pid=$!
wait "${pid}"
echo "wait: $?"'
  assert "${STDOUT}" == "wait: 3"
}

test_ignored_its_failure_goes_unnoticed() {
  _run 'false & pid=$!
wait "${pid}"
echo done'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == done
}

test_with_set_e_a_failed_wait_stops_the_script() {
  _run 'set -e
(exit 3) & pid=$!
wait "${pid}"
echo done'
  assert "${STATUS}" == 3
  assert "${STDOUT}" empty
}

test_wait_without_a_pid_returns_0_whatever_they_returned() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == synced
  _run 'false & (exit 3) &
wait
echo "wait: $?"'
  assert "${STDOUT}" == "wait: 0"
}

test_wait_without_a_pid_goes_on_under_set_e_and_in_a_condition() {
  _run 'set -e
(exit 3) &
wait
if wait; then echo "condition: true"; fi
echo "went on"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "condition: true
went on"
}

test_waiting_for_each_pid_catches_the_failure() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == "failed=1"
  assert "${STATUS}" == 1
}

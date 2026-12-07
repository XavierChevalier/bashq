#!/usr/bin/env bash
# Proof of polling-without-timeout: a loop that waits for a command with no
# count and no deadline runs until something kills it, and says nothing of
# what it waited for. pg_isready is a stand-in on the PATH that always fails:
# a database that never starts. The fix's deadline is 1 second here instead
# of 60, to keep the case short.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write wait.sh <<'SH'
#!/usr/bin/env bash
while ! pg_isready -h db; do sleep 1; done
echo "db ready"
SH
)"
  FIXED="$(proof::write fixed/wait.sh <<'SH'
#!/usr/bin/env bash
deadline=$((SECONDS + 60))
while ! pg_isready -h db; do
  ((SECONDS < deadline)) || { echo "db not ready after 60s" >&2; exit 1; }
  sleep 1
done
echo "db ready"
SH
)"
  UNDER_TIMEOUT="$(proof::write timeout/wait.sh <<'SH'
#!/usr/bin/env bash
timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'
SH
)"
  cd "$(test::tmp_dir)"
  mock pg_isready --exit 2
}

test_bashq_reports_the_loop_without_a_deadline() {
  proof::reports polling-without-timeout "${BAD}"
  assert "${STDOUT}" contains "this loop waits for pg_isready with no count and no deadline"
  proof::silent polling-without-timeout "${FIXED}"
  proof::silent polling-without-timeout "${UNDER_TIMEOUT}"
}

test_the_loop_hangs_until_something_kills_it_with_no_message() {
  capture timeout 2 bash "${BAD}"
  assert "${STATUS}" == 124 # killed by timeout, still waiting
  assert "${STDOUT}" empty
  assert "${STDERR}" empty
  assert "$(mock::count pg_isready)" -ge 2
}

test_the_deadline_ends_the_wait_with_a_message() {
  sed 's/60/1/g' "${FIXED}" >short.sh
  capture timeout 5 bash short.sh
  assert "${STATUS}" == 1
  assert "${STDERR}" == "db not ready after 1s"
}

test_timeout_around_the_loop_ends_it() {
  capture timeout -s KILL 5 bash -c 'timeout 1 bash -c "until pg_isready -h db; do sleep 0.2; done"'
  assert "${STATUS}" == 124
}

test_a_break_in_a_subshell_leaves_no_loop_and_bash_goes_on() {
  capture bash -c 'n=0; while ((n++ < 3)); do ( break ); echo "after $n"; done'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'after 1\nafter 2\nafter 3'
  assert "${STDERR}" contains "break: only meaningful in a \`for', \`while', or \`until' loop"
  assert "$(grep -c 'only meaningful in a' <<<"${STDERR}")" == 3 # once a turn
}

test_a_break_in_a_pipeline_leaves_no_loop_without_a_word() {
  capture bash -c 'n=0; while ((n++ < 3)); do true | break; echo "after $n"; done'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'after 1\nafter 2\nafter 3'
  assert "${STDERR}" empty
}

test_a_break_in_a_nested_loop_only_leaves_that_loop() {
  capture bash -c 'n=0; while ((n++ < 3)); do for i in 1; do break; done; echo "after $n"; done'
  assert "${STDOUT}" == $'after 1\nafter 2\nafter 3'
}

test_continue_2_with_no_outer_loop_starts_the_loop_again() {
  capture bash -c 'n=0; while ((n++ < 3)); do continue 2; echo never; done; echo "n=$n"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "n=4"
}

test_bashq_reports_a_break_in_a_subshell_and_a_counter_that_only_counts() {
  local file
  file="$(proof::write subshell.sh <<'SH'
#!/usr/bin/env bash
until [[ -f /run/app.pid ]]; do
  ( break )
  sleep 1
done
tries=0
while ! pg_isready -h db; do
  (( tries++ ))
  sleep 1
done
SH
)"
  proof::reports polling-without-timeout "${file}"
  assert "$(grep -c '\[polling-without-timeout\]' <<<"${STDOUT}")" == 2
}

test_a_loop_on_its_own_background_job_ends_with_the_job() {
  local file
  file="$(proof::write job.sh <<'SH'
#!/usr/bin/env bash
sleep 0.3 &
pid=$!
while kill -0 "$pid" 2>/dev/null; do sleep 0.1; done
echo "job done"
SH
)"
  proof::silent polling-without-timeout "${file}"
  capture timeout 5 bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "job done"
}

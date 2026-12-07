#!/usr/bin/env bash
# Proof of exit-status-lost: an exit with no status after an error message
# exits with the message's status, 0.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
if ! false; then
  echo "error: the build failed" >&2
  exit
fi
echo "built"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
if ! false; then
  echo "error: the build failed" >&2
  exit 1
fi
echo "built"
SH
)"
  DIE="$(proof::write die.sh <<'SH'
#!/usr/bin/env bash
die() { echo "$*" >&2; exit; }
die "error: no config file"
SH
)"
  FIXED_DIE="$(proof::write fixed/die.sh <<'SH'
#!/usr/bin/env bash
die() { echo "$*" >&2; exit 1; }
die "error: no config file"
SH
)"
}

test_bashq_reports_the_bare_exit() {
  proof::reports exit-status-lost "${BAD}"
  proof::silent exit-status-lost "${FIXED}"
}

test_bashq_reports_the_bare_exit_of_a_die_helper() {
  proof::reports exit-status-lost "${DIE}"
  proof::silent exit-status-lost "${FIXED_DIE}"
}

test_the_bare_exit_reports_success_after_the_failure() {
  capture bash "${BAD}"
  assert "${STDERR}" == "error: the build failed"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 0
}

test_and_takes_the_failure_for_a_success_and_goes_on() {
  capture bash -c 'bash "$1" && echo "deploying"' _ "${BAD}"
  assert "${STDOUT}" == deploying
  capture bash -c 'bash "$1" && echo "deploying"' _ "${FIXED}"
  assert "${STDOUT}" empty
}

test_exit_1_reports_the_failure() {
  capture bash "${FIXED}"
  assert "${STDERR}" == "error: the build failed"
  assert "${STATUS}" == 1
}

test_the_bare_exit_of_a_die_helper_reports_success() {
  capture bash "${DIE}"
  assert "${STDERR}" == "error: no config file"
  assert "${STATUS}" == 0
  capture bash "${FIXED_DIE}"
  assert "${STDERR}" == "error: no config file"
  assert "${STATUS}" == 1
}

test_a_bare_exit_after_a_failing_command_keeps_its_status() {
  capture bash -c 'false || exit'
  assert "${STATUS}" == 1
}

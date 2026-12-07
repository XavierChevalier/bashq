#!/usr/bin/env bash
# Proof of exit-status-lost: an exit with no status after an error message
# exits with the message's status, 0.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
if ! false; then
  echo "error: the build failed" >&2; exit
fi
echo built
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
if ! false; then
  echo "error: the build failed" >&2; exit 1
fi
echo built
SH
)"
}

test_bashq_reports_the_bare_exit() {
  proof::reports exit-status-lost "${BAD}"
  proof::silent exit-status-lost "${FIXED}"
}

test_the_bare_exit_reports_success_after_the_failure() {
  capture bash "${BAD}"
  assert "${STDERR}" == "error: the build failed"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 0
}

test_exit_1_reports_the_failure() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
}

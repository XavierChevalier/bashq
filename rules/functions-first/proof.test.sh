#!/usr/bin/env bash
# Proof of functions-first: bash defines a function when it reaches its
# definition, so a step that runs before the definition cannot call it.
# Assignments and setup (set, shopt, trap, umask, source) before the
# functions run no function and are not reported.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
# Syncs the build to the server.
readonly TARGET=/srv/www
echo "syncing to ${TARGET}"
upload
upload() {
  echo "uploaded"
}
notify() {
  echo "notified"
}
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
# Syncs the build to the server.
readonly TARGET=/srv/www
upload() {
  echo "uploaded"
}
echo "syncing to ${TARGET}"
upload
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_function_defined_after_the_steps() {
  proof::reports functions-first "${BAD}"
  assert "${STDOUT}" contains "sync.sh:6 note upload is defined after code that runs (line 4): define the functions first, after the constants [functions-first]"
  assert "${STDOUT}" contains "sync.sh:9 note notify is defined after code that runs (line 4)"
  proof::silent functions-first "${FIXED}"
}

test_a_step_before_the_definition_cannot_call_it() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "syncing to /srv/www"
  assert "${STDERR}" contains "upload: command not found"
  assert "${STDOUT}" !contains "uploaded"
}

test_the_steps_after_the_definitions_call_them() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "syncing to /srv/www
uploaded"
}

test_bashq_lets_constants_and_setup_come_first() {
  local script
  script="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
# Syncs the build to the server.
set -euo pipefail
shopt -s nullglob
trap 'echo "bye"' EXIT
umask 077
readonly TARGET=/srv/www
export MODE=fast
declare -i TRIES=3
SRC=build
source /dev/null
. /dev/null
upload() {
  echo "uploaded"
}
upload
SH
)"
  proof::silent functions-first "${script}"
  capture bash "${script}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "uploaded
bye"
}

test_bashq_does_not_check_functions_defined_in_functions() {
  local script
  script="$(proof::write nested.sh <<'SH'
#!/usr/bin/env bash
# Syncs the build to the server.
main() {
  echo "syncing"
  upload() {
    echo "uploaded"
  }
  upload
}
main "$@"
SH
)"
  proof::silent functions-first "${script}"
  capture bash "${script}"
  assert "${STDOUT}" == "syncing
uploaded"
}

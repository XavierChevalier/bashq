#!/usr/bin/env bash
# Proof of duplicate-function: when a script defines a function its
# library already defines, the definition bash runs last silently replaces
# the other one: no warning, status 0. Two scripts, or two branches of an
# if, never define the function together; a function declared inside a
# function is only defined when that function runs.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  PROJECT="$(test::tmp_dir)"
  mkdir -p "${PROJECT}/lib" "${PROJECT}/fixed/lib"
  cat >"${PROJECT}/lib/log.sh" <<'SH'
#!/usr/bin/env bash
# Logging of the scripts.
log() {
  echo "[lib] $*" >&2
}
SH
  cat >"${PROJECT}/run.sh" <<'SH'
#!/usr/bin/env bash
# Runs the build and logs each step.
set -euo pipefail
source "$(dirname "$0")/lib/log.sh"

log "building"

# The steps of the build.
readonly STEPS="compile test"

# Prints a step on standard output.
log() {
  echo "[run] $*"
}

log "${STEPS}"
log "built"
SH
  cp "${PROJECT}/lib/log.sh" "${PROJECT}/fixed/lib/log.sh"
  sed 's/^log() {$/log_step() {/; s/^log "\${STEPS}"$/log_step "${STEPS}"/' \
    "${PROJECT}/run.sh" >"${PROJECT}/fixed/run.sh"
  cd "${PROJECT}"
}

test_bashq_reports_the_second_definition() {
  proof::reports duplicate-function .
  assert "${STDOUT}" contains "run.sh:12:1 warning log is already defined at lib/log.sh:3: this definition replaces it [duplicate-function]"
  cd fixed
  proof::silent duplicate-function .
}

test_the_later_definition_silently_replaces_the_first() {
  capture bash run.sh
  assert "${STATUS}" == 0
  # Before the second definition, the library's log runs; after it, only
  # the script's, even for the "built" meant for the library's, and bash
  # says nothing about the replacement.
  assert "${STDERR}" == "[lib] building"
  assert "${STDOUT}" == "[run] compile test
[run] built"
}

test_the_fix_keeps_both_functions() {
  capture bash fixed/run.sh
  assert "${STATUS}" == 0
  assert "${STDERR}" == "[lib] building
[lib] built"
  assert "${STDOUT}" == "[run] compile test"
}

test_a_library_sourced_after_the_definition_replaces_it() {
  mkdir late
  cp -r lib late/
  cat >late/app.sh <<'SH'
#!/usr/bin/env bash
log() { echo "[app] $*"; }
source "$(dirname "$0")/lib/log.sh"
log "deploying" 2>&1
SH
  capture bash late/app.sh
  assert "${STDOUT}" == "[lib] deploying"
  cd late
  proof::reports duplicate-function .
  assert "${STDOUT}" contains "lib/log.sh:3:1 warning log is already defined at app.sh:2: this definition replaces it"
}

test_of_two_libraries_a_script_sources_the_last_one_wins() {
  mkdir -p both/lib
  echo 'notify() { echo "mail"; }' >both/lib/mail.sh
  echo 'notify() { echo "chat"; }' >both/lib/chat.sh
  printf '%s\n' '#!/usr/bin/env bash' 'source lib/mail.sh' 'source lib/chat.sh' 'notify' >both/run.sh
  cd both
  capture bash run.sh
  assert "${STDOUT}" == "chat"
  proof::reports duplicate-function .
  assert "${STDOUT}" contains "lib/chat.sh:1:1 warning notify is already defined at lib/mail.sh:1"
}

test_two_independent_scripts_keep_their_own_usage() {
  mkdir apart
  printf '%s\n' '#!/usr/bin/env bash' 'usage() { echo "usage: a.sh"; }' 'usage' >apart/a.sh
  printf '%s\n' '#!/usr/bin/env bash' 'usage() { echo "usage: b.sh"; }' 'usage' >apart/b.sh
  capture bash apart/a.sh
  assert "${STDOUT}" == "usage: a.sh"
  capture bash apart/b.sh
  assert "${STDOUT}" == "usage: b.sh"
  cd apart
  proof::silent duplicate-function .
}

test_alternatives_in_an_if_define_the_function_once() {
  local alt
  alt="$(proof::write alt.sh <<'SH'
#!/usr/bin/env bash
if [[ $1 == mac ]]; then
  checksum() { echo "shasum"; }
else
  checksum() { echo "sha256sum"; }
fi
checksum
SH
)"
  proof::silent duplicate-function "${alt}"
  capture bash "${alt}" mac
  assert "${STDOUT}" == "shasum"
  capture bash "${alt}" linux
  assert "${STDOUT}" == "sha256sum"
}

test_a_function_declared_inside_a_function_exists_only_once_it_runs() {
  local nested
  nested="$(proof::write nested.sh <<'SH'
#!/usr/bin/env bash
helper() { echo "top"; }
setup() {
  helper() { echo "inner"; }
}
helper
setup
helper
SH
)"
  proof::silent duplicate-function "${nested}"
  capture bash "${nested}"
  assert "${STDOUT}" == "top
inner"
}

#!/usr/bin/env bash
# Proof of undefined-function: bash looks a function up only when it runs
# the line, so a call of a name no file defines runs until that line, then
# fails with command not found, status 127.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _write <path>: writes standard input to <path> under the case's WORK
# directory, so that the files of a project are in one tree (each call of
# proof::write makes a directory of its own), and prints its path.
_write() {
  mkdir -p "${WORK}/${1%/*}"
  cat >"${WORK}/$1"
  printf '%s\n' "${WORK}/$1"
}

before_each() {
  WORK="$(test::tmp_dir)"
  LIB="$(_write project/lib/deploy.sh <<'SH'
deploy::switch() {
  echo "switched to $1"
}
SH
)"
  BAD="$(_write project/bin/deploy <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../lib/deploy.sh"
echo "uploaded"
if [[ ${1:-} == --switch ]]; then
  deploy::swtich v2
fi
echo "done"
SH
)"
  FIXED="$(_write fixed/bin/deploy <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../lib/deploy.sh"
echo "uploaded"
if [[ ${1:-} == --switch ]]; then
  deploy::switch v2
fi
if declare -F deploy::post_hook >/dev/null; then
  deploy::post_hook
fi
echo "done"
SH
)"
  FIXED_LIB="$(_write fixed/lib/deploy.sh <"${LIB}")"
  cd "${WORK}"
}

test_bashq_reports_the_misspelt_call_with_the_right_name() {
  proof::reports undefined-function "${BAD}" "${LIB}"
  assert "${STDOUT}" contains "deploy::swtich is not defined in any file: the call fails with command not found; did you mean deploy::switch?"
  proof::silent undefined-function "${FIXED}" "${FIXED_LIB}"
}

test_the_script_runs_until_the_branch_that_calls_it() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'uploaded\ndone'
  assert "${STDERR}" empty
}

test_the_call_fails_with_command_not_found_status_127() {
  capture bash "${BAD}" --switch
  assert "${STATUS}" == 0 # the script goes on as if it had switched
  assert "${STDOUT}" == $'uploaded\ndone'
  assert "${STDERR}" contains "deploy::swtich: command not found"
  capture bash -c 'source "$1"; deploy::swtich v2' _ "${LIB}"
  assert "${STATUS}" == 127
  assert "${STDERR}" contains "deploy::swtich: command not found"
}

test_the_corrected_name_runs_and_the_tested_hook_is_skipped() {
  capture bash "${FIXED}" --switch
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'uploaded\nswitched to v2\ndone'
  capture bash -c 'deploy::post_hook() { echo "hook ran"; }; source "$1" --switch' _ "${FIXED}"
  assert "${STDOUT}" == $'uploaded\nswitched to v2\nhook ran\ndone'
}

test_no_program_on_the_path_has_a_double_colon() {
  capture bash --norc --noprofile -c 'compgen -c | grep -c "::" || true'
  assert "${STDOUT}" == 0
}

test_bashq_reads_trap_eval_and_a_run_argument_as_calls() {
  local file
  file="$(proof::write calls/run.sh <<'SH'
#!/usr/bin/env bash
deploy::fetch() { echo "fetched"; }
retry() {
  local n=$1
  shift
  "$@"
}
trap 'deploy::cleanup' EXIT
eval 'deploy::setup'
retry 3 deploy::fecth
SH
)"
  proof::reports undefined-function "${file}"
  assert "$(grep -c '\[undefined-function\]' <<<"${STDOUT}")" == 3
  capture bash "${file}"
  assert "${STDERR}" contains "deploy::setup: command not found"
  assert "${STDERR}" contains "deploy::fecth: command not found"
  assert "${STDERR}" contains "deploy::cleanup: command not found"
}

test_a_name_a_string_defines_at_run_time_is_a_function() {
  local file
  file="$(proof::write calls/config.sh <<'SH'
#!/usr/bin/env bash
config::load() { :; }
for key in host port; do
  eval "config::get_${key}() { echo \"${key} value\"; }"
done
config::get_port
SH
)"
  proof::silent undefined-function "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "port value"
}

test_command_not_found_handle_runs_instead_of_the_error() {
  local file
  file="$(proof::write calls/handle.sh <<'SH'
#!/usr/bin/env bash
deploy::run() { :; }
command_not_found_handle() { echo "handled: $1"; return 0; }
deploy::missing
SH
)"
  proof::silent undefined-function "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "handled: deploy::missing"
  assert "${STDERR}" empty
}

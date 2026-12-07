#!/usr/bin/env bash
# Proof of source-not-found: a file sourced from the script's directory
# that is not there fails the script at that line; with set -e it stops,
# without it goes on with none of the file's functions and fails further
# on. ShellCheck (0.11 here) tells it apart from nothing: it reports any
# file it does not follow as SC1091, at info level, and resolves the path
# from the current directory.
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
  BAD="$(_write project/deploy.sh <<'SH'
#!/usr/bin/env bash
set -e
source "${BASH_SOURCE%/*}/lib/log.sh"
log::info "deploying"
echo "deployed"
SH
)"
  FIXED="$(_write fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/lib/log.sh"
if [[ -f "${SCRIPT_DIR}/config.sh" ]]; then
  source "${SCRIPT_DIR}/config.sh"
fi
log::info "deploying"
echo "deployed"
SH
)"
  _write fixed/lib/log.sh >/dev/null <<'SH'
log::info() { echo "info: $*"; }
SH
  cd "${WORK}"
}

test_bashq_reports_the_missing_file() {
  proof::reports source-not-found "${BAD}"
  assert "${STDOUT}" contains "lib/log.sh is sourced from the script's directory but does not exist"
  proof::silent source-not-found "${FIXED}"
}

test_with_set_e_the_script_stops_at_the_source() {
  capture bash "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "lib/log.sh: No such file or directory"
  assert "${STDOUT}" empty
}

test_without_set_e_it_goes_on_and_fails_further_on() {
  sed '/^set -e$/d' "${BAD}" >project/no-errexit.sh
  capture bash project/no-errexit.sh
  assert "${STATUS}" == 0
  assert "${STDERR}" contains "lib/log.sh: No such file or directory"
  assert "${STDERR}" contains "log::info: command not found"
  assert "${STDOUT}" == "deployed"
}

test_the_fixed_path_and_the_tested_config_run() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'info: deploying\ndeployed'
}

test_or_exit_1_still_stops_and_or_true_goes_on() {
  capture bash -c 'source ./missing.sh || exit 1; echo "went on"'
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
  capture bash -c 'set -e; source ./missing.sh || true; echo "went on"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "went on"
}

test_dev_null_only_hides_the_message_and_set_e_still_stops() {
  capture bash -c 'set -e; source ./missing.sh 2>/dev/null; echo "went on"'
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
  assert "${STDERR}" empty
}

test_bashq_reports_or_exit_and_not_or_true() {
  local file
  file="$(_write handled/deploy.sh <<'SH'
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/a.sh" || exit 1
source "${BASH_SOURCE%/*}/lib/b.sh" || true
SH
)"
  proof::reports source-not-found "${file}"
  assert "${STDOUT}" contains "lib/a.sh is sourced"
  assert "${STDOUT}" !contains "lib/b.sh"
}

test_dollar_0_of_a_sourced_file_is_the_script_that_sources_it() {
  _write project/lib/where.sh >/dev/null <<'SH'
echo "\$0=${0##*/} BASH_SOURCE=${BASH_SOURCE[0]##*/}"
SH
  _write project/main.sh >/dev/null <<'SH'
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/where.sh"
SH
  capture bash project/main.sh
  assert "${STDOUT}" == "\$0=main.sh BASH_SOURCE=where.sh"
}

test_a_relative_path_is_read_from_the_current_directory() {
  _write project/run.sh >/dev/null <<'SH'
#!/usr/bin/env bash
source lib/log.sh
SH
  _write project/lib/log.sh >/dev/null <<<'echo "from the script directory"'
  _write elsewhere/lib/log.sh >/dev/null <<<'echo "from the current directory"'
  cd elsewhere
  capture bash ../project/run.sh
  assert "${STDOUT}" == "from the current directory"
}

test_a_script_run_through_a_symlink_sources_from_the_link_directory() {
  _write project/lib/log.sh >/dev/null <<<'echo "project lib"'
  _write bin/lib/log.sh >/dev/null <<<'echo "bin lib"'
  _write project/tool.sh >/dev/null <<'SH'
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/log.sh"
SH
  ln -s ../project/tool.sh bin/tool
  capture bash bin/tool
  assert "${STDOUT}" == "bin lib"
}

test_shellcheck_reports_any_unfollowed_file_as_info() {
  proof::requires shellcheck
  cd project
  capture shellcheck deploy.sh
  assert "${STDOUT}" contains "SC1091 (info): Not following: ./lib/log.sh was not specified as input"
  capture shellcheck -x deploy.sh
  assert "${STDOUT}" contains "SC1091 (info): Not following: ./lib/log.sh"
  assert "${STDOUT}" contains "does not exist"
  capture shellcheck -x -S warning deploy.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
}

test_shellcheck_resolves_the_path_from_the_current_directory() {
  proof::requires shellcheck
  _write elsewhere/lib/log.sh >/dev/null <<<'log::info() { :; }'
  cd elsewhere
  capture shellcheck -x ../project/deploy.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
}

#!/usr/bin/env bash
# Proof of library-side-effects: the code a library runs at its top level
# runs in the script that sources it, and changes that script: its shell
# options, directory, traps, file mode mask, or ends it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  BAD="$(proof::write lib/log.sh <<'SH'
# Logging.

set -euo pipefail
LOG_FILE="${LOG_FILE:-app.log}"
exec 3>>"${LOG_FILE}"
log::info() { echo "info: $*" >&3; }
SH
)"
  FIXED="$(proof::write fixed/lib/log.sh <<'SH'
# Logging.

LOG_FILE="${LOG_FILE:-app.log}"
log::init() { exec 3>>"${LOG_FILE}"; }
log::info() { echo "info: $*" >&3; }
SH
)"
}

# _source <library> <code>: runs a script that sources the library, then
# runs the code.
_source() {
  capture bash -c 'source "$1"; eval "$2"' _ "$1" "$2"
}

# _lib <name>: writes a library from stdin, with a function, and prints
# its path.
_lib() {
  {
    cat
    echo 'lib::f() { :; }'
  } | proof::write "lib/$1"
}

test_bashq_reports_the_set_with_its_effect() {
  proof::check library-side-effects "${BAD}"
  assert "${STDOUT}" contains "log.sh:3:1 warning set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]"
  assert "${STDOUT}" contains "log.sh:5:1"
  proof::silent library-side-effects "${FIXED}"
}

test_bashq_does_not_report_a_script_nor_the_allowed_top_level() {
  local script lib
  script="$(proof::write main.sh <<'SH'
set -euo pipefail
main() { echo "main"; }
main "$@"
SH
)"
  proof::silent library-side-effects "${script}"
  lib="$(proof::write lib/ok.sh <<'SH'
[[ -n ${OK_LOADED:-} ]] && return 0
readonly OK_LOADED=1
COUNT=$(( ${COUNT:-0} + 1 ))
source "${BASH_SOURCE[0]%/*}/other.sh"
: "${LEVEL:=info}"
export LEVEL
ok::f() { :; }
SH
)"
  proof::silent library-side-effects "${lib}"
}

test_bashq_reports_shopt_cd_trap_and_umask_with_their_effects() {
  local lib
  lib="$(proof::write lib/effects.sh <<'SH'
lib::f() { :; }
shopt -s nullglob
cd /
trap 'echo "trap: the library"' EXIT
umask 077
SH
)"
  proof::check library-side-effects "${lib}"
  assert "${STDOUT}" contains "effects.sh:2:1 warning shopt runs when a script sources this library: it changes the shell options"
  assert "${STDOUT}" contains "effects.sh:3:1 warning cd runs when a script sources this library: it changes the directory"
  assert "${STDOUT}" contains "effects.sh:4:1 warning trap runs when a script sources this library: it replaces the traps"
  assert "${STDOUT}" contains "effects.sh:5:1 warning umask runs when a script sources this library: it changes the file mode mask"
}

test_bashq_reports_an_exit_in_a_library() {
  local lib
  lib="$(proof::write lib/jq.sh <<'SH'
lib::f() { :; }
command -v jq >/dev/null || exit 0
SH
)"
  proof::check library-side-effects "${lib}"
  assert "${STDOUT}" contains "jq.sh:2:1 warning exit runs when a script sources this library: it ends the run of every script that does"
}

test_set_changes_the_shell_options_of_the_script() {
  _source "${BAD}" 'shopt -o errexit nounset pipefail'
  assert "${STDOUT}" matches 'errexit[[:space:]]+on'
  assert "${STDOUT}" matches 'nounset[[:space:]]+on'
  assert "${STDOUT}" matches 'pipefail[[:space:]]+on'
  _source "${BAD}" 'false; echo "after false"'
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_the_other_code_runs_too() {
  _source "${BAD}" 'echo "fd 3: $(readlink /proc/$$/fd/3)"'
  assert app.log exists
  assert "${STDOUT}" contains app.log
}

test_shopt_changes_the_shell_options() {
  local lib
  lib="$(_lib shopt.sh <<<'shopt -s nullglob')"
  _source "${lib}" 'echo nothing*'
  assert "${STDOUT}" empty
}

test_cd_changes_the_directory() {
  local lib
  lib="$(_lib cd.sh <<<'cd /')"
  _source "${lib}" 'pwd'
  assert "${STDOUT}" == /
}

test_trap_replaces_the_traps() {
  local lib
  lib="$(_lib trap.sh <<<"trap 'echo library' EXIT")"
  capture bash -c 'trap "echo script" EXIT; source "$1"' _ "${lib}"
  assert "${STDOUT}" == library
}

test_umask_changes_the_file_mode_mask() {
  local lib
  lib="$(_lib umask.sh <<<'umask 077')"
  _source "${lib}" 'umask'
  assert "${STDOUT}" == 0077
}

test_exit_ends_the_run() {
  local lib
  lib="$(_lib exit.sh <<<'command -v jq >/dev/null || exit 0')"
  capture bash -c 'PATH=/nonexistent; source "$1"; echo "after source"' _ "${lib}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
}

test_the_include_guard_stops_a_second_source() {
  local lib
  lib="$(_lib guard.sh <<'SH'
[[ -n ${GUARD_LOADED:-} ]] && return 0
GUARD_LOADED=1
COUNT=$(( ${COUNT:-0} + 1 ))
SH
)"
  capture bash -c 'source "$1"; source "$1"; echo "count: ${COUNT}"' _ "${lib}"
  assert "${STDOUT}" == "count: 1"
}

test_a_default_keeps_the_value_of_the_script() {
  local lib
  lib="$(_lib default.sh <<<': "${LEVEL:=info}"')"
  _source "${lib}" 'echo "${LEVEL}"'
  assert "${STDOUT}" == info
  capture bash -c 'LEVEL=debug; source "$1"; echo "${LEVEL}"' _ "${lib}"
  assert "${STDOUT}" == debug
}

test_the_fixed_library_changes_nothing_until_the_script_calls_it() {
  _source "${FIXED}" 'shopt -o errexit; false; echo "after false"'
  assert "${STDOUT}" matches 'errexit[[:space:]]+off'
  assert "${STDOUT}" contains "after false"
  assert app.log !exists
  _source "${FIXED}" 'log::init; log::info "hello"'
  assert app.log has "info: hello"
}

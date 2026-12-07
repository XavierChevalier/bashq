#!/usr/bin/env bash
# Proof of argument-count-mismatch: bash checks neither count, extra
# arguments are dropped and missing ones are empty strings; only set -u
# stops at a missing one, when the function reads it. The cases check what
# bashq reports and not, and each of these behaviours.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
log() {
  echo "release: $1"
}
copy dist.tar.gz
log "copied" "dist.tar.gz"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
log() {
  echo "release: $1"
}
copy dist.tar.gz backup.tar.gz
log "copied dist.tar.gz"
SH
)"
  cd "$(test::tmp_dir)"
  echo archive >dist.tar.gz
}

test_bashq_reports_too_few_and_too_many() {
  proof::reports argument-count-mismatch "${BAD}"
  assert "${STDOUT}" contains 'release.sh:8:1 warning copy reads $2 but is called with 1 arguments: pass them all, or give $2 a default [argument-count-mismatch]'
  assert "${STDOUT}" contains 'release.sh:9:1 warning log is called with 2 arguments but reads only up to $1: remove the extra ones, or use them [argument-count-mismatch]'
  proof::silent argument-count-mismatch "${FIXED}"
}

test_bash_drops_the_extra_arguments_silently() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "release: copied"
  assert "${STDOUT}" !contains "dist.tar.gz"
}

test_a_missing_argument_is_an_empty_string() {
  capture bash -c 'f() { printf "[%s][%s]\n" "$1" "$2"; }; f a'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "[a][]"
}

test_the_missing_argument_reaches_the_command_as_an_empty_string() {
  # cp gets an empty target and fails (its message varies with coreutils)
  capture bash -c 'copy() { cp -- "$1" "$2"; }; copy dist.tar.gz'
  assert "${STATUS}" -ne 0
  assert "${STDERR}" !empty
  assert backup.tar.gz !exists
  capture bash -c 'copy() { cp -- "$1" "$2"; }; copy dist.tar.gz ""'
  assert "${STATUS}" -ne 0
}

test_the_script_ends_with_the_status_of_log_a_success() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
}

test_the_fix_copies_and_logs_the_file() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "release: copied dist.tar.gz"
  assert backup.tar.gz has archive
}

test_set_u_stops_at_a_missing_argument_the_function_reads() {
  capture bash -u -c 'f() { echo "[$1][$2]"; }; f a; echo after'
  assert "${STATUS}" -ne 0
  assert "${STDERR}" contains '$2: unbound variable'
  assert "${STDOUT}" empty
}

test_a_default_makes_the_parameter_optional_even_under_set_u() {
  local file
  file="$(proof::write level.sh <<'SH'
#!/usr/bin/env bash
set -u
log() {
  local level="${2:-info}"
  echo "${level}: $1"
}
log "started"
log "failed" error
SH
)"
  proof::silent argument-count-mismatch "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == $'info: started\nerror: failed'
}

test_a_tested_or_passed_parameter_is_optional() {
  local file
  file="$(proof::write optional.sh <<'SH'
#!/usr/bin/env bash
greet() {
  if [[ -n $2 ]]; then echo "$1 $2"; else echo "$1"; fi
}
usage() {
  echo "usage: tool <file>" >&2
  exit "$1"
}
greet hello
usage
usage 1
SH
)"
  proof::silent argument-count-mismatch "${file}"
}

test_a_function_reading_all_its_arguments_is_not_checked() {
  local file
  file="$(proof::write variadic.sh <<'SH'
#!/usr/bin/env bash
say() {
  echo "$1"
  shift
  echo "rest: $*"
}
count() {
  echo "$# $1"
}
say a b c
count a b c
SH
)"
  proof::silent argument-count-mismatch "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == $'a\nrest: b c\n3 a'
}

test_a_call_through_another_command_is_not_checked() {
  local file
  file="$(proof::write indirect.sh <<'SH'
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
with_retry() {
  "$@" || "$@"
}
with_retry copy dist.tar.gz
SH
)"
  proof::silent argument-count-mismatch "${file}"
}

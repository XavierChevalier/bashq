#!/usr/bin/env bash
# Proof of error-to-stdout: an error message written to standard output ends
# up in the data a caller captures with $( ) or pipes, and not on standard
# error. >&2, 1>&2, >/dev/stderr and a redirection around a function send
# it to standard error.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write deploy-db.sh <<'SH'
#!/usr/bin/env bash
config=$1
if [[ ! -f $config ]]; then
  echo "error: no config: ${config}"
  exit 1
fi
echo "host=db1"
SH
)"
  FIXED="$(proof::write fixed/deploy-db.sh <<'SH'
#!/usr/bin/env bash
config=$1
if [[ ! -f $config ]]; then
  echo "error: no config: ${config}" >&2
  exit 1
fi
echo "host=db1"
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
die() {
  echo "fatal: $*"
  exit 1
} >&2
echo "error: one" 1>&2
echo "error: two" >/dev/stderr
if [[ $1 == --help ]]; then
  echo "usage: kept.sh [--help]"
  exit 0
fi
die "three"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_message_on_standard_output() {
  proof::reports error-to-stdout "${BAD}"
  assert "${STDOUT}" contains "deploy-db.sh:4:3 warning error message written to standard output: add >&2 [error-to-stdout]"
  proof::silent error-to-stdout "${FIXED}"
}

test_bashq_reports_a_message_before_a_failing_exit_usage_included() {
  local script
  script="$(proof::write usage.sh <<'SH'
#!/usr/bin/env bash
if [[ $# -eq 0 ]]; then
  echo "usage: usage.sh <file>"
  exit 2
fi
SH
)"
  proof::reports error-to-stdout "${script}"
  assert "${STDOUT}" contains "usage.sh:3:3 warning error message written to standard output: add >&2 [error-to-stdout]"
}

test_bashq_leaves_redirected_messages_and_usage_on_its_own() {
  proof::silent error-to-stdout "${NOT_REPORTED}"
}

test_the_caller_captures_the_error_as_data() {
  local out
  out="$(bash "${BAD}" nope)" || true
  assert "${out}" == "error: no config: nope"
  capture bash -c 'bash "$1" nope | wc -l' _ "${BAD}"
  assert "${STDOUT// /}" == 1
}

test_with_redirect_the_error_goes_to_standard_error() {
  capture bash "${FIXED}" nope
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
  assert "${STDERR}" == "error: no config: nope"
}

test_the_redirections_bashq_accepts_all_reach_standard_error() {
  # Standard error is a pipe here: see the next case for a file.
  capture bash -c 'bash "$1" 2>&1 >/dev/null | cat' _ "${NOT_REPORTED}"
  assert "${STDOUT}" == $'error: one\nerror: two\nfatal: three'
  capture bash -c 'bash "$1" 2>/dev/null' _ "${NOT_REPORTED}"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_dev_stderr_truncates_a_standard_error_redirected_to_a_file() {
  capture bash -c 'bash "$1" 2>err.log' _ "${NOT_REPORTED}"
  # >/dev/stderr opened err.log again, from its start: "error: one" is lost.
  assert err.log same_as $'error: two\nfatal: three'
  capture bash -c '{ echo "error: one" >&2; echo "error: two" >&2; } 2>err.log'
  assert err.log same_as $'error: one\nerror: two'
}

test_usage_for_help_goes_to_standard_output() {
  capture bash "${NOT_REPORTED}" --help
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "usage: kept.sh [--help]"
}

test_a_text_before_return_0_is_the_result_of_the_function() {
  local script
  script="$(proof::write result.sh <<'SH'
#!/usr/bin/env bash
verdict() {
  [[ -s "$1" ]] || {
    echo "ERROR no answer in $1"
    return 0
  }
  cat -- "$1"
}
result="$(verdict "$1")" && echo "the verdict: ${result}"
SH
)"
  proof::silent error-to-stdout "${script}"
  capture bash "${script}" none
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "the verdict: ERROR no answer in none"
  assert "${STDERR}" empty
}

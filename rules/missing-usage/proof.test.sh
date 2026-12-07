#!/usr/bin/env bash
# Proof of missing-usage: a script that takes arguments and has no usage
# tells nothing to whoever runs it with no argument, a wrong one or --help:
# it runs with what it got. The fix prints how to call it and exits 2.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
host="$1"
dir="$2"
echo "backing up ${dir} to ${host}"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
usage() { echo "usage: backup.sh [-n] <host> <dir>" >&2; }
[[ $# -eq 2 ]] || { usage; exit 2; }
host="$1"
dir="$2"
echo "backing up ${dir} to ${host}"
SH
)"
}

test_bashq_reports_the_script_without_usage() {
  proof::check missing-usage "${BAD}"
  assert "${STDOUT}" contains "backup.sh:1 warning script takes arguments and says nowhere how to call it"
  proof::silent missing-usage "${FIXED}"
}

test_help_and_no_argument_say_nothing_of_how_to_call_it() {
  capture bash "${BAD}" --help
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "backing up  to --help"
  assert "${STDOUT}${STDERR}" !contains "usage"
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "backing up  to "
}

test_the_fix_prints_its_usage_on_help_and_no_argument() {
  local args
  for args in "--help" "" "host"; do
    # shellcheck disable=SC2086 # the words of args, none for ""
    capture bash "${FIXED}" ${args}
    assert "${STATUS}" == 2
    assert "${STDERR}" == "usage: backup.sh [-n] <host> <dir>"
    assert "${STDOUT}" empty
  done
}

test_the_fix_runs_with_a_host_and_a_directory() {
  capture bash "${FIXED}" db1 /var/lib
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "backing up /var/lib to db1"
  assert "${STDERR}" empty
}

test_a_wrapper_that_execs_leaves_the_usage_to_the_program_it_runs() {
  SCRIPT="$(proof::write wrapper.sh <<'SH'
#!/usr/bin/env bash
export LC_ALL=C
echo "cat of $# files" >&2
exec cat "$@"
SH
)"
  proof::silent missing-usage "${SCRIPT}"
  # Without exec, the same script is reported.
  sed 's/^exec //' "${SCRIPT}" >"${SCRIPT%/*}/no-exec.sh"
  proof::reports missing-usage "${SCRIPT%/*}/no-exec.sh"
  # GNU cat prints its usage (BSD cat rejects --help, with a usage too).
  capture bash "${SCRIPT}" --help
  assert "${STDOUT}${STDERR}" contains "sage: cat"
}

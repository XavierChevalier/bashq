#!/usr/bin/env bash
# Proof of strict-mode: without errexit a failed command, without nounset an
# unset variable, without pipefail a failure on the left of a pipe go
# unnoticed, and the script carries on. set -euo pipefail at the top stops
# it. A library inherits the options of the script that sources it; options
# on the shebang apply when the script is run as a program (./backup.sh),
# not when it is given to bash (bash backup.sh); a set in a function applies
# only once the function runs.
#
# dash 0.5.12 rejects set -o pipefail (newer dash accepts it), hence
# set -eu in sh. env -S on the shebang needs GNU coreutils 8.30 or a BSD env.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
set -e
cat "$1" | gzip >backup.gz
echo "saved to ${target_dir}/backup.gz"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
cat "$1" | gzip >backup.gz
echo "saved to ${target_dir}/backup.gz"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_missing_options() {
  proof::reports strict-mode "${BAD}"
  assert "${STDOUT}" contains "backup.sh:1 warning script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail [strict-mode]"
  proof::silent strict-mode "${FIXED}"
}

test_the_script_carries_on_after_the_failures() {
  capture bash "${BAD}" missing.txt
  assert "${STDERR}" contains "missing.txt: No such file or directory"
  assert "${STDOUT}" == "saved to /backup.gz"
  assert "${STATUS}" == 0
}

test_the_strict_script_stops_at_the_first_failure() {
  capture bash "${FIXED}" missing.txt
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
  echo data >data.txt
  capture bash "${FIXED}" data.txt
  assert "${STDERR}" contains "target_dir: unbound variable"
  assert "${STDOUT}" empty
  assert "${STATUS}" != 0
}

test_without_errexit_a_failed_command_goes_unnoticed() {
  capture bash -c 'false; echo carried on'
  assert "${STDOUT}" == "carried on"
  assert "${STATUS}" == 0
  capture bash -c 'set -e; false; echo carried on'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_without_nounset_an_unset_variable_expands_to_nothing() {
  capture bash -c 'echo "rm -rf ${dir}/"'
  assert "${STDOUT}" == "rm -rf /"
  capture bash -c 'set -u; echo "rm -rf ${dir}/"'
  assert "${STDERR}" contains "dir: unbound variable"
  assert "${STDOUT}" empty
  assert "${STATUS}" != 0
}

test_without_pipefail_a_failure_on_the_left_of_a_pipe_goes_unnoticed() {
  capture bash -c 'set -eu; false | cat; echo carried on'
  assert "${STDOUT}" == "carried on"
  capture bash -c 'set -euo pipefail; false | cat; echo carried on'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_sh_takes_set_eu_and_bashq_asks_no_pipefail_of_it() {
  local script
  script="$(proof::write sh/run.sh <<'SH'
#!/bin/sh
set -eu
false
echo carried on
SH
)"
  proof::silent strict-mode "${script}"
  proof::requires dash
  capture dash "${script}"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_a_library_inherits_the_options_of_the_script_that_sources_it() {
  local lib
  lib="$(proof::write lib.sh <<'SH'
lib::load() {
  false
  echo "lib carried on"
}
SH
)"
  proof::silent strict-mode "${lib}"
  capture bash -c 'set -euo pipefail; source "$1"; lib::load; echo after' _ "${lib}"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
}

test_the_shebang_options_apply_when_the_script_runs_as_a_program() {
  local script
  script="$(proof::write shebang.sh <<'SH'
#!/bin/bash -eu
set -o pipefail
false
echo carried on
SH
)"
  chmod +x "${script}"
  proof::silent strict-mode "${script}"
  capture "${script}"
  assert "${STDOUT}" empty
  assert "${STATUS}" == 1
  # Given to bash, the shebang is a comment: its options are lost.
  capture bash "${script}"
  assert "${STDOUT}" == "carried on"
  assert "${STATUS}" == 0
}

test_env_s_passes_the_options_on_the_shebang() {
  local script
  script="$(proof::write env.sh <<'SH'
#!/usr/bin/env -S bash -euo pipefail
echo "${SHELLOPTS}"
SH
)"
  chmod +x "${script}"
  proof::silent strict-mode "${script}"
  capture "${script}"
  [[ "${STATUS}" == 0 ]] || test::skip "env -S not supported: ${STDERR}"
  assert "${STDOUT}" contains errexit
  assert "${STDOUT}" contains nounset
  assert "${STDOUT}" contains pipefail
}

test_every_spelling_of_set_turns_the_options_on() {
  local spelling file
  for spelling in 'set -euo pipefail' 'set -e -u -o pipefail' $'set -o errexit -o nounset\nset -o pipefail'; do
    file="$(printf '#!/usr/bin/env bash\n%s\necho "${SHELLOPTS}"\n' "${spelling}" | proof::write spelling.sh)"
    echo "spelling: ${spelling}"
    proof::silent strict-mode "${file}"
    capture bash "${file}"
    assert "${STDOUT}" contains errexit
    assert "${STDOUT}" contains nounset
    assert "${STDOUT}" contains pipefail
  done
}

test_a_later_set_plus_u_turns_nounset_off_again() {
  local file
  file="$(proof::write later.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
set +u
echo "[${nope}]"
SH
)"
  proof::reports strict-mode "${file}"
  assert "${STDOUT}" contains "script does not set nounset"
  capture bash "${file}"
  assert "${STDOUT}" == "[]"
  assert "${STATUS}" == 0
}

test_a_set_in_a_function_does_not_cover_what_runs_before_it() {
  local file
  file="$(proof::write main.sh <<'SH'
#!/usr/bin/env bash
main() {
  set -euo pipefail
  false
  echo "main carried on"
}
false
echo "top level carried on"
main
SH
)"
  proof::reports strict-mode "${file}"
  assert "${STDOUT}" contains "script does not set errexit, nounset, pipefail"
  capture bash "${file}"
  assert "${STDOUT}" == "top level carried on"
  assert "${STATUS}" == 1
}

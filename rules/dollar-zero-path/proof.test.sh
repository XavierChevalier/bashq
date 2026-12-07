#!/usr/bin/env bash
# Proof of dollar-zero-path: $0 is the script bash runs, not the file the
# code is in. A file that finds its directory with dirname "$0" works when
# it is run, and loads from another directory when a test or another
# script sources it; ${BASH_SOURCE[0]} is the file, run or sourced.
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
  BAD="$(_write project/release.sh <<'SH'
#!/usr/bin/env bash
# Releases the project.

source "$(dirname "$0")/lib/common.sh"
common::hello
SH
)"
  FIXED="$(_write fixed/release.sh <<'SH'
#!/usr/bin/env bash
# Releases the project.

source "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"
common::hello
SH
)"
  local dir
  for dir in project fixed; do
    _write "${dir}/lib/common.sh" >/dev/null <<<'common::hello() { echo "hello from common"; }'
    _write "${dir}/tests/release.test.sh" >/dev/null <<'SH'
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../release.sh"
SH
  done
  mkdir "${WORK}/elsewhere"
  cd "${WORK}/elsewhere"
}

test_bashq_reports_dirname_of_dollar_0() {
  proof::reports dollar-zero-path "${BAD}"
  assert "${STDOUT}" contains "release.sh:4:20 warning dirname \"\$0\" gives the directory of the script bash runs, not of this file"
  proof::silent dollar-zero-path "${FIXED}"
}

test_dirname_of_dollar_0_works_when_the_script_is_run() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "hello from common"
}

test_a_test_that_sources_the_script_makes_it_load_from_the_tests_directory() {
  capture bash "${WORK}/project/tests/release.test.sh"
  assert "${STATUS}" == 127
  assert "${STDERR}" contains "tests/lib/common.sh: No such file or directory"
  assert "${STDERR}" contains "common::hello: command not found"
}

test_sourced_by_bash_c_dollar_0_is_bash() {
  _write project/lib/dir.sh >/dev/null <<<'echo "$0 -> $(dirname "$0")"'
  capture bash -c "source '${WORK}/project/lib/dir.sh'"
  assert "${STDOUT}" == "bash -> ."
}

test_bash_source_names_the_file_run_or_sourced() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == "hello from common"
  capture bash "${WORK}/fixed/tests/release.test.sh"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "hello from common"
}

test_in_a_function_bash_source_is_the_file_that_defines_it() {
  _write project/lib/where.sh >/dev/null <<<'where() { echo "${BASH_SOURCE[0]##*/} \$0=${0##*/}"; }'
  _write project/main.sh >/dev/null <<'SH'
#!/usr/bin/env bash
source "${BASH_SOURCE[0]%/*}/lib/where.sh"
where
SH
  capture bash "${WORK}/project/main.sh"
  assert "${STDOUT}" == "where.sh \$0=main.sh"
}

test_the_bash_source_test_tells_a_run_from_a_source() {
  local file
  file="$(_write project/both.sh <<'SH'
#!/usr/bin/env bash
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  cd "$(dirname "$0")" && echo "run"
else
  echo "sourced"
fi
SH
)"
  proof::silent dollar-zero-path "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "run"
  capture bash -c 'source "$1"' _ "${file}"
  assert "${STDOUT}" == "sourced"
}

test_dollar_0_in_single_quotes_is_the_argument_of_bash_c() {
  local file
  file="$(_write project/each.sh <<'SH'
#!/usr/bin/env bash
bash -c 'echo "dir: $(dirname "$0")"' /srv/app/run.sh
SH
)"
  proof::silent dollar-zero-path "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "dir: /srv/app"
}

test_dash_has_no_bash_source() {
  proof::requires dash
  capture dash -c 'echo "[${BASH_SOURCE}]"'
  assert "${STDOUT}" == "[]"
}

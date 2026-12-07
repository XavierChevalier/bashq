#!/usr/bin/env bash
# Proof of pushd-without-popd: a function that calls pushd and no popd
# leaves its caller in another directory, where the caller's relative paths
# point somewhere else. popd, or cd in a subshell, leaves it where it was.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
build() {
  pushd "$1" >/dev/null || return
  echo "built" >out.txt
}
mkdir -p src
build src
echo "done" >build.log
pwd
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
build() {
  pushd "$1" >/dev/null || return
  echo "built" >out.txt
  popd >/dev/null
}
mkdir -p src
build src
echo "done" >build.log
pwd
SH
)"
  SUBSHELL="$(proof::write subshell/build.sh <<'SH'
#!/usr/bin/env bash
build() {
  ( cd "$1" && echo "built" >out.txt )
}
mkdir -p src
build src
echo "done" >build.log
pwd
SH
)"
}

test_bashq_reports_the_pushd_without_popd() {
  proof::reports pushd-without-popd "${BAD}"
  proof::silent pushd-without-popd "${FIXED}"
  proof::silent pushd-without-popd "${SUBSHELL}"
}

test_the_caller_is_left_in_another_directory() {
  cd "${BAD%/*}"
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${PWD}/src"
  # The caller's relative path now points into src.
  assert src/out.txt exists
  assert src/build.log exists
  assert build.log !exists
}

test_popd_puts_the_caller_back() {
  cd "${FIXED%/*}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "${PWD}"
  assert src/out.txt exists
  assert build.log exists
}

test_cd_in_a_subshell_cannot_leak() {
  cd "${SUBSHELL%/*}"
  capture bash "${SUBSHELL}"
  assert "${STDOUT}" == "${PWD}"
  assert src/out.txt exists
  assert build.log exists
}

test_with_two_pushd_and_one_popd_the_second_is_reported() {
  SCRIPT="$(proof::write two/build.sh <<'SH'
#!/usr/bin/env bash
mkdir -p a/b
pushd a >/dev/null
pushd b >/dev/null
popd >/dev/null
pwd
SH
)"
  proof::check pushd-without-popd "${SCRIPT}"
  assert "${STDOUT}" contains "build.sh:4:1 warning pushd with no popd"
  assert "${STDOUT}" !contains "build.sh:3:"
  # And the script ends one directory down: in a, where the first pushd
  # left it.
  cd "${SCRIPT%/*}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "${PWD}/a"
}

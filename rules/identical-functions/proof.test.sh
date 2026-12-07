#!/usr/bin/env bash
# Proof of identical-functions: two functions with the same body do the
# same thing. That a copy will drift is no claim about bash: the cases check
# what bashq compares, and the reasons the section gives that are about
# bash: quoting changes what a body does, and a ( … ) body runs in a
# subshell, so its changes to variables and to the directory do not last.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  PROJECT="$(test::tmp_dir)"
  mkdir -p "${PROJECT}/tools"
  cat >"${PROJECT}/tools/release.sh" <<'SH'
#!/usr/bin/env bash
# Switches the current release to the version of $1.

# Points current at the release of a version.
switch_release() {
  local version="$1"
  rm -f current
  ln -s "releases/${version}" current
}

switch_release "$1"
SH
  cat >"${PROJECT}/tools/rollback.sh" <<'SH'
#!/usr/bin/env bash
# Switches the current release back to the version of $1.

# The version to go back to.
readonly PREVIOUS="$1"

# Points current at the release of a version.
rollback_switch() { local version="$1"; rm -f current; ln -s "releases/${version}" current; }

rollback_switch "${PREVIOUS}"
SH
  FIXED="$(test::tmp_dir)"
  mkdir -p "${FIXED}/tools/lib"
  sed -n '/^# Points/,/^}/p' "${PROJECT}/tools/release.sh" >"${FIXED}/tools/lib/release.sh"
  printf '%s\n' '#!/usr/bin/env bash' 'source "$(dirname "$0")/lib/release.sh"' 'switch_release "$1"' \
    >"${FIXED}/tools/release.sh"
  printf '%s\n' '#!/usr/bin/env bash' 'source "$(dirname "$0")/lib/release.sh"' 'switch_release "$1"' \
    >"${FIXED}/tools/rollback.sh"
  cd "${PROJECT}"
}

test_bashq_reports_the_copy_on_one_line() {
  proof::reports identical-functions .
  assert "${STDOUT}" contains "tools/rollback.sh:8:1 warning rollback_switch has the same body as switch_release at tools/release.sh:5: keep one, in a library both source [identical-functions]"
  cd "${FIXED}"
  proof::silent identical-functions .
}

test_both_functions_do_the_same() {
  local site
  for site in a b; do
    mkdir -p "${site}/releases/1.2"
  done
  (cd a && bash ../tools/release.sh 1.2)
  (cd b && bash ../tools/rollback.sh 1.2)
  assert "$(readlink a/current)" == "releases/1.2"
  assert "$(readlink b/current)" == "$(readlink a/current)"
  (cd "${FIXED}" && mkdir -p releases/1.2 && bash tools/rollback.sh 1.2)
  assert "$(readlink "${FIXED}/current")" == "releases/1.2"
}

test_quoting_changes_what_a_body_does() {
  capture bash -c 'f() { local v="a  b"; echo $v; }; f'
  assert "${STDOUT}" == "a b"
  capture bash -c 'g() { local v="a  b"; echo "$v"; }; g'
  assert "${STDOUT}" == "a  b"
  local quoted
  quoted="$(proof::write quoted.sh <<'SH'
f() { local v="a  b"; echo $v; echo; }
g() { local v="a  b"; echo "$v"; echo; }
SH
)"
  proof::silent identical-functions "${quoted}"
}

test_comments_count() {
  local commented
  commented="$(proof::write commented.sh <<'SH'
f() {
  echo a
  echo b
  echo c
}
g() {
  # the steps
  echo a
  echo b
  echo c
}
SH
)"
  proof::silent identical-functions "${commented}"
}

test_bodies_under_three_commands_are_not_compared() {
  local short
  short="$(proof::write short.sh <<'SH'
f() { echo a; echo b; }
g() { echo a; echo b; }
SH
)"
  proof::silent identical-functions "${short}"
}

test_a_subshell_body_keeps_no_change() {
  capture bash -c 'f() { n=1; cd /; }; f; echo "$n $PWD"'
  assert "${STDOUT}" == "1 /"
  capture bash -c 'cd /tmp; f() ( n=1; cd /; ); f; echo "${n:-unset} $PWD"'
  assert "${STDOUT}" == "unset /tmp"
  local sub
  sub="$(proof::write sub.sh <<'SH'
f() { n=1; cd /; echo "$n"; }
g() ( n=1; cd /; echo "$n"; )
SH
)"
  proof::silent identical-functions "${sub}"
}

test_the_same_function_twice_in_a_file_is_duplicate_function() {
  local twice
  twice="$(proof::write twice.sh <<'SH'
f() { echo a; echo b; echo c; }
f() { echo a; echo b; echo c; }
SH
)"
  proof::silent identical-functions "${twice}"
  proof::reports duplicate-function "${twice}"
  assert "${STDOUT}" contains "twice.sh:2:1 warning f is already defined at "
  assert "${STDOUT}" contains "twice.sh:1: this definition replaces it [duplicate-function]"
}

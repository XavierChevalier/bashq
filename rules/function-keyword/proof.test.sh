#!/usr/bin/env bash
# Proof of function-keyword. No claim about how bash behaves beyond the one
# the section makes: bash accepts the three styles, f() {, function f { and
# function f() {, and they define the same function; picking one is a
# convention. The cases check that bashq reports the declaration in the
# minority style with the documented message, the project's count, and on
# a tie the f() style, and not the fix.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  PROJECT="$(test::tmp_dir)"
  mkdir "${PROJECT}/lib"
  cat >"${PROJECT}/lib/fs.sh" <<'SH'
# Helpers on files.
copy() { cp -- "$1" "$2"; }
move() { mv -- "$1" "$2"; }
SH
  cat >"${PROJECT}/lib/log.sh" <<'SH'
# Helpers to log.
log() { echo "$*" >&2; }
SH
  cat >"${PROJECT}/lib/net.sh" <<'SH'
# Helpers on the network.
function fetch {
  echo "fetched $1"
}
SH
  cd "${PROJECT}"
}

test_bashq_reports_the_declaration_in_the_minority_style() {
  proof::reports function-keyword "${PROJECT}"
  assert "${STDOUT}" contains "lib/net.sh:2:1 note fetch is declared as function f, the project declares functions as f() (3 of 4): use one style [function-keyword]"
}

test_bashq_is_silent_once_rewritten_in_the_project_style() {
  printf '# Helpers on the network.\nfetch() {\n  echo "fetched $1"\n}\n' >"${PROJECT}/lib/net.sh"
  proof::silent function-keyword "${PROJECT}"
}

test_on_a_tie_the_f_parentheses_style_wins() {
  local one
  one="$(proof::write tie/a.sh <<'SH'
# Two functions, two styles.
first() { :; }
function second { :; }
SH
)"
  proof::reports function-keyword "${one}"
  assert "${STDOUT}" contains "tie/a.sh:3:1 note second is declared as function f, the project declares functions as f() (1 of 2): use one style [function-keyword]"
  assert "${STDOUT}" !contains "first is declared"
}

test_the_majority_style_wins_even_with_the_keyword() {
  local one
  one="$(proof::write keyword/a.sh <<'SH'
# Mostly function f() style.
function first() { :; }
function second() { :; }
third() { :; }
SH
)"
  proof::reports function-keyword "${one}"
  assert "${STDOUT}" contains "keyword/a.sh:4:1 note third is declared as f(), the project declares functions as function f() (2 of 3): use one style [function-keyword]"
}

test_a_file_checked_alone_is_its_own_project() {
  mkdir "${PROJECT}/alone"
  cat >"${PROJECT}/alone/net.sh" <<'SH'
# Helpers on the network.
function fetch {
  echo "fetched $1"
}
SH
  proof::silent function-keyword alone/net.sh
  printf '# Helpers on the network.\nfetch() {\n  echo "fetched $1"\n}\n' >"${PROJECT}/lib/net.sh"
  proof::reports function-keyword lib alone
  assert "${STDOUT}" contains "alone/net.sh:2:1 note fetch is declared as function f, the project declares functions as f() (4 of 5): use one style [function-keyword]"
}

test_bash_accepts_the_three_styles_alike() {
  capture bash -c '
    a() { echo "a $1"; }
    function b { echo "b $1"; }
    function c() { echo "c $1"; }
    a 1; b 2; c 3
    declare -F a b c'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "a 1
b 2
c 3
a
b
c"
}

test_the_rewritten_function_runs_the_same() {
  capture bash -c 'source "$1"; fetch x' _ "${PROJECT}/lib/net.sh"
  local before="${STDOUT}"
  printf '# Helpers on the network.\nfetch() {\n  echo "fetched $1"\n}\n' >"${PROJECT}/lib/net.sh"
  capture bash -c 'source "$1"; fetch x' _ "${PROJECT}/lib/net.sh"
  assert "${STDOUT}" == "${before}"
  assert "${STDOUT}" == "fetched x"
}

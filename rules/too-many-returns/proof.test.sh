#!/usr/bin/env bash
# Proof of too-many-returns: a return skips the cleanup at the end of the
# function. The other cases check the count of its page: every return
# and exit, guards included, not those of nested functions, not the top
# level.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _returns <file>
#   Prints "<line> <function> <count>" for each function bashq reports with
#   max 1.
_returns() {
  "${BASHQ}" check --shellcheck never --no-baseline --rule too-many-returns \
    --max too-many-returns=1 -- "$1" | sed -n 's/^[^:]*:\([0-9]*\) warning \(.*\) has \([0-9]*\) return and exit.*/\1 \2 \3/p'
}

before_each() {
  cd "$(test::tmp_dir)"
  # mktemp -d makes the work directory here, which the case removes.
  export TMPDIR="${PWD}"
  cat >lib.sh <<'SH'
#!/usr/bin/env bash
install::run() {
  local work
  work="$(mktemp -d)"
  echo "${work}" >work.txt
  [[ -n $1 ]] || return 2
  [[ -f $1 ]] || return 1
  tar -xzf "$1" -C "${work}" 2>/dev/null || return 1
  [[ -x ${work}/configure ]] || return 1
  (cd "${work}" && ./configure) || return 1
  make -C "${work}" || return 1
  if [[ -n ${2:-} ]]; then exit 3; fi
  rm -rf "${work}"
}
SH
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
install::build() {
  tar -xzf "$1" -C "$2" 2>/dev/null && [[ -x $2/configure ]] &&
    (cd "$2" && ./configure) && make -C "$2"
}
install::run() {
  [[ -f ${1:-} ]] || { echo "usage: install::run <archive>" >&2; return 2; }
  local work status=0
  work="$(mktemp -d)"
  echo "${work}" >work.txt
  install::build "$1" "${work}" || status=$?
  rm -rf "${work}"
  return "${status}"
}
SH
}

test_bashq_reports_7_returns_and_exits_and_not_the_fix() {
  proof::reports too-many-returns lib.sh
  assert "${STDOUT}" contains "lib.sh:2 warning install::run has 7 return and exit statements (max 5) [too-many-returns]"
  proof::silent too-many-returns fixed.sh
}

test_an_early_return_skips_the_cleanup_at_the_end() {
  echo "not an archive" >app.tar.gz
  capture bash -c 'source lib.sh; install::run app.tar.gz'
  assert "${STATUS}" == 1
  assert "$(cat work.txt)" is_dir
}

test_the_fix_cleans_up_on_every_failure() {
  echo "not an archive" >app.tar.gz
  capture bash -c 'source fixed.sh; install::run app.tar.gz'
  assert "${STATUS}" -ne 0
  assert "$(cat work.txt)" !exists
}

test_5_pass_and_6_are_reported() {
  printf 'f() {\n  a || return 1; b || return 2; c || return 3; d || exit 4; return 0\n}\n' >five.sh
  proof::silent too-many-returns five.sh
  printf 'f() {\n  a || return 1; b || return 2; c || return 3; d || exit 4; e || exit 5; return 0\n}\n' >six.sh
  proof::reports too-many-returns six.sh
  assert "${STDOUT}" contains "six.sh:1 warning f has 6 return and exit statements (max 5)"
}

test_nested_functions_count_for_themselves_and_the_top_level_is_not_checked() {
  cat >f.sh <<'SH'
outer() {
  a || return 1
  inner() { return 1; return 2; return 3; }
  return 0
}
[[ -n $1 ]] || exit 1
[[ -n $2 ]] || exit 2
exit 0
SH
  assert "$(_returns f.sh)" == $'1 outer 2\n3 inner 3'
}

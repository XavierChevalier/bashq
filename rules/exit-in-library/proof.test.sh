#!/usr/bin/env bash
# Proof of exit-in-library: exit in a function of a sourced library ends
# the script that sourced it, which can neither handle the error nor clean
# up; return hands the status back. An exit in ( … ) or $( … ) only ends
# the subshell.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib/net.sh <<'SH'
# Fetches a URL, or fails.
net::fetch() {
  if [[ $1 != http://* ]]; then
    echo "not a URL: $1" >&2
    exit 1
  fi
  echo "fetched $1"
}
SH
)"
  FIXED="$(proof::write fixed/lib/net.sh <<'SH'
# Fetches a URL, or fails.
net::fetch() {
  if [[ $1 != http://* ]]; then
    echo "not a URL: $1" >&2
    return 1
  fi
  echo "fetched $1"
}
SH
)"
  # The script that sources the library: it tries a mirror when the fetch
  # fails, and cleans up its work file at the end.
  MAIN="$(proof::write main.sh <<'SH'
#!/usr/bin/env bash
source "$1"
touch work.tmp
net::fetch "ftp://example.org" || net::fetch "http://mirror.example.org" || echo "both failed"
rm -f work.tmp
echo "cleaned up"
SH
)"
  cd "${MAIN%/*}"
}

test_bashq_reports_the_exit_in_the_library() {
  proof::reports exit-in-library "${BAD}"
  proof::silent exit-in-library "${FIXED}"
}

test_the_exit_ends_the_script_that_sourced_the_library() {
  capture bash "${MAIN}" "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDERR}" == "not a URL: ftp://example.org"
  # The script could not try the mirror, nor clean up.
  assert "${STDOUT}" empty
  assert work.tmp exists
}

test_return_lets_the_caller_try_something_else_and_clean_up() {
  capture bash "${MAIN}" "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "fetched http://mirror.example.org
cleaned up"
  assert work.tmp !exists
}

test_the_caller_can_still_exit_on_the_returned_status() {
  capture bash -c 'source "$1"; net::fetch "$2" || exit 1; echo "not reached"' _ "${FIXED}" "ftp://example.org"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

test_an_exit_in_a_subshell_only_ends_the_subshell() {
  LIB="$(proof::write sub/lib/net.sh <<'SH'
# Prints the host of a URL, or "none".
net::host() {
  local host
  host="$(case $1 in http://*) echo "${1#http://}" ;; *) exit 1 ;; esac)"
  ( [[ -n ${host} ]] || exit 1 ) || host="none"
  echo "host: ${host}"
}
SH
)"
  proof::silent exit-in-library "${LIB}"
  capture bash -c 'source "$1"; net::host "ftp://x"; echo "script goes on"' _ "${LIB}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "host: none
script goes on"
}

test_a_script_may_exit_from_its_own_functions() {
  SCRIPT="$(proof::write die.sh <<'SH'
#!/usr/bin/env bash
die() { echo "$1" >&2; exit 1; }
[[ -n ${1:-} ]] || die "usage: die.sh <name>"
echo "hello $1"
SH
)"
  proof::silent exit-in-library "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 1
  assert "${STDERR}" == "usage: die.sh <name>"
}

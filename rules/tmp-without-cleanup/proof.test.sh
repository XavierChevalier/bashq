#!/usr/bin/env bash
# Proof of tmp-without-cleanup: a file from mktemp that no EXIT trap removes
# is left behind by an error, set -e or Ctrl-C before the rm. TMPDIR points
# mktemp at the case's directory; Ctrl-C is a SIGINT the script sends
# itself (a job started with & ignores the SIGINT of kill).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
set -e
work="$(mktemp -d)"
echo "${work}" >work.path
"$@"
rm -rf "${work}"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
set -e
work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
echo "${work}" >work.path
"$@"
rm -rf "${work}"
SH
)"
  cd "$(test::tmp_dir)"
  TMPDIR="$(test::tmp_dir)"
  export TMPDIR
}

# _left: the number of files and directories left in TMPDIR.
_left() {
  find "${TMPDIR}" -mindepth 1 -maxdepth 1 | wc -l
}

# _run <code>: runs the code with bash, from a file.
_run() {
  local file
  file="$(proof::write "run-$RANDOM.sh" <<<"$1")"
  capture bash "${file}"
}

test_bashq_reports_the_mktemp_without_trap() {
  proof::reports tmp-without-cleanup "${BAD}"
  proof::silent tmp-without-cleanup "${FIXED}"
}

test_bashq_reports_a_trap_on_int_alone_and_a_trap_on_return() {
  local file
  file="$(proof::write traps.sh <<'SH'
tmp=$(mktemp)
trap 'rm -f "$tmp"' INT TERM
f() {
  local dir
  dir=$(mktemp -d)
  trap 'rm -rf "$dir"' RETURN
}
SH
)"
  proof::check tmp-without-cleanup "${file}"
  assert "${STDOUT}" contains "traps.sh:1:1"
  assert "${STDOUT}" contains "traps.sh:5:3"
}

test_bashq_does_not_report_a_trap_on_exit_calling_a_function_nor_trap_0() {
  local cleanup zero
  cleanup="$(proof::write cleanup.sh <<'SH'
#!/usr/bin/env bash
set -e
cleanup() { rm -rf "${work}"; }
trap cleanup EXIT
work="$(mktemp -d)"
false
SH
)"
  zero="$(proof::write zero.sh <<'SH'
#!/usr/bin/env bash
set -e
tmp=$(mktemp)
trap 'rm -f "${tmp}"' 0
false
SH
)"
  proof::silent tmp-without-cleanup "${cleanup}" "${zero}"
}

test_a_normal_run_removes_it() {
  capture bash "${BAD}" true
  assert "${STATUS}" == 0
  assert "$(_left)" == 0
}

test_set_e_leaves_it_behind() {
  capture bash "${BAD}" false
  assert "${STATUS}" == 1
  assert "$(<work.path)" is_dir
  assert "$(_left)" == 1
}

test_an_error_that_exits_leaves_it_behind() {
  capture bash "${BAD}" bash -c 'exit 3'
  assert "${STATUS}" == 3
  assert "$(<work.path)" is_dir
}

test_ctrl_c_leaves_it_behind() {
  capture bash "${BAD}" eval 'kill -INT $$'
  assert "${STATUS}" == 130
  assert "$(<work.path)" is_dir
}

test_the_exit_trap_removes_it_on_set_e() {
  capture bash "${FIXED}" false
  assert "${STATUS}" == 1
  assert "$(<work.path)" !exists
  assert "$(_left)" == 0
}

test_the_exit_trap_removes_it_on_ctrl_c() {
  capture bash "${FIXED}" eval 'kill -INT $$'
  assert "${STATUS}" == 130
  assert "$(<work.path)" !exists
}

test_trap_0_is_the_exit_trap() {
  _run 'set -e
tmp=$(mktemp)
echo "${tmp}" >work.path
trap '\''rm -f "${tmp}"'\'' 0
false'
  assert "${STATUS}" == 1
  assert "$(<work.path)" !exists
}

test_a_trap_on_int_and_term_alone_misses_the_normal_exit() {
  _run 'tmp=$(mktemp)
echo "${tmp}" >work.path
trap '\''rm -f "${tmp}"'\'' INT TERM
echo done'
  assert "${STATUS}" == 0
  assert "$(<work.path)" is_file
}

test_a_trap_on_return_misses_set_e() {
  _run 'set -e
f() {
  local tmp
  tmp=$(mktemp)
  echo "${tmp}" >work.path
  trap '\''rm -f "${tmp}"'\'' RETURN
  false
}
f'
  assert "${STATUS}" == 1
  assert "$(<work.path)" is_file
}

test_a_trap_on_return_misses_exit_and_ctrl_c() {
  local end status
  for end in 'exit 1' 'kill -INT $$'; do
    status=1
    [[ ${end} == kill* ]] && status=130
    _run 'f() {
  local tmp
  tmp=$(mktemp)
  echo "${tmp}" >work.path
  trap '\''rm -f "${tmp}"'\'' RETURN
  '"${end}"'
}
f'
    echo "end: ${end}"
    assert "${STATUS}" == "${status}"
    assert "$(<work.path)" is_file
  done
}

test_a_trap_on_return_runs_when_the_function_returns() {
  _run 'f() {
  local tmp
  tmp=$(mktemp)
  echo "${tmp}" >work.path
  trap '\''rm -f "${tmp}"'\'' RETURN
}
f'
  assert "$(<work.path)" !exists
}

test_a_trap_calling_a_cleanup_function_removes_it() {
  _run 'set -e
cleanup() { rm -rf "${work}"; }
trap cleanup EXIT
work="$(mktemp -d)"
echo "${work}" >work.path
false'
  assert "${STATUS}" == 1
  assert "$(<work.path)" !exists
}

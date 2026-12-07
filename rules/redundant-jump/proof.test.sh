#!/usr/bin/env bash
# Proof of redundant-jump: a return with no status at the end of a function,
# or a continue at the end of a loop body, does what reaching the end does
# anyway; return 1, an earlier return and continue 2 do something; and in a
# function a trap runs, a return with no status returns the status from
# before the trap (bash 5.2; bash 5.3 returns the last command's), so it is not
# reported there. The cases check these, and what bashq reports.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib.sh <<'SH'
#!/usr/bin/env bash
has_config() {
  echo "looking for $1"
  [[ -f "$1" ]]
  return
}
for f in "$@"; do
  has_config "$f" || echo "no $f"
  continue
done
SH
)"
  FIXED="$(proof::write fixed/lib.sh <<'SH'
#!/usr/bin/env bash
has_config() {
  echo "looking for $1"
  [[ -f "$1" ]]
}
for f in "$@"; do
  has_config "$f" || echo "no $f"
done
SH
)"
  cd "$(test::tmp_dir)"
  touch app.conf
}

test_bashq_reports_the_return_and_the_continue() {
  proof::reports redundant-jump "${BAD}"
  assert "${STDOUT}" contains "lib.sh:5:3 note return at the end of a function changes nothing: remove it [redundant-jump]"
  assert "${STDOUT}" contains "lib.sh:9:3 note continue at the end of a loop changes nothing: remove it [redundant-jump]"
  proof::silent redundant-jump "${FIXED}"
}

test_removing_them_changes_nothing() {
  capture bash "${BAD}" app.conf missing.conf
  assert "${STDOUT}" == $'looking for app.conf\nlooking for missing.conf\nno missing.conf'
  assert "$(bash "${FIXED}" app.conf missing.conf)" == "${STDOUT}"
}

test_a_return_with_no_status_returns_the_last_command_status() {
  capture bash -c 'f() { false; return; }; f'
  assert "${STATUS}" == 1
  capture bash -c 'f() { false; }; f'
  assert "${STATUS}" == 1
}

test_return_1_changes_the_status() {
  capture bash -c 'f() { true; return 1; }; f'
  assert "${STATUS}" == 1
}

test_an_earlier_return_skips_the_rest() {
  capture bash -c 'f() { return; echo after; }; f'
  assert "${STDOUT}" empty
  assert "${STATUS}" == 0
}

test_continue_2_skips_the_rest_of_the_outer_loop() {
  capture bash -c 'for a in 1 2; do for b in x; do echo "$a$b"; continue 2; done; echo "end $a"; done'
  assert "${STDOUT}" == $'1x\n2x'
}

test_bashq_does_not_report_what_does_something() {
  local file
  file="$(proof::write other.sh <<'SH'
#!/usr/bin/env bash
refuse() {
  echo "refused"
  return 1
}
check() {
  [[ -n $1 ]] || return
  echo "$1"
}
noop() {
  return
}
for a in 1 2; do
  for b in x; do
    echo "$a$b"
    continue 2
  done
  echo "end $a"
done
SH
)"
  proof::silent redundant-jump "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'1x\n2x'
}

# Bash 5.2 and earlier: in a trap, a bare return gives the status from
# before the trap (0 here); bash 5.3 gives the last command's (1).
test_in_a_trap_a_return_with_no_status_depends_on_the_bash_version() {
  local version
  version="$(bash -c 'echo $(( BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1] ))')"
  echo "bash ${version}"
  capture bash -c 'f() { false; return; }; g() { false; }
trap '\''f; echo "f: $?"; g; echo "g: $?"'\'' EXIT; true'
  if (( version <= 502 )); then
    assert "${STDOUT}" == $'f: 0\ng: 1'
  else
    assert "${STDOUT}" == $'f: 1\ng: 1'
  fi
}

test_so_bashq_does_not_report_the_return_of_a_function_a_trap_runs() {
  local file
  file="$(proof::write cleanup.sh <<'SH'
#!/usr/bin/env bash
remove() {
  rm -f "$1"
  return
}
on_exit() {
  remove "${tmp}"
}
tmp="$(mktemp)"
trap on_exit EXIT
SH
)"
  proof::silent redundant-jump "${file}"
}

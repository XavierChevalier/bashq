#!/usr/bin/env bash
# Proof of else-after-return: when every branch of an if leaves (return,
# exit, break, continue), the else is useless: its body after the fi runs
# in the same cases. When a branch does not leave, it is not.
#
# ssh is a stub on the PATH that logs its arguments: nothing connects.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
# Checks that the host of $1 answers.
host="${1:-}"

# Returns 1 without a host.
check_host() {
  if [[ -z $host ]]; then
    return 1
  else
    ssh "$host" true
  fi
}

check_host
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
# Checks that the host of $1 answers.
host="${1:-}"

# Returns 1 without a host.
check_host() {
  [[ -n $host ]] || return 1
  ssh "$host" true
}

check_host
SH
)"
  local ssh
  ssh="$(proof::write bin/ssh <<'SH'
#!/usr/bin/env bash
echo "ssh $*" >>"${SSH_LOG}"
echo "connected to $1"
SH
)"
  chmod +x "${ssh}"
  PATH="${ssh%/*}:${PATH}"
  cd "$(test::tmp_dir)"
  export SSH_LOG="${PWD}/ssh.log"
}

test_bashq_reports_the_else_after_return() {
  proof::reports else-after-return "${BAD}"
  assert "${STDOUT}" contains "sync.sh:9:3 note else after a branch that leaves: move its body after the fi [else-after-return]"
  proof::silent else-after-return "${FIXED}"
}

test_without_a_host_both_return_1_and_run_nothing() {
  capture bash "${BAD}"
  assert "${STATUS}" == 1
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert ssh.log !exists
}

test_with_a_host_both_run_the_else_body() {
  capture bash "${BAD}" web1
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "connected to web1"
  local bad_out="${STDOUT}"
  capture bash "${FIXED}" web1
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${bad_out}"
  assert "$(cat ssh.log)" == "ssh web1 true
ssh web1 true"
}

test_a_group_ending_with_return_leaves() {
  local group
  group="$(proof::write group.sh <<'SH'
#!/usr/bin/env bash
f() {
  if [[ -z $1 ]]; then
    { echo "no host" >&2; return 1; }
  else
    echo "host $1"
  fi
}
f "$1"
SH
)"
  proof::reports else-after-return "${group}"
  assert "${STDOUT}" contains "group.sh:5:3 note else after a branch that leaves"
  capture bash -c 'f() { { echo "no host" >&2; return 1; }; echo "after the group"; }; f'
  assert "${STATUS}" == 1
  assert "${STDERR}" == "no host"
  assert "${STDOUT}" empty
}

test_a_continue_in_a_loop_leaves_the_branch() {
  local loop
  loop="$(proof::write loop.sh <<'SH'
#!/usr/bin/env bash
for f in "$@"; do
  if [[ ! -f $f ]]; then
    continue
  else
    echo "$f"
  fi
done
SH
)"
  proof::reports else-after-return "${loop}"
  assert "${STDOUT}" contains "loop.sh:5:3 note else after a branch that leaves"
}

test_an_else_after_a_branch_that_does_not_leave_is_needed() {
  local kept
  kept="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
f() {
  if [[ $1 == a ]]; then
    echo "one"
  elif [[ $1 == b ]]; then
    return 1
  else
    echo "two"
  fi
}
f "$1"
SH
)"
  proof::silent else-after-return "${kept}"
  capture bash "${kept}" a
  assert "${STDOUT}" == "one"
  # The else body moved after the fi would also run after "one".
  capture bash -c 'f() { if [[ $1 == a ]]; then echo one; elif [[ $1 == b ]]; then return 1; fi; echo two; }; f a'
  assert "${STDOUT}" == "one
two"
}

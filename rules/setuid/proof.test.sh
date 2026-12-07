#!/usr/bin/env bash
# Proof of setuid: Linux ignores the set-group-id bit of a #! script (the
# interpreter runs with the caller's group), while it honours the same bit on
# a binary in the same directory. The setuid bit takes the same path in the
# kernel, but proving it needs a file owned by another user, so root: not
# run. Where a kernel honours the bit, the race that lets the interpreter run
# other code is not run either (no such kernel here), nor the sudo rule of
# the fix (it needs root).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  mkdir bin
  printf '#!/usr/bin/env bash\necho rotated\n' >bin/rotate
  chmod 4755 bin/rotate
  mkdir fixed
  cp bin/rotate fixed/rotate
  chmod u-s,g-s fixed/rotate
}

# setuid::other_group prints a group of the user other than its current
# one, or nothing.
setuid::other_group() {
  local g
  for g in $(id -G); do
    if [[ "${g}" != "$(id -g)" ]]; then
      echo "${g}"
      return
    fi
  done
  [[ "${EUID}" -ne 0 ]] || echo 65534 # root may use any group
}

test_bashq_reports_the_setuid_script() {
  proof::reports setuid bin/rotate
  assert "${STDOUT}" contains "bin/rotate:1 error script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]"
  proof::silent setuid fixed/rotate
}

test_bashq_reports_the_setgid_bit_too() {
  chmod u-s,g+s fixed/rotate
  [[ -g fixed/rotate ]] || test::skip "this system clears the setgid bit"
  proof::reports setuid fixed/rotate
  assert "${STDOUT}" contains "fixed/rotate:1 error script has the setgid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command [setuid]"
}

test_bashq_reports_both_bits_in_one_finding() {
  chmod u+s,g+s bin/rotate
  [[ -g bin/rotate ]] || test::skip "this system clears the setgid bit"
  proof::reports setuid bin/rotate
  assert "${STDOUT}" contains "bin/rotate:1 error script has the setuid and setgid bits: most kernels ignore them on scripts, and where honoured a script cannot use them safely; use sudo with a rule for this command [setuid]"
  assert "$(grep -c '\[setuid\]' <<<"${STDOUT}")" == 1
}

test_the_fix_clears_both_bits() {
  [[ -u bin/rotate ]]
  chmod u-s,g-s bin/rotate
  assert "$(stat -c %a bin/rotate 2>/dev/null || stat -f %Lp bin/rotate)" == 755
  capture bin/rotate
  assert "${STDOUT}" == rotated
}

test_linux_runs_a_setgid_script_with_the_callers_group() {
  [[ "$(uname -s)" == Linux ]] || test::skip "the claim is checked on Linux only"
  local group
  group="$(setuid::other_group)"
  [[ -n "${group}" ]] || test::skip "the user has no other group"
  # A binary with the bit: the kernel honours it here.
  cp "$(command -v id)" id
  chgrp "${group}" id
  chmod 2755 id
  capture ./id -g
  [[ "${STDOUT}" == "${group}" ]] || test::skip "set-id bits are not honoured in this directory (nosuid)"
  # A script with the same bit, in the same directory: ignored. bash -p
  # would keep the group it was given, so the kernel gave none.
  printf '#!/bin/bash -p\nid -g\n' >script
  chgrp "${group}" script
  chmod 2755 script
  [[ -g script ]]
  capture ./script
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "$(id -g)"
  assert "${STDOUT}" != "${group}"
}

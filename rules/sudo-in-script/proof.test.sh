#!/usr/bin/env bash
# Proof of sudo-in-script: what bash does with the forms the rule exempts.
# exec sudo "$0" "$@" re-runs the whole script with its arguments, and
# nothing after it runs in the first process; a sudo given to ssh is an
# argument, which the local shell does not run.
#
# Not run: sudo itself. A proof needs no sudo and no password, and run as
# root, or by a user with NOPASSWD, sudo asks for nothing. So neither the
# prompt in the middle of a run nor a command run as root with cached
# credentials is shown here; sudo is a mock that records its arguments.
# Checked by hand with sudo 1.9.15p5, as a user without NOPASSWD and with
# no terminal, as in CI: `setsid su nobody -s /bin/bash -c 'sudo true'
# </dev/null` printed "sudo: a terminal is required to read the password"
# and exited 1: sudo fails at once there, it does not wait.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Sets the build host up.
mkdir -p build
sudo apt-get install -y build-essential
make -C build
SH
)"
  FIXED="$(proof::write fixed/setup.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Sets the build host up; apt-get needs root, so the whole script runs as root.
[[ ${EUID} -eq 0 ]] || exec sudo "$0" "$@"
echo "as root, with: $*"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_sudo_in_the_middle() {
  proof::reports sudo-in-script "${BAD}"
  assert "${STDOUT}" contains 'setup.sh:5:1 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs'
  proof::silent sudo-in-script "${FIXED}"
  local code file
  file="$(proof::write sudo.sh <<'SH'
f() { sudo systemctl restart app; }
exec sudo apt-get update
command sudo -u app make
/usr/bin/sudo make install
SH
)"
  proof::reports sudo-in-script "${file}"
  assert "${STDOUT}" contains "sudo.sh:1:7 warning sudo in the middle of the script"
  assert "${STDOUT}" contains "sudo.sh:2:1 warning sudo in the middle of the script"
  assert "${STDOUT}" contains "sudo.sh:3:1 warning sudo in the middle of the script"
  assert "${STDOUT}" contains "sudo.sh:4:1 warning sudo in the middle of the script"
  for code in 'f() { sudo systemctl restart app; }' 'exec sudo apt-get update' 'command sudo -u app make' \
    '/usr/bin/sudo make install'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports sudo-in-script "${file}"
  done
  # shellcheck disable=SC2016 # the script's expansions
  for code in 'exec sudo "$0" "$@"' 'sudo -E "${BASH_SOURCE[0]}"' 'sudo -u app "$0"' 'sudo -v' \
    'sudo -n true' 'sudo -k' 'sudo -l' 'ssh "$host" sudo systemctl restart app'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent sudo-in-script "${file}"
  done
}

test_where_sudo_fails_the_script_stops_after_part_of_the_work() {
  # The stand-in does what sudo did when checked by hand with no terminal.
  mock sudo --exit 1 --stderr "sudo: a terminal is required to read the password"
  mock make
  capture bash "${BAD}"
  assert "${STATUS}" == 1
  assert build is_dir
  assert "$(mock::count make)" == 0
}

test_exec_sudo_reruns_the_whole_script_with_its_arguments() {
  mock sudo
  # shellcheck disable=SC2016 # the script's expansions
  local script
  script="$(printf '%s\n' '#!/usr/bin/env bash' 'exec sudo "$0" "$@"' 'echo "after the exec"' | proof::write rerun.sh)"
  capture bash "${script}" --env prod "two words"
  assert "${STATUS}" == 0
  assert "$(mock::calls sudo)" == "${script} --env prod two words"
  assert "${STDOUT}" !contains "after the exec"
}

test_exec_sudo_passes_each_argument_whole() {
  mock sudo <<'SH'
printf 'sudo: [%s]\n' "$@"
SH
  # shellcheck disable=SC2016 # the script's expansions
  local script
  script="$(printf '%s\n' '#!/usr/bin/env bash' 'exec sudo "$0" "$@"' | proof::write rerun.sh)"
  capture bash "${script}" --env prod "two words"
  assert "${STDOUT}" == "sudo: [${script}]"$'\n'"sudo: [--env]"$'\n'"sudo: [prod]"$'\n'"sudo: [two words]"
}

test_the_guard_reruns_the_script_unless_it_is_root() {
  mock sudo
  capture bash "${FIXED}" --env prod
  assert "${STATUS}" == 0
  if ((EUID == 0)); then
    assert "$(mock::count sudo)" == 0
    assert "${STDOUT}" == "as root, with: --env prod"
  else
    assert "$(mock::calls sudo)" == "${FIXED} --env prod"
    assert "${STDOUT}" empty
  fi
}

test_a_sudo_given_to_ssh_is_not_run_by_the_script() {
  mock sudo
  mock ssh
  # shellcheck disable=SC2016 # run by the inner bash
  capture bash -c 'ssh "$1" sudo systemctl restart app' _ build-01
  assert "$(mock::count sudo)" == 0
  assert "$(mock::calls ssh)" == "build-01 sudo systemctl restart app"
}

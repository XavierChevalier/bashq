#!/usr/bin/env bash
# Proof of remote-dynamic-code: ssh sends its command as one string that
# the shell of the host parses again, and find and xargs put a file name
# inside the code of sh -c: a space, a quote or a ; in the value changes
# the command.
#
# The host is an sshd -i of this test reached through ssh's ProxyCommand,
# on this machine: it runs as the user, or, as root, in a user namespace as
# a user "deploy" of its own (sshd refuses to run as root without its
# privilege separation user). Not run: su -c (it needs root or a password),
# docker/podman exec (a daemon) and kubectl/oc exec (a cluster); the sh -c
# they run parses the string the way the sh -c of find and xargs does.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
# Builds a release directory on the build host.
set -euo pipefail

host="build.example.com"

# release <dir>: builds <dir> on the host.
release() {
  local dir="$1"
  echo "building ${dir} on ${host}"
  # The checkout is already there; the build
  # leaves a file named built in it.
  # It needs the toolchain of the host.
  ssh "${host}" "cd ${dir} && touch built"
}

release "$1"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
# Builds a release directory on the build host.
set -euo pipefail

host="build.example.com"

# release <dir>: builds <dir> on the host.
release() {
  local dir="$1"
  echo "building ${dir} on ${host}"
  # The checkout is already there; the build
  # leaves a file named built in it.
  # It needs the toolchain of the host.
  ssh "${host}" "cd $(printf %q "${dir}") && touch built"
}

release "$1"
SH
)"
  WORK="$(test::tmp_dir)"
  cd "${WORK}"
}

# _remote::setup
#   Puts a wrapper ssh first on the PATH whose every host is an sshd -i of
#   this test, which runs the commands with bash on this machine.
_remote::setup() {
  proof::requires ssh ssh-keygen sshd
  local dir sshd user
  dir="$(test::tmp_dir)"
  sshd="$(command -v sshd)"
  user="$(id -un)"
  ssh-keygen -q -t ed25519 -N '' -f "${dir}/id"
  ssh-keygen -q -t ed25519 -N '' -f "${dir}/host_key"
  cp "${dir}/id.pub" "${dir}/authorized_keys"
  printf '%s\n' "HostKey ${dir}/host_key" 'PidFile none' 'StrictModes no' 'UsePAM no' \
    "AuthorizedKeysFile ${dir}/authorized_keys" >"${dir}/sshd.conf"
  if (( EUID == 0 )); then
    user=deploy
    printf '%s\n' 'root:x:0:0:root:/root:/bin/bash' "deploy:x:4242:4242::${dir}:/bin/bash" >"${dir}/passwd"
    cat >"${dir}/serve.sh" <<SH
exec unshare --user --map-root-user --mount bash -c 'mount --bind "\$0" /etc/passwd && exec unshare --user --map-user=4242 --map-group=4242 ${sshd} -i -f "\$1"' ${dir}/passwd "\$1"
SH
  else
    printf 'exec %s -i -f "$1"\n' "${sshd}" >"${dir}/serve.sh"
  fi
  printf '%s\n' "Host *" "  User ${user}" "  IdentityFile ${dir}/id" '  IdentitiesOnly yes' '  BatchMode yes' \
    "  UserKnownHostsFile ${dir}/known_hosts" '  StrictHostKeyChecking accept-new' \
    "  ProxyCommand bash ${dir}/serve.sh ${dir}/sshd.conf" >"${dir}/ssh.conf"
  mkdir "${dir}/net"
  printf '#!/bin/sh\nexec %s -F %s "$@"\n' "$(command -v ssh)" "${dir}/ssh.conf" >"${dir}/net/ssh"
  chmod +x "${dir}/net/ssh"
  PATH="${dir}/net:${PATH}"
}

test_bashq_reports_the_value_in_the_ssh_command() {
  proof::reports remote-dynamic-code "${BAD}"
  assert "${STDOUT}" contains "release.sh:14:3 warning ssh runs a string built at run time on the host, whose shell parses the values again"
  proof::silent remote-dynamic-code "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports remote-dynamic-code "${file}"
  done <<'EOF'
ssh -p 2222 -i key -o BatchMode=yes -l app "$host" "rm -rf $dir"
su app -c "deploy $version"
su app --command="deploy $version"
docker exec web sh -c "rm -rf $dir"
kubectl exec web -- bash -c "rm -rf $dir"
printf '%s\n' "$@" | xargs sh -c "gzip $level"
find . -name '*.log' -exec sh -c 'gzip "{}"' \;
printf '%s\n' *.log | xargs -I{} sh -c 'gzip "{}"'
EOF
}

test_bashq_reports_one_finding_per_command_at_the_command_that_runs_the_code() {
  local file
  file="$(proof::write forms.sh <<'SH'
ssh -p 2222 -i key -o BatchMode=yes -l app "$host" "rm -rf $dir"
su app -c "deploy $version"
su app --command="deploy $version"
docker exec web sh -c "rm -rf $dir"
kubectl exec web -- bash -c "rm -rf $dir"
printf '%s\n' "$@" | xargs sh -c "gzip $level"
find . -name '*.log' -exec sh -c 'gzip "{}"' \;
printf '%s\n' *.log | xargs -I{} sh -c 'gzip "{}"'
SH
)"
  proof::check remote-dynamic-code "${file}"
  assert "$(grep -c '\[remote-dynamic-code\]' <<<"${STDOUT}")" -eq 8
  assert "${STDOUT}" contains "forms.sh:2:1 warning su -c runs a string built at run time as another user"
  assert "${STDOUT}" contains "forms.sh:3:1 warning su -c runs a string built at run time as another user"
  assert "${STDOUT}" contains "forms.sh:4:1 warning docker runs sh -c on a string built at run time"
  assert "${STDOUT}" contains "forms.sh:5:1 warning kubectl runs bash -c on a string built at run time"
  assert "${STDOUT}" contains "forms.sh:6:22 warning xargs runs sh -c on a string built at run time"
  assert "${STDOUT}" contains "forms.sh:7:1 warning find puts each file name inside the code of sh -c"
  assert "${STDOUT}" contains "forms.sh:8:23 warning xargs puts each file name inside the code of sh -c"
}

test_bashq_does_not_report_static_code_or_arguments() {
  local file
  file="$(proof::write silent.sh <<'SH'
ssh -p 2222 "$host" uptime
su app -c 'deploy --all'
find . -name '*.log' -exec sh -c 'gzip "$1"' _ {} \;
sh -c 'cd "$1" && make' _ "$dir"
sudo sh -c "$x"
SH
)"
  proof::silent remote-dynamic-code "${file}"
  # sudo sh -c "$x" is dynamic-code's.
  file="$(printf '%s\n' 'sudo sh -c "$x"' | proof::write sudo.sh)"
  proof::reports dynamic-code "${file}"
}

test_ssh_runs_the_command_on_the_host() {
  _remote::setup
  mkdir app
  capture bash "${BAD}" "${WORK}/app"
  assert "${STATUS}" == 0
  assert app/built exists
}

test_a_semicolon_in_the_value_runs_a_command_on_the_host() {
  _remote::setup
  mkdir app
  capture bash "${BAD}" "${WORK}/app; touch ${WORK}/injected"
  assert "${WORK}/injected" exists
}

test_a_space_in_the_value_splits_it_on_the_host() {
  _remote::setup
  mkdir "my app"
  capture bash "${BAD}" "${WORK}/my app"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "cd: too many arguments"
  assert "my app/built" !exists
}

test_a_quote_in_the_value_breaks_the_command_on_the_host() {
  _remote::setup
  mkdir "it's"
  capture bash "${BAD}" "${WORK}/it's"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "unexpected EOF while looking for matching"
  assert "it's/built" !exists
}

test_values_quoted_with_printf_q_reach_the_host_as_they_are() {
  _remote::setup
  mkdir "my app" "it's"
  capture bash "${FIXED}" "${WORK}/my app"
  assert "${STATUS}" == 0
  assert "my app/built" exists
  capture bash "${FIXED}" "${WORK}/it's"
  assert "${STATUS}" == 0
  assert "it's/built" exists
  capture bash "${FIXED}" "${WORK}/app; touch ${WORK}/injected"
  assert "${STATUS}" != 0
  assert "${WORK}/injected" !exists
}

test_find_puts_the_file_name_inside_the_code() {
  : >'a";touch injected;".log'
  capture find . -name '*.log' -exec sh -c 'gzip "{}"' \;
  assert injected exists
}

test_xargs_puts_the_file_name_inside_the_code() {
  : >'$(touch injected).log'
  capture bash -c 'printf "%s\n" *.log | xargs -I{} sh -c '\''gzip "{}"'\'''
  assert injected exists
}

test_the_file_name_passed_as_an_argument_runs_nothing() {
  : >'a";touch injected;".log'
  capture find . -name '*.log' -exec sh -c 'gzip "$1"' _ {} \;
  assert "${STATUS}" == 0
  assert injected !exists
  assert 'a";touch injected;".log.gz' exists
}

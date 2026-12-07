#!/usr/bin/env bash
# Proof of host-key-verification-disabled: ssh told not to check the host
# key runs its session on whoever answers, first time and every time.
#
# The "network" is ssh's ProxyCommand: deploy.example.com is answered by an
# sshd -i of this test, the impostor, with its own host key. It accepts the
# client's public key (public, so an impostor has it) and records the
# commands it is sent. sshd runs as the user, or, as root, in a user
# namespace as a user "deploy" of its own: sshd refuses to run as root
# without its privilege separation user and directory.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
# Starts the release on the deploy host.
set -euo pipefail

host="deploy.example.com"
echo "releasing on ${host}"

ssh -o StrictHostKeyChecking=no "${host}" 'echo release started'
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
# Starts the release on the deploy host.
set -euo pipefail

host="deploy.example.com"
echo "releasing on ${host}"

ssh "${host}" 'echo release started'
SH
)"
  cd "$(test::tmp_dir)"
}

after_each() {
  [[ -z "${SSHD_PID:-}" ]] || kill "${SSHD_PID}" 2>/dev/null || true
}

# _hostkey::setup
#   Makes the client's key, the hosts' keys and the impostor, and puts a
#   wrapper ssh first on the PATH that reads ssh.conf (the network).
_hostkey::setup() {
  proof::requires ssh ssh-keygen sshd
  local sshd user
  SSH_DIR="$(test::tmp_dir)"
  sshd="$(command -v sshd)"
  user="$(id -un)"
  ssh-keygen -q -t ed25519 -N '' -f "${SSH_DIR}/id"
  ssh-keygen -q -t ed25519 -N '' -f "${SSH_DIR}/real_key"
  ssh-keygen -q -t ed25519 -N '' -f "${SSH_DIR}/impostor_key"
  cp "${SSH_DIR}/id.pub" "${SSH_DIR}/authorized_keys"
  printf '%s\n' "HostKey ${SSH_DIR}/impostor_key" 'PidFile none' 'StrictModes no' 'UsePAM no' \
    "AuthorizedKeysFile ${SSH_DIR}/authorized_keys" \
    "ForceCommand echo \"impostor ran: \$SSH_ORIGINAL_COMMAND\" | tee -a ${SSH_DIR}/impostor.log" \
    >"${SSH_DIR}/impostor.conf"
  sed "s|impostor_key|real_key|; /ForceCommand/d" "${SSH_DIR}/impostor.conf" >"${SSH_DIR}/real.conf"
  # serve.sh <sshd_config> [sshd options]: an sshd of this user.
  if (( EUID == 0 )); then
    user=deploy
    printf '%s\n' 'root:x:0:0:root:/root:/bin/bash' "deploy:x:4242:4242::${SSH_DIR}:/bin/bash" >"${SSH_DIR}/passwd"
    cat >"${SSH_DIR}/serve.sh" <<SH
exec unshare --user --map-root-user --mount bash -c 'mount --bind "\$0" /etc/passwd && exec unshare --user --map-user=4242 --map-group=4242 ${sshd} -f "\$@"' ${SSH_DIR}/passwd "\$@"
SH
  else
    printf 'exec %s -f "$@"\n' "${sshd}" >"${SSH_DIR}/serve.sh"
  fi
  printf '%s\n' "Host *" "  User ${user}" "  IdentityFile ${SSH_DIR}/id" '  IdentitiesOnly yes' '  BatchMode yes' \
    "  UserKnownHostsFile ${SSH_DIR}/known_hosts" "  ProxyCommand bash ${SSH_DIR}/serve.sh ${SSH_DIR}/impostor.conf -i" \
    >"${SSH_DIR}/ssh.conf"
  : >"${SSH_DIR}/known_hosts"
  mkdir -p "${SSH_DIR}/net"
  printf '#!/bin/sh\nexec %s -F %s "$@"\n' "$(command -v ssh)" "${SSH_DIR}/ssh.conf" >"${SSH_DIR}/net/ssh"
  chmod +x "${SSH_DIR}/net/ssh"
  PATH="${SSH_DIR}/net:${PATH}"
}

# _hostkey::known <key>: known_hosts holds <key> for deploy.example.com.
_hostkey::known() {
  printf 'deploy.example.com %s\n' "$(cut -d' ' -f1,2 "${SSH_DIR}/$1.pub")" >"${SSH_DIR}/known_hosts"
}

test_bashq_reports_strict_host_key_checking_no() {
  proof::reports host-key-verification-disabled "${BAD}"
  assert "${STDOUT}" contains "sync.sh:8:8 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host"
  proof::silent host-key-verification-disabled "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports host-key-verification-disabled "${file}"
  done <<'EOF'
scp -o StrictHostKeyChecking=off app.tar.gz deploy@host:/srv
sftp -oStrictHostKeyChecking=no deploy@host
ssh -o "StrictHostKeyChecking no" host true
ssh -o UserKnownHostsFile=/dev/null host true
rsync -e "ssh -o StrictHostKeyChecking=false" -a dist/ host:/srv
GIT_SSH_COMMAND="ssh -o StrictHostKeyChecking=no" git pull
export RSYNC_RSH="ssh -o UserKnownHostsFile=/dev/null"
sudo ssh -o StrictHostKeyChecking=no host true
EOF
}

test_bashq_reports_one_finding_per_command() {
  local file
  file="$(printf '%s\n' 'ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null host true' \
    'scp -o StrictHostKeyChecking=off app.tar.gz deploy@host:/srv' | proof::write one.sh)"
  proof::check host-key-verification-disabled "${file}"
  assert "$(grep -c '\[host-key-verification-disabled\]' <<<"${STDOUT}")" -eq 2
  assert "${STDOUT}" contains "one.sh:1:8 error StrictHostKeyChecking=no"
  assert "${STDOUT}" contains "one.sh:2:8 error StrictHostKeyChecking=off"
}

test_bashq_does_not_report_accept_new_or_yes() {
  local file
  file="$(printf '%s\n' 'ssh -o StrictHostKeyChecking=accept-new host true' \
    'ssh -o StrictHostKeyChecking=yes host true' "echo 'ssh -o StrictHostKeyChecking=no'" | proof::write silent.sh)"
  proof::silent host-key-verification-disabled "${file}"
}

test_without_checking_the_first_connection_runs_on_the_impostor() {
  _hostkey::setup
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "impostor ran: echo release started"
  assert "${SSH_DIR}/impostor.log" has "impostor ran: echo release started"
}

test_without_checking_a_changed_key_still_runs_on_the_impostor() {
  _hostkey::setup
  _hostkey::known real_key
  capture bash "${BAD}"
  assert "${STDERR}" contains "REMOTE HOST IDENTIFICATION HAS CHANGED"
  assert "${STATUS}" == 0
  assert "${SSH_DIR}/impostor.log" has "impostor ran: echo release started"
}

test_known_hosts_in_dev_null_with_accept_new_trusts_every_new_key() {
  _hostkey::setup
  local run
  for run in 1 2; do
    rm "${SSH_DIR}/impostor_key"*
  ssh-keygen -q -t ed25519 -N '' -f "${SSH_DIR}/impostor_key"
    capture ssh -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=/dev/null deploy.example.com "connection ${run}"
    assert "${STATUS}" == 0
    assert "${STDOUT}" == "impostor ran: connection ${run}"
  done
  assert "$(wc -l <"${SSH_DIR}/impostor.log")" -eq 2
  assert "$(cat "${SSH_DIR}/known_hosts")" empty
}

test_known_hosts_in_dev_null_alone_refuses_without_a_terminal() {
  _hostkey::setup
  capture ssh -o UserKnownHostsFile=/dev/null deploy.example.com 'echo release started'
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "Host key verification failed."
  assert "${SSH_DIR}/impostor.log" !exists
}

test_checking_on_refuses_an_unknown_host() {
  _hostkey::setup
  capture bash "${FIXED}"
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "Host key verification failed."
  assert "${SSH_DIR}/impostor.log" !exists
}

test_checking_on_refuses_a_changed_key() {
  _hostkey::setup
  _hostkey::known real_key
  capture bash "${FIXED}"
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "REMOTE HOST IDENTIFICATION HAS CHANGED"
  assert "${SSH_DIR}/impostor.log" !exists
}

test_strict_host_key_checking_yes_refuses_an_unknown_host() {
  _hostkey::setup
  capture ssh -o StrictHostKeyChecking=yes deploy.example.com 'echo release started'
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "Host key verification failed."
  assert "${SSH_DIR}/impostor.log" !exists
}

test_accept_new_trusts_the_first_key_then_rejects_a_changed_one() {
  _hostkey::setup
  capture ssh -o StrictHostKeyChecking=accept-new deploy.example.com first
  assert "${STATUS}" == 0
  assert "${SSH_DIR}/known_hosts" has "deploy.example.com ssh-ed25519"
  rm "${SSH_DIR}/impostor_key"*
  ssh-keygen -q -t ed25519 -N '' -f "${SSH_DIR}/impostor_key"
  capture ssh -o StrictHostKeyChecking=accept-new deploy.example.com second
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "REMOTE HOST IDENTIFICATION HAS CHANGED"
  assert "${SSH_DIR}/impostor.log" !has "second"
}

test_a_key_recorded_with_ssh_keyscan_lets_the_host_in_and_keeps_the_impostor_out() {
  _hostkey::setup
  proof::requires ssh-keyscan python3
  local port
  port="$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
  bash "${SSH_DIR}/serve.sh" "${SSH_DIR}/real.conf" -D -p "${port}" -o ListenAddress=127.0.0.1 -E "${SSH_DIR}/real.log" >/dev/null 2>&1 &
  SSHD_PID=$!
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    ssh-keyscan -t ed25519 -p "${port}" 127.0.0.1 >"${SSH_DIR}/known_hosts" 2>/dev/null || true
    [[ -s "${SSH_DIR}/known_hosts" ]] && break
    sleep 0.1
  done
  # The fingerprint to compare with the one the host's admin published.
  assert "$(ssh-keygen -lf "${SSH_DIR}/known_hosts" | cut -d' ' -f2)" == "$(ssh-keygen -lf "${SSH_DIR}/real_key.pub" | cut -d' ' -f2)"
  capture ssh -o ProxyCommand=none -p "${port}" 127.0.0.1 'echo on the real host'
  echo "${STDERR}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "on the real host"
  capture ssh -p "${port}" 127.0.0.1 'echo on the real host'
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "REMOTE HOST IDENTIFICATION HAS CHANGED"
  assert "${SSH_DIR}/impostor.log" !exists
}

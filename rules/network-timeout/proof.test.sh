#!/usr/bin/env bash
# Proof of network-timeout: a network command with no timeout waits as long
# as the other end does not answer, and so does the script; its timeout
# option ends it. The other end is a python3 server on 127.0.0.1 that
# accepts every connection and never answers. "Forever" is shown as "still
# waiting when timeout kills it"; wget's defaults (20 tries of 15 minutes)
# are from its manual, too long to run. A firewall that drops packets needs
# root to set up, and is not run.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _silent: starts the server and sets PORT and URL.
_silent() {
  local dir
  dir="$(test::tmp_dir)"
  python3 - "${dir}/port" <<'PY' &
import os, socket, sys
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen(16)
open(sys.argv[1] + ".new", "w").write(str(s.getsockname()[1]))
os.rename(sys.argv[1] + ".new", sys.argv[1])
conns = []
while True:
    conns.append(s.accept()[0])
PY
  SERVER=$!
  local i
  for ((i = 0; i < 100; i++)); do
    [[ -s "${dir}/port" ]] && break
    sleep 0.02
  done
  PORT="$(<"${dir}/port")"
  URL="http://127.0.0.1:${PORT}/app.tgz"
}

# _hangs <command>...: the command is still waiting after 0.6 s.
_hangs() {
  capture timeout 0.6 "$@"
  assert "${STATUS}" == 124
}

# _gives_up <command>...: the command ends by itself, with an error,
# before timeout would kill it.
_gives_up() {
  capture timeout 5 "$@"
  assert "${STATUS}" != 124
  assert "${STATUS}" != 0
}

before_each() {
  proof::requires python3
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -fsS "$1" -o app.tgz
echo "deployed"
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --max-time 0.3 "$1" -o app.tgz
echo "deployed"
SH
)"
  cd "$(test::tmp_dir)"
  _silent
}

after_each() {
  kill "${SERVER:-}" 2>/dev/null || true
  wait 2>/dev/null || true
}

test_bashq_reports_a_network_command_without_timeout() {
  proof::reports network-timeout "${BAD}"
  proof::silent network-timeout "${FIXED}"
}

test_bashq_reports_a_timeout_on_the_connection_alone() {
  local file
  file="$(proof::write connect.sh <<'SH'
curl -fsS --connect-timeout 1 "$1" -o app.tgz
SH
)"
  proof::reports network-timeout "${file}"
}

test_bashq_does_not_report_the_fixes() {
  local file
  file="$(proof::write fixes.sh <<'SH'
wget --timeout=30 "$1"
ssh -o ConnectTimeout=10 host true
nc -w 5 host 22
timeout 60 rsync -a src/ host:dst/
SH
)"
  proof::silent network-timeout "${file}"
}

test_the_script_hangs_with_curl() {
  proof::requires curl
  _hangs bash "${BAD}" "${URL}"
  assert "${STDOUT}" empty
}

test_max_time_ends_curl_and_the_script() {
  proof::requires curl
  _gives_up bash "${FIXED}" "${URL}"
  assert "${STATUS}" == 28
  assert "${STDOUT}" empty
}

test_curl_m_ends_curl() {
  proof::requires curl
  _gives_up curl -sS -m 0.3 "${URL}"
  assert "${STATUS}" == 28
}

test_curl_connect_timeout_does_not_end_a_silent_server() {
  proof::requires curl
  _hangs curl -sS --connect-timeout 0.3 "${URL}"
}

test_wget_hangs() {
  proof::requires wget
  _hangs wget -q -O /dev/null "${URL}"
}

test_wget_timeout_ends_wget_with_its_network_failure_status_4() {
  proof::requires wget
  _gives_up wget -q -O /dev/null --timeout=0.3 --tries=1 "${URL}"
  assert "${STATUS}" == 4
  _gives_up wget -q -O /dev/null -T 0.3 --tries=1 "${URL}"
  assert "${STATUS}" == 4
  _gives_up wget -q -O /dev/null --read-timeout=0.3 --tries=1 "${URL}"
  assert "${STATUS}" == 4
}

test_wget_connect_and_dns_timeouts_do_not_end_a_silent_server() {
  proof::requires wget
  _hangs wget -q -O /dev/null --connect-timeout=0.3 --tries=1 "${URL}"
  _hangs wget -q -O /dev/null --dns-timeout=0.3 --tries=1 "${URL}"
}

test_nc_hangs() {
  proof::requires nc
  _hangs nc 127.0.0.1 "${PORT}"
}

test_nc_w_ends_nc() {
  proof::requires nc
  capture timeout 5 nc -w 1 127.0.0.1 "${PORT}"
  assert "${STATUS}" != 124
}

test_the_timeout_wrapper_ends_the_command() {
  proof::requires curl
  capture timeout 0.3 curl -sS "${URL}"
  assert "${STATUS}" == 124
}

# ssh and rsync: run where they are installed (CI). -F /dev/null and HOME
# in the case's directory keep the user's configuration out.
_ssh_home() {
  HOME="$(test::tmp_dir)"
  export HOME
}

test_ssh_hangs() {
  proof::requires ssh
  _ssh_home
  _hangs ssh -F /dev/null -o BatchMode=yes -p "${PORT}" 127.0.0.1 true
}

test_ssh_connect_timeout_in_any_case_ends_ssh_with_255() {
  proof::requires ssh
  _ssh_home
  _gives_up ssh -F /dev/null -o BatchMode=yes -o ConnectTimeout=1 -p "${PORT}" 127.0.0.1 true
  assert "${STATUS}" == 255
  assert "${STDERR}" contains "timed out"
  _gives_up ssh -F /dev/null -o BatchMode=yes -oconnecttimeout=1 -p "${PORT}" 127.0.0.1 true
  assert "${STATUS}" == 255
}

test_rsync_to_a_host_hangs() {
  proof::requires rsync
  _hangs rsync -a "rsync://127.0.0.1:${PORT}/module/" dst/
}

test_rsync_timeout_ends_rsync_with_its_timeout_status_30() {
  proof::requires rsync
  _gives_up rsync -a --timeout=1 "rsync://127.0.0.1:${PORT}/module/" dst/
  assert "${STATUS}" == 30
}

test_rsync_contimeout_does_not_end_a_silent_server() {
  proof::requires rsync
  capture timeout 2 rsync -a --contimeout=1 "rsync://127.0.0.1:${PORT}/module/" dst/
  assert "${STATUS}" == 124
}

test_rsync_over_ssh_with_connect_timeout_ends_rsync() {
  proof::requires rsync ssh
  _ssh_home
  _gives_up rsync -a -e "ssh -F /dev/null -o BatchMode=yes -o ConnectTimeout=1 -p ${PORT}" 127.0.0.1:x dst/
  # ssh gives up (255); rsync then reports 255, or 12 (protocol stream
  # error) on some versions: either way it ended, and failed.
}

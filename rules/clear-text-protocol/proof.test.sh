#!/usr/bin/env bash
# Proof of clear-text-protocol: what goes over http://, ftp:// or telnet,
# passwords included, can be read by whoever is on the path, who can also
# change what comes back; over https they see neither.
#
# The machine on the path is a python3 server on 127.0.0.1: curl is sent to
# it by a --connect-to line in its .curlrc (CURL_HOME), the way a router or
# a poisoned DNS would send it, and the scripts are run unchanged. The
# server records the bytes it receives and answers a script of its own.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write fetch.sh <<'SH'
#!/usr/bin/env bash
# Downloads the installer, then runs it.
set -euo pipefail
curl http://downloads.example.com/tool/install.sh --netrc -fsSo install.sh
bash install.sh
SH
)"
  FIXED="$(proof::write fixed/fetch.sh <<'SH'
#!/usr/bin/env bash
# Downloads the installer, then runs it.
set -euo pipefail
curl https://downloads.example.com/tool/install.sh --netrc -fsSo install.sh
bash install.sh
SH
)"
  WORK="$(test::tmp_dir)"
  cd "${WORK}"
}

after_each() {
  [[ -z "${SERVER_PID:-}" ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _clear::server <http|ftp|raw>
#   Starts the machine on the path, sets PORT, and sends curl to it for
#   downloads.example.com (ports 80, 443 and 21). It writes what it
#   receives to wire.log.
_clear::server() {
  proof::requires python3 curl
  cat >server.py <<'PY'
import socket, sys
mode, log = sys.argv[1], open("wire.log", "ab", buffering=0)
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen()
s.settimeout(5)
open("port", "w").write(str(s.getsockname()[1]))
while True:
    try:
        c, _ = s.accept()
    except socket.timeout:
        break
    c.settimeout(1)
    try:
        if mode == "ftp":
            c.sendall(b"220 ready\r\n")
            for answer in (b"331 password please\r\n", b"530 no\r\n"):
                log.write(c.recv(4096))
                c.sendall(answer)
        elif mode == "raw":
            c.settimeout(0.5)
            while True:
                chunk = c.recv(4096)
                if not chunk:
                    break
                log.write(chunk)
        else:
            data = b""
            while b"\r\n\r\n" not in data:
                chunk = c.recv(4096)
                if not chunk:
                    break
                data += chunk
                if not data[:1].isalpha():  # not http: a TLS hello
                    break
            log.write(data)
            body = b"echo 'not the installer: the machine on the path wrote this'\n"
            c.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s" % (len(body), body))
    except OSError:
        pass
    c.close()
PY
  python3 server.py "$1" >/dev/null 2>&1 &
  SERVER_PID=$!
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    [[ -s port ]] && break
    sleep 0.1
  done
  PORT="$(cat port)"
  mkdir -p home
  export HOME="${WORK}/home" CURL_HOME="${WORK}/home"
  printf 'noproxy = "*"\n' >home/.curlrc
  printf 'connect-to = "downloads.example.com:%s:127.0.0.1:%s"\n' 80 "${PORT}" 443 "${PORT}" 21 "${PORT}" >>home/.curlrc
  printf 'machine downloads.example.com login deploy password hunter2\n' >home/.netrc
}

test_bashq_reports_the_http_url() {
  proof::reports clear-text-protocol "${BAD}"
  assert "${STDOUT}" contains "fetch.sh:4:6 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https"
  proof::silent clear-text-protocol "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports clear-text-protocol "${file}"
  done <<'EOF'
wget ftp://mirror.example.com/pub/tool.tar.gz
git clone http://git.example.com/app.git
pip install --index-url=http://pypi.example.com/simple app
npm install --registry http://npm.example.com app
curl -fsS "http://${host}:8080/health"
telnet switch.example.com
rcp backup.tar.gz host:/srv
EOF
}

test_bashq_names_the_encrypted_protocol_to_use_instead() {
  local file
  file="$(printf '%s\n' 'wget ftp://mirror.example.com/pub/tool.tar.gz' 'git clone http://git.example.com/app.git' \
    'telnet switch.example.com' 'rcp backup.tar.gz host:/srv' | proof::write names.sh)"
  proof::check clear-text-protocol "${file}"
  assert "$(grep -c '\[clear-text-protocol\]' <<<"${STDOUT}")" -eq 4
  assert "${STDOUT}" contains "names.sh:1:6 warning ftp:// sends and receives in clear text: anyone on the network can read or change it; use sftp or https"
  assert "${STDOUT}" contains "names.sh:2:11 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https"
  assert "${STDOUT}" contains "names.sh:3:1 warning telnet sends and receives in clear text, passwords included: use ssh"
  assert "${STDOUT}" contains "names.sh:4:1 warning rcp sends and receives in clear text, passwords included: use scp"
}

test_bashq_does_not_report_this_machine_or_text() {
  local file
  file="$(proof::write silent.sh <<'SH'
curl -fsS http://localhost:8080/health
curl -fsS http://127.0.0.1:8080/health
curl -fsS http://[::1]:8080/health
curl -fsS http://app.localhost:8080/health
echo "see http://example.com"
# curl http://example.com
cat <<EOF
curl http://example.com
EOF
SH
)"
  proof::silent clear-text-protocol "${file}"
}

test_the_machine_on_the_path_reads_the_request_and_the_password() {
  _clear::server http
  capture bash "${BAD}"
  assert wire.log has "GET /tool/install.sh HTTP/1.1"
  assert wire.log has "Authorization: Basic $(printf deploy:hunter2 | base64)"
}

test_the_machine_on_the_path_changes_what_comes_back_and_it_runs() {
  _clear::server http
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "not the installer: the machine on the path wrote this"
}

test_over_https_it_reads_neither_and_cannot_answer() {
  _clear::server http
  capture bash "${FIXED}"
  assert "${STATUS}" != 0
  assert install.sh !exists
  assert "$(wc -c <wire.log)" -gt 0
  assert wire.log !has "install.sh"
  assert wire.log !has "$(printf deploy:hunter2 | base64)"
  assert wire.log !has "hunter2"
}

test_ftp_sends_the_password_as_it_is() {
  _clear::server ftp
  capture curl --netrc -fsS -o tool.tar.gz ftp://downloads.example.com/pub/tool.tar.gz
  assert wire.log has "USER deploy"
  assert wire.log has "PASS hunter2"
}

test_telnet_sends_what_is_typed_as_it_is() {
  proof::requires telnet
  _clear::server raw
  capture bash -c '{ printf "deploy\nhunter2\n"; sleep 0.3; } | telnet 127.0.0.1 "$1"' _ "${PORT}"
  assert wire.log has "deploy"
  assert wire.log has "hunter2"
}

test_a_localhost_name_does_not_leave_this_machine() {
  _clear::server http
  capture curl -fsS "http://app.localhost:${PORT}/health"
  assert "${STATUS}" == 0
  assert wire.log has "Host: app.localhost:${PORT}"
}

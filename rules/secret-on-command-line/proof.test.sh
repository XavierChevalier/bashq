#!/usr/bin/env bash
# Proof of secret-on-command-line: the arguments of a running command, a
# secret expanded from a variable included, can be read by every user in
# /proc/<pid>/cmdline, with ps; its environment cannot.
#
# The command is curl, sending to a python3 server on 127.0.0.1 that holds
# the request half a second, long enough to read curl's arguments. Some
# tools blank a password in their own arguments once started: curl -u does
# (proven below); the arguments the kernel received still hold it (strace).
# Not run: mysqldump, sshpass, docker login (not installed, or a daemon);
# CI logs and shell histories.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write notify.sh <<'SH'
#!/usr/bin/env bash
# Sends the release notes to the API.
set -euo pipefail

api="$1"
curl -fsS -H "Authorization: Bearer ${API_TOKEN}" --data @notes.txt "${api}/releases"
SH
)"
  FIXED="$(proof::write fixed/notify.sh <<'SH'
#!/usr/bin/env bash
# Sends the release notes to the API.
set -euo pipefail

api="$1"
header="$(mktemp)"
trap 'rm -f "${header}"' EXIT
printf 'Authorization: Bearer %s\n' "${API_TOKEN}" >"${header}"
curl -fsS -H @"${header}" --data @notes.txt "${api}/releases"
SH
)"
  cd "$(test::tmp_dir)"
  echo "1.4: faster builds" >notes.txt
  export API_TOKEN="tok-5f2a9c41d"
}

after_each() {
  [[ -z "${SERVER_PID:-}" ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _argv::server
#   Starts an API on 127.0.0.1 that answers each request after half a
#   second, sets API, and writes the requests it receives to requests.log.
_argv::server() {
  proof::requires python3 curl ps
  cat >server.py <<'PY'
import socket, time
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen()
s.settimeout(5)
open("port", "w").write(str(s.getsockname()[1]))
log = open("requests.log", "ab", buffering=0)
while True:
    try:
        c, _ = s.accept()
    except socket.timeout:
        break
    c.settimeout(1)
    try:
        log.write(c.recv(65536))
        time.sleep(0.5)
        c.sendall(b"HTTP/1.1 201 Created\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
    except OSError:
        pass
    c.close()
PY
  python3 server.py >/dev/null 2>&1 &
  SERVER_PID=$!
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    [[ -s port ]] && break
    sleep 0.1
  done
  API="http://127.0.0.1:$(cat port)"
}

# _argv::seen <command...>
#   Runs the command in the background and prints the line ps shows for the
#   curl it starts, then the mode of that curl's cmdline and environ files.
_argv::seen() {
  local pid=""
  "$@" >/dev/null 2>&1 &
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    pid="$(pgrep -n -f "^curl .*${API}" || true)"
    [[ -n "${pid}" ]] && break
    sleep 0.05
  done
  [[ -n "${pid}" ]] || return 1
  sleep 0.1
  ps -o args= -p "${pid}"
  stat -c %A "/proc/${pid}/cmdline" "/proc/${pid}/environ"
  wait
}

test_bashq_reports_the_token_in_the_header() {
  proof::reports secret-on-command-line "${BAD}"
  assert "${STDOUT}" contains "notify.sh:6:11 error curl -H with a credential puts a secret on the command line, where any user can read it with ps"
  proof::silent secret-on-command-line "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports secret-on-command-line "${file}"
  done <<'EOF'
  mysqldump --password="${DB_PASSWORD}" app >backup.sql
mysql -p"${DB_PASSWORD}" app
curl -u "deploy:${PASSWORD}" https://api.example.com
sshpass -p "${PASSWORD}" ssh host
wget --http-password="${PASSWORD}" https://example.com/file
docker login -p "${TOKEN}" registry.example.com
htpasswd -b .htpasswd admin "${PASSWORD}"
openssl enc -aes-256-cbc -pbkdf2 -pass "pass:${PASSPHRASE}" -in a -out b
git clone "https://bot:${TOKEN}@github.com/acme/app.git"
psql "postgresql://app:${PGPASS}@db/app"
EOF
}

test_bashq_names_the_safe_way_of_each_tool() {
  local file
  file="$(proof::write forms.sh <<'SH'
mysqldump --password="${DB_PASSWORD}" app >backup.sql
mysql -p"${DB_PASSWORD}" app
curl -u "deploy:${PASSWORD}" https://api.example.com
sshpass -p "${PASSWORD}" ssh host
wget --http-password="${PASSWORD}" https://example.com/file
docker login -p "${TOKEN}" registry.example.com
htpasswd -b .htpasswd admin "${PASSWORD}"
openssl enc -aes-256-cbc -pbkdf2 -pass "pass:${PASSPHRASE}" -in a -out b
psql "postgresql://app:${PGPASS}@db/app"
SH
)"
  proof::check secret-on-command-line "${file}"
  assert "$(grep -c '\[secret-on-command-line\]' <<<"${STDOUT}")" -eq 9
  assert "${STDOUT}" contains "forms.sh:1:11 error mysqldump --password puts a secret on the command line, where any user can read it with ps: set MYSQL_PWD or use --defaults-extra-file"
  assert "${STDOUT}" contains "forms.sh:2:7 error mysql -p puts a secret on the command line, where any user can read it with ps: set MYSQL_PWD or use --defaults-extra-file"
  assert "${STDOUT}" contains "forms.sh:3:6 error curl -u user:password puts a secret on the command line, where any user can read it with ps: put it in a .netrc file (--netrc-file) or a config file (-K)"
  assert "${STDOUT}" contains "forms.sh:4:9 error sshpass -p puts a secret on the command line, where any user can read it with ps: use sshpass -e (SSHPASS) or -f file"
  assert "${STDOUT}" contains "forms.sh:5:6 error wget --http-password puts a secret on the command line, where any user can read it with ps: put it in a .netrc or .wgetrc file, or use --ask-password"
  assert "${STDOUT}" contains "forms.sh:6:14 error docker login -p puts a secret on the command line, where any user can read it with ps: pipe it to --password-stdin"
  assert "${STDOUT}" contains "forms.sh:7:10 error htpasswd -b puts a secret on the command line, where any user can read it with ps: use htpasswd -i, which reads it on standard input"
  assert "${STDOUT}" contains "forms.sh:8:40 error openssl pass: puts a secret on the command line, where any user can read it with ps: use -pass env:VAR or -pass file:path"
  assert "${STDOUT}" contains "forms.sh:9:6 error a URL with a password puts a secret on the command line, where any user can read it with ps: give the password through the tool's own variable or file (.netrc, .pgpass, a git credential helper)"
}

test_bashq_does_not_report_prompts_ports_or_literal_secrets() {
  local file
  file="$(printf '%s\n' 'mysql -p app' 'curl -u deploy https://api.example.com' 'docker run -p 8080:80 app' | proof::write silent.sh)"
  proof::silent secret-on-command-line "${file}"
  file="$(printf '%s\n' 'mysqldump --password=hunter2 app' | proof::write literal.sh)"
  proof::silent secret-on-command-line "${file}"
  proof::reports hardcoded-secret "${file}"
}

test_ps_shows_the_token_expanded_from_the_variable() {
  _argv::server
  capture _argv::seen bash "${BAD}" "${API}"
  assert "${STDOUT}" contains "curl -fsS -H Authorization: Bearer tok-5f2a9c41d --data @notes.txt ${API}/releases"
}

test_every_user_can_read_the_arguments_but_not_the_environment() {
  _argv::server
  capture _argv::seen bash "${BAD}" "${API}"
  assert "$(sed -n 2p <<<"${STDOUT}")" == "-r--r--r--"
  assert "$(sed -n 3p <<<"${STDOUT}")" == "-r--------"
}

test_a_header_read_from_a_file_is_sent_and_not_shown() {
  _argv::server
  capture _argv::seen bash "${FIXED}" "${API}"
  assert "${STDOUT}" contains "curl -fsS -H @"
  assert "${STDOUT}" !contains "tok-5f2a9c41d"
  assert requests.log has "Authorization: Bearer tok-5f2a9c41d"
}

test_curl_u_blanks_the_password_once_started_but_receives_it_in_its_arguments() {
  _argv::server
  capture _argv::seen curl -fsS -u "deploy:${API_TOKEN}" "${API}/releases"
  assert "${STDOUT}" !contains "tok-5f2a9c41d"
  proof::requires strace
  capture strace -f -e trace=execve -s 256 curl -fsS -u "deploy:${API_TOKEN}" "${API}/releases"
  assert "${STDERR}" contains '"-u", "deploy:tok-5f2a9c41d"'
}

test_curl_u_with_the_user_alone_prompts_for_the_password() {
  capture curl -fsS -u deploy "http://127.0.0.1:9/"
  assert "${STDERR}" contains "Enter host password for user 'deploy':"
}

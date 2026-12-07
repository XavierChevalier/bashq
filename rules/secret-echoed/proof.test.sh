#!/usr/bin/env bash
# Proof of secret-echoed: echo, printf and logger write the value of a
# secret where people read it: the terminal, standard error, a .log file,
# syslog. A pipe, a redirection to another file, printf -v and $( ) do not
# show it.
#
# logger is sent to a python3 syslog socket of the test (logger -u), not to
# the system's syslog.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
# Publishes the release.
set -euo pipefail

echo "publishing with ${GITHUB_TOKEN}"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
# Publishes the release.
set -euo pipefail

if [[ -n "${GITHUB_TOKEN:-}" ]]; then echo "GITHUB_TOKEN is set"; else echo "GITHUB_TOKEN is missing"; fi
SH
)"
  cd "$(test::tmp_dir)"
  export GITHUB_TOKEN="ghp_example7f3d0c2a"
}

after_each() {
  [[ -z "${SYSLOG_PID:-}" ]] || kill "${SYSLOG_PID}" 2>/dev/null || true
}

test_bashq_reports_the_echoed_token() {
  proof::reports secret-echoed "${BAD}"
  assert "${STDOUT}" contains "echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value"
  proof::silent secret-echoed "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports secret-echoed "${file}"
  done <<'EOF'
echo "token: ${GITHUB_TOKEN}"
echo "token length: ${#GITHUB_TOKEN}"
printf 'password=%s\n' "${DB_PASSWORD}" >&2
echo "${API_KEY}" >/dev/stderr
echo "${API_KEY}" >>deploy.log
logger "token ${GITHUB_TOKEN}"
EOF
}

test_bashq_names_the_command_and_the_secret_it_prints() {
  local file
  file="$(printf '%s\n' "printf 'password=%s\\n' \"\${DB_PASSWORD}\" >&2" 'echo "${API_KEY}" >>deploy.log' \
    'logger "token ${GITHUB_TOKEN}"' | proof::write names.sh)"
  proof::check secret-echoed "${file}"
  assert "$(grep -c '\[secret-echoed\]' <<<"${STDOUT}")" -eq 3
  assert "${STDOUT}" contains "names.sh:1:1 warning printf prints DB_PASSWORD, which ends up on screens and in CI logs: print that it is set, not its value"
  assert "${STDOUT}" contains "names.sh:2:1 warning echo prints API_KEY"
  assert "${STDOUT}" contains "names.sh:3:1 warning logger prints GITHUB_TOKEN"
}

test_bashq_does_not_report_a_pipe_a_file_or_a_capture() {
  local file
  file="$(proof::write silent.sh <<'SH'
echo "${GITHUB_TOKEN}" | docker login ghcr.io -u bot --password-stdin
echo "${GITHUB_TOKEN}" >"${HOME}/.token"
echo "TOKEN=${GITHUB_TOKEN}" >>.env
printf -v header 'Authorization: Bearer %s' "${GITHUB_TOKEN}"
header="$(echo "Authorization: Bearer ${GITHUB_TOKEN}")"
SH
)"
  proof::silent secret-echoed "${file}"
}

test_echo_prints_the_token() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "publishing with ghp_example7f3d0c2a"
}

test_the_length_is_printed_too() {
  capture bash -c 'echo "token length: ${#GITHUB_TOKEN}"'
  assert "${STDOUT}" == "token length: 19"
}

test_standard_error_and_a_log_file_get_the_token() {
  capture bash -c 'echo "${GITHUB_TOKEN}" >&2'
  assert "${STDERR}" == "ghp_example7f3d0c2a"
  capture bash -c 'printf "%s\n" "${GITHUB_TOKEN}" >/dev/stderr; echo "${GITHUB_TOKEN}" >>deploy.log'
  assert "${STDERR}" == "ghp_example7f3d0c2a"
  assert deploy.log has "ghp_example7f3d0c2a"
}

test_logger_sends_the_token_to_syslog() {
  proof::requires logger python3
  python3 -c '
import socket, sys
s = socket.socket(socket.AF_UNIX, socket.SOCK_DGRAM)
s.bind("syslog.sock")
open("ready", "w").close()
s.settimeout(3)
open("syslog.txt", "wb").write(s.recv(4096))' >/dev/null 2>&1 &
  SYSLOG_PID=$!
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    [[ -e ready ]] && break
    sleep 0.1
  done
  capture logger -u syslog.sock "publishing with ${GITHUB_TOKEN}"
  wait "${SYSLOG_PID}"
  assert syslog.txt has "publishing with ghp_example7f3d0c2a"
}

test_a_pipe_gives_the_token_to_the_command_not_the_screen() {
  mock docker <<'EOF'
cat >"${PWD}/docker.stdin"
EOF
  capture bash -c 'echo "${GITHUB_TOKEN}" | docker login ghcr.io -u bot --password-stdin'
  assert "${STDOUT}" empty
  assert "${STDERR}" empty
  assert docker.stdin has "ghp_example7f3d0c2a"
}

test_a_redirection_a_printf_v_and_a_capture_print_nothing() {
  capture bash -c 'echo "${GITHUB_TOKEN}" >.token; echo "TOKEN=${GITHUB_TOKEN}" >>.env; printf -v header "Bearer %s" "${GITHUB_TOKEN}"; header="$(echo "${GITHUB_TOKEN}")"'
  assert "${STDOUT}" empty
  assert "${STDERR}" empty
  assert .token has "ghp_example7f3d0c2a"
  assert .env has "TOKEN=ghp_example7f3d0c2a"
}

test_the_fix_says_whether_the_token_is_set_not_what_it_is() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == "GITHUB_TOKEN is set"
  GITHUB_TOKEN="" capture bash "${FIXED}"
  assert "${STDOUT}" == "GITHUB_TOKEN is missing"
}

test_alternate_and_default_values_together_print_the_token() {
  # The fix the section gave before: ${X:-missing} is the value when set.
  capture bash -c 'echo "GITHUB_TOKEN is ${GITHUB_TOKEN:+set}${GITHUB_TOKEN:-missing}"'
  assert "${STDOUT}" == "GITHUB_TOKEN is setghp_example7f3d0c2a"
}

test_an_alternate_value_prints_its_word_never_the_secret() {
  local file
  file="$(proof::write status.sh <<'SH'
#!/usr/bin/env bash
echo "GITHUB_TOKEN: ${GITHUB_TOKEN:+set}"
echo "GITHUB_TOKEN: ${GITHUB_TOKEN+set}"
SH
)"
  proof::silent secret-echoed "${file}"
  GITHUB_TOKEN=ghp_secret capture bash "${file}"
  assert "${STDOUT}" == $'GITHUB_TOKEN: set\nGITHUB_TOKEN: set'
  assert "${STDOUT}" !contains "ghp_secret"
}

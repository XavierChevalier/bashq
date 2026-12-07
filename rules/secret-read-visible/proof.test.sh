#!/usr/bin/env bash
# Proof of secret-read-visible: on a terminal, what read reads is shown as
# it is typed; read -s hides it, and the line it leaves open is ended by the
# echo that follows.
#
# The terminal is a pseudo-terminal of python3 (pty): it runs the script,
# types the password once the prompt is shown, and records the screen.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
# Writes the database configuration.
set -euo pipefail
if [[ -z "${DB_PASSWORD:-}" ]]; then
  read -rp 'Database password: ' DB_PASSWORD
fi
echo "connecting"
SH
)"
  FIXED="$(proof::write fixed/setup.sh <<'SH'
#!/usr/bin/env bash
# Writes the database configuration.
set -euo pipefail
if [[ -z "${DB_PASSWORD:-}" ]]; then
  read -rsp 'Database password: ' DB_PASSWORD; echo
fi
echo "connecting"
SH
)"
  cd "$(test::tmp_dir)"
}

# _read::screen <script>
#   Runs the script on a terminal, types hunter2 and Enter after the prompt,
#   and prints the screen, carriage returns removed.
_read::screen() {
  proof::requires python3
  python3 - "$1" <<'PY' | tr -d '\r'
import os, pty, select, sys, time
pid, fd = pty.fork()
if pid == 0:
    os.execvp("bash", ["bash", sys.argv[1]])
screen, typed, deadline = b"", False, time.time() + 5
while time.time() < deadline:
    if select.select([fd], [], [], 0.1)[0]:
        try:
            data = os.read(fd, 1024)
        except OSError:
            break
        if not data:
            break
        screen += data
    if not typed and screen.endswith(b": "):
        time.sleep(0.2)
        os.write(fd, b"hunter2\n")
        typed = True
os.waitpid(pid, 0)
sys.stdout.write(screen.decode())
PY
}

test_bashq_reports_read_without_s() {
  proof::reports secret-read-visible "${BAD}"
  assert "${STDOUT}" contains "setup.sh:5:3 warning read shows DB_PASSWORD on the screen as it is typed: use read -s"
  proof::silent secret-read-visible "${FIXED}"
}

test_bashq_names_the_prompt_or_the_variable() {
  local file
  file="$(printf '%s\n' "read -rp 'Password: ' answer" "read -r -p 'API key: ' value" "read -r api_token" | proof::write prompts.sh)"
  proof::check secret-read-visible "${file}"
  assert "${STDOUT}" contains 'prompts.sh:1:1 warning read shows the answer to "Password: " on the screen as it is typed: use read -s'
  assert "${STDOUT}" contains 'prompts.sh:2:1 warning read shows the answer to "API key: " on the screen as it is typed'
  assert "${STDOUT}" contains 'prompts.sh:3:1 warning read shows api_token on the screen as it is typed'
}

test_bashq_reports_a_prompt_that_asks_for_a_secret() {
  local file
  file="$(printf '%s\n' "read -rp 'Password: ' answer" "read -r -p 'API key: ' value" "read -r api_token" | proof::write prompts.sh)"
  proof::check secret-read-visible "${file}"
  assert "$(grep -c '\[secret-read-visible\]' <<<"${STDOUT}")" -eq 3
  file="$(printf '%s\n' "read -rsp 'Password: ' answer" "read -srp 'PIN: ' pin" "read -r name" | proof::write silent.sh)"
  proof::silent secret-read-visible "${file}"
}

test_read_shows_the_password_as_it_is_typed() {
  capture _read::screen "${BAD}"
  assert "${STDOUT}" == "Database password: hunter2"$'\n'"connecting"
}

test_read_s_hides_it() {
  capture _read::screen "${FIXED}"
  assert "${STDOUT}" !contains "hunter2"
}

test_the_echo_after_read_s_ends_the_line_the_user_did_not_see() {
  capture _read::screen "${FIXED}"
  assert "${STDOUT}" == "Database password: "$'\n'"connecting"
  sed 's/; echo$//' "${FIXED}" >no-echo.sh
  capture _read::screen no-echo.sh
  assert "${STDOUT}" == "Database password: connecting"
}

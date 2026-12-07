#!/usr/bin/env bash
# Proof of hardcoded-secret: a secret written in a script is in the file for
# anyone who reads it, in the trace of a run under xtrace (CI logs), and in
# the git history after it is deleted. Read from the environment with
# ${VAR:?}, it is in none of the files, and the script stops when it is not
# set.
#
# The credential formats are built at run time, so that this file holds
# none of them. Not shown: xtrace prints the value of the fix's
# : "${DB_PASSWORD:?…}" too (+ : hunter2); that is xtrace-with-secrets'.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write db.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD=hunter2
echo "connecting with a password of ${#DB_PASSWORD} characters"
SH
)"
  FIXED="$(proof::write fixed/db.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
: "${DB_PASSWORD:?set DB_PASSWORD}"
echo "connecting with a password of ${#DB_PASSWORD} characters"
SH
)"
  cd "$(test::tmp_dir)"
}

# _repeat <text> <n>: prints <text> <n> times.
_repeat() {
  local i
  for ((i = 0; i < $2; i++)); do printf '%s' "$1"; done
}

test_bashq_reports_the_secret_in_the_code() {
  proof::reports hardcoded-secret "${BAD}"
  assert "${STDOUT}" contains "db.sh:3:1 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]"
  proof::silent hardcoded-secret "${FIXED}"
}

test_whoever_reads_the_script_has_the_secret() {
  assert "${BAD}" has hunter2
  assert "${FIXED}" !has hunter2
}

test_a_run_under_xtrace_prints_the_secret_in_its_log() {
  capture bash -x "${BAD}"
  assert "${STDERR}" contains "+ DB_PASSWORD=hunter2"
}

test_the_secret_stays_in_the_history_once_deleted() {
  proof::requires git
  local git=(git -c user.name=proof -c user.email=proof@example.com)
  cp "${BAD}" db.sh
  "${git[@]}" init -q .
  "${git[@]}" add db.sh
  "${git[@]}" commit -qm "connect to the database"
  cp "${FIXED}" db.sh
  "${git[@]}" commit -qam "read the password from the environment"
  assert db.sh !has hunter2
  assert "$(git log -p)" contains "+DB_PASSWORD=hunter2"
}

test_the_fix_stops_when_the_secret_is_not_set() {
  capture env -u DB_PASSWORD bash "${FIXED}"
  assert "${STDERR}" contains "DB_PASSWORD: set DB_PASSWORD"
  assert "${STDOUT}" empty
  assert "${STATUS}" != 0
  capture env DB_PASSWORD=hunter2 bash "${FIXED}"
  assert "${STDOUT}" == "connecting with a password of 7 characters"
}

# A line the section lists as reported.
test_bashq_reports_the_line() {
  proof::reports hardcoded-secret "$(printf '#!/usr/bin/env bash\n%s\n' "$1" | proof::write line.sh)"
}
test::cases test_bashq_reports_the_line <<'EOF'
DB_PASSWORD=hunter2
GPG_PASSPHRASE=hunter2
APP_SECRET=hunter2
GITHUB_TOKEN=hunter2
STRIPE_API_KEY=hunter2
AWS_ACCESS_KEY=hunter2
AWS_SECRET_KEY=hunter2
SSH_PRIVATE_KEY=hunter2
OAUTH_CLIENT_SECRET=hunter2
GCP_CREDENTIALS=hunter2
db_password=hunter2
"f() { local api_token=hunter2; }"
"export NPM_TOKEN=hunter2"
"declare -r VAULT_TOKEN=hunter2"
"mysql --password=hunter2"
"gh auth login --token=hunter2"
EOF

test_bashq_reports_the_known_formats_anywhere() {
  local value file
  for value in \
    "AKIA$(_repeat A 16)" \
    "ghp_$(_repeat a 36)" \
    "glpat-$(_repeat a 20)" \
    "xoxb-$(_repeat 1 12)" \
    "AIza$(_repeat a 35)" \
    "sk_live_$(_repeat a 24)" \
    "sk-ant-$(_repeat a 24)" \
    "-----BEGIN RSA PRIVATE KEY-----" \
    "https://deploy:hunter$(_repeat 2 1)@example.com/repo.git"; do
    echo "value: ${value}"
    file="$(printf '#!/usr/bin/env bash\ncurl -H "x: %s" "$url"\n' "${value}" | proof::write format.sh)"
    proof::reports hardcoded-secret "${file}"
    file="$(printf '#!/usr/bin/env bash\ncat <<EOF\n%s\nEOF\n# %s\n' "${value}" "${value}" | proof::write text.sh)"
    proof::reports hardcoded-secret "${file}"
    assert "$(grep -c '\[hardcoded-secret\]' <<<"${STDOUT}")" == 2 # heredoc and comment
  done
}

test_bashq_reports_one_finding_per_line() {
  proof::check hardcoded-secret "$(printf '#!/usr/bin/env bash\nA_TOKEN=x B_TOKEN=y\n' | proof::write two.sh)"
  assert "$(grep -c '\[hardcoded-secret\]' <<<"${STDOUT}")" == 1
}

test_bashq_does_not_report_values_from_elsewhere_nor_other_names() {
  proof::silent hardcoded-secret "$(proof::write quiet.sh <<'SH'
#!/usr/bin/env bash
TOKEN="$(vault read -field=token secret/ci)"
PASSWORD="${PASSWORD:?}"
mysql --password="$pw"
API_TOKEN=""
TOKEN_FILE=/run/secrets/token
PASSWORD_URL=https://vault.example.com
passwd=/etc/passwd
SH
)"
}

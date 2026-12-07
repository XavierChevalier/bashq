#!/usr/bin/env bash
# Proof of hardcoded-ip. No claim about how bash behaves: an address
# written in the code is a matter of configuration. The cases check what
# bashq reports and does not report, that the script with the address
# reaches that host whatever the environment says, and that the fix,
# ${DB_HOST:?}, takes the host from the environment and stops without it.
# ssh is a mock: nothing leaves the machine.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Backs up the database.
out="backup.sql"
# The dump runs on the database host.
ssh 10.0.4.12 pg_dump app >"${out}"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Backs up the database.
out="backup.sql"
db_host="${DB_HOST:?}"
ssh "${db_host}" pg_dump app >"${out}"
SH
)"
  cd "$(test::tmp_dir)"
  unset DB_HOST
}

test_bashq_reports_the_address() {
  proof::reports hardcoded-ip "${BAD}"
  assert "${STDOUT}" contains "backup.sh:6:5 warning 10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name"
  proof::silent hardcoded-ip "${FIXED}"
}

test_bashq_reports_arguments_assignments_urls_heredocs_and_ipv6() {
  local code file
  for code in 'db=10.0.4.12' 'curl "http://10.0.0.5:8080/health"' $'cat <<EOF\nhost 10.1.2.3\nEOF' \
    'ping -c1 2a00:1450:4007::1' "ssh 'admin@172.16.0.9'"; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports hardcoded-ip "${file}"
  done
}

test_bashq_reports_one_finding_per_line() {
  local file
  file="$(printf '%s\n' 'rsync 10.0.0.1:/a 10.0.0.2:/b' | proof::write s.sh)"
  proof::reports hardcoded-ip "${file}"
  assert "$(grep -c '\[hardcoded-ip\]' <<<"${STDOUT}")" == 1
}

test_bashq_names_the_address_where_it_is() {
  local file
  file="$(proof::write hosts.sh <<'SH'
db=10.0.4.12
curl "http://10.0.0.5:8080/health"
cat <<EOF
host 10.1.2.3
EOF
ping -c1 2a00:1450:4007::1
ssh 'admin@172.16.0.9'
rsync 10.0.0.1:/a 10.0.0.2:/b
SH
)"
  proof::reports hardcoded-ip "${file}"
  assert "${STDOUT}" contains "hosts.sh:1:4 warning 10.0.4.12 is an IP address written in the code"
  assert "${STDOUT}" contains "hosts.sh:2:7 warning 10.0.0.5 is an IP address written in the code"
  assert "${STDOUT}" contains "hosts.sh:4:1 warning 10.1.2.3 is an IP address written in the code"
  assert "${STDOUT}" contains "hosts.sh:6:10 warning 2a00:1450:4007::1 is an IP address written in the code"
  assert "${STDOUT}" contains "hosts.sh:7:5 warning 172.16.0.9 is an IP address written in the code"
  assert "${STDOUT}" contains "hosts.sh:8:7 warning 10.0.0.1 is an IP address written in the code"
  assert "${STDOUT}" !contains "10.0.0.2"
}

test_bashq_does_not_report_the_addresses_of_every_host_documentation_versions_and_others() {
  local code file
  for code in 'bind 0.0.0.0' 'curl http://127.0.0.1:8080' 'mask=255.255.255.0' 'b=255.255.255.255' \
    'curl http://169.254.169.254/latest/meta-data' 'ping ::1' 'listen ::' 'host 192.0.2.10' 'host 198.51.100.7' \
    'host 203.0.113.5' 'host 2001:db8::1' 'tag=v1.2.3.4' 'curl -O app-1.2.3.4.tgz' 'tool --version 2.0.0.1' \
    'VERSION=1.2.3.4' 'at 12:30:45' 'ip link set eth0 address aa:bb:cc:dd:ee:ff' 'a::b() { :; }' \
    '# the old host: 10.0.4.12'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent hardcoded-ip "${file}"
  done
}

test_the_written_address_is_reached_whatever_the_environment_says() {
  mock ssh
  capture env DB_HOST=10.9.9.9 bash "${BAD}"
  assert "${STATUS}" == 0
  assert "$(mock::calls ssh)" == "10.0.4.12 pg_dump app"
}

test_the_fix_takes_the_host_from_the_environment() {
  mock ssh
  capture env DB_HOST=db.staging.example.com bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "$(mock::calls ssh)" == "db.staging.example.com pg_dump app"
}

test_the_fix_stops_before_ssh_without_the_variable() {
  mock ssh
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "DB_HOST: parameter null or not set"
  assert "$(mock::count ssh)" == 0
  assert backup.sql !exists
}

test_a_double_colon_function_name_is_a_name_bash_accepts() {
  # shellcheck disable=SC2016 # run by the inner bash
  capture bash -c 'a::b() { echo called; }; a::b'
  assert "${STDOUT}" == "called"
}

#!/usr/bin/env bash
# Proof of hardcoded-tmp: /tmp, /var/tmp and /dev/shm are writable by every
# user, so whoever creates a fixed path there first decides what it is: a
# link to a file of yours that the script then overwrites, or a file of
# theirs that it then reads. Two runs at once share it. mktemp makes a new,
# private name every time.
#
# Run in a world-writable sticky directory made in the case's temporary
# directory (the scripts' /tmp/ is rewritten to it), by one user: a second
# account needs root. With one user the link is always followed; Linux's
# fs.protected_symlinks (on in most distributions) refuses to follow a link
# that another user planted there, and fs.protected_regular refuses to
# open their file for writing: the script then fails instead.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
version="$1"
echo "release ${version}" >/tmp/release.log
cat /tmp/release.log
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
version="$1"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT
echo "release ${version}" >"${tmp}/release.log"
cat "${tmp}/release.log"
echo "${tmp}" >&2
SH
)"
  cd "$(test::tmp_dir)"
  PUBLIC="${PWD}/public"
  mkdir "${PUBLIC}"
  chmod 1777 "${PUBLIC}"
}

# _public <script>: prints the path of a copy of <script> whose /tmp/ is
# ${PUBLIC}/.
_public() {
  local copy="${1%.sh}.public.sh"
  sed "s#/tmp/#${PUBLIC}/#g" "$1" >"${copy}"
  printf '%s\n' "${copy}"
}

test_bashq_reports_the_fixed_path() {
  proof::reports hardcoded-tmp "${BAD}"
  assert "${STDOUT}" contains "release.sh:4:28 warning /tmp/release.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]"
  assert "${STDOUT}" contains "release.sh:5:5 warning /tmp/release.log is a fixed path in /tmp"
  proof::silent hardcoded-tmp "${FIXED}"
}

# Each form the section lists: the line, the path and directory bashq names.
test_bashq_checks_arguments_assignments_and_redirections() {
  proof::reports hardcoded-tmp "$(printf '#!/usr/bin/env bash\n%s\n' "$1" | proof::write form.sh)"
  assert "${STDOUT}" contains "warning $2 is a fixed path in $3, where any user can create it first"
}
test::cases test_bashq_checks_arguments_assignments_and_redirections <<'EOF'
"cp app.log /tmp/app.log"      /tmp/app.log     /tmp
"log=/tmp/app.log"             /tmp/app.log     /tmp
"echo x >/var/tmp/app.log"     /var/tmp/app.log /var/tmp
"touch \"/dev/shm/build-\$\$\"" /dev/shm/build-  /dev/shm
EOF

test_bashq_does_not_report_the_directories_templates_and_text() {
  proof::silent hardcoded-tmp "$(proof::write quiet.sh <<'SH'
#!/usr/bin/env bash
cd /tmp
a="$(mktemp -p /tmp)"
b="$(mktemp /tmp/app.XXXXXX)"
c="${TMPDIR:-/tmp}/app.log"
echo x >"$tmp/out"
cat <<EOF
Logs are in /tmp/app.log.
EOF
SH
)"
}

test_every_user_can_write_in_the_public_directories() {
  local dir
  for dir in /tmp /var/tmp /dev/shm; do
    [[ -d "${dir}" ]] || continue
    echo "directory: ${dir}"
    # GNU stat; BSD: stat -f %Sp.
    assert "$(stat -c %A "${dir}" 2>/dev/null || stat -f %Sp "${dir}")" == drwxrwxrwt
  done
}

test_a_link_created_first_makes_the_script_overwrite_your_file() {
  mkdir home
  echo "my settings" >home/.bashrc
  ln -s "${PWD}/home/.bashrc" "${PUBLIC}/release.log"
  capture bash "$(_public "${BAD}")" 1.2
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "release 1.2"
  assert home/.bashrc same_as "release 1.2"
}

test_a_file_created_first_is_what_the_script_reads() {
  local script
  script="$(proof::write cache.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ -f /tmp/release.env ]] || echo "target=staging" >/tmp/release.env
source /tmp/release.env
echo "deploying to ${target}"
SH
)"
  proof::reports hardcoded-tmp "${script}"
  assert "$(grep -c '\[hardcoded-tmp\]' <<<"${STDOUT}")" == 3
  assert "${STDOUT}" contains "cache.sh:3:7 "
  assert "${STDOUT}" contains "cache.sh:3:53 "
  assert "${STDOUT}" contains "cache.sh:4:8 "
  echo 'target=prod; touch pwned' >"${PUBLIC}/release.env"
  capture bash "$(_public "${script}")"
  assert "${STDOUT}" == "deploying to prod"
  assert pwned exists
}

test_two_runs_at_once_share_the_file() {
  local script
  script="$(proof::write slow.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
echo "$1" >/tmp/release.version
sleep 0.4
echo "releasing $(cat /tmp/release.version)"
SH
)"
  script="$(_public "${script}")"
  bash "${script}" 1.0 >first.out &
  sleep 0.2
  bash "${script}" 2.0 >second.out
  wait
  assert first.out same_as "releasing 2.0"
}

test_mktemp_makes_a_new_private_name_every_run() {
  local first second
  export TMPDIR="${PUBLIC}"
  capture bash "${FIXED}" 1.2
  assert "${STDOUT}" == "release 1.2"
  first="${STDERR}"
  capture bash "${FIXED}" 1.2
  second="${STDERR}"
  assert "${first}" starts_with "${PUBLIC}/"
  assert "${first}" != "${second}"
  assert "${first}" !exists # removed by the EXIT trap
  assert "${second}" starts_with "${PUBLIC}/"
  assert "${second}" !exists
  first="$(mktemp -d)"
  second="$(mktemp "${PUBLIC}/app.XXXXXX")"
  assert "$(stat -c %a "${first}" 2>/dev/null || stat -f %Lp "${first}")" == 700
  assert "$(stat -c %a "${second}" 2>/dev/null || stat -f %Lp "${second}")" == 600
}

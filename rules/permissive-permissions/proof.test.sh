#!/usr/bin/env bash
# Proof of permissive-permissions: chmod 777, chmod o+w, mkdir -m 0777 and
# umask 000 give write to every user of the machine.
#
# The cases read the mode bits (stat -c %A, GNU coreutils): showing another
# user write the file would need root to be that user. Not run for the same
# reason: that the sticky bit of chmod 1777 keeps users from removing each
# other's files.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
# Installs the deploy hook.
set -euo pipefail

hook="hooks/deploy.sh"
mkdir -p hooks
cat >"${hook}" <<'EOF'
#!/usr/bin/env bash
echo deploying
EOF

# Every member of the team runs it,
# so let everyone run it.
chmod 777 "${hook}"
SH
)"
  FIXED="$(proof::write fixed/setup.sh <<'SH'
#!/usr/bin/env bash
# Installs the deploy hook.
set -euo pipefail

hook="hooks/deploy.sh"
mkdir -p hooks
cat >"${hook}" <<'EOF'
#!/usr/bin/env bash
echo deploying
EOF

# Every member of the team runs it,
# so let everyone run it.
chmod 755 "${hook}"
SH
)"
  cd "$(test::tmp_dir)"
  umask 022
}

test_bashq_reports_chmod_777() {
  proof::reports permissive-permissions "${BAD}"
  assert "${STDOUT}" contains "setup.sh:14:1 warning chmod 777 lets any user write: give write to the owner only (755, 644, u+w)"
  proof::silent permissive-permissions "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports permissive-permissions "${file}"
  done <<'EOF'
chmod -R 0666 conf
chmod 776 run.sh
chmod o+w app.log
chmod a=rwx shared
chmod ugo+rwx shared
chmod u+x,o+w run.sh
install -m 777 app /usr/local/bin/app
mkdir -m 0777 /srv/drop
umask 000
umask 0
umask 001
sudo chmod 777 /srv/app
EOF
}

test_bashq_names_the_command_and_the_mode_and_tells_umask_apart() {
  local file
  file="$(printf '%s\n' 'install -m 777 app /usr/local/bin/app' 'mkdir -m 0777 /srv/drop' 'umask 000' \
    'sudo chmod 777 /srv/app' | proof::write names.sh)"
  proof::check permissive-permissions "${file}"
  assert "$(grep -c '\[permissive-permissions\]' <<<"${STDOUT}")" -eq 4
  assert "${STDOUT}" contains "names.sh:1:1 warning install -m 777 lets any user write: give write to the owner only (755, 644, u+w)"
  assert "${STDOUT}" contains "names.sh:2:1 warning mkdir -m 0777 lets any user write"
  assert "${STDOUT}" contains "names.sh:3:1 warning umask 000 lets any user write the files the script creates: use umask 022, or 077 for private files"
  assert "${STDOUT}" contains "names.sh:4:1 warning chmod 777 lets any user write"
}

test_bashq_does_not_report_the_owner_the_group_or_a_sticky_directory() {
  local file
  file="$(printf '%s\n' 'chmod 775 dir' 'chmod g+w dir' 'umask 002' 'chmod +w file' \
    'chmod 1777 /srv/drop' 'chmod "$mode" file' 'chmod 2775 /srv/team' | proof::write silent.sh)"
  proof::silent permissive-permissions "${file}"
}

test_chmod_777_lets_any_user_write() {
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "$(stat -c %A hooks/deploy.sh)" == "-rwxrwxrwx"
}

test_chmod_755_lets_only_the_owner_write() {
  capture bash "${FIXED}"
  assert "$(stat -c %A hooks/deploy.sh)" == "-rwxr-xr-x"
}

test_chmod_o_plus_w_and_a_equals_rwx_let_any_user_write() {
  : >app.log
  chmod 644 app.log
  chmod o+w app.log
  assert "$(stat -c %A app.log)" == "-rw-r--rw-"
  chmod a=rwx app.log
  assert "$(stat -c %A app.log)" == "-rwxrwxrwx"
}

test_umask_000_gives_every_file_created_afterwards_to_everyone() {
  capture bash -c 'umask 000; echo "port=80" >app.conf; mkdir cache'
  assert "$(stat -c %A app.conf)" == "-rw-rw-rw-"
  assert "$(stat -c %A cache)" == "drwxrwxrwx"
}

test_umask_022_keeps_others_from_writing() {
  capture bash -c 'umask 022; echo "port=80" >app.conf; mkdir cache'
  assert "$(stat -c %A app.conf)" == "-rw-r--r--"
  assert "$(stat -c %A cache)" == "drwxr-xr-x"
}

test_mkdir_m_0777_lets_any_user_write_whatever_the_umask() {
  capture bash -c 'umask 077; mkdir -m 0777 drop'
  assert "$(stat -c %A drop)" == "drwxrwxrwx"
}

test_group_modes_leave_others_out() {
  mkdir team
  chmod 775 team
  assert "$(stat -c %A team)" == "drwxrwxr-x"
  capture bash -c 'umask 002; : >team/notes'
  assert "$(stat -c %A team/notes)" == "-rw-rw-r--"
}

test_chmod_plus_w_follows_the_umask() {
  : >file
  chmod 444 file
  capture bash -c 'umask 022; chmod +w file'
  assert "$(stat -c %A file)" == "-rw-r--r--"
  capture bash -c 'umask 000; chmod +w file'
  assert "$(stat -c %A file)" == "-rw-rw-rw-"
}

test_chmod_1777_makes_a_sticky_directory() {
  mkdir drop
  chmod 1777 drop
  assert "$(stat -c %A drop)" == "drwxrwxrwt"
}

test_chmod_2775_gives_new_directories_the_group_of_the_shared_one() {
  mkdir team
  chmod 2775 team
  mkdir team/sub
  assert "$(stat -c %A team)" == "drwxrwsr-x"
  assert "$(stat -c %A team/sub)" == "drwxr-sr-x"
  assert "$(stat -c %G team/sub)" == "$(stat -c %G team)"
}

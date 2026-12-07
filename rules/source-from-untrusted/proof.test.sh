#!/usr/bin/env bash
# Proof of source-from-untrusted: a relative path given to source or .
# resolves from the current directory, not from the script's, and a bare
# name is searched in the PATH first; /tmp, /var/tmp and /dev/shm let any
# user create a file. Anchored to the script, the path reads the script's
# file wherever the script is run from.
#
# Not run: another user creating the file in /tmp, which needs a second
# account; what is shown is the mode of those directories.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write project/release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Publishes the release.
. lib/net.sh
net::upload
SH
)"
  FIXED="$(proof::write fixed/project/release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Publishes the release.
. "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
net::upload
SH
)"
  _lib "${BAD%/*}/lib/net.sh" "the project's upload"
  _lib "${FIXED%/*}/lib/net.sh" "the project's upload"
  ELSEWHERE="$(test::tmp_dir)"
  cd "${ELSEWHERE}"
}

# _lib <path> <text>: a library whose net::upload prints <text>.
_lib() {
  mkdir -p "${1%/*}"
  printf 'net::upload() { echo "%s"; }\n' "$2" >"$1"
}

test_bashq_reports_the_relative_source() {
  proof::reports source-from-untrusted "${BAD}"
  assert "${STDOUT}" contains 'release.sh:4:1 warning . sources lib/net.sh from the current directory, not from the script'"'"'s: anchor it, . "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"'
  proof::silent source-from-untrusted "${FIXED}"
}

test_bashq_reports_public_directories_and_relative_paths_only() {
  local code file
  for code in 'source /tmp/env.sh' '. /var/tmp/x.sh' 'source /dev/shm/y' 'source ./lib.sh' \
    'source "lib/$name.sh"' '. config.sh'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::reports source-from-untrusted "${file}"
  done
  for code in '. /etc/os-release' 'source ~/.bashrc' 'source "$(dirname "$0")/lib.sh"' \
    'source "${BASH_SOURCE%/*}/lib.sh"' 'source "$SCRIPT_DIR/lib.sh"' 'source "$HOME/.env"'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent source-from-untrusted "${file}"
  done
}

test_bashq_says_which_file_any_user_can_write_and_how_to_anchor_a_relative_one() {
  local file
  # shellcheck disable=SC2016 # the $name is the script's
  file="$(proof::write sources.sh <<'SH'
source /tmp/env.sh
. /var/tmp/x.sh
source /dev/shm/y
source ./lib.sh
source "lib/$name.sh"
. config.sh
SH
)"
  proof::reports source-from-untrusted "${file}"
  assert "${STDOUT}" contains "sources.sh:1:1 warning source sources /tmp/env.sh, which any user can write"
  assert "${STDOUT}" contains "sources.sh:2:1 warning . sources /var/tmp/x.sh, which any user can write"
  assert "${STDOUT}" contains "sources.sh:3:1 warning source sources /dev/shm/y, which any user can write"
  assert "${STDOUT}" contains 'sources.sh:4:1 warning source sources ./lib.sh from the current directory, not from the script'"'"'s: anchor it, source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"'
  assert "${STDOUT}" contains 'sources.sh:5:1 warning source sources lib/$name.sh from the current directory, not from the script'"'"'s: anchor it, source "$(dirname "${BASH_SOURCE[0]}")/lib/$name.sh"'
  assert "${STDOUT}" contains 'sources.sh:6:1 warning . sources config.sh from the current directory, not from the script'"'"'s: anchor it, . "$(dirname "${BASH_SOURCE[0]}")/config.sh"'
}

test_run_from_another_directory_the_script_sources_the_file_left_there() {
  _lib "${ELSEWHERE}/lib/net.sh" "planted"
  capture bash "${BAD}"
  assert "${STDOUT}" == "planted"
}

test_run_from_a_directory_without_the_file_the_script_fails() {
  capture bash "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "lib/net.sh: No such file or directory"
}

test_a_bare_name_is_searched_in_the_path_first() {
  mkdir "${ELSEWHERE}/on-path"
  echo 'echo "from the PATH"' >"${ELSEWHERE}/on-path/config.sh"
  echo 'echo "from the current directory"' >"${ELSEWHERE}/config.sh"
  capture env PATH="${ELSEWHERE}/on-path:${PATH}" bash -c '. config.sh'
  assert "${STDOUT}" == "from the PATH"
  capture bash -c '. config.sh'
  assert "${STDOUT}" == "from the current directory"
}

test_the_anchored_path_reads_the_script_s_file_wherever_it_runs_from() {
  _lib "${ELSEWHERE}/lib/net.sh" "planted"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "the project's upload"
}

test_the_short_bash_source_anchor_breaks_when_the_script_is_run_by_its_bare_name() {
  cd "${FIXED%/*}"
  capture bash release.sh
  assert "${STDOUT}" == "the project's upload"
  sed -i 's|"$(dirname "${BASH_SOURCE\[0\]}")/lib/net.sh"|"${BASH_SOURCE%/*}/lib/net.sh"|' release.sh
  assert release.sh !has 'dirname'
  capture bash release.sh
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "release.sh/lib/net.sh: Not a directory"
}

test_the_shared_temporary_directories_let_any_user_create_a_file() {
  local dir
  for dir in /tmp /var/tmp /dev/shm; do
    [[ -d ${dir} ]] || continue
    echo "dir: ${dir}"
    # Writable by others, and sticky: whoever creates a name first owns it.
    assert "$(find "${dir}" -maxdepth 0 -perm -1002)" == "${dir}"
  done
}

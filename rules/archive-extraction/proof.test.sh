#!/usr/bin/env bash
# Proof of archive-extraction: tar -P writes the absolute and .. paths of an
# archive where they point; an archive downloaded and extracted unchecked,
# or piped into tar, unpacks whatever the server sent, even cut short. A
# sha256sum -c in between stops the script, under errexit, before tar runs.
#
# The mirror is a python3 http.server on 127.0.0.1; the absolute paths of
# the archives point into the case's temporary directory.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1.
curl -fsSLo app.tgz "$1/app.tgz"
tar -xzf app.tgz
SH
)"
  FIXED="$(proof::write fixed/install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1, checked against $2.
expected_sha256="$2"
curl -fsSLo app.tgz "$1/app.tgz"
echo "${expected_sha256}  app.tgz" | sha256sum -c -
tar -xzf app.tgz
SH
)"
  PIPED="$(proof::write piped/install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1.
curl -fsSL "$1/app.tgz" | tar -xz
SH
)"
  WORK="$(test::tmp_dir)"
  # The genuine archive, and the one the mirror serves.
  mkdir -p "${WORK}/genuine/app" "${WORK}/mirror"
  echo "the app" >"${WORK}/genuine/app/README"
  tar -czf "${WORK}/genuine.tgz" -C "${WORK}/genuine" app
  GENUINE_SHA256="$(sha256sum "${WORK}/genuine.tgz" | cut -d' ' -f1)"
  echo "echo pwned" >"${WORK}/genuine/app/payload"
  tar -czf "${WORK}/mirror/app.tgz" -C "${WORK}/genuine" app
  rm "${WORK}/genuine/app/payload"
  DEST="${WORK}/dest"
  mkdir "${DEST}"
  cd "${DEST}"
  export no_proxy=127.0.0.1 NO_PROXY=127.0.0.1
}

after_each() {
  [[ -z ${SERVER_PID:-} ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _serve <dir>: serves <dir> on 127.0.0.1, on a free port; sets MIRROR.
_serve() {
  local port_file
  port_file="$(test::tmp_dir)/port"
  python3 -I -c '
import functools, http.server, sys
class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass
server = http.server.HTTPServer(("127.0.0.1", 0), functools.partial(Quiet, directory=sys.argv[1]))
with open(sys.argv[2] + ".new", "w") as f:
    f.write(str(server.server_address[1]))
import os; os.rename(sys.argv[2] + ".new", sys.argv[2])
server.serve_forever()
' "$1" "${port_file}" >/dev/null 2>&1 &
  SERVER_PID=$!
  local _
  for _ in {1..40}; do
    [[ -s ${port_file} ]] && break
    sleep 0.05
  done
  MIRROR="http://127.0.0.1:$(<"${port_file}")"
}

test_bashq_reports_the_unchecked_extraction() {
  proof::reports archive-extraction "${BAD}"
  assert "${STDOUT}" contains "install.sh:5:1 warning app.tgz is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c)"
  proof::silent archive-extraction "${FIXED}"
  proof::reports archive-extraction "${PIPED}"
  assert "${STDOUT}" contains "a download is extracted as it arrives, unchecked"
  local file
  file="$(printf '%s\n' 'tar -xPf app.tar' | proof::write p.sh)"
  proof::reports archive-extraction "${file}"
  assert "${STDOUT}" contains "tar -P extracts absolute paths and .. as they are"
  file="$(printf '%s\n' 'tar -cPf app.tar /etc/app' | proof::write c.sh)"
  proof::silent archive-extraction "${file}"
}

test_bashq_does_not_follow_a_download_redirected_from_standard_output() {
  local file
  # shellcheck disable=SC2016 # the $1 is the script's
  file="$(proof::write create.sh <<'SH'
tar -cPf app.tar /etc/app
wget -qO- "$1/app.tgz" >a.tgz
tar -xzf a.tgz
SH
)"
  proof::silent archive-extraction "${file}"
}

test_tar_p_writes_absolute_and_dot_dot_paths_outside_the_directory() {
  _absolute_archive
  mkdir x && cd x
  capture tar -xPf "${WORK}/app.tar"
  assert "${STATUS}" == 0
  assert "${WORK}/outside/abs" has "payload"
  assert "${DEST}/escaped" has "payload"
}

test_without_p_tar_strips_the_slash_and_refuses_dot_dot() {
  _absolute_archive
  mkdir x && cd x
  capture tar -xf "${WORK}/app.tar"
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "Removing leading \`/' from member names"
  assert "${STDERR}" contains "Member name contains '..'"
  assert "${WORK}/outside/abs" !exists
  assert "${DEST}/escaped" !exists
  assert "${DEST}/x${WORK}/outside/abs" is_file
}

# _absolute_archive: app.tar holds one member with an absolute path, into
# ${WORK}/outside, and one with a .. path.
_absolute_archive() {
  mkdir -p "${WORK}/src" "${WORK}/outside"
  echo payload >"${WORK}/src/evil"
  tar -C "${WORK}/src" -cPf "${WORK}/app.tar" --transform="s|^evil\$|${WORK}/outside/abs|" evil
  tar -C "${WORK}/src" -rPf "${WORK}/app.tar" --transform='s|^evil$|../escaped|' evil
}

test_the_unchecked_download_extracts_what_the_mirror_sent() {
  proof::requires curl python3
  _serve "${WORK}/mirror"
  capture bash "${BAD}" "${MIRROR}"
  assert "${STATUS}" == 0
  assert app/payload has "pwned"
}

test_a_cut_download_is_extracted_up_to_the_cut() {
  proof::requires curl python3
  mkdir -p "${WORK}/cut/app"
  echo "first" >"${WORK}/cut/app/1-first"
  head -c 300000 /dev/urandom >"${WORK}/cut/app/2-big"
  tar -czf "${WORK}/full.tgz" -C "${WORK}/cut" app/1-first app/2-big
  head -c 150000 "${WORK}/full.tgz" >"${WORK}/mirror/app.tgz"
  _serve "${WORK}/mirror"
  capture bash "${BAD}" "${MIRROR}"
  assert "${STATUS}" != 0
  assert app/1-first has "first"
  assert "$(stat -c %s app/2-big)" -lt 300000
}

test_the_piped_download_extracts_what_the_mirror_sent() {
  proof::requires curl python3
  _serve "${WORK}/mirror"
  capture bash "${PIPED}" "${MIRROR}"
  assert "${STATUS}" == 0
  assert app/payload has "pwned"
}

test_the_checksum_stops_the_script_before_tar() {
  proof::requires curl python3
  _serve "${WORK}/mirror"
  capture bash "${FIXED}" "${MIRROR}" "${GENUINE_SHA256}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" contains "app.tgz: FAILED"
  assert app !exists
}

test_the_checksum_stops_nothing_without_errexit() {
  proof::requires curl python3
  _serve "${WORK}/mirror"
  sed -i '/^set -euo pipefail$/d' "${FIXED}"
  capture bash "${FIXED}" "${MIRROR}" "${GENUINE_SHA256}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "app.tgz: FAILED"
  assert app/payload has "pwned"
}

test_the_genuine_archive_passes_the_check_and_is_extracted() {
  proof::requires curl python3
  cp "${WORK}/genuine.tgz" "${WORK}/mirror/app.tgz"
  _serve "${WORK}/mirror"
  capture bash "${FIXED}" "${MIRROR}" "${GENUINE_SHA256}"
  assert "${STATUS}" == 0
  assert app/README has "the app"
  assert app/payload !exists
}

#!/usr/bin/env bash
# Proof of download-without-checksum: a file downloaded then run is run
# whatever its bytes; only a check against a digest the script holds stops
# a tampered one. The server is a stand-in on 127.0.0.1 (plain http: the
# claim is about what the bytes are, which TLS does not vouch for), whose
# install script has been tampered with: it leaves a file named pwned.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write install/get.sh <<'SH'
#!/usr/bin/env bash
version=1.2.0
curl -fsSLo install.sh "${BASE_URL:-https://example.com}/install-${version}.sh"
bash install.sh
SH
)"
  FIXED="$(proof::write fixed/get.sh <<'SH'
#!/usr/bin/env bash
version=1.2.0
install_sha256=0f4b4d1bbd4cc4ab7ac0c80e6e1f5fd8e5d29b1aa8e8f0c8d4cd8e1b2e1a3c11
curl -fsSLo install.sh "${BASE_URL:-https://example.com}/install-${version}.sh"
echo "${install_sha256}  install.sh" | sha256sum -c - || exit 1
bash install.sh
SH
)"
  WORK="$(test::tmp_dir)"
  cd "${WORK}"
}

after_each() {
  [[ -z "${SERVER_PID:-}" ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _serve: serves the directory www on a free port of 127.0.0.1 and sets
# BASE_URL. www holds the tampered install script.
_serve() {
  proof::requires curl python3
  mkdir -p www run
  printf '%s\n' 'touch pwned' 'echo "installed"' >www/install-1.2.0.sh
  python3 -c '
import functools, http.server, os, sys
h = functools.partial(http.server.SimpleHTTPRequestHandler, directory="www")
h.func.log_message = lambda *a: None
s = http.server.HTTPServer(("127.0.0.1", 0), h)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()' >/dev/null 2>&1 &
  SERVER_PID=$!
  local i
  for ((i = 0; i < 50; i++)); do [[ -f port ]] && break; sleep 0.1; done
  export BASE_URL="http://127.0.0.1:$(<port)"
  unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
  export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
  cd run
}

test_bashq_reports_the_download_run_without_a_check() {
  proof::reports download-without-checksum "${BAD}"
  assert "${STDOUT}" contains "install.sh is downloaded at line 3 and run without a checksum or signature check"
  proof::silent download-without-checksum "${FIXED}"
}

test_the_tampered_download_runs_with_the_scripts_rights() {
  _serve
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "installed"
  assert pwned exists
}

test_the_digest_in_the_script_stops_the_tampered_download() {
  _serve
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" == "install.sh: FAILED"
  assert pwned !exists
}

test_the_digest_of_the_expected_file_lets_it_run() {
  _serve
  printf '%s\n' 'echo "installed"' >../www/install-1.2.0.sh
  sed "s/^install_sha256=.*/install_sha256=$(sha256sum <../www/install-1.2.0.sh | cut -d' ' -f1)/" \
    "${FIXED}" >get.sh
  capture bash get.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'install.sh: OK\ninstalled'
}

test_a_failed_check_without_exit_does_not_stop_the_script() {
  _serve
  sed 's/ || exit 1$//' "${FIXED}" >get.sh
  proof::silent download-without-checksum get.sh
  capture bash get.sh
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'install.sh: FAILED\ninstalled'
  assert pwned exists
}

test_a_checksum_file_from_the_same_server_vouches_for_the_tampered_file() {
  _serve
  (cd ../www && sha256sum install-1.2.0.sh >SHA256SUMS)
  local file
  file="$(proof::write sums/get.sh <<'SH'
#!/usr/bin/env bash
set -e
curl -fsSLO "${BASE_URL}/install-1.2.0.sh"
curl -fsSLO "${BASE_URL}/SHA256SUMS"
sha256sum -c SHA256SUMS
bash install-1.2.0.sh
SH
)"
  proof::silent download-without-checksum "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'install-1.2.0.sh: OK\ninstalled'
  assert pwned exists
}

test_bash_n_and_bash_c_with_the_file_run_nothing() {
  printf '%s\n' 'touch pwned' >install.sh
  capture bash -n install.sh
  assert "${STATUS}" == 0
  capture bash -c 'echo "checking $0"' install.sh
  assert "${STDOUT}" == "checking install.sh"
  assert pwned !exists
}

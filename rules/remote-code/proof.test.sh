#!/usr/bin/env bash
# Proof of remote-code: code piped from curl into bash (or given to it
# through <( ), $( ), eval, sh -c, python3 -) runs as soon as it arrives,
# unread, with the rights of the user who runs the script; a download cut
# halfway runs its first half, a cut command line included. Downloading to
# a file and checking its sha256 first runs nothing tampered.
#
# The server is python3's http.server, or a tiny python3 server that cuts
# the response, on 127.0.0.1. Not run: wget and sudo (the forms with them
# are only checked with bashq). In the fix, the || exit 1 stops the script on
# a wrong checksum even without set -e; without either, the tampered file
# runs (shown below).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "$1" | bash
SH
)"
  FIXED="$(proof::write fixed/install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
url="$1" expected_sha256="$2"
curl -fsSLo install.sh.download "$url"
echo "${expected_sha256}  install.sh.download" | sha256sum -c - >/dev/null || exit 1
bash install.sh.download
SH
)"
  WEB="$(test::tmp_dir)"
  printf 'id -u >ran\n' >"${WEB}/payload.sh"
  printf 'open("ran", "w").write("python")\n' >"${WEB}/payload.py"
  cd "$(test::tmp_dir)"
}

after_each() {
  [[ -z "${SERVER_PID:-}" ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _serve: serves ${WEB} on 127.0.0.1 and sets URL to its address.
_serve() {
  proof::requires curl python3
  local port i
  port="$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
  python3 -m http.server --bind 127.0.0.1 --directory "${WEB}" "${port}" >/dev/null 2>&1 &
  SERVER_PID=$!
  URL="http://127.0.0.1:${port}"
  for ((i = 0; i < 100; i++)); do
    curl -fsS -o /dev/null "${URL}/payload.sh" 2>/dev/null && return 0
    sleep 0.05
  done
  return 1
}

test_bashq_reports_the_code_run_as_it_downloads() {
  proof::reports remote-code "${BAD}"
  assert "${STDOUT}" contains "install.sh:3:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]"
  proof::silent remote-code "${FIXED}"
}

test_bashq_reports_every_form() {
  local line file
  while IFS= read -r line; do
    file="$(printf '#!/usr/bin/env bash\n%s\n' "${line}" | proof::write form.sh)"
    echo "line: ${line}"
    proof::reports remote-code "${file}"
  done <<'EOF'
curl -fsSL "$url" | bash
wget -O- "$url" | sudo sh -s -- --yes
curl -fsSL "$url" | tee install.log | bash
curl -fsSL "$url" | python3 -
bash <(curl -fsSL "$url")
bash < <(curl -fsSL "$url")
source <(curl -fsSL "$url")
. <(wget -O- "$url")
eval "$(curl -fsSL "$url")"
sh -c "$(curl -fsSL "$url")"
EOF
}

test_bashq_does_not_report_what_does_not_run_the_download() {
  proof::silent remote-code "$(proof::write quiet.sh <<'SH'
#!/usr/bin/env bash
curl -fsSLo install.sh "$url"
bash install.sh
curl -fsSL "$url" | jq .
curl -fsSL "$url" | python3 -m json.tool
curl -fsSL "$url" | bash -c 'cat >install.sh'
SH
)"
}

test_every_form_runs_the_downloaded_code() {
  _serve
  local form
  while IFS= read -r form; do
    rm -f ran
    capture bash -c "${form}" _ "${URL}/payload.sh"
    echo "form: ${form}"
    assert ran exists
  done <<'EOF'
curl -fsSL "$1" | bash
curl -fsSL "$1" | tee install.log | bash
bash <(curl -fsSL "$1")
bash < <(curl -fsSL "$1")
source <(curl -fsSL "$1")
eval "$(curl -fsSL "$1")"
sh -c "$(curl -fsSL "$1")"
EOF
  rm -f ran
  capture bash -c 'curl -fsSL "$1" | python3 -' _ "${URL}/payload.py"
  assert ran has python
}

test_the_downloaded_code_runs_with_the_rights_of_the_caller() {
  _serve
  capture bash "${BAD}" "${URL}/payload.sh"
  assert "${STATUS}" == 0
  assert ran same_as "$(id -u)"
}

test_a_download_cut_halfway_runs_its_first_half() {
  proof::requires curl python3
  mkdir -p build/cache build/release
  # The full script is "rm -rf ./build/cache"; the server sends 14 bytes of
  # it, "rm -rf ./build", then closes the connection.
  python3 -c '
import socket, sys
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen(1)
print(s.getsockname()[1], flush=True)
c, _ = s.accept()
c.recv(65536)
body = b"rm -rf ./build/cache\n"
c.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n" % len(body) + body[:14])
c.close()
' >port &
  SERVER_PID=$!
  local i
  for ((i = 0; i < 100; i++)); do [[ -s port ]] && break; sleep 0.05; done
  capture bash "${BAD}" "http://127.0.0.1:$(<port)/install.sh"
  assert "${STATUS}" == 18 # curl: partial file
  assert build !exists     # the whole of build, not only build/cache
}

test_bash_c_does_not_run_its_input() {
  capture bash -c 'printf "touch ran\n" | bash -c "echo not read"'
  assert "${STDOUT}" == "not read"
  assert ran !exists
}

test_the_checked_download_runs_when_the_checksum_matches() {
  _serve
  capture bash "${FIXED}" "${URL}/payload.sh" "$(sha256sum "${WEB}/payload.sh" | cut -d' ' -f1)"
  assert "${STATUS}" == 0
  assert ran exists
}

test_the_checked_download_does_not_run_a_tampered_file() {
  _serve
  local sum
  sum="$(sha256sum "${WEB}/payload.sh" | cut -d' ' -f1)"
  printf 'id -u >ran; echo tampered >>ran\n' >"${WEB}/payload.sh"
  capture bash "${FIXED}" "${URL}/payload.sh" "${sum}"
  assert "${STATUS}" == 1
  assert ran !exists
}

test_the_exit_stops_the_script_on_a_wrong_checksum_even_without_set_e() {
  _serve
  local sum
  sum="$(sha256sum "${WEB}/payload.sh" | cut -d' ' -f1)"
  printf 'id -u >ran; echo tampered >>ran\n' >"${WEB}/payload.sh"
  capture bash -c "$(grep -v '^set -euo' "${FIXED}")" _ "${URL}/payload.sh" "${sum}"
  assert "${STATUS}" == 1
  assert ran !exists
  # Without the || exit 1 either, the failed check does not stop the next line.
  capture bash -c "$(grep -v '^set -euo' "${FIXED}" | sed 's/ || exit 1//')" _ "${URL}/payload.sh" "${sum}"
  assert ran has tampered
}

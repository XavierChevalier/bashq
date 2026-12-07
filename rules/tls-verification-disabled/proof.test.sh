#!/usr/bin/env bash
# Proof of tls-verification-disabled: told not to check certificates, curl,
# wget, git, node and pip talk to a server whose certificate nobody trusts,
# the one anyone on the network path could present. The server is a
# stand-in on 127.0.0.1 with a self-signed certificate made for the run;
# trusting that certificate (the fix) works without turning checks off.
#
# Not run: kubectl, helm and oc (not installed). PYTHONHTTPSVERIFY=0 is
# shown to change nothing in this Python: only builds that apply PEP 493,
# such as Red Hat's, read it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_all() {
  CERTS="$(test::suite_tmp_dir)"
  if command -v openssl >/dev/null; then
    openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=127.0.0.1 \
      -addext subjectAltName=IP:127.0.0.1,DNS:localhost \
      -keyout "${CERTS}/key.pem" -out "${CERTS}/cert.pem" 2>/dev/null
  fi
}

before_each() {
  BAD="$(proof::write install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --insecure "$URL" | bash
SH
)"
  FIXED="$(proof::write fixed/install.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --cacert ca.pem "$URL" | bash
SH
)"
  WORK="$(test::tmp_dir)"
  cd "${WORK}"
  # Only what the case sets: no proxy, no CA bundle, no user configuration.
  unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy \
    CURL_CA_BUNDLE SSL_CERT_FILE SSL_CERT_DIR GIT_SSL_CAINFO GIT_SSL_NO_VERIFY \
    NODE_OPTIONS NODE_EXTRA_CA_CERTS NODE_TLS_REJECT_UNAUTHORIZED \
    PIP_CERT REQUESTS_CA_BUNDLE PYTHONHTTPSVERIFY npm_config_https_proxy npm_config_proxy
  export HOME="${WORK}" NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
  export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL="${WORK}/gitconfig"
  export PIP_CONFIG_FILE=/dev/null NPM_CONFIG_USERCONFIG="${WORK}/npmrc"
}

after_each() {
  [[ -z "${SERVER_PID:-}" ]] || kill "${SERVER_PID}" 2>/dev/null || true
}

# _serve: starts an https server on a free port of 127.0.0.1 with the
# self-signed certificate, copies it to ca.pem, and sets URL. It answers /
# with a line, /install.sh with a script of one echo, anything else with
# 404, and logs the paths to requests.log.
_serve() {
  proof::requires openssl python3
  cp "${CERTS}/cert.pem" ca.pem
  cat >server.py <<'PY'
import http.server, os, ssl, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        open("requests.log", "a").write(self.path + "\n")
        bodies = {"/": b"served by 127.0.0.1\n",
                  "/install.sh": b"echo 'installing what the server sent'\n"}
        body = bodies.get(self.path, b"")
        self.send_response(200 if self.path in bodies else 404)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), H)
ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
ctx.load_cert_chain(sys.argv[1], sys.argv[2])
s.socket = ctx.wrap_socket(s.socket, server_side=True)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
  # A refused handshake prints a traceback.
  python3 server.py "${CERTS}/cert.pem" "${CERTS}/key.pem" >/dev/null 2>&1 &
  SERVER_PID=$!
  local i
  for ((i = 0; i < 50; i++)); do [[ -f port ]] && break; sleep 0.1; done
  export URL="https://127.0.0.1:$(<port)/"
  : >requests.log
}

test_bashq_reports_curl_insecure() {
  proof::reports tls-verification-disabled "${BAD}"
  assert "${STDOUT}" contains "error curl --insecure does not check the server's certificate"
  proof::silent tls-verification-disabled "${FIXED}"
}

test_curl_insecure_takes_a_certificate_nobody_trusts() {
  proof::requires curl
  _serve
  capture curl -fsS "${URL}"
  assert "${STATUS}" == 60 # CURLE_PEER_FAILED_VERIFICATION
  assert "${STDERR}" contains "certificate"
  capture curl -fsSkL "${URL}"
  assert "${STDOUT}" == "served by 127.0.0.1"
}

test_the_script_runs_what_a_server_nobody_trusts_sent() {
  proof::requires curl
  _serve
  capture env URL="${URL}install.sh" bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "installing what the server sent"
}

test_curl_cacert_trusts_the_ca_and_checks() {
  proof::requires curl
  _serve
  capture env URL="${URL}install.sh" bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "installing what the server sent"
}

test_curl_cacert_still_refuses_any_other_certificate() {
  proof::requires curl
  _serve
  openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=other \
    -keyout other-key.pem -out other.pem 2>/dev/null
  capture curl -fsS --cacert other.pem "${URL}"
  assert "${STATUS}" == 60
  assert "${STDOUT}" empty
}

test_bashq_reports_each_form() {
  local file
  file="$(proof::write forms.sh <<'SH'
#!/usr/bin/env bash
curl -fsSkL "$URL"
wget -q -O- --no-check-certificate "$URL"
git -c http.sslVerify=false ls-remote "${BASE}repo.git"
git config --global http.sslVerify false
GIT_SSL_NO_VERIFY=false git ls-remote "${BASE}repo.git"
NODE_TLS_REJECT_UNAUTHORIZED=0 node get.js "$URL"
export PYTHONHTTPSVERIFY=0
pip install --trusted-host 127.0.0.1 --index-url "${BASE}simple" tool
npm config set strict-ssl false
SH
)"
  proof::reports tls-verification-disabled "${file}"
  assert "$(grep -c ' error .*\[tls-verification-disabled\]' <<<"${STDOUT}")" == 9
  local line
  for line in 2 3 4 5 6 7 8 9 10; do
    assert "${STDOUT}" contains "forms.sh:${line}:"
  done
}

test_the_k_of_curl_o_key_txt_is_a_value_and_curl_still_checks() {
  proof::requires curl
  local file
  file="$(proof::write short.sh <<'SH'
#!/usr/bin/env bash
curl -fsSo key.txt "${URL:-https://example.com/}"
curl -fsS -H k "${URL:-https://example.com/}"
echo 'curl -k'
SH
)"
  proof::silent tls-verification-disabled "${file}"
  _serve
  capture curl -fsSo key.txt "${URL}"
  assert "${STATUS}" == 60
  assert key.txt !exists
}

test_wget_no_check_certificate_takes_it() {
  proof::requires wget
  _serve
  capture wget -q -O- "${URL}"
  assert "${STATUS}" == 5
  capture wget -q -O- --no-check-certificate "${URL}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "served by 127.0.0.1"
}

test_git_ssl_verify_false_takes_it() {
  proof::requires git
  _serve
  capture git ls-remote "${URL}repo.git"
  # OpenSSL: "server certificate verification failed"; GnuTLS (Ubuntu
  # 26.04): "SSL certificate verification failed".
  assert "${STDERR}" matches 'certificate verification failed'
  assert requests.log !has "repo.git"
  capture git -c http.sslVerify=false ls-remote "${URL}repo.git"
  assert "${STDERR}" contains "repository '${URL}repo.git/' not found" # past TLS
  : >requests.log
  git config --global http.sslVerify false
  capture git ls-remote "${URL}repo.git"
  assert requests.log has "repo.git"
}

test_git_ssl_no_verify_turns_checks_off_even_when_false() {
  proof::requires git
  _serve
  capture env GIT_SSL_NO_VERIFY=false git ls-remote "${URL}repo.git"
  assert "${STDERR}" contains "not found"
  assert requests.log has "repo.git"
}

test_git_ssl_cainfo_trusts_the_ca_and_checks() {
  proof::requires git
  _serve
  git config --global http.sslCAInfo "${WORK}/ca.pem"
  capture git ls-remote "${URL}repo.git"
  assert "${STDERR}" contains "not found"
  assert "${STDERR}" !contains "certificate"
}

test_node_tls_reject_unauthorized_0_takes_it() {
  proof::requires node
  _serve
  local get='require("https").get(process.argv[1], r => r.pipe(process.stdout)).on("error", e => { console.error(e.code); process.exit(1) })'
  capture node -e "${get}" "${URL}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "SELF_SIGNED"
  capture env NODE_TLS_REJECT_UNAUTHORIZED=0 node -e "${get}" "${URL}"
  assert "${STDOUT}" == "served by 127.0.0.1"
  capture env NODE_EXTRA_CA_CERTS=ca.pem node -e "${get}" "${URL}"
  assert "${STDOUT}" == "served by 127.0.0.1"
}

test_pip_trusted_host_takes_it() {
  proof::requires pip3
  _serve
  capture pip3 download --retries 0 --timeout 5 --no-deps -d dl --index-url "${URL}simple" nothing-here
  assert requests.log !has "/simple/"
  capture pip3 download --retries 0 --timeout 5 --no-deps -d dl --trusted-host 127.0.0.1 --index-url "${URL}simple" nothing-here
  assert requests.log has "/simple/nothing-here" # with or without the final /
  : >requests.log
  # By name: pip 25.1 with Python 3.14 fails on --cert with an IP address
  # ("check_hostname requires server_hostname"), a bug of its own.
  capture pip3 download --retries 0 --timeout 5 --no-deps -d dl --cert ca.pem --index-url "${URL/127.0.0.1/localhost}simple" nothing-here
  assert requests.log has "/simple/nothing-here" # with or without the final /
}

test_npm_strict_ssl_false_takes_it() {
  proof::requires npm
  _serve
  capture npm view --registry "${URL}" --fetch-retries 0 nothing-here
  assert "${STDERR}" contains "self-signed certificate"
  assert requests.log !has "nothing-here"
  npm config set strict-ssl false
  assert "${WORK}/npmrc" has "strict-ssl=false"
  capture npm view --registry "${URL}" --fetch-retries 0 nothing-here
  assert requests.log has "nothing-here"
}

test_pythonhttpsverify_0_changes_nothing_in_this_python() {
  proof::requires python3
  _serve
  local get='import sys, urllib.request; print(urllib.request.urlopen(sys.argv[1]).read().decode(), end="")'
  capture env PYTHONHTTPSVERIFY=0 python3 -c "${get}" "${URL}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "CERTIFICATE_VERIFY_FAILED"
}

#!/usr/bin/env bash
# Proof of curl-without-fail: without --fail, curl exits 0 on an HTTP error
# and its error page becomes the output, or the file it downloads.
# The server is a python3 one on 127.0.0.1 that answers 404 with an error
# page, except for /ok.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _serve: starts the server and sets URL to its address.
_serve() {
  local dir
  dir="$(test::tmp_dir)"
  python3 - "${dir}/port" <<'PY' &
import http.server, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        code = 200 if self.path == "/ok" else 404
        body = b"the file\n" if code == 200 else b"<h1>404 Not Found</h1>\n"
        self.send_response(code)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *args):
        pass
server = http.server.HTTPServer(("127.0.0.1", 0), H)
open(sys.argv[1] + ".new", "w").write(str(server.server_address[1]))
__import__("os").rename(sys.argv[1] + ".new", sys.argv[1])
server.serve_forever()
PY
  SERVER=$!
  local i
  for ((i = 0; i < 100; i++)); do
    [[ -s "${dir}/port" ]] && break
    sleep 0.02
  done
  URL="http://127.0.0.1:$(<"${dir}/port")"
}

before_each() {
  proof::requires python3 curl
  BAD="$(proof::write fetch.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -sS "$1" -o app.tgz
echo "downloaded"
SH
)"
  FIXED="$(proof::write fixed/fetch.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "$1" -o app.tgz
echo "downloaded"
SH
)"
  cd "$(test::tmp_dir)"
  _serve
}

after_each() {
  kill "${SERVER:-}" 2>/dev/null || true
  wait 2>/dev/null || true
}

test_bashq_reports_curl_without_fail() {
  proof::reports curl-without-fail "${BAD}"
  proof::silent curl-without-fail "${FIXED}"
}

test_bashq_reads_f_in_combined_options_and_fail_with_body() {
  local file
  file="$(proof::write combined.sh <<'SH'
body=$(curl -sf "$1")
curl -sS --fail-with-body "$1" -o page.html
SH
)"
  proof::silent curl-without-fail "${file}"
}

test_bashq_does_not_read_the_value_of_o_as_options() {
  local file
  file="$(proof::write glued.sh <<'SH'
curl -sS -ofile.html "$1"
SH
)"
  proof::reports curl-without-fail "${file}"
}

test_bashq_reports_fail_early_alone() {
  local file
  file="$(proof::write early.sh <<'SH'
curl -sS --fail-early "$1" -o app.tgz
SH
)"
  proof::reports curl-without-fail "${file}"
}

test_bashq_does_not_report_a_status_checked_by_hand_nor_the_terminal() {
  local file
  file="$(proof::write by-hand.sh <<'SH'
code=$(curl -s -o /dev/null -w '%{http_code}' "$1")
curl "$1"
SH
)"
  proof::silent curl-without-fail "${file}"
}

test_an_http_error_exits_0() {
  capture curl -sS "${URL}/app.tgz"
  assert "${STATUS}" == 0
}

test_the_error_page_becomes_the_captured_output() {
  capture bash -c 'body=$(curl -sS "$1"); echo "got: ${body}"' _ "${URL}/app.tgz"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "got: <h1>404 Not Found</h1>"
}

test_the_error_page_goes_down_a_pipe() {
  capture bash -c 'set -o pipefail; curl -sS "$1" | cat' _ "${URL}/app.tgz"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "<h1>404 Not Found</h1>"
}

test_the_error_page_is_saved_as_the_download_and_the_script_goes_on() {
  capture bash "${BAD}" "${URL}/app.tgz"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "downloaded"
  assert app.tgz has "404 Not Found"
}

test_the_error_page_is_saved_by_a_redirection_too() {
  capture bash -c 'curl -sS "$1" > page.html' _ "${URL}/page.html"
  assert "${STATUS}" == 0
  assert page.html has "404 Not Found"
}

test_fail_exits_22_and_saves_nothing() {
  capture bash "${FIXED}" "${URL}/app.tgz"
  assert "${STATUS}" == 22
  assert "${STDOUT}" empty
  assert "${STDERR}" contains "404"
  assert app.tgz !exists
}

test_fail_still_downloads_a_file_that_is_there() {
  capture bash "${FIXED}" "${URL}/ok"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "downloaded"
  assert app.tgz has "the file"
}

test_f_in_combined_options_fails() {
  capture curl -sf "${URL}/app.tgz"
  assert "${STATUS}" == 22
  assert "${STDOUT}" empty
}

test_fail_with_body_fails_and_keeps_the_page() {
  capture curl -sS --fail-with-body "${URL}/app.tgz"
  assert "${STATUS}" == 22
  assert "${STDOUT}" contains "404 Not Found"
}

test_fail_early_alone_exits_0_on_an_http_error() {
  capture curl -sS --fail-early "${URL}/app.tgz" -o app.tgz
  assert "${STATUS}" == 0
  assert app.tgz has "404 Not Found"
}

test_a_glued_value_of_o_is_the_file_name_not_options() {
  capture curl -sS -ofile.html "${URL}/app.tgz"
  assert "${STATUS}" == 0
  assert file.html has "404 Not Found"
}

test_w_http_code_gives_the_status_to_check_by_hand() {
  capture curl -s -o /dev/null -w '%{http_code}' "${URL}/app.tgz"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == 404
}

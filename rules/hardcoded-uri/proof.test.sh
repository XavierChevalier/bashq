#!/usr/bin/env bash
# Proof of hardcoded-uri. No claim about how bash behaves: a URL written
# twice is a matter of maintenance. The cases check that bashq reports
# each copy after the first, with the line of the first, as a note; that
# a base URL repeated with other paths counts, and that a scheme alone,
# heredoc bodies and comments do not; and not the fix, a constant.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Publishes a release: creates it, then uploads its archive.
curl -fsS -X POST "https://api.example.com/v1/${REPO}/releases" -d "{\"tag\": \"$1\"}"

build() {
  tar -czf app.tgz app/
}

checksum() {
  sha256sum app.tgz >app.tgz.sha256
}

build
checksum
# Upload the archive and its checksum.
curl -fsS -T app.tgz \
  "https://api.example.com/v1/${REPO}/releases/$1/assets"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
# Publishes a release: creates it, then uploads its archive.
readonly API=https://api.example.com/v1
curl -fsS -X POST "${API}/${REPO}/releases" -d "{\"tag\": \"$1\"}"
curl -fsS -T app.tgz "${API}/${REPO}/releases/$1/assets"
SH
)"
}

test_bashq_reports_the_url_written_again() {
  proof::reports hardcoded-uri "${BAD}"
  assert "${STDOUT}" contains "release.sh:18:3 note https://api.example.com/v1/ is written again (first on line 4): make it a constant [hardcoded-uri]"
  assert "$(grep -c '\[hardcoded-uri\]' <<<"${STDOUT}")" == 1
  proof::silent hardcoded-uri "${FIXED}"
}

test_bashq_reports_the_example_of_the_docs() {
  local file
  file="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
# Lists the users, then the groups.
set -euo pipefail
curl https://api.example.com/v1
#
#
#
#
#
#
#
#
#
#
#
#
#
curl https://api.example.com/v1
SH
)"
  proof::reports hardcoded-uri "${file}"
  assert "${STDOUT}" contains "release.sh:18:6 note https://api.example.com/v1 is written again (first on line 4): make it a constant [hardcoded-uri]"
}

test_bashq_reports_a_base_url_repeated_with_other_paths() {
  local file
  # shellcheck disable=SC2016 # the script's expansions
  file="$(printf '%s\n' 'curl -O "https://x.io/dl/$v/app.tgz"' 'curl -O "https://x.io/dl/${w}.sig"' | proof::write s.sh)"
  proof::reports hardcoded-uri "${file}"
  assert "${STDOUT}" contains "s.sh:2:9 note https://x.io/dl/ is written again (first on line 1): make it a constant"
}

test_bashq_does_not_report_literal_urls_that_differ_in_their_path() {
  local file
  file="$(printf '%s\n' 'curl -O https://x.io/dl/app.tgz' 'curl -O https://x.io/dl/app.sig' | proof::write s.sh)"
  proof::silent hardcoded-uri "${file}"
}

test_bashq_reads_no_scheme_alone_no_heredoc_no_comment_and_no_copy_on_the_same_line() {
  local code file
  # shellcheck disable=SC2016 # the script's expansions
  for code in $'curl "http://$host/a"\ncurl "http://$host/b"' \
    $'cat <<EOF\nhttps://x.io/a\nEOF\ncat <<EOF\nhttps://x.io/a\nEOF' \
    $'# https://x.io/a\n# https://x.io/a' 'cp https://x.io/a https://x.io/a'; do
    file="$(printf '%s\n' "${code}" | proof::write s.sh)"
    echo "code: ${code}"
    proof::silent hardcoded-uri "${file}"
  done
}

test_bashq_reports_nothing_in_the_file_of_what_is_not_reported() {
  local file
  # shellcheck disable=SC2016 # the script's expansions
  file="$(proof::write download.sh <<'SH'
curl -O https://x.io/dl/app.tgz
curl -O https://x.io/dl/app.sig
curl "http://$host/a"
curl "http://$host/b"
cat <<EOF
https://x.io/a
EOF
cat <<EOF
https://x.io/a
EOF
# https://x.io/b
# https://x.io/b
cp https://x.io/c https://x.io/c
SH
)"
  proof::silent hardcoded-uri "${file}"
}

test_the_severity_is_note() {
  proof::check hardcoded-uri "${BAD}"
  assert "${STDOUT}" contains " note "
  assert "${STDOUT}" !contains " warning "
}

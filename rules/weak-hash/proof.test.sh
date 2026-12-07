#!/usr/bin/env bash
# Proof of weak-hash: two different files can have the same md5 digest, so
# md5sum -c passes on a file that is not the one published; sha256sum -c
# does not. shasum without -a is sha1.
#
# The two files start with the 128-byte blocks of Wang and Yu's md5
# collision (2004); md5 then stays equal whatever suffix both share. Not
# run: a sha1 collision. The public ones (SHAttered, 2017; Shambles, 2020)
# are files too large to write here, and making one takes days of GPUs.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

COLLISION_A=d131dd02c5e6eec4693d9a0698aff95c2fcab58712467eab4004583eb8fb7f8955ad340609f4b30283e488832571415a085125e8f7cdc99fd91dbdf280373c5bd8823e3156348f5bae6dacd436c919c6dd53e2b487da03fd02396306d248cda0e99f33420f577ee8ce54b67080a80d1ec69821bcb6a8839396f9652b6ff72a70
COLLISION_B=d131dd02c5e6eec4693d9a0698aff95c2fcab50712467eab4004583eb8fb7f8955ad340609f4b30283e4888325f1415a085125e8f7cdc99fd91dbd7280373c5bd8823e3156348f5bae6dacd436c919c6dd53e23487da03fd02396306d248cda0e99f33420f577ee8ce54b67080280d1ec69821bcb6a8839396f965ab6ff72a70

before_each() {
  BAD="$(proof::write install.sh <<'SH'
#!/usr/bin/env bash
# Downloads the tool and checks it.
set -euo pipefail

base="https://downloads.example.com/tool"
curl -fsSLO "${base}/tool.bin"
curl -fsSLO "${base}/tool.bin.md5"

md5sum -c tool.bin.md5
SH
)"
  FIXED="$(proof::write fixed/install.sh <<'SH'
#!/usr/bin/env bash
# Downloads the tool and checks it.
set -euo pipefail

base="https://downloads.example.com/tool"
curl -fsSLO "${base}/tool.bin"
curl -fsSLO "${base}/tool.bin.sha256"

sha256sum -c tool.bin.sha256
SH
)"
  cd "$(test::tmp_dir)"
  # The publisher's files, and the attacker's tool.bin.
  mkdir published attacker
  _weak::bytes "${COLLISION_A}" >published/tool.bin
  _weak::bytes "${COLLISION_B}" >attacker/tool.bin
  (cd published && md5sum tool.bin >tool.bin.md5 && sha256sum tool.bin >tool.bin.sha256)
}

# _weak::bytes <hex>: prints the bytes, then a suffix both files share.
_weak::bytes() {
  local hex="$1"
  printf "$(sed 's/../\\x&/g' <<<"${hex}")"
  printf '\n# tool 1.4\n'
}

# _weak::network <dir>: curl -O serves tool.bin from <dir>, the rest from
# published/.
_weak::network() {
  export TOOL_DIR="${PWD}/$1" PUBLISHED="${PWD}/published"
  mock curl <<'EOF'
name="${!#}"
name="${name##*/}"
if [[ "${name}" == tool.bin ]]; then cp "${TOOL_DIR}/${name}" .; else cp "${PUBLISHED}/${name}" .; fi
EOF
}

test_bashq_reports_md5sum_checking_a_download() {
  proof::reports weak-hash "${BAD}"
  assert "${STDOUT}" contains "install.sh:9:1 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature"
  proof::silent weak-hash "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports weak-hash "${file}"
  done <<'EOF'
sha1sum --check app.sha1
shasum -c app.sha1
shasum -a 1 -c app.sha1
curl -fsSLO https://example.com/app && md5 app
wget https://example.com/app && openssl dgst -sha1 app
curl -fsSLO https://example.com/app && openssl md5 app
EOF
}

test_bashq_reports_the_command_that_hashes_once_each() {
  local file
  file="$(printf '%s\n' 'sha1sum --check app.sha1' 'shasum -c app.sha1' 'shasum -a 1 -c app.sha1' \
    'curl -fsSLO https://example.com/app && md5 app' 'wget https://example.com/app && openssl dgst -sha1 app' \
    'curl -fsSLO https://example.com/app && openssl md5 app' | proof::write forms.sh)"
  proof::check weak-hash "${file}"
  assert "$(grep -c '\[weak-hash\]' <<<"${STDOUT}")" -eq 6
  assert "${STDOUT}" contains "forms.sh:2:1 warning sha1 is broken"
  assert "${STDOUT}" contains "forms.sh:4:40 warning md5 is broken"
  assert "${STDOUT}" contains "forms.sh:5:33 warning sha1 is broken"
  assert "${STDOUT}" contains "forms.sh:6:40 warning md5 is broken"
}

test_bashq_reports_the_local_md5_in_a_file_that_downloads() {
  local file
  file="$(printf '%s\n' 'curl -fsSLO https://example.com/app' 'sha256sum -c app.sha256' 'shasum -a 256 -c app.sha256' \
    'openssl dgst -sha256 app' '[[ "$(md5sum <app.conf)" == "$(cat app.conf.md5)" ]] || echo "app.conf was edited"' \
    | proof::write both.sh)"
  proof::check weak-hash "${file}"
  assert "$(grep -c '\[weak-hash\]' <<<"${STDOUT}")" -eq 1
  assert "${STDOUT}" contains "both.sh:5:7 warning md5 is broken"
}

test_bashq_does_not_report_a_local_change_or_sha256() {
  local file
  file="$(printf '%s\n' '[[ "$(md5sum <app.conf)" == "$(cat app.conf.md5)" ]] || echo "app.conf was edited"' \
    | proof::write local.sh)"
  proof::silent weak-hash "${file}"
  file="$(printf '%s\n' 'curl -fsSLO https://example.com/app' 'sha256sum -c app.sha256' 'shasum -a 256 -c app.sha256' \
    'openssl dgst -sha256 app' | proof::write sha256.sh)"
  proof::silent weak-hash "${file}"
}

test_two_different_files_have_the_same_md5() {
  capture cmp -s published/tool.bin attacker/tool.bin
  assert "${STATUS}" == 1
  assert "$(md5sum <published/tool.bin)" == "$(md5sum <attacker/tool.bin)"
  assert "$(md5sum <attacker/tool.bin | cut -d' ' -f1)" == "fd3e0a7ffabc79d0c9c01fb54ba37aad"
}

test_md5sum_c_passes_on_the_attackers_file() {
  _weak::network attacker
  capture bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "tool.bin: OK"
  capture cmp -s tool.bin published/tool.bin
  assert "${STATUS}" == 1
}

test_sha256sum_c_fails_on_the_attackers_file() {
  _weak::network attacker
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" == "tool.bin: FAILED"
}

test_sha256sum_c_passes_on_the_published_file() {
  _weak::network published
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "tool.bin: OK"
}

test_shasum_without_a_is_sha1() {
  proof::requires shasum
  assert "$(shasum <published/tool.bin | cut -d' ' -f1)" == "$(sha1sum <published/tool.bin | cut -d' ' -f1)"
  assert "$(shasum -a 1 <published/tool.bin | cut -d' ' -f1)" == "$(sha1sum <published/tool.bin | cut -d' ' -f1)"
}

#!/usr/bin/env bash
# Proof of weak-cipher: openssl enc without -pbkdf2 or -iter makes the key
# from one hash of the password and the salt; the ECB mode encrypts equal
# blocks the same way. -pbkdf2 -iter derives another key, silently.
#
# The key derivation checked is OpenSSL's since 1.1.0 (sha256; md5 before).
# Not run: decrypting DES, 3DES, RC4 or Blowfish without the key, which
# needs far more than the seconds a proof has.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Encrypts the nightly dump twice: one
# copy for the old restore script, one
# for the new one.
set -euo pipefail

dump="$1"
pass_file="$2"

# The old restore script reads
# triple DES.
openssl enc -des3 -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.des3"

# The new one reads AES.
openssl enc -aes-256-cbc -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.enc"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Encrypts the nightly dump.
set -euo pipefail

dump="$1"
pass_file="$2"

openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.enc"
SH
)"
  cd "$(test::tmp_dir)"
  proof::requires openssl
  echo "INSERT INTO users VALUES ('ada');" >dump.sql
  echo "hunter2" >pass
}

test_bashq_reports_des3_and_the_old_key_derivation() {
  proof::reports weak-cipher "${BAD}"
  assert "${STDOUT}" contains "backup.sh:12:13 error des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg"
  assert "$(grep -c '\[weak-cipher\]' <<<"${STDOUT}")" -eq 2
  assert "${STDOUT}" contains "backup.sh:15:1 error openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000"
  proof::silent weak-cipher "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports weak-cipher "${file}"
  done <<'EOF'
openssl enc -des -pbkdf2 -in a -out b
openssl enc -des-ede3-cbc -pbkdf2 -in a -out b
openssl rc4 -in a -out b
openssl enc -bf -pbkdf2 -in a -out b
openssl enc -aes-128-ecb -pbkdf2 -in a -out b
openssl genrsa -des3 -out key.pem 4096
EOF
}

test_bashq_names_the_broken_cipher_where_it_is_given() {
  local file
  file="$(printf '%s\n' 'openssl enc -des -pbkdf2 -in a -out b' 'openssl enc -des-ede3-cbc -pbkdf2 -in a -out b' \
    'openssl rc4 -in a -out b' 'openssl enc -bf -pbkdf2 -in a -out b' 'openssl enc -aes-128-ecb -pbkdf2 -in a -out b' \
    'openssl genrsa -des3 -out key.pem 4096' | proof::write forms.sh)"
  proof::check weak-cipher "${file}"
  assert "$(grep -c '\[weak-cipher\]' <<<"${STDOUT}")" -eq 6
  assert "${STDOUT}" contains "forms.sh:1:13 error des is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg"
  assert "${STDOUT}" contains "forms.sh:2:13 error des-ede3-cbc is a broken cipher"
  assert "${STDOUT}" contains "forms.sh:3:9 error rc4 is a broken cipher"
  assert "${STDOUT}" contains "forms.sh:4:13 error bf is a broken cipher"
  assert "${STDOUT}" contains "forms.sh:5:13 error aes-128-ecb is a broken cipher"
  assert "${STDOUT}" contains "forms.sh:6:16 error des3 is a broken cipher"
}

test_bashq_does_not_report_a_raw_key_or_base64() {
  local file
  file="$(printf '%s\n' 'openssl enc -aes-256-cbc -pbkdf2 -in a -out b' \
    'openssl enc -aes-256-cbc -K "${key}" -iv "${iv}" -in a -out b' 'openssl enc -base64 -in a -out b' | proof::write silent.sh)"
  proof::silent weak-cipher "${file}"
}

test_the_key_is_one_sha256_of_the_password_and_the_salt() {
  capture openssl enc -aes-256-cbc -pass pass:hunter2 -S 0102030405060708 -P
  assert "${STDOUT}" contains "key=$(printf 'hunter2\x01\x02\x03\x04\x05\x06\x07\x08' | sha256sum | cut -d' ' -f1 | tr a-f A-F)"
}

test_openssl_warns_about_the_old_key_derivation_of_both_commands() {
  capture bash "${BAD}" dump.sql pass
  assert "${STATUS}" == 0
  assert "$(grep -c 'deprecated key derivation used' <<<"${STDERR}")" -eq 2
}

test_pbkdf2_derives_another_key_without_a_warning() {
  capture openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -pass pass:hunter2 -S 0102030405060708 -P
  assert "${STDOUT}" !contains "key=$(printf 'hunter2\x01\x02\x03\x04\x05\x06\x07\x08' | sha256sum | cut -d' ' -f1 | tr a-f A-F)"
  capture bash "${FIXED}" dump.sql pass
  assert "${STATUS}" == 0
  assert "${STDERR}" empty
  assert "$(openssl enc -d -aes-256-cbc -pbkdf2 -iter 600000 -pass file:pass -in dump.sql.enc)" == "INSERT INTO users VALUES ('ada');"
}

test_ecb_encrypts_equal_blocks_the_same_way() {
  local key=000102030405060708090a0b0c0d0e0f
  capture bash -c 'printf "%032d" 0 | openssl enc -aes-128-ecb -K "$1" -nopad | od -An -tx1 -v -w16' _ "${key}"
  assert "$(sed -n 1p <<<"${STDOUT}")" == "$(sed -n 2p <<<"${STDOUT}")"
  capture bash -c 'printf "%032d" 0 | openssl enc -aes-128-cbc -K "$1" -iv "$1" -nopad | od -An -tx1 -v -w16' _ "${key}"
  assert "$(sed -n 1p <<<"${STDOUT}")" != "$(sed -n 2p <<<"${STDOUT}")"
}

test_a_raw_key_is_used_as_it_is_without_a_warning() {
  local key=000102030405060708090a0b0c0d0e0f
  capture openssl enc -aes-128-cbc -K "${key}" -iv "${key}" -in dump.sql -out dump.enc
  assert "${STATUS}" == 0
  assert "${STDERR}" empty
}

test_enc_base64_alone_only_encodes() {
  capture openssl enc -base64 -in dump.sql
  assert "${STDOUT}" == "$(base64 <dump.sql)"
  assert "$(base64 -d <<<"${STDOUT}")" == "INSERT INTO users VALUES ('ada');"
}

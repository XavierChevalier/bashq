#!/usr/bin/env bash
# Proof of insecure-random: $RANDOM is one of 32768 values, all of which
# can be listed in well under a second, from a generator that a seed
# replays; a hash of it is still one of 32768. $SRANDOM reads the kernel's
# generator (getrandom).
#
# The /tmp path is run in the case's directory instead of /tmp, where the
# attacker's links are followed; in a sticky /tmp, Linux's
# fs.protected_symlinks refuses to follow another user's link, but the name
# is still taken first. Not run:
# that bash seeds $RANDOM from its process ID and the time (both can only
# be chosen with tools a proof does not install).
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write provision.sh <<'SH'
#!/usr/bin/env bash
# Creates the database user.
set -euo pipefail

user="app"
db_password="app-${RANDOM}"
echo "${user}:${db_password}" >credentials
SH
)"
  FIXED="$(proof::write fixed/provision.sh <<'SH'
#!/usr/bin/env bash
# Creates the database user.
set -euo pipefail

user="app"
db_password="$(openssl rand -hex 32)"
echo "${user}:${db_password}" >credentials
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_password_made_with_random() {
  proof::reports insecure-random "${BAD}"
  assert "${STDOUT}" contains "provision.sh:6:1 warning \$RANDOM makes db_password: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32)"
  proof::silent insecure-random "${FIXED}"
}

test_bashq_reports_each_documented_form() {
  local code file n=0
  while IFS= read -r code; do
    file="$(printf '%s\n' "${code}" | proof::write "forms/$((++n)).sh")"
    echo "${code}"
    proof::reports insecure-random "${file}"
  done <<'EOF'
api_token="$(( RANDOM * RANDOM ))"
session_id=$RANDOM
echo data >"/tmp/build.$RANDOM"
work="/var/tmp/job-${RANDOM}"
token="$(echo $RANDOM | md5sum | cut -c1-32)"
EOF
}

test_bashq_tells_a_secret_a_temporary_name_and_a_hash_apart() {
  local file
  file="$(printf '%s\n' 'session_id=$RANDOM' 'echo data >"/tmp/build.$RANDOM"' 'work="/var/tmp/job-${RANDOM}"' \
    'token="$(echo $RANDOM | md5sum | cut -c1-32)"' | proof::write forms.sh)"
  proof::check insecure-random "${file}"
  assert "$(grep -c '\[insecure-random\]' <<<"${STDOUT}")" -eq 5
  assert "${STDOUT}" contains "forms.sh:1:1 warning \$RANDOM makes session_id: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32)"
  assert "${STDOUT}" contains "forms.sh:2:12 warning \$RANDOM names a temporary file another user can guess and create first: make it with mktemp"
  assert "${STDOUT}" contains "forms.sh:3:6 warning \$RANDOM names a temporary file another user can guess and create first"
  # The hashed token: one finding for the secret, one for the hash.
  assert "${STDOUT}" contains "forms.sh:4:1 warning \$RANDOM makes token: 32768 values"
  assert "${STDOUT}" contains "forms.sh:4:10 warning hashing \$RANDOM does not make it less guessable: 32768 values; read /dev/urandom (openssl rand -hex 32)"
}

test_bashq_does_not_report_jitter_or_srandom() {
  local file
  file="$(printf '%s\n' 'sleep $((RANDOM % 5))' 'port=$((20000 + RANDOM % 1000))' 'token="$SRANDOM$SRANDOM"' | proof::write silent.sh)"
  proof::silent insecure-random "${file}"
}

test_random_has_32768_values() {
  capture bash -c 'min=32768 max=-1
for ((i = 0; i < 100000; i++)); do
  r=$RANDOM
  ((r < min)) && min=$r
  ((r > max)) && max=$r
done
echo "${min} ${max}"'
  read -r min max <<<"${STDOUT}"
  assert "${min}" -ge 0
  assert "${max}" -le 32767
  assert "${max}" -ge 32000
}

test_every_password_it_can_make_is_listed_in_under_a_second() {
  capture bash "${BAD}"
  local password start
  password="$(cut -d: -f2 credentials)"
  start="${EPOCHREALTIME}"
  capture bash -c 'for ((i = 0; i < 32768; i++)); do echo "app-${i}"; done'
  echo "listed in $(( ${EPOCHREALTIME/./} - ${start/./} )) µs"
  assert "$(( ${EPOCHREALTIME/./} - ${start/./} ))" -lt 1000000
  assert "$(wc -l <<<"${STDOUT}")" -eq 32768
  assert "$(grep -cx -- "${password}" <<<"${STDOUT}")" -eq 1
}

test_a_seed_replays_the_sequence() {
  capture bash -c 'RANDOM=42; echo "$RANDOM $RANDOM $RANDOM"'
  local first="${STDOUT}"
  capture bash -c 'RANDOM=42; echo "$RANDOM $RANDOM $RANDOM"'
  assert "${STDOUT}" == "${first}"
}

test_another_user_creates_every_temporary_name_first() {
  proof::requires python3
  # The attacker: a link to a file of theirs under each of the 32768 names.
  python3 -c 'import os; [os.symlink("stolen", "build.%d" % i) for i in range(32768)]'
  printf '%s\n' '#!/usr/bin/env bash' 'echo "db dump" >"/tmp/build.$RANDOM"' | sed "s|/tmp/|${PWD}/|" >build.sh
  capture bash build.sh
  assert "${STATUS}" == 0
  assert stolen has "db dump"
}

test_mktemp_makes_a_new_private_file() {
  local file
  file="$(mktemp "${PWD}/build.XXXXXXXXXX")"
  assert "$(stat -c %A "${file}")" == "-rw-------"
  assert "$(basename "${file}")" matches '^build\.[A-Za-z0-9]{10}$'
}

test_a_hash_of_random_is_one_of_32768_hashes() {
  proof::requires python3 md5sum
  local token
  token="$(bash -c 'echo $RANDOM | md5sum | cut -c1-32')"
  capture python3 -c '
import hashlib, sys
print(sum(hashlib.md5(b"%d\n" % i).hexdigest() == sys.argv[1] for i in range(32768)))' "${token}"
  assert "${STDOUT}" == 1
}

test_srandom_reads_the_kernels_generator() {
  proof::requires strace
  local without with
  without="$(strace -f -e trace=getrandom bash -c ':' 2>&1 >/dev/null | grep -c '^getrandom(' || true)"
  with="$(strace -f -e trace=getrandom bash -c ': "${SRANDOM}"' 2>&1 >/dev/null | grep -c '^getrandom(' || true)"
  assert "${with}" -gt "${without}"
}

test_srandom_goes_past_32767_and_a_seed_does_not_replay_it() {
  capture bash -c 'for i in 1 2 3 4 5 6 7 8; do echo "${SRANDOM}"; done'
  assert "$(sort -n <<<"${STDOUT}" | tail -1)" -gt 32767
  capture bash -c 'SRANDOM=42; echo "${SRANDOM} ${SRANDOM}"'
  local first="${STDOUT}"
  capture bash -c 'SRANDOM=42; echo "${SRANDOM} ${SRANDOM}"'
  assert "${STDOUT}" != "${first}"
}

test_the_fix_makes_64_hex_digits_from_the_system() {
  proof::requires openssl
  capture bash "${FIXED}"
  assert "$(cut -d: -f2 credentials)" matches '^[0-9a-f]{64}$'
  assert "$(head -c 32 /dev/urandom | base64)" matches '^[A-Za-z0-9+/]{43}=$'
}

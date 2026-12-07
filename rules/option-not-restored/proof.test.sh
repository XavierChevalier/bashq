#!/usr/bin/env bash
# Proof of option-not-restored: shell options are global, so an option a
# function changes stays changed for its callers and the rest of the
# script. local - restores the options of set when the function returns,
# not those of shopt. The probe's curl asks a closed port of 127.0.0.1.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib/net.sh <<'SH'
net::probe() {
  set +e
  curl -fsS --max-time 5 "$1" >/dev/null
  echo "probe: $?"
}
SH
)"
  FIXED="$(proof::write fixed/lib/net.sh <<'SH'
net::probe() {
  local -
  set +e
  curl -fsS --max-time 5 "$1" >/dev/null
  echo "probe: $?"
}
SH
)"
  MAIN="$(proof::write main.sh <<'SH'
#!/usr/bin/env bash
set -e
source "$1"
net::probe http://127.0.0.1:1/
false
echo "carried on after false"
SH
)"
  cd "$(test::tmp_dir)"
  # The probe asks a closed port of 127.0.0.1, with no proxy in the way.
  unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
}

test_bashq_reports_set_plus_e_not_undone() {
  proof::reports option-not-restored "${BAD}"
  assert "${STDOUT}" contains "set +e in net::probe is not undone"
  proof::silent option-not-restored "${FIXED}"
}

test_set_plus_e_in_a_function_leaves_errexit_off_for_the_caller() {
  proof::requires curl
  capture bash "${MAIN}" "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'probe: 7\ncarried on after false'
}

test_local_dash_turns_errexit_back_on_when_the_function_returns() {
  proof::requires curl
  capture bash "${MAIN}" "${FIXED}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" == "probe: 7"
}

test_the_strict_mode_turned_off_no_longer_stops_the_script() {
  capture bash -c 'set -euo pipefail; f() { '"$1"'; }; f; '"$2"'; echo "carried on"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "carried on"
  capture bash -c 'set -euo pipefail; f() { local -; '"$1"'; }; f; '"$2"'; echo "carried on"'
  assert "${STATUS}" != 0
  assert "${STDOUT}" !contains "carried on"
}
test::cases test_the_strict_mode_turned_off_no_longer_stops_the_script <<'EOF'
"set +e"            false
"set +u"            'echo "$undefined_var"'
"set +o pipefail"   'false | true'
EOF

test_set_x_in_a_function_traces_the_callers_secrets() {
  capture bash -c 'f() { set -x; }; token=s3cr3t; f; curl_token=$token'
  assert "${STDERR}" contains "curl_token=s3cr3t"
  capture bash -c 'f() { local -; set -x; }; token=s3cr3t; f; curl_token=$token'
  assert "${STDERR}" !contains "s3cr3t"
}

test_nullglob_left_on_makes_ls_list_the_whole_directory() {
  touch app.log notes.md
  capture bash -c 'f() { shopt -s nullglob; }; f; ls *.txt'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'app.log\nnotes.md'
  capture bash -c 'ls *.txt'
  assert "${STATUS}" == 2
  assert "${STDOUT}" empty
}

test_local_dash_does_not_restore_shopt() {
  capture bash -c 'f() { local -; shopt -s nullglob; set -f; }; f; shopt -q nullglob && echo "nullglob on"; [[ $- == *f* ]] || echo "noglob off"'
  assert "${STDOUT}" == $'nullglob on\nnoglob off'
}

test_the_fixes_for_shopt_leave_nullglob_off() {
  local file
  file="$(proof::write logs.sh <<'SH'
#!/usr/bin/env bash
count_logs() (
  shopt -s nullglob
  local logs=(*.log)
  echo "${#logs[@]}"
)

compress_logs() {
  local had_nullglob=0 log
  shopt -q nullglob && had_nullglob=1
  shopt -s nullglob
  for log in /var/log/app/*.log; do gzip "$log"; done
  ((had_nullglob)) || shopt -u nullglob
}
SH
)"
  proof::silent option-not-restored "${file}"
  sed -i 's|/var/log/app/|./|' "${file}"
  touch a.log b.log
  capture bash -c 'source "$1"; count_logs; shopt -q nullglob || echo "off after count_logs"
    compress_logs; shopt -q nullglob || echo "off after compress_logs"; ls' _ "${file}"
  assert "${STDOUT}" == $'2\noff after count_logs\noff after compress_logs\na.log.gz\nb.log.gz'
}

test_a_function_called_only_in_a_subshell_cannot_leak() {
  local file
  file="$(proof::write list.sh <<'SH'
#!/usr/bin/env bash
list_logs() {
  shopt -s nullglob
  echo *.log
}
logs=$(list_logs)
shopt -q nullglob || echo "nullglob still off"
SH
)"
  proof::silent option-not-restored "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == "nullglob still off"
}

test_each_bashx_case_runs_in_a_subshell_of_its_own() {
  local file
  file="$(proof::write cases.test.sh <<'SH'
#!/usr/bin/env bash
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
test_turns_errexit_off() { set +e; shopt -s nullglob; }
test_finds_errexit_on() {
  [[ $- == *e* ]] || exit 1
  ! shopt -q nullglob || exit 1
}
SH
)"
  proof::silent option-not-restored "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "All 2 tests passed"
}

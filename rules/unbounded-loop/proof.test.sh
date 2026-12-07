#!/usr/bin/env bash
# Proof of unbounded-loop: a while or until loop whose condition is a
# constant (true, :, (( 1 )), until false, while ! false, until ! true) never
# ends through it; only a break, a return or an exit gets out. Waiting for a
# service that does not come back then hangs for ever, while the bounded loop
# gives up.
#
# The service is a closed port on 127.0.0.1 (down) or a local python3 HTTP
# server (up); sleep is mocked so that 30 tries take no time.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write deploy.sh <<'SH'
#!/usr/bin/env bash
wait_up() {
  local url="$1"
  while true; do
    curl -fs -o /dev/null "$url" && break
    sleep 2
  done
  echo "up: $url"
}
wait_up "$1"
SH
)"
  FIXED="$(proof::write fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
wait_up() {
  local url="$1" tries=0
  until curl -fs -o /dev/null "$url"; do
    tries=$((tries + 1))
    ((tries < 30)) || { echo "gave up on $url" >&2; return 1; }
    sleep 2
  done
  echo "up: $url"
}
wait_up "$1"
SH
)"
  cd "$(test::tmp_dir)"
}

after_each() {
  [[ -z "${SERVER_PID:-}" ]] || kill "${SERVER_PID}"
}

# _free_port: prints a TCP port of 127.0.0.1 that nothing listens on.
_free_port() {
  python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])'
}

# _await_server <port>: waits up to 5 s for a server on 127.0.0.1:<port>.
_await_server() {
  local i
  for ((i = 0; i < 100; i++)); do
    curl -fsS -o /dev/null "http://127.0.0.1:$1/" 2>/dev/null && return 0
    sleep 0.05
  done
  return 1
}

test_bashq_reports_the_constant_conditions() {
  local cond file
  for cond in 'while true' 'while :' 'while (( 1 ))' 'until false' 'while ! false' 'until ! true'; do
    file="$(printf '#!/usr/bin/env bash\n%s; do\n  break\ndone\n' "${cond}" | proof::write "${cond//[^a-z]/_}.sh")"
    echo "condition: ${cond}"
    proof::reports unbounded-loop "${file}"
  done
  proof::reports unbounded-loop "${BAD}"
  proof::silent unbounded-loop "${FIXED}"
}

test_bashq_reports_each_loop_of_one_file_at_its_line() {
  local file line
  file="$(proof::write loops.sh <<'SH'
#!/usr/bin/env bash
while true; do break; done
while :; do break; done
while (( 1 )); do break; done
until false; do break; done
while ! false; do break; done
until ! true; do break; done
SH
)"
  proof::check unbounded-loop "${file}"
  assert "$(grep -c '\[unbounded-loop\]' <<<"${STDOUT}")" == 6
  for line in 2 3 4 5 6 7; do
    assert "${STDOUT}" contains "loops.sh:${line}:1 "
  done
}

test_bashq_reports_a_loop_even_with_a_counter_and_a_break_inside() {
  proof::reports unbounded-loop "$(proof::write counter.sh <<'SH'
#!/usr/bin/env bash
n=0
while true; do
  n=$((n + 1))
  ((n < 10)) || break
done
SH
)"
}

test_bashq_reports_neither_bounds_nor_the_words_in_text() {
  local file
  file="$(proof::write bounds.sh <<'SH'
#!/usr/bin/env bash
printf 'a\nb\n' >list
n=0
while read -r line; do n=$((n + 1)); done <list
echo "lines: $n"
i=0
while [[ $i -lt 3 ]]; do i=$((i + 1)); done
echo "i: $i"
until false && true; do break; done
echo "while true; do :; done"
cat <<'EOF'
while true; do :; done
EOF
# while true; do :; done
SH
)"
  proof::silent unbounded-loop "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == $'lines: 2\ni: 3\nwhile true; do :; done\nwhile true; do :; done'
}

test_a_constant_condition_never_ends_the_loop() {
  local cond
  for cond in 'while true' 'while :' 'while (( 1 ))' 'until false' 'while ! false' 'until ! true'; do
    # The condition is checked 1000 times; only the break gets out.
    capture bash -c "n=0; ${cond}; do n=\$((n + 1)); ((n < 1000)) || break; done; echo \$n"
    echo "condition: ${cond}"
    assert "${STDOUT}" == 1000
  done
}

test_only_a_break_a_return_or_an_exit_gets_out() {
  capture bash -c 'while true; do break; done; echo after break'
  assert "${STDOUT}" == "after break"
  capture bash -c 'f() { while :; do return 3; done; }; f; echo "after return $?"'
  assert "${STDOUT}" == "after return 3"
  capture bash -c 'until false; do exit 4; done; echo never'
  assert "${STATUS}" == 4
  assert "${STDOUT}" empty
}

test_a_condition_that_changes_ends_the_loop_by_itself() {
  capture bash -c 'i=0; while [[ $i -lt 3 ]]; do i=$((i + 1)); done; echo "$i"'
  assert "${STDOUT}" == 3
  capture bash -c 'n=0; while read -r line; do n=$((n + 1)); done < <(printf "a\nb\n"); echo "$n"'
  assert "${STDOUT}" == 2
}

test_the_unbounded_wait_hangs_while_the_service_is_down() {
  proof::requires curl python3 timeout
  mock sleep
  capture timeout 1 bash "${BAD}" "http://127.0.0.1:$(_free_port)/"
  assert "${STATUS}" == 124 # still looping when timeout killed it
  assert "$(mock::count sleep)" -gt 30
}

test_the_bounded_wait_gives_up_after_30_tries() {
  proof::requires curl python3
  local url
  url="http://127.0.0.1:$(_free_port)/"
  mock sleep
  capture bash "${FIXED}" "${url}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "gave up on ${url}"
  assert "${STDOUT}" empty
  assert "$(mock::count sleep)" == 29 # 30 tries, a pause between each
}

test_both_waits_end_at_once_when_the_service_is_up() {
  proof::requires curl python3
  local port url
  port="$(_free_port)"
  python3 -m http.server --bind 127.0.0.1 "${port}" >/dev/null 2>&1 &
  SERVER_PID=$!
  _await_server "${port}"
  url="http://127.0.0.1:${port}/"
  mock sleep
  capture bash "${BAD}" "${url}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "up: ${url}"
  capture bash "${FIXED}" "${url}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "up: ${url}"
  assert "$(mock::count sleep)" == 0
}

#!/usr/bin/env bash
# Proof of retry-without-backoff: a retry loop with a literal sleep waits
# the same time before every try, so the tries keep coming at the same pace
# however long the service fails; the fix's wait doubles with each try.
#
# That a fixed pace keeps a struggling service down is about the service,
# not about bash: it is not run. The cases run the loops with a curl that
# always fails and a sleep that only records how long it was asked to wait,
# so they take no time and need no network.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write deploy-check.sh <<'SH'
#!/usr/bin/env bash
# Waits for the new version to answer.
url="${1:?usage: deploy-check.sh <url>}"
for attempt in 1 2 3 4 5; do
  echo "try ${attempt}"
  curl -fsS --max-time 10 "${url}" && break
  sleep 2
done
SH
)"
  FIXED="$(proof::write fixed/deploy-check.sh <<'SH'
#!/usr/bin/env bash
# Waits for the new version to answer.
url="${1:?usage: deploy-check.sh <url>}"
for attempt in 1 2 3 4 5; do
  echo "try ${attempt}"
  curl -fsS --max-time 10 "${url}" && break
  sleep $((2 ** attempt))
done
SH
)"
  # A curl that fails, as against a service that is down, and a sleep that
  # writes its duration to waits.log instead of waiting.
  local bin
  bin="$(test::tmp_dir)"
  printf '#!/bin/sh\nexit 7\n' >"${bin}/curl"
  printf '#!/bin/sh\necho "$1" >>"%s/waits.log"\n' "${bin}" >"${bin}/sleep"
  chmod +x "${bin}/curl" "${bin}/sleep"
  PATH="${bin}:${PATH}"
  WAITS="${bin}/waits.log"
}

test_bashq_reports_the_constant_sleep() {
  proof::check retry-without-backoff "${BAD}"
  assert "${STDOUT}" contains "deploy-check.sh:7:3 note retry waits a constant 2 between tries"
  proof::silent retry-without-backoff "${FIXED}"
}

test_the_constant_sleep_waits_the_same_before_every_try() {
  capture bash "${BAD}" http://127.0.0.1:1/health
  assert "${STDOUT}" contains "try 5"
  assert "$(paste -sd ' ' "${WAITS}")" == "2 2 2 2 2"
}

test_the_backoff_doubles_the_wait_after_each_try() {
  capture bash "${FIXED}" http://127.0.0.1:1/health
  assert "${STDOUT}" contains "try 5"
  assert "$(paste -sd ' ' "${WAITS}")" == "2 4 8 16 32"
}

test_an_until_loop_retries_at_the_same_pace_too() {
  SCRIPT="$(proof::write until.sh <<'SH'
#!/usr/bin/env bash
tries=0
until curl -fsS "${1:?usage: until.sh <url>}"; do
  tries=$((tries + 1))
  (( tries < 3 )) || exit 1
  sleep 0.5
done
SH
)"
  proof::check retry-without-backoff "${SCRIPT}"
  assert "${STDOUT}" contains "until.sh:6:3 note retry waits a constant 0.5 between tries"
  capture bash "${SCRIPT}" http://127.0.0.1:1/health
  assert "${STATUS}" == 1
  assert "$(paste -sd ' ' "${WAITS}")" == "0.5 0.5"
}

test_a_loop_that_paces_or_polls_is_not_a_retry() {
  SCRIPT="$(proof::write pace.sh <<'SH'
#!/usr/bin/env bash
i=0
while [[ ${i} -lt 3 ]]; do
  curl -fsS "${1:?usage: pace.sh <url>}" || true
  i=$((i + 1))
  sleep 1
done
until [[ -f ready ]]; do
  sleep 1
  touch ready
done
SH
)"
  proof::silent retry-without-backoff "${SCRIPT}"
  # The first loop runs its three rounds whatever curl does: it does not
  # stop on success, it paces.
  cd "${SCRIPT%/*}"
  capture bash "${SCRIPT}" http://127.0.0.1:1/health
  assert "${STATUS}" == 0
  assert "$(paste -sd ' ' "${WAITS}")" == "1 1 1 1"
}

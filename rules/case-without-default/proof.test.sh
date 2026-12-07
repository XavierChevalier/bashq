#!/usr/bin/env bash
# Proof of case-without-default: a case on an argument with no *) branch
# lets a value it does not expect, a typo, pass with no message and status
# 0. A * pattern, alone or among others, matches any value; a quoted '*'
# only matches a star.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Starts or stops the backup service: backup.sh start|stop.
start() { echo "started"; }
stop() { echo "stopped"; }

case "$1" in
  start) start ;;
  stop) stop ;;
esac
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Starts or stops the backup service: backup.sh start|stop.
start() { echo "started"; }
stop() { echo "stopped"; }

case "$1" in
  start) start ;;
  stop) stop ;;
  *) echo "unknown command: $1" >&2; exit 2 ;;
esac
SH
)"
}

test_bashq_reports_the_case_without_default() {
  proof::reports case-without-default "${BAD}"
  assert "${STDOUT}" contains "backup.sh:6:1 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]"
  proof::silent case-without-default "${FIXED}"
}

test_a_typo_passes_silently() {
  capture bash "${BAD}" stpo
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
  assert "${STDERR}" empty
}

test_the_default_branch_rejects_the_typo() {
  capture bash "${FIXED}" stpo
  assert "${STATUS}" == 2
  assert "${STDERR}" == "unknown command: stpo"
  capture bash "${FIXED}" stop
  assert "${STDOUT}" == "stopped"
}

test_a_star_among_other_patterns_matches_anything() {
  local among
  among="$(proof::write among.sh <<'SH'
#!/usr/bin/env bash
case $1 in
  start) echo "started" ;;
  help|*) echo "usage: among.sh start" >&2; exit 2 ;;
esac
SH
)"
  proof::silent case-without-default "${among}"
  capture bash "${among}" stpo
  assert "${STATUS}" == 2
  assert "${STDERR}" == "usage: among.sh start"
}

test_a_quoted_star_matches_only_a_star() {
  local quoted
  quoted="$(proof::write quoted.sh <<'SH'
#!/usr/bin/env bash
case $1 in
  start) echo "started" ;;
  '*') echo "a star" ;;
esac
SH
)"
  proof::reports case-without-default "${quoted}"
  assert "${STDOUT}" contains "quoted.sh:2:1 warning case on an argument with no *) branch"
  capture bash "${quoted}" stpo
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
  capture bash "${quoted}" '*'
  assert "${STDOUT}" == "a star"
}

test_a_case_on_another_variable_zero_or_a_command_is_not_reported() {
  local others
  others="$(proof::write others.sh <<'SH'
#!/usr/bin/env bash
kind() { echo "file"; }
mode=fast
case $mode in
  fast) echo "fast" ;;
esac
case $0 in
  others.sh) echo "script" ;;
esac
case $(kind "$1") in
  file) echo "a file" ;;
esac
SH
)"
  proof::silent case-without-default "${others}"
}

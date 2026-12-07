#!/usr/bin/env bash
# Proof of err-trap-without-errtrace: without errtrace (set -E), bash does
# not run the ERR trap inside functions, command substitutions and
# subshells. Under set -e a failure in a function stops the script and the
# handler never runs; a failure in ( … ) or in a loop at the end of a pipe
# runs it after, with the line and command of the subshell or pipeline;
# without set -e the failure is lost unless it is the last command. With
# set -E the handler runs where the command fails.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

HANDLER='trap '\''echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2'\'' ERR'

before_each() {
  BAD="$(proof::write deploy.sh <<SH
#!/usr/bin/env bash
set -euo pipefail
${HANDLER}
deploy() {
  false
  echo "deployed"
}
deploy
SH
)"
  FIXED="$(proof::write fixed/deploy.sh <<SH
#!/usr/bin/env bash
set -Eeuo pipefail
${HANDLER}
deploy() {
  false
  echo "deployed"
}
deploy
SH
)"
}

# _run <options> <body>: runs bash with the options, the handler on line 2
# and the body from line 3; the handler prints on stdout, with the body.
_run() {
  capture bash -c "set $1
${HANDLER/ >&2/}
$2"
}

# A body after the handler where errtrace changes something: a subshell,
# a loop at the end of a pipe, a function, a substitution nobody reads.
test_bashq_reports_the_trap_before() {
  local script
  script="$(proof::write "$1.sh" <<SH
#!/usr/bin/env bash
${HANDLER}
$(printf '%b' "$2")
SH
)"
  proof::check err-trap-without-errtrace "${script}"
  assert "${STDOUT}" contains "$1.sh:2:1 warning trap … ERR without set -E"
}
test::cases test_bashq_reports_the_trap_before <<'EOF'
subshell '(\n  false\n  echo "after"\n)'
pipe     'echo x | while read -r line; do\n  false\ndone'
middle   'f() {\n  false\n  echo "after"\n}\nf'
subst    'echo "[$(false)]"\nf() { local v=$(false); echo "[${v}]"; }\nf'
EOF

test_bashq_reports_the_err_trap_without_errtrace() {
  proof::check err-trap-without-errtrace "${BAD}"
  assert "${STDOUT}" contains "deploy.sh:3:1 warning trap … ERR without set -E does not fire inside functions"
  proof::silent err-trap-without-errtrace "${FIXED}"
}

test_under_set_e_a_failure_in_a_function_stops_the_script_without_the_handler() {
  capture bash "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
  assert "${STDERR}" empty
}

test_with_set_E_the_handler_runs_where_the_command_fails() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 1
  assert "${STDERR}" == "error on line 5: false"
}

test_under_set_e_a_subshell_runs_the_handler_after_with_its_own_line_and_command() {
  _run -e '(
  false
  echo "after"
)'
  assert "${STATUS}" == 1
  assert "${STDOUT}" == "error on line 6: ( false; echo \"after\" )"
  _run -eE '(
  false
  echo "after"
)'
  # The handler runs at the false, in the subshell, then for the subshell.
  assert "${STDOUT}" == "error on line 4: false
error on line 6: ( false; echo \"after\" )"
}

test_under_set_e_a_loop_at_the_end_of_a_pipe_runs_it_with_the_pipeline() {
  _run -e 'echo x | while read -r line; do
  false
done'
  assert "${STATUS}" == 1
  assert "${STDOUT}" == "error on line 3: echo x"
  _run -eE 'echo x | while read -r line; do
  false
done'
  assert "${STDOUT}" == "error on line 4: false
error on line 3: echo x"
}

test_without_set_e_a_failure_in_the_middle_of_a_function_is_lost() {
  _run +e 'f() {
  false
  echo "after"
}
f'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "after"
  _run -E 'f() {
  false
  echo "after"
}
f'
  assert "${STDOUT}" == "error on line 4: false
after"
}

test_without_set_e_the_last_command_runs_it_once_at_the_call() {
  _run +e 'f() {
  echo "before"
  false
}
f'
  assert "${STDOUT}" == "before
error on line 7: false"
}

test_a_failure_in_a_substitution_nobody_reads_never_runs_it() {
  _run +e 'echo "[$(false)]"
f() { local v=$(false); echo "[${v}]"; }
f'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "[]
[]"
  # With errtrace, the handler runs in the substitution (and prints into it).
  _run -E 'echo "[$(false)]"
f() { local v=$(false); echo "[${v}]"; }
f'
  assert "${STDOUT}" == "[error on line 3: false]
[error on line 4: false]"
}

test_a_condition_runs_no_err_trap_errtrace_or_not() {
  _run -E 'if false; then :; fi
false || true
while false; do :; done
echo "end"'
  assert "${STDOUT}" == "end"
}

test_an_assignment_or_a_subshell_of_one_command_fails_on_its_own_line() {
  _run +e 'x=$(false)
( cd /nonexistent 2>/dev/null && make )'
  assert "${STDOUT}" == "error on line 3: x=\$(false)
error on line 4: ( cd /nonexistent 2> /dev/null && make )"
  SCRIPT="$(proof::write one.sh <<SH
#!/usr/bin/env bash
${HANDLER}
x=\$(false)
( cd /nonexistent 2>/dev/null && make )
base=\$(basename "\$0")
SH
)"
  proof::silent err-trap-without-errtrace "${SCRIPT}"
}

test_errtrace_is_an_option_of_bash_not_of_sh() {
  proof::requires dash
  # dash has no ERR trap, and no errtrace (its -E is emacs mode).
  capture dash -c "trap 'echo failed' ERR"
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "ERR: bad trap"
  capture dash -c 'set -o errtrace'
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "Illegal option -o errtrace"
  SCRIPT="$(proof::write sh.sh <<'SH'
#!/bin/sh
trap 'echo failed' ERR
f() { false; }
f
SH
)"
  proof::silent err-trap-without-errtrace "${SCRIPT}"
}

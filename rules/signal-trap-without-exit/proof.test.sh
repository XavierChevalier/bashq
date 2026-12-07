#!/usr/bin/env bash
# Proof of signal-trap-without-exit: once INT or TERM has a handler, the
# signal no longer kills the script: bash runs the handler and goes on.
# With trap cleanup EXIT INT TERM, the signal removes the work directory,
# the script carries on without it, runs the cleanup again at the end and
# exits 0. Trapped on EXIT only, the cleanup runs once and the script dies
# of the signal: 130 for INT, 143 for TERM, 129 for HUP.
#
# Ctrl-C sends INT to the whole foreground process group. A command run in
# the background of a script that has no job control ignores INT, so the
# case of a signal that interrupts a running command sends TERM, as a CI
# job cancelled does; the others send the signal with kill to the script.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
# Builds in a work directory; SIGNAL is the signal the build gets.
work="$(mktemp -d)"
cleanup() {
  rm -rf "${work}"; echo "cleaned up"
}
trap cleanup EXIT INT TERM
echo "step 1" >"${work}/log"
kill -"${SIGNAL:-INT}" $$
[[ -d ${work} ]] || echo "step 2 without the work directory"
echo "build done"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
# Builds in a work directory; SIGNAL is the signal the build gets.
work="$(mktemp -d)"
cleanup() {
  rm -rf "${work}"; echo "cleaned up"
}
trap cleanup EXIT
echo "step 1" >"${work}/log"
kill -"${SIGNAL:-INT}" $$
[[ -d ${work} ]] || echo "step 2 without the work directory"
echo "build done"
SH
)"
  TMPDIR="$(test::tmp_dir)"
  export TMPDIR
}

test_bashq_reports_the_handler_that_does_not_exit() {
  proof::check signal-trap-without-exit "${BAD}"
  assert "${STDOUT}" contains "build.sh:7:1 warning the handler of INT does not exit: after Ctrl-C the script goes on"
  proof::silent signal-trap-without-exit "${FIXED}"
}

test_after_int_the_script_goes_on_cleans_twice_and_exits_0() {
  capture env SIGNAL=INT bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "cleaned up
step 2 without the work directory
build done
cleaned up"
}

test_after_term_the_script_goes_on_too() {
  capture env SIGNAL=TERM bash "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "cleaned up
step 2 without the work directory
build done
cleaned up"
}

test_set_e_does_not_stop_it_when_the_signal_interrupts_nothing() {
  capture env SIGNAL=INT bash -e "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" contains "step 2 without the work directory
build done"
}

test_set_e_stops_it_when_the_interrupted_command_fails() {
  SCRIPT="$(proof::write running.sh <<'SH'
#!/usr/bin/env bash
cleanup() { echo "cleaned up"; }
trap cleanup EXIT INT TERM
echo started >started
sleep 2
echo "build done"
SH
)"
  cd "${SCRIPT%/*}"
  # TERM to the script and to the sleep it runs, as to a process group.
  _term_while_running() {
    bash "$@" &
    local pid=$! i
    for i in 1 2 3 4 5 6 7 8 9 10; do [[ -f started ]] && break; sleep 0.05; done
    sleep 0.1
    kill -TERM "${pid}" $(pgrep -P "${pid}")
    wait "${pid}"
  }
  proof::requires pgrep
  capture _term_while_running "${SCRIPT}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "cleaned up
build done
cleaned up"
  rm started
  capture _term_while_running -e "${SCRIPT}"
  # sleep died of TERM, 143: set -e stops the script with it.
  assert "${STATUS}" == 143
  assert "${STDOUT}" == "cleaned up
cleaned up"
}

test_trapped_on_exit_only_the_cleanup_runs_once_and_the_script_dies_of_the_signal() {
  local signal status
  for signal in INT:130 TERM:143 HUP:129; do
    status="${signal#*:}"
    capture env SIGNAL="${signal%:*}" bash "${FIXED}"
    assert "${STATUS}" == "${status}"
    assert "${STDOUT}" == "cleaned up"
  done
}

test_exit_130_ends_it_and_a_bare_exit_keeps_the_status_0_of_the_last_command() {
  capture bash -c 'trap "echo cleaned up; exit 130" INT; true; kill -INT $$; echo "build done"'
  assert "${STATUS}" == 130
  assert "${STDOUT}" == "cleaned up"
  capture bash -c 'trap "echo cleaned up; exit" INT; true; kill -INT $$; echo "build done"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "cleaned up"
}

test_a_handler_that_re_raises_the_signal_ends_the_script() {
  SCRIPT="$(proof::write reraise.sh <<'SH'
#!/usr/bin/env bash
trap 'rm -f lock; trap - INT; kill -INT $$' INT
kill -INT $$
echo "build done"
SH
)"
  proof::silent signal-trap-without-exit "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 130
  assert "${STDOUT}" empty
}

test_a_handler_that_passes_term_on_to_the_child_stops_it() {
  SCRIPT="$(proof::write entrypoint.sh <<'SH'
#!/usr/bin/env bash
sleep 5 &
child=$!
trap 'rm -f lock; kill -TERM "${child}"' TERM
kill -TERM $$
wait "${child}"
echo "child ended with $?"
SH
)"
  proof::silent signal-trap-without-exit "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "child ended with 143"
}

test_a_handler_that_sets_a_variable_lets_the_script_stop() {
  SCRIPT="$(proof::write flag.sh <<'SH'
#!/usr/bin/env bash
stop=0
trap 'rm -f lock; stop=1' INT
for step in 1 2 3; do
  (( stop )) && { echo "stopped before step ${step}"; exit 130; }
  echo "step ${step}"
  kill -INT $$
done
SH
)"
  proof::silent signal-trap-without-exit "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 130
  assert "${STDOUT}" == "step 1
stopped before step 2"
}

test_a_handler_that_only_prints_lets_the_script_go_on() {
  SCRIPT="$(proof::write prints.sh <<'SH'
#!/usr/bin/env bash
trap 'echo "not now" >&2' INT
kill -INT $$
echo "step done"
SH
)"
  proof::silent signal-trap-without-exit "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 0
  assert "${STDERR}" == "not now"
  assert "${STDOUT}" == "step done"
}

test_the_empty_handler_ignores_int_and_the_resets_restore_it() {
  capture bash -c "trap '' INT; kill -INT \$\$; echo 'went on'"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "went on"
  local reset
  for reset in 'trap - INT' 'trap INT' 'trap 2 15'; do
    capture bash -c "trap 'rm -f lock' INT TERM; ${reset}; kill -INT \$\$; echo 'went on'"
    assert "${STATUS}" == 130
    assert "${STDOUT}" empty
  done
}

test_a_hup_handler_alone_reloads_and_goes_on() {
  SCRIPT="$(proof::write reload.sh <<'SH'
#!/usr/bin/env bash
trap 'rm -f cache; echo "reloaded"' HUP
kill -HUP $$
echo "serving"
SH
)"
  proof::silent signal-trap-without-exit "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STDOUT}" == "reloaded
serving"
}

test_a_script_goes_on_after_quit_with_or_without_a_handler() {
  capture bash -c 'kill -QUIT $$; echo "went on"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "went on"
  capture bash -c 'trap "rm -f lock; echo handled" QUIT; kill -QUIT $$; echo "went on"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "handled
went on"
}

test_a_handler_set_again_right_after_never_runs() {
  SCRIPT="$(proof::write again.sh <<'SH'
#!/usr/bin/env bash
cleanup() { rm -f lock; echo "cleaned up"; }
trap cleanup EXIT INT
trap 'exit 130' INT
kill -INT $$
echo "build done"
SH
)"
  proof::silent signal-trap-without-exit "${SCRIPT}"
  capture bash "${SCRIPT}"
  assert "${STATUS}" == 130
  assert "${STDOUT}" == "cleaned up"
}

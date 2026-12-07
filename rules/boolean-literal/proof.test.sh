#!/usr/bin/env bash
# Proof of boolean-literal: [[ false ]], [ false ] and test false are true,
# as false is a non-empty string; if $verbose runs the value of verbose as
# a command, whatever it holds: a typo fails with 127 and the script goes
# on, a command line runs. [[ $verbose == true ]] runs nothing.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database; -v prints each step.

# Whether to print each step.
verbose=false
if [[ ${1:-} == -v ]]; then
  verbose=true
fi

# Backs up the database.
backup() {
  if $verbose; then
    echo "dumping the database"
  fi
  echo "done"
}

backup
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the database; -v prints each step.

# Whether to print each step.
verbose=false
if [[ ${1:-} == -v ]]; then
  verbose=true
fi

# Backs up the database.
backup() {
  if [[ $verbose == true ]]; then
    echo "dumping the database"
  fi
  echo "done"
}

backup
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_flag_run_as_a_command() {
  proof::reports boolean-literal "${BAD}"
  assert "${STDOUT}" contains "backup.sh:12:6 warning \$verbose runs its value as a command: test it with [[ \$verbose == true ]] [boolean-literal]"
  proof::silent boolean-literal "${FIXED}"
}

test_the_fix_does_the_same_with_true_and_false() {
  capture bash "${BAD}" -v
  assert "${STDOUT}" == "dumping the database
done"
  capture bash "${FIXED}" -v
  assert "${STDOUT}" == "dumping the database
done"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "done"
}

test_the_words_alone_in_a_test_are_always_true() {
  local tests
  tests="$(proof::write tests.sh <<'SH'
#!/usr/bin/env bash
[[ false ]] && echo "[[ false ]] is true"
[ false ] && echo "[ false ] is true"
test false && echo "test false is true"
SH
)"
  proof::check boolean-literal "${tests}"
  assert "$(grep -c '\[boolean-literal\]' <<<"${STDOUT}")" == 3
  assert "${STDOUT}" contains "tests.sh:2:4 warning [[ false ]] is always true: a non-empty string; run the command, or compare a variable with == false"
  assert "${STDOUT}" contains "tests.sh:3:3 warning [ false ] is always true: a non-empty string; run the command, or compare a variable with = false"
  assert "${STDOUT}" contains "tests.sh:4:6 warning test false is always true: a non-empty string; run the command, or compare a variable with = false"
  capture bash "${tests}"
  assert "${STDOUT}" == "[[ false ]] is true
[ false ] is true
test false is true"
}

test_a_typo_in_the_value_runs_and_the_script_goes_on() {
  capture bash -c 'verbose=ture; if $verbose; then echo on; fi; echo "went on"'
  assert "${STATUS}" == 0
  assert "${STDERR}" contains "ture: command not found"
  assert "${STDOUT}" == "went on"
}

test_a_command_in_the_value_runs() {
  capture bash -c 'verbose="touch ran"; if $verbose; then echo on; fi'
  assert ran exists
  assert "${STDOUT}" == "on"
}

test_comparing_the_value_runs_nothing() {
  capture bash -c 'verbose="touch ran"; if [[ $verbose == true ]]; then echo on; fi'
  assert ran !exists
  assert "${STDOUT}" empty
}

test_the_commands_true_and_false_are_not_reported() {
  local commands
  commands="$(printf '%s\n' 'if true; then echo yes; fi' 'if false; then echo no; fi' | proof::write commands.sh)"
  proof::silent boolean-literal "${commands}"
  capture bash "${commands}"
  assert "${STDOUT}" == "yes"
}

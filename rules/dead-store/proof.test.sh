#!/usr/bin/env bash
# Proof of dead-store: a value overwritten before anything reads it does
# nothing. The cases check that bashq reports it and not the fix, and that
# what the section gives as reasons not to report does read the first value
# or does something: a function, a child process with an exported variable,
# a substitution, indirection, an append, declare -n, and the assignment of
# RANDOM, SECONDS or OPTIND.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write setup.sh <<'SH'
#!/usr/bin/env bash
setup() {
  local mode="dev"
  mode="prod"
  echo "mode: ${mode}"
}
setup
SH
)"
  FIXED="$(proof::write fixed/setup.sh <<'SH'
#!/usr/bin/env bash
setup() {
  local mode="prod"
  echo "mode: ${mode}"
}
setup
SH
)"
}

# _silent_and_prints <expected> <script>: bashq does not report the script,
# and bash prints <expected> running it.
_silent_and_prints() {
  local file
  file="$(proof::write script.sh <<<"#!/usr/bin/env bash"$'\n'"$2")"
  proof::silent dead-store "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "$1"
}

test_bashq_reports_the_overwritten_value() {
  proof::reports dead-store "${BAD}"
  assert "${STDOUT}" contains "setup.sh:3:3 warning the value of mode is overwritten before it is read: remove this assignment [dead-store]"
  proof::silent dead-store "${FIXED}"
}

test_the_first_assignment_does_nothing() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "mode: prod"
  assert "$(bash "${FIXED}")" == "${STDOUT}"
}

test_a_function_called_in_between_reads_the_first_value() {
  _silent_and_prints "mode: dev" 'show() { echo "mode: ${mode}"; }
mode="dev"
show
mode="prod"'
}

test_a_child_process_reads_an_exported_first_value() {
  _silent_and_prints "MODE: dev" 'export MODE="dev"
bash -c '\''echo "MODE: ${MODE}"'\''
MODE="prod"'
}

test_a_substitution_in_the_new_value_can_read_the_first_one() {
  _silent_and_prints "a-b" 'out="a"
out="$(echo "${out}-b")"
echo "${out}"'
}

test_the_new_value_can_expand_the_variable() {
  _silent_and_prints "2" 'n=1
n=$(( n + 1 ))
echo "${n}"'
}

test_indirection_in_between_reads_the_first_value() {
  _silent_and_prints "seen: dev" 'mode="dev"
name=mode
seen="${!name}"
mode="prod"
echo "seen: ${seen}"'
}

test_an_append_reads_the_first_value() {
  _silent_and_prints "/usr/bin:/opt/bin" 'path="/usr/bin"
path+=":/opt/bin"
echo "${path}"'
}

test_an_array_element_keeps_the_other_elements() {
  _silent_and_prints "c b" 'list=(a b)
list[0]=c
echo "${list[@]}"'
}

test_declare_n_makes_a_reference_that_the_next_assignment_goes_through() {
  _silent_and_prints "target: set" 'declare -n ref=target
ref="set"
echo "target: ${target}"'
}

test_assigning_random_seeds_the_generator() {
  _silent_and_prints "same" 'RANDOM=42
first=$RANDOM
RANDOM=42
again=$RANDOM
[[ ${first} == "${again}" ]] && echo same'
}

test_assigning_seconds_sets_the_clock() {
  _silent_and_prints "from 100" 'SECONDS=100
(( SECONDS >= 100 )) && echo "from 100"'
}

test_assigning_optind_makes_getopts_start_over() {
  _silent_and_prints "v v" 'opts() { getopts v opt "$@"; echo -n "${opt}"; }
opts -v
OPTIND=1
echo -n " "
opts -v
echo'
}

test_without_optind_the_second_getopts_finds_no_option_left() {
  _silent_and_prints "v ?" 'opts() { getopts v opt "$@"; echo -n "${opt}"; }
opts -v
echo -n " "
opts -v
echo'
}

test_bashq_does_not_report_the_special_variables() {
  local file
  file="$(proof::write special.sh <<'SH'
#!/usr/bin/env bash
RANDOM=42
RANDOM=7
SECONDS=0
SECONDS=10
OPTIND=1
OPTIND=1
SH
)"
  proof::silent dead-store "${file}"
}

test_an_empty_local_before_a_substitution_is_not_reported() {
  local file
  file="$(proof::write empty.sh <<'SH'
#!/usr/bin/env bash
f() {
  local out=""
  out="$(date)"
  echo "${out}"
}
f
SH
)"
  proof::silent dead-store "${file}"
}

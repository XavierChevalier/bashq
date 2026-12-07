#!/usr/bin/env bash
# Proof of readonly-in-function: readonly NAME=value in a function makes a
# global constant; the second call fails with "NAME: readonly variable".
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  cd "$(test::tmp_dir)"
  export XDG_CONFIG_HOME="${PWD}/conf-home"
  mkdir -p "${XDG_CONFIG_HOME}/app"
  echo 'PORT=8080' >"${XDG_CONFIG_HOME}/app/app.conf"
  BAD="$(proof::write lib/config.sh <<'SH'
#!/usr/bin/env bash
set -e
config::load() {
  readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
  source "${CONFIG_DIR}/app.conf"
}
config::load
echo "loaded: ${PORT}"
config::load
echo "reloaded: ${PORT}"
SH
)"
  FIXED="$(proof::write fixed/lib/config.sh <<'SH'
#!/usr/bin/env bash
set -e
readonly CONFIG_DIR="${XDG_CONFIG_HOME:-${HOME}/.config}/app"
config::load() {
  source "${CONFIG_DIR}/app.conf"
}
config::load
echo "loaded: ${PORT}"
config::load
echo "reloaded: ${PORT}"
SH
)"
}

# _run <code>: runs the code with bash, from a file.
_run() {
  local file
  file="$(proof::write "run-$RANDOM.sh" <<<"$1")"
  capture bash "${file}"
}

test_bashq_reports_readonly_in_the_function() {
  proof::reports readonly-in-function "${BAD}"
  proof::silent readonly-in-function "${FIXED}"
}

test_bashq_reports_declare_gr() {
  local file
  file="$(proof::write gr.sh <<'SH'
f() { declare -gr NAME="$1"; }
SH
)"
  proof::reports readonly-in-function "${file}"
}

test_bashq_does_not_report_the_local_forms_the_guards_nor_a_subshell() {
  local file
  file="$(proof::write ok.sh <<'SH'
a() { local -r NAME="$1"; }
b() { declare -r NAME="$1"; }
c() { readonly NAME; }
d() { local NAME; readonly NAME="$1"; }
e() { [[ -v NAME ]] || readonly NAME=1; }
f() ( readonly NAME=1 )
g() { [[ -n ${loaded:-} ]] && return; loaded=1; readonly MODE=1; }
SH
)"
  proof::silent readonly-in-function "${file}"
}

test_the_second_call_fails_with_readonly_variable_and_set_e_stops() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "loaded: 8080"
  assert "${STDERR}" contains "CONFIG_DIR: readonly variable"
  assert "${STATUS}" == 1
}

test_the_name_is_a_global_after_the_call() {
  _run 'f() { readonly NAME=1; }
f
echo "global: ${NAME}"
declare -p NAME'
  assert "${STDOUT}" == 'global: 1
declare -r NAME="1"'
}

test_without_set_e_the_second_call_fails_and_goes_on() {
  _run 'f() { readonly NAME=1; echo "call"; }
f
f
echo "status: $?"'
  assert "${STDERR}" contains "NAME: readonly variable"
  assert "${STDOUT}" == "call
call
status: 0"
}

test_an_array_drops_the_rest_of_the_top_level_command_without_set_e() {
  _run 'f() { readonly -a NAMES=(a b); echo "call"; }
main() {
  f
  f
  echo "end of main"
}
main "$@"
echo "next line"'
  assert "${STDERR}" contains "NAMES: readonly variable"
  assert "${STDOUT}" == "call
next line"
}

test_no_other_function_can_use_the_name_even_as_a_local() {
  _run 'f() { readonly NAME=1; }
g() { local NAME=2; echo "g: ${NAME}"; }
f
g'
  assert "${STDERR}" contains "local: NAME: readonly variable"
  assert "${STDOUT}" == "g: 1"
}

test_declare_gr_fails_the_same_way() {
  _run 'set -e
f() { declare -gr NAME="$1"; echo "call $1"; }
f 1
f 2'
  assert "${STDOUT}" == "call 1"
  assert "${STDERR}" contains "NAME: readonly variable"
  assert "${STATUS}" == 1
}

test_local_r_and_declare_r_are_made_again_at_each_call() {
  _run 'set -e
a() { local -r NAME="$1"; echo "a $NAME"; }
b() { declare -r NAME="$1"; echo "b $NAME"; }
a 1; a 2; b 1; b 2
echo "outside: ${NAME:-unset}"'
  assert "${STDOUT}" == "a 1
a 2
b 1
b 2
outside: unset"
}

test_readonly_name_without_a_value_does_not_fail_again() {
  _run 'set -e
NAME=1
f() { readonly NAME; }
f
f
echo ok'
  assert "${STDOUT}" == ok
}

test_readonly_after_local_makes_the_local_read_only() {
  _run 'set -e
f() { local NAME; readonly NAME="$1"; echo "call $NAME"; }
f 1
f 2
NAME=3
echo "global $NAME"'
  assert "${STDOUT}" == "call 1
call 2
global 3"
}

test_the_include_guard_works_twice() {
  _run 'set -e
f() { [[ -v NAME ]] || readonly NAME=1; echo "call $NAME"; }
f
f'
  assert "${STDOUT}" == "call 1
call 1"
}

test_a_run_once_function_works_twice() {
  _run 'set -e
f() { [[ -n ${loaded:-} ]] && return; loaded=1; readonly NAME=1; echo "loaded"; }
f
f
echo "done"'
  assert "${STDOUT}" == "loaded
done"
}

test_readonly_in_a_subshell_ends_with_it() {
  _run 'set -e
f() ( readonly NAME=1; echo "call $NAME" )
f
f
NAME=2
echo "$NAME"'
  assert "${STDOUT}" == "call 1
call 1
2"
}

test_the_top_level_constant_works_for_every_call() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "loaded: 8080
reloaded: 8080"
}

test_each_unreported_function_can_be_called_twice_under_set_e() {
  local file
  file="$(proof::write ok.sh <<'SH'
#!/usr/bin/env bash
set -e
a() { local -r NAME="$1"; echo "a $NAME"; }
b() { declare -r NAME="$1"; echo "b $NAME"; }
a 1; a 2; b 1; b 2
echo "outside: ${NAME:-unset}"
NAME=1
c() { readonly NAME; }
c; c
echo "readonly NAME twice: ok"
d() { local LEVEL; readonly LEVEL="$1"; echo "d $LEVEL"; }
d 1; d 2
LEVEL=3
echo "global LEVEL: $LEVEL"
e() { [[ -v PORT ]] || readonly PORT=1; echo "e $PORT"; }
e; e
g() { [[ -n ${loaded:-} ]] && return; loaded=1; readonly MODE=1; echo "g loaded"; }
g; g
h() ( readonly USER_ID=1; echo "h $USER_ID" )
h; h
USER_ID=2
echo "global USER_ID: $USER_ID"
SH
)"
  proof::silent readonly-in-function "${file}"
  capture bash "${file}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "a 1
a 2
b 1
b 2
outside: unset
readonly NAME twice: ok
d 1
d 2
global LEVEL: 3
e 1
e 1
g loaded
h 1
h 1
global USER_ID: 2"
}

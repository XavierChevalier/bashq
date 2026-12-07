#!/usr/bin/env bash
# Proof of constant-naming. No claim about how bash behaves for the name
# itself: uppercase words separated by _ is a convention. The cases check
# that bashq reports the example's name with the documented message and
# position, and not the fix; then what the section says of bash: readonly
# makes a constant, export and declare -x outside functions (or with -g in
# one) a variable of the environment, declare -x in a function without -g a
# local; local -r is a constant of the call; export -f and readonly -f name
# functions, declare -n a reference to another variable.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write release.sh <<'SH'
#!/usr/bin/env bash
# Lists the releases.

set -euo pipefail
readonly releases=/srv/app/releases
echo "${releases}"
SH
)"
  FIXED="$(proof::write fixed/release.sh <<'SH'
#!/usr/bin/env bash
# Lists the releases.

set -euo pipefail
readonly RELEASES=/srv/app/releases
echo "${RELEASES}"
SH
)"
  NOT_CHECKED="$(proof::write others.sh <<'SH'
#!/usr/bin/env bash
# Names constant-naming does not check.
greet() { echo "hello from greet"; }
export -f greet
readonly -f greet
tries() {
  local -r max_tries=3
  declare -x proxy_url=http://127.0.0.1:1
  echo "${max_tries}"
}
target=old
declare -n ref=target
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_lowercase_readonly() {
  proof::reports constant-naming "${BAD}"
  assert "${STDOUT}" contains "release.sh:5:10 warning constant name releases does not match ^[A-Z_][A-Z0-9_]*\$ [constant-naming]"
  proof::silent constant-naming "${FIXED}"
}

test_bashq_reports_export_and_declare_r_x_outside_functions_and_g_inside() {
  local script
  script="$(proof::write globals.sh <<'SH'
#!/usr/bin/env bash
# Globals named in lowercase.
export app_env=prod
declare -r max_jobs=4
declare -x log_level=debug
setup() {
  declare -gx cache_dir=/var/cache/app
}
SH
)"
  proof::check constant-naming "${script}"
  assert "${STDOUT}" contains "globals.sh:3:8 warning constant name app_env does not match ^[A-Z_][A-Z0-9_]*\$ [constant-naming]"
  assert "${STDOUT}" contains "globals.sh:4:12 warning constant name max_jobs does not match ^[A-Z_][A-Z0-9_]*\$ [constant-naming]"
  assert "${STDOUT}" contains "globals.sh:5:12 warning constant name log_level does not match ^[A-Z_][A-Z0-9_]*\$ [constant-naming]"
  assert "${STDOUT}" contains "globals.sh:7:15 warning constant name cache_dir does not match ^[A-Z_][A-Z0-9_]*\$ [constant-naming]"
}

test_bashq_does_not_check_functions_references_and_locals() {
  proof::silent constant-naming "${NOT_CHECKED}"
}

test_the_renamed_constant_prints_the_same() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "/srv/app/releases"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "/srv/app/releases"
}

test_readonly_turns_a_change_into_an_error() {
  capture bash -c 'source "$1"; releases=/tmp' _ "${BAD}"
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "releases: readonly variable"
}

test_export_and_declare_gx_reach_the_commands_the_script_runs() {
  capture bash -c 'export app_env=prod; f() { declare -gx cache_dir=/var/cache/app; }; f; bash -c "echo \$app_env \$cache_dir"'
  assert "${STDOUT}" == "prod /var/cache/app"
}

test_declare_x_in_a_function_without_g_is_a_local() {
  capture bash -c 'source "$1"; tries; echo "after: ${proxy_url-unset}"' _ "${NOT_CHECKED}"
  assert "${STDOUT}" == "3
after: unset"
}

test_local_r_is_a_constant_of_the_call_only() {
  capture bash -c 'f() { local -r max_tries=3; max_tries=4; }; f'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "max_tries: readonly variable"
  capture bash -c 'source "$1"; tries >/dev/null; echo "after: ${max_tries-unset}"' _ "${NOT_CHECKED}"
  assert "${STDOUT}" == "after: unset"
}

test_export_f_names_a_function_the_child_bash_can_run() {
  capture bash -c 'source "$1"; bash -c greet' _ "${NOT_CHECKED}"
  assert "${STDOUT}" == "hello from greet"
}

test_readonly_f_names_a_function_that_cannot_be_redefined() {
  capture bash -c 'source "$1"; greet() { echo redefined; }; greet' _ "${NOT_CHECKED}"
  assert "${STDERR}" contains "greet: readonly function"
  assert "${STDOUT}" == "hello from greet"
}

test_declare_n_names_a_reference_to_another_variable() {
  capture bash -c 'source "$1"; ref=new; echo "${target}"' _ "${NOT_CHECKED}"
  assert "${STDOUT}" == "new"
}

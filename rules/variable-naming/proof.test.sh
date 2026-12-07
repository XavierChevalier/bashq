#!/usr/bin/env bash
# Proof of variable-naming. No claim about how bash behaves for the name
# itself: lowercase words separated by _ is a convention (Google's shell
# style guide). The cases check that bashq reports the example's name with
# the documented message, and not the fix; then that what the "Not reported"
# list says of bash holds: a function that makes IFS or PATH local changes
# how bash runs for the time of the call, local -r is a constant of the call,
# local -x is a local the commands of the function see, declare -g a global.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
# Syncs a host.
sync_host() {
  local hostName="$1"
  echo "syncing ${hostName}"
}
sync_host "$@"
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
# Syncs a host.
sync_host() {
  local host_name="$1"
  echo "syncing ${host_name}"
}
sync_host "$@"
SH
)"
  NOT_REPORTED="$(proof::write shell.sh <<'SH'
#!/usr/bin/env bash
# The variables the rule leaves alone.
join() {
  local IFS=,
  echo "$*"
}
run_from() {
  local PATH="$1"
  tool
}
tries() {
  local -r MAX_TRIES=3
  echo "${MAX_TRIES}"
}
child_sees() {
  local -x LOG_LEVEL=debug
  bash -c 'echo "child LOG_LEVEL=${LOG_LEVEL-unset}"'
}
remember() {
  declare -g Last_host="$1"
}
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_camel_case_local() {
  proof::reports variable-naming "${BAD}"
  assert "${STDOUT}" contains "sync.sh:4:9 warning variable name hostName does not match ^[a-z_][a-z0-9_]*\$ [variable-naming]"
  proof::silent variable-naming "${FIXED}"
}

test_bashq_reports_an_exported_local_named_neither_way() {
  local script
  script="$(proof::write exported.sh <<'SH'
#!/usr/bin/env bash
# Runs a tool with a local exported to it.
f() {
  declare -x hostName="$1"
  tool
}
SH
)"
  proof::reports variable-naming "${script}"
  assert "${STDOUT}" contains "exported.sh:4:14 warning variable name hostName does not match ^[a-z_][a-z0-9_]*\$ [variable-naming]"
}

test_bashq_leaves_shell_variables_constants_and_globals_alone() {
  proof::silent variable-naming "${NOT_REPORTED}"
}

test_a_custom_pattern_accepts_camel_case() {
  printf '%s\n' 'rules:' '  variable-naming:' "    pattern: '^[a-z][a-zA-Z0-9]*\$'" >.bashq.yaml
  proof::silent variable-naming "${BAD}"
}

test_the_renamed_variable_runs_the_same() {
  capture bash "${BAD}" web1
  assert "${STDOUT}" == "syncing web1"
  capture bash "${FIXED}" web1
  assert "${STDOUT}" == "syncing web1"
}

test_local_ifs_changes_how_the_function_joins_and_only_there() {
  capture bash -c 'source "$1"; join a b c; set -- a b c; echo "$*"' _ "${NOT_REPORTED}"
  assert "${STDOUT}" == "a,b,c
a b c"
}

test_local_path_changes_where_the_function_finds_commands_and_only_there() {
  mkdir tools
  printf '#!/bin/sh\necho "tool from tools"\n' >tools/tool
  chmod +x tools/tool
  capture bash -c 'source "$1"; run_from "$PWD/tools"; command -v tool || echo "no tool after the call"' _ "${NOT_REPORTED}"
  assert "${STDOUT}" == "tool from tools
no tool after the call"
}

test_local_r_is_a_constant_of_the_call_only() {
  capture bash -c 'source "$1"; tries; echo "after: ${MAX_TRIES-unset}"' _ "${NOT_REPORTED}"
  assert "${STDOUT}" == "3
after: unset"
  capture bash -c 'f() { local -r MAX_TRIES=3; MAX_TRIES=4; }; f'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "MAX_TRIES: readonly variable"
}

test_local_x_is_seen_by_the_commands_of_the_function_only() {
  capture bash -c 'source "$1"; child_sees; bash -c "echo after: \${LOG_LEVEL-unset}"' _ "${NOT_REPORTED}"
  assert "${STDOUT}" == "child LOG_LEVEL=debug
after: unset"
}

test_declare_g_in_a_function_sets_a_global() {
  capture bash -c 'source "$1"; remember web1; echo "${Last_host}"' _ "${NOT_REPORTED}"
  assert "${STDOUT}" == "web1"
}

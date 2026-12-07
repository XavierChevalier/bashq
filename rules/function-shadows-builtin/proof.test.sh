#!/usr/bin/env bash
# Proof of function-shadows-builtin: bash looks a name up among the
# functions before the builtins, so a function named like a builtin runs in
# its place everywhere after the definition; a function named like a
# keyword never runs.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write run.sh <<'SH'
#!/usr/bin/env bash
test() { echo "running the tests"; }
if test -f /nonexistent; then
  echo "/nonexistent is a file"
fi
SH
)"
  FIXED="$(proof::write fixed/run.sh <<'SH'
#!/usr/bin/env bash
app::test() { echo "running the tests"; }
cd() { builtin cd "$@" && echo "now in ${PWD}"; }
if test -f /nonexistent; then
  echo "/nonexistent is a file"
fi
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_function_named_test() {
  proof::reports function-shadows-builtin "${BAD}"
  proof::silent function-shadows-builtin "${FIXED}"
}

test_bashq_reports_a_keyword_defined_with_function() {
  local file
  file="$(proof::write time.sh <<'SH'
function time { echo "my time"; }
SH
)"
  proof::reports function-shadows-builtin "${file}"
}

test_bashq_does_not_report_wrappers_help_stubs_subshells_nor_polyfills() {
  local file
  file="$(proof::write ok.sh <<'SH'
cd() { command cd "$@" && ls; }
help() { echo "usage: ok.sh <command>"; }
date() { echo 2024-01-01; }
( read() { :; } )
command -v mapfile >/dev/null || mapfile() { :; }
SH
)"
  proof::silent function-shadows-builtin "${file}"
}

test_bashq_does_not_report_a_bash_only_builtin_in_a_sh_script() {
  local file
  file="$(proof::write sh-only.sh <<'SH'
#!/bin/sh
pushd() { cd "$1"; }
SH
)"
  proof::silent function-shadows-builtin "${file}"
  file="$(proof::write bash-pushd.sh <<'SH'
#!/usr/bin/env bash
pushd() { cd "$1"; }
SH
)"
  proof::reports function-shadows-builtin "${file}"
}

test_every_test_call_runs_the_function() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "running the tests
/nonexistent is a file"
}

test_the_libraries_the_script_sources_run_it_too() {
  local lib
  lib="$(proof::write lib/fs.sh <<'SH'
fs::exists() { [ -e "$1" ]; }
SH
)"
  capture bash -c 'source "$1"; [() { echo "my ["; }; fs::exists /nonexistent && echo "exists"' _ "${lib}"
  assert "${STDOUT}" == "my [
exists"
}

test_a_library_that_defines_it_changes_the_script_that_sources_it() {
  local lib
  lib="$(proof::write lib/log.sh <<'SH'
echo() { printf 'log: %s\n' "$*"; }
SH
)"
  capture bash -c 'source "$1"; echo "hello"' _ "${lib}"
  assert "${STDOUT}" == "log: hello"
}

test_a_function_named_like_a_keyword_never_runs() {
  capture bash -c 'function time { echo "my time"; }; time true'
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
  assert "${STDERR}" contains real
}

test_time_with_parentheses_is_a_syntax_error() {
  capture bash -c 'time() { echo "my time"; }'
  assert "${STATUS}" == 2
  assert "${STDERR}" contains "syntax error"
}

test_the_punctuation_ones_and_the_interactive_ones_are_builtins() {
  local name
  for name in . : [ cd echo printf read set exit kill wait \
    help history fc bind bg fg logout suspend; do
    capture bash -c 'type -t "$1"; compgen -b | grep -Fxq -- "$1"' _ "${name}"
    echo "builtin: ${name}"
    assert "${STDOUT}" == builtin
    assert "${STATUS}" == 0
  done
}

test_time_coproc_select_and_if_are_reserved_words() {
  local name
  for name in time coproc select if; do
    capture bash -c 'type -t "$1"; compgen -k | grep -Fxq -- "$1"' _ "${name}"
    echo "keyword: ${name}"
    assert "${STDOUT}" == keyword
    assert "${STATUS}" == 0
  done
}

test_builtin_command_and_command_p_call_the_builtin() {
  local how
  for how in "builtin cd" "command cd" "command -p cd"; do
    capture bash -c "cd() { ${how} \"\$@\" && echo \"now in \${PWD}\"; }; cd /"
    echo "wrapper: ${how}"
    assert "${STDOUT}" == "now in /"
  done
}

test_command_v_does_not_call_it() {
  capture bash -c 'cd() { echo "called"; }; command -v cd'
  assert "${STDOUT}" == cd
}

test_a_function_stubs_an_external_command() {
  capture bash -c 'date() { echo 2024-01-01; }; date'
  assert "${STDOUT}" == 2024-01-01
}

test_a_definition_in_a_subshell_ends_with_it() {
  capture bash -c '( echo() { printf "mine\n"; }; echo x ); echo y'
  assert "${STDOUT}" == "mine
y"
}

test_a_polyfill_is_not_defined_when_bash_has_the_builtin() {
  capture bash -c 'command -v mapfile >/dev/null || mapfile() { :; }; type -t mapfile'
  assert "${STDOUT}" == builtin
}

test_the_fix_leaves_test_alone_and_wraps_cd_on_purpose() {
  capture bash "${FIXED}"
  assert "${STATUS}" == 0
  assert "${STDOUT}" empty
  capture bash -c 'cd() { builtin cd "$@" && echo "now in ${PWD}"; }; cd /'
  assert "${STDOUT}" == "now in /"
}

test_dash_lacks_the_builtins_only_bash_has() {
  proof::requires dash
  local name
  for name in builtin caller compgen complete compopt declare dirs disown \
    enable let mapfile popd pushd readarray shopt source typeset; do
    capture dash -c "command -v ${name}"
    echo "dash: ${name}"
    assert "${STATUS}" != 0
  done
}

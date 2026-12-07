#!/usr/bin/env bash
# Proof of self-assignment: x=$x leaves a set variable as it was, value and
# attributes. It does change an unset one: the variable becomes set and
# empty, or, under set -u, the line stops the script. local x=$x, export
# X=$X, x=${x:-default} and x+=$x do change something.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Prints the target directory of the backup.
export TARGET="/srv/backup"
x="${1:-/tmp}"
TARGET="${TARGET}"
declare -p TARGET
x=$x
declare -p x
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Prints the target directory of the backup.
export TARGET="/srv/backup"
x="${1:-/tmp}"
declare -p TARGET
declare -p x
SH
)"
}

test_bashq_reports_the_self_assignments() {
  proof::reports self-assignment "${BAD}"
  assert "${STDOUT}" contains "backup.sh:7:1 warning x is assigned its own value: the line does nothing [self-assignment]"
  assert "${STDOUT}" contains "backup.sh:5:1 warning TARGET is assigned its own value"
  proof::silent self-assignment "${FIXED}"
}

test_the_line_does_nothing_to_a_set_variable() {
  capture bash "${BAD}" '/data  dir'
  local bad_out="${STDOUT}"
  capture bash "${FIXED}" '/data  dir'
  assert "${STDOUT}" == "${bad_out}"
  assert "${STDOUT}" == 'declare -x TARGET="/srv/backup"
declare -- x="/data  dir"'
  capture bash -c 'declare -i n=5; declare -a a=(1 2); n=$n; a=$a; declare -p n a'
  assert "${STDOUT}" == 'declare -i n="5"
declare -a a=([0]="1" [1]="2")'
}

test_an_unset_variable_becomes_set_and_empty() {
  capture bash -c 'unset x; [[ -v x ]] || echo "unset"; x=$x; [[ -v x ]] && echo "set to \"$x\""'
  assert "${STDOUT}" == 'unset
set to ""'
}

test_under_nounset_the_line_stops_the_script_on_an_unset_variable() {
  capture bash -c 'set -u; unset x; x=$x; echo "after"'
  assert "${STATUS}" != 0
  assert "${STDERR}" contains "x: unbound variable"
  assert "${STDOUT}" empty
}

test_local_copies_the_value_into_a_new_scope() {
  capture bash -c 'x=outer; f() { local x=$x; echo "$x"; x=inner; }; f; echo "$x"'
  assert "${STDOUT}" == "outer
outer"
  proof::silent self-assignment "$(printf '%s\n' 'f() {' '  local x=$x' '  x=inner' '}' | proof::write local.sh)"
}

test_export_exports_the_value() {
  capture bash -c 'X=value; bash -c "echo \"[\$X]\""; export X=$X; bash -c "echo \"[\$X]\""'
  assert "${STDOUT}" == "[]
[value]"
  proof::silent self-assignment "$(printf '%s\n' 'export X=$X' | proof::write export.sh)"
}

test_a_default_and_an_append_change_the_value() {
  capture bash -c 'x=""; x=${x:-default}; y=ab; y+=$y; echo "$x $y"'
  assert "${STDOUT}" == "default abab"
  proof::silent self-assignment "$(printf '%s\n' 'x=${x:-default}' 'y+=$y' | proof::write ops.sh)"
}

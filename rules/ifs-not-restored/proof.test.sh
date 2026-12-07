#!/usr/bin/env bash
# Proof of ifs-not-restored: IFS assigned in a function without local IFS
# stays changed for its callers, and every later unquoted expansion and read
# splits on it. local IFS, a prefix assignment, a subshell, or a restore
# (saved value, the default, unset IFS) leave the rest of the script alone.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write import.sh <<'SH'
#!/usr/bin/env bash
list="a b,c"
parse() {
  local line=$1
  echo "parse ${line}"
  IFS=,
  read -r first rest <<<"${line}"
  echo "first=${first}"
}
parse "x,y z"
for w in $list; do echo "[${w}]"; done
read -r one two <<<"1 2"
echo "one=${one}"
SH
)"
  FIXED="$(proof::write fixed/import.sh <<'SH'
#!/usr/bin/env bash
list="a b,c"
parse() {
  local line=$1
  echo "parse ${line}"
  local IFS=,
  read -r first rest <<<"${line}"
  echo "first=${first}"
}
parse "x,y z"
for w in $list; do echo "[${w}]"; done
read -r one two <<<"1 2"
echo "one=${one}"
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
list="a b,c"
IFS=, read -r first rest <<<"x,y z"
( IFS=,; echo "${first}" )
old_ifs=$IFS
IFS=,
read -r a b <<<"1,2"
IFS=$old_ifs
IFS=:
IFS=$' \t\n'
IFS=';'
unset IFS
for w in $list; do echo "[${w}]"; done
SH
)"
}

test_bashq_reports_the_ifs_changed_for_the_callers() {
  proof::reports ifs-not-restored "${BAD}"
  assert "${STDOUT}" contains "import.sh:6:3 warning IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it [ifs-not-restored]"
  proof::silent ifs-not-restored "${FIXED}"
}

test_bashq_leaves_prefixes_subshells_restores_and_the_strict_mode() {
  local strict
  strict="$(proof::write strict.sh <<'SH'
#!/usr/bin/env bash
set -euo pipefail
IFS=$'\n\t'
SH
)"
  proof::silent ifs-not-restored "${NOT_REPORTED}"
  proof::silent ifs-not-restored "${strict}"
}

test_later_expansions_and_reads_of_the_caller_split_on_the_new_ifs() {
  capture bash "${BAD}"
  assert "${STDOUT}" == $'parse x,y z\nfirst=x\n[a b]\n[c]\none=1 2'
}

test_local_ifs_leaves_the_caller_on_the_default() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == $'parse x,y z\nfirst=x\n[a]\n[b,c]\none=1'
}

test_prefixes_subshells_and_restores_leave_the_default_splitting() {
  capture bash "${NOT_REPORTED}"
  assert "${STDOUT}" == $'x\n[a]\n[b,c]'
}

test_each_restore_puts_back_the_default_splitting() {
  local restore
  for restore in 'IFS=$old_ifs' "IFS=\$' \\t\\n'" 'unset IFS'; do
    capture bash -c 'old_ifs=$IFS; IFS=,; '"${restore}"'; set -- $1; echo "$#"' _ $'a b\tc,d'
    echo "restore: ${restore}"
    assert "${STDOUT}" == 3
  done
}

test_a_prefix_assignment_lasts_one_command() {
  capture bash -c 'IFS=, read -r a b <<<"1,2"; echo "$a"; printf "%q\n" "$IFS"'
  assert "${STDOUT}" == $'1\n$\' \\t\\n\''
}

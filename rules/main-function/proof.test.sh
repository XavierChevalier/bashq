#!/usr/bin/env bash
# Proof of main-function. That a long script should start in a main function
# is a convention: the cases check that bashq reports the example with the
# documented message and length, and not the fix; that 50 lines pass and 51
# are reported; that setup and a guarded call of main are left alone, and a
# library too. What the section says of bash is proven: both layouts run
# alike, the variables of the top level are globals every function sees and
# changes, a local of main is gone once main returns, the guarded call runs
# main when the file is run, not when it is sourced, and the && form makes a
# set -e shell that sources the file exit.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# main_function::check <max> <path>...
#   Runs bashq with only main-function on and its max set to <max>, and sets
#   STATUS, STDOUT and STDERR (see capture).
main_function::check() {
  local max="$1"
  shift
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule main-function \
    --max "main-function=${max}" -- "$@"
}

# main_function::steps <n> <indent>
#   Prints n steps, each indented with <indent>.
main_function::steps() {
  local i
  for ((i = 1; i <= $1; i++)); do
    printf '%secho "step %d"\n' "$2" "${i}"
  done
}

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the databases.

set -euo pipefail

dump() {
  echo "dumping $1"
}

for db in users orders; do
  dump "${db}"
done
echo "backup done"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
# Backs up the databases.

set -euo pipefail

dump() {
  echo "dumping $1"
}

main() {
  local db
  for db in users orders; do
    dump "${db}"
  done
  echo "backup done"
}

main "$@"
SH
)"
  GUARDED="$(proof::write guarded.sh <<'SH'
#!/usr/bin/env bash
# Backs up the databases.
set -euo pipefail
shopt -s nullglob
trap 'echo "exiting"' EXIT
umask 077
readonly A=1
export B=2
declare -i C=3
D=4
main() {
  echo "main ran"
}
if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
SH
)"
  AND="$(proof::write and.sh <<'SH'
#!/usr/bin/env bash
# Says hi.
set -e
main() { echo "main ran"; }
[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_long_script_without_main() {
  main_function::check 10 "${BAD}"
  assert "${STDOUT}" contains "backup.sh:1 warning script is 13 lines long and runs its code at the top level: move it into a main function, called last with main \"\$@\" (max 10) [main-function]"
  main_function::check 10 "${FIXED}"
  assert "${STDOUT}" !contains "[main-function]"
}

test_the_two_layouts_run_alike() {
  capture bash "${BAD}"
  assert "${STDOUT}" == "dumping users
dumping orders
backup done"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "dumping users
dumping orders
backup done"
}

test_fifty_lines_pass_and_fifty_one_are_reported() {
  local fifty fifty_one
  fifty="$({
    printf '#!/usr/bin/env bash\n# Says hi.\n'
    main_function::steps 48 ''
  } | proof::write fifty.sh)"
  fifty_one="$({
    printf '#!/usr/bin/env bash\n# Says hi.\n'
    main_function::steps 49 ''
  } | proof::write fifty-one.sh)"
  proof::silent main-function "${fifty}"
  proof::reports main-function "${fifty_one}"
  assert "${STDOUT}" contains "fifty-one.sh:1 warning script is 51 lines long and runs its code at the top level: move it into a main function, called last with main \"\$@\" (max 50) [main-function]"
}

test_bashq_leaves_setup_and_a_guarded_main_alone() {
  main_function::check 10 "${GUARDED}"
  assert "${STDOUT}" !contains "[main-function]"
  main_function::check 1 "${AND}"
  assert "${STDOUT}" !contains "[main-function]"
}

test_bashq_does_not_check_a_library() {
  local lib
  lib="$(main_function::steps 60 '' | proof::write steps.sh)"
  proof::silent main-function "${lib}"
}

test_top_level_variables_are_globals_every_function_changes() {
  local script
  script="$(proof::write globals.sh <<'SH'
#!/usr/bin/env bash
# Counts the files it backs up.
count=0
backup_one() {
  count=99
}
backup_one
echo "count=${count}"
SH
)"
  capture bash "${script}"
  assert "${STDOUT}" == "count=99"
}

test_variables_of_main_are_not_seen_after_it() {
  local script
  script="$(proof::write locals.sh <<'SH'
#!/usr/bin/env bash
# Counts the files it backs up.
main() {
  local count=0
  echo "in main count=${count}"
}
main "$@"
echo "after main count=${count-unset}"
SH
)"
  capture bash "${script}"
  assert "${STDOUT}" == "in main count=0
after main count=unset"
}

test_the_guarded_main_runs_when_run_not_when_sourced() {
  capture bash "${GUARDED}"
  assert "${STDOUT}" == "main ran
exiting"
  capture bash -c 'source "$1"; declare -F main' _ "${GUARDED}"
  assert "${STDOUT}" == "main
exiting"
}

test_the_and_form_makes_a_set_e_shell_that_sources_it_exit() {
  capture bash -c 'source "$1"; echo "after source"' _ "${AND}"
  assert "${STATUS}" == 1
  assert "${STDOUT}" empty
}

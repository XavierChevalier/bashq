#!/usr/bin/env bash
# Proof of main-function. That a long script should start in a main function
# is a convention: the cases check that bashq reports the example with the
# documented message and length, and not the fix. What the section says of
# bash is proven: the variables of the top level are globals every function
# sees and changes, and the guarded call runs main when the file is run, not
# when it is sourced.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# main_function::steps <n> <indent>
#   Prints n steps of a backup, each indented with <indent>.
main_function::steps() {
  local i
  for ((i = 1; i <= $1; i++)); do
    printf '%secho "step %d"\n' "$2" "${i}"
  done
}

before_each() {
  BAD="$({
    printf '#!/usr/bin/env bash\n# Backs up the database.\n\nset -euo pipefail\n'
    main_function::steps 80 ''
  } | proof::write backup.sh)"
  FIXED="$({
    printf '#!/usr/bin/env bash\n# Backs up the database.\n\nset -euo pipefail\n\nmain() {\n'
    main_function::steps 80 '  '
    printf '}\n\nmain "$@"\n'
  } | proof::write fixed/backup.sh)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_long_script_without_main() {
  proof::reports main-function "${BAD}"
  assert "${STDOUT}" contains "backup.sh:1 warning script is 84 lines long and runs its code at the top level: move it into a main function, called last with main \"\$@\" (max 50) [main-function]"
  proof::silent main-function "${FIXED}"
}

test_bashq_leaves_setup_and_a_guarded_main_alone() {
  local script
  script="$({
    printf '#!/usr/bin/env bash\n# Backs up the database.\nset -euo pipefail\nshopt -s nullglob\ntrap "echo done" EXIT\numask 077\nreadonly A=1\nexport B=2\ndeclare -i C=3\nD=4\n'
    printf 'main() {\n'
    main_function::steps 60 '  '
    printf '}\n[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"\n'
  } | proof::write guarded.sh)"
  proof::silent main-function "${script}"
}

test_bashq_does_not_check_a_library() {
  local lib
  lib="$({
    printf '# Steps of a backup.\n'
    main_function::steps 60 ''
  } | proof::write lib.sh)"
  proof::silent main-function "${lib}"
}

test_the_two_scripts_do_the_same_steps() {
  capture bash "${BAD}"
  local bad="${STDOUT}"
  capture bash "${FIXED}"
  assert "${STDOUT}" == "${bad}"
  assert "$(wc -l <<<"${STDOUT}")" -eq 80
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
  local script
  script="$(proof::write guarded.sh <<'SH'
#!/usr/bin/env bash
# Says hello.
main() {
  echo "main ran"
}
[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"
SH
)"
  capture bash "${script}"
  assert "${STDOUT}" == "main ran"
  capture bash -c 'source "$1"; declare -F main' _ "${script}"
  assert "${STDOUT}" == "main"
}

#!/usr/bin/env bash
# Proof of global-variables: every function can read and change a global;
# declare -g in a function makes one; readonly makes a constant that nothing
# can change, even from a function; an assignment in a subshell or before a
# command does not last. The other cases check what the count of
# the rule's page takes in: over 20 names, each once, on line 1.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _globals <file>
#   Prints the number of globals bashq counts in the file (max 1, so nothing
#   printed means at most 1).
_globals() {
  "${BASHQ}" check --shellcheck never --no-baseline --rule global-variables \
    --max global-variables=1 -- "$1" | sed -n 's/.*file has \([0-9]*\) global variables.*/\1/p'
}

before_each() {
  cd "$(test::tmp_dir)"
  {
    echo '#!/usr/bin/env bash'
    for i in {1..26}; do echo "SETTING_${i}=${i}"; done
    echo 'release() { echo "${SETTING_1} ${SETTING_26}"; }'
  } >release.sh
  {
    echo '#!/usr/bin/env bash'
    for i in {1..26}; do echo "readonly SETTING_${i}=${i}"; done
    echo 'release() { echo "${SETTING_1} ${SETTING_26}"; }'
  } >fixed.sh
}

test_bashq_reports_26_globals_on_line_1() {
  proof::reports global-variables release.sh
  assert "${STDOUT}" contains "release.sh:1 warning file has 26 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]"
  proof::silent global-variables fixed.sh
}

test_20_pass_and_21_are_reported() {
  for i in {1..20}; do echo "v${i}=${i}"; done >at.sh
  proof::silent global-variables at.sh
  echo 'v21=21' >>at.sh
  proof::reports global-variables at.sh
  assert "${STDOUT}" contains "at.sh:1 warning file has 21 global variables: pass values as arguments, or make the constants readonly (max 20)"
}

test_every_function_can_read_and_change_a_global() {
  capture bash -c 'count=1; bump() { count=$((count + 1)); }; show() { echo "${count}"; }; bump; show'
  assert "${STDOUT}" == 2
}

test_declare_g_in_a_function_makes_a_global() {
  capture bash -c 'init() { declare -g seen=yes; declare local_only=no; }; init; echo "${seen}-${local_only:-unset}"'
  assert "${STDOUT}" == "yes-unset"
}

test_a_readonly_name_cannot_be_changed_even_from_a_function() {
  capture bash -c 'readonly URL=https://example.org; change() { URL=other; }; change; echo "not reached"'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "URL: readonly variable"
  assert "${STDOUT}" !contains "not reached"
  capture bash -c 'URL=https://example.org; init() { readonly URL; }; init; URL=other; echo "not reached"'
  assert "${STATUS}" == 1
  assert "${STDERR}" contains "URL: readonly variable"
  assert "${STDOUT}" !contains "not reached"
  # readonly on a local leaves the global as it was: still state.
  capture bash -c 'URL=https://example.org; f() { local URL=x; readonly URL; }; f; URL=other; echo "${URL}"'
  assert "${STATUS}" == 0
  assert "${STDOUT}" == other
}

test_assignments_in_a_subshell_or_before_a_command_do_not_last() {
  capture bash -c 'a=before; ( a=sub ); x=$(a=subst; echo); a=prefix true; echo "${a}"'
  assert "${STDOUT}" == before
}

# What counts: <globals> <file content, one line>.
test_the_count_takes_in_what_the_page_says() {
  printf '%s\n' "$2" >f.sh
  assert "$(_globals f.sh)" == "$1"
}
test::cases test_the_count_takes_in_what_the_page_says <<'EOF'
# plain, declare, typeset, export, for; each name once
5 'a=1; a=2; declare b=1; typeset c=1; export d=1; for e in 1; do :; done'
# declare -g in a function; a plain assignment or a local there does not count
3 'a=1; b=1; f() { declare -g c=1; d=1; local e=1; }'
# readonly anywhere: readonly A=1, declare -r, readonly later, readonly in a function
2 'a=1; b=1; readonly R1=1; declare -r R2=1; R3=1; readonly R3; R4=1; f() { readonly R4; }'
# but a local made readonly is not the global
3 'a=1; b=1; R=1; f() { local R=0; readonly R; }'
# subshells and prefix assignments
3 'a=1; b=1; ( c=1 ); x=$(d=1; echo); LC_ALL=C sort </dev/null'
EOF

test_making_the_constants_readonly_runs_the_same() {
  echo 'release' >>release.sh
  echo 'release' >>fixed.sh
  capture bash release.sh
  assert "${STDOUT}" == "1 26"
  capture bash fixed.sh
  assert "${STDOUT}" == "1 26"
}

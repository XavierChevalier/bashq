#!/usr/bin/env bash
# Proof of missing-local: bash variables are global unless declared local.
# Every way a function assigns a variable (=, +=, for, select, arithmetic,
# read, mapfile, printf -v, getopts) changes the caller's variable or leaves
# a global behind; local, declare and typeset keep it inside, and a prefix
# assignment or a subshell lets nothing out.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write sync.sh <<'SH'
#!/usr/bin/env bash
sync::all() {
  for host in web1 web2; do
    echo "sync ${host}"
  done
}
host=backup
sync::all
echo "then ${host}"
SH
)"
  FIXED="$(proof::write fixed/sync.sh <<'SH'
#!/usr/bin/env bash
sync::all() {
  local host
  for host in web1 web2; do
    echo "sync ${host}"
  done
}
host=backup
sync::all
echo "then ${host}"
SH
)"
  cd "$(test::tmp_dir)"
}

test_bashq_reports_the_undeclared_variable() {
  proof::reports missing-local "${BAD}"
  assert "${STDOUT}" contains "host is assigned without local: it leaks out of sync::all [missing-local]"
  proof::silent missing-local "${FIXED}"
}

test_the_assignment_changes_the_callers_variable() {
  capture bash "${BAD}"
  assert "${STDOUT}" ends_with "then web2"
  capture bash "${FIXED}"
  assert "${STDOUT}" ends_with "then backup"
}

test_it_changes_a_local_of_the_caller_too() {
  capture bash -c 'f() { host=web1; }; main() { local host=backup; f; echo "${host}"; }; main'
  assert "${STDOUT}" == web1
}

test_the_next_call_finds_the_global_already_set() {
  capture bash -c 'f() { list+=(x); echo "${#list[@]}"; }; f; f'
  assert "${STDOUT}" == "1
2"
}

# Each way of assigning: the variable, the statement in the function, the
# value the variable holds after the function returned. The function is
# called as f -a (for getopts) with "1 2" on its standard input.
test_each_way_of_assigning_leaks_out_and_is_reported() {
  local file
  file="$(printf '#!/usr/bin/env bash\nf() {\n  %s\n}\n' "$2" | proof::write f.sh)"
  proof::reports missing-local "${file}"
  assert "${STDOUT}" contains "$1 is assigned without local"
  capture bash -c "f() { $2; }; f -a <<<'1 2' 2>/dev/null; echo \"\${$1[*]}\""
  assert "${STDOUT}" == "$3"
}
test::cases test_each_way_of_assigning_leaks_out_and_is_reported <<'EOF'
n      "n=1"                                         1
list   "list+=(x)"                                   x
arr    "arr[0]=1"                                    1
host   "for host in a b; do :; done"                 b
opt    "select opt in a b; do break; done <<<1"      a
n      "(( n += 2 ))"                                2
i      "(( i++ )) || true"                           1
n      "let n=1"                                     1
n      ": \$(( n = 1 ))"                             1
i      "for ((i = 0; i < 3; i++)); do :; done"       3
a      "read -r a b"                                 1
b      "read -r a b"                                 2
arr    "read -ra arr"                                "1 2"
lines  "mapfile -t lines"                            "1 2"
lines  "readarray -t lines"                          "1 2"
out    "printf -v out %s x"                          x
opt    "getopts a opt"                               a
EOF

test_local_declare_and_typeset_keep_it_inside() {
  local decl file
  for decl in local declare typeset; do
    file="$(printf '#!/usr/bin/env bash\nf() {\n  %s n\n  n=1\n}\n' "${decl}" | proof::write "${decl}.sh")"
    proof::silent missing-local "${file}"
    capture bash -c "f() { ${decl} n; n=1; }; f; echo \"\${n-unset}\""
    echo "declared with: ${decl}"
    assert "${STDOUT}" == unset
  done
}

test_declare_g_export_and_readonly_make_a_global() {
  local decl file
  for decl in 'declare -g' export readonly; do
    file="$(printf '#!/usr/bin/env bash\nf() {\n  %s n=1\n}\n' "${decl}" | proof::write "${decl// /}.sh")"
    proof::silent missing-local "${file}"
    capture bash -c "f() { ${decl} n=1; }; f; echo \"\${n-unset}\""
    echo "declared with: ${decl}"
    assert "${STDOUT}" == 1
  done
}

test_bashq_does_not_report_names_without_a_lowercase_letter() {
  proof::silent missing-local "$(proof::write upper.sh <<'SH'
#!/usr/bin/env bash
f() {
  RESULT=1
  IFS=,
}
SH
)"
}

test_a_prefix_assignment_only_lasts_for_its_command() {
  proof::silent missing-local "$(proof::write prefix.sh <<'SH'
#!/usr/bin/env bash
f() {
  local a b
  IFS=, read -r a b <<<"1,2"
  lang=C sort /dev/null
}
SH
)"
  capture bash -c 'f() { local a b; IFS=, read -r a b <<<"1,2"; echo "$a $b"; lang=C sort /dev/null; }
    f; printf "%q %s\n" "${IFS}" "${lang-unset}"'
  assert "${STDOUT}" == "1 2
\$' \\t\\n' unset"
}

test_in_sh_a_prefix_assignment_before_a_special_builtin_stays() {
  # POSIX: assignments before a special builtin (:, eval, export…) last
  # after it. bash does so only in POSIX mode; dash always.
  capture bash -c 'f() { lang=C :; }; f; echo "${lang-unset}"'
  assert "${STDOUT}" == unset
  capture bash --posix -c 'f() { lang=C :; }; f; echo "${lang-unset}"'
  assert "${STDOUT}" == C
  proof::requires dash
  capture dash -c 'f() { lang=C :; }; f; echo "${lang-unset}"'
  assert "${STDOUT}" == C
}

test_an_assignment_in_a_subshell_cannot_leak() {
  proof::silent missing-local "$(proof::write subshell.sh <<'SH'
#!/usr/bin/env bash
f() {
  ( n=1 )
  echo "$(k=2; echo "$k")"
}
SH
)"
  capture bash -c 'f() { ( n=1 ); echo "$(k=2; echo "$k")"; }; f; echo "${n-unset} ${k-unset}"'
  assert "${STDOUT}" == "2
unset unset"
}

test_a_function_declared_inside_another_is_a_scope_of_its_own() {
  proof::reports missing-local "$(proof::write nested.sh <<'SH'
#!/usr/bin/env bash
outer() {
  local y
  inner() {
    y=1
  }
}
SH
)"
  assert "${STDOUT}" contains "y is assigned without local: it leaks out of inner"
  # outer's local y does not cover inner: called on its own, inner leaks.
  capture bash -c 'outer() { local y; inner() { y=1; }; }; outer; inner; echo "${y-unset}"'
  assert "${STDOUT}" == 1
}

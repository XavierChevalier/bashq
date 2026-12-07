#!/usr/bin/env bash
# Proof of condition-complexity. No claim about how bash behaves but one:
# the fix (name the parts, or a function) decides like the long condition.
# The other cases check what its page says counts as one condition, where
# each is reported, and the baseline row of a measure rule.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _operators <body of f>
#   Prints the operators bashq counts in the conditions of f (each finding
#   with max 1, so nothing printed means at most 1).
_operators() {
  printf 'f() {\n%s\n}\n' "$1" >f.sh
  "${BASHQ}" check --shellcheck never --no-baseline --rule condition-complexity \
    --max condition-complexity=1 -- f.sh | sed -n 's/.*condition has \([0-9]*\) logical operators.*/\1/p'
}

before_each() {
  cd "$(test::tmp_dir)"
  cat >check.sh <<'SH'
#!/usr/bin/env bash
deployable() {
  if [[ -n $1 && $1 != localhost ]] && [[ $2 == release || $2 == hotfix ]] && [[ $3 == yes ]]; then
    echo "deploy $1"
  fi
}
deployable "$@"
SH
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
is_host() { [[ -n $1 && $1 != localhost ]]; }
is_release() { [[ $1 == release || $1 == hotfix ]]; }
deployable() {
  if is_host "$1" && is_release "$2" && [[ $3 == yes ]]; then
    echo "deploy $1"
  fi
}
deployable "$@"
SH
}

test_bashq_reports_4_operators_and_not_the_fix() {
  proof::reports condition-complexity check.sh
  assert "${STDOUT}" contains "check.sh:3:3 warning condition has 4 logical operators (max 3) [condition-complexity]"
  proof::silent condition-complexity fixed.sh
}

test_the_fix_decides_like_the_long_condition() {
  local row long args
  for row in "web1|release|yes" "web1|hotfix|yes" "localhost|release|yes" "web1|feature|yes" \
    "web1|release|no" "|release|yes"; do
    IFS='|' read -ra args <<<"${row}"
    capture bash check.sh "${args[@]}"
    long="${STDOUT}"
    capture bash fixed.sh "${args[@]}"
    echo "arguments: ${row}"
    assert "${STDOUT}" == "${long}"
  done
}

# Only a release or a hotfix, confirmed, to a host that is neither empty nor
# localhost, deploys: <output> <host> <kind> <confirmation>.
test_the_condition_deploys_only_what_it_should() {
  local script
  for script in check.sh fixed.sh; do
    capture bash "${script}" "$2" "$3" "$4"
    assert "${STATUS}" == 0
    assert "${STDOUT}" == "$1"
  done
}
test::cases test_the_condition_deploys_only_what_it_should <<'EOF'
'deploy web1' web1 release yes
'deploy web1' web1 hotfix yes
'' localhost release yes
'' web1 feature yes
'' web1 release no
'' '' release yes
EOF

test_3_operators_pass_and_4_are_reported() {
  printf 'f() {\n  [[ a && b && c && d ]]\n}\n' >at.sh
  proof::silent condition-complexity at.sh
  printf 'f() {\n  [[ a && b && c && d && e ]]\n}\n' >over.sh
  proof::reports condition-complexity over.sh
  assert "${STDOUT}" contains "over.sh:2:3 warning condition has 4 logical operators (max 3)"
}

test_each_condition_is_reported_where_it_starts() {
  cat >conditions.sh <<'SH'
f() {
  if [[ a && b ]] && c; then :; fi
  if false; then :; elif [[ a || b ]] && c; then :; fi
  while a && b || c && d; do :; done
  until [[ a && b ]] && (( c || d )); do :; done
  if [ "$a" = 1 -a "$b" = 2 -o "$c" = 3 ] && d; then :; fi
  x=1; [[ a && b && c || d ]]
  (( a && b || c && d ))
}
SH
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule condition-complexity \
    --max condition-complexity=1 -- conditions.sh
  assert "${STATUS}" == 1
  assert "$(grep '\[condition-complexity\]$' <<<"${STDOUT}" | sed 's/ warning condition has / /; s/ logical operators.*//')" == "$(cat <<'TXT'
conditions.sh:2:3 2
conditions.sh:3:21 2
conditions.sh:4:3 3
conditions.sh:5:3 3
conditions.sh:6:3 3
conditions.sh:7:8 3
conditions.sh:8:3 3
TXT
)"
}

# What counts as one condition: <operators> <body of f>.
test_one_condition_counts_what_the_docs_say() {
  assert "$(_operators "$2")" == "$1"
}
test::cases test_one_condition_counts_what_the_docs_say <<'EOF'
# the example of the docs: if [[ a && b ]] && c has 2
2 'if [[ a && b ]] && c; then :; fi'
2 'if false; then :; elif [[ a || b ]] && c; then :; fi'
3 'while a && b || c && d; do :; done'
3 'until [[ a && b ]] && (( c || d )); do :; done'
# the -a and -o of [ ] count
3 'if [ "$a" = 1 -a "$b" = 2 -o "$c" = 3 ] && d; then :; fi'
# every other [[ ]] and (( )) on its own
3 'x=1; [[ a && b && c || d ]]'
3 '(( a && b || c && d ))'
EOF

test_a_chain_of_commands_outside_a_condition_is_not_one() {
  assert "$(_operators 'mkdir -p d && cd d && make && make install && echo done')" empty
}

test_the_baseline_row_holds_the_most_operators_of_one_condition() {
  cat >lib.sh <<'SH'
f() {
  if [[ a && b && c && d && e ]]; then :; fi
  if [[ a && b && c && d ]]; then :; fi
}
SH
  capture "${BASHQ}" baseline --shellcheck never --baseline base.tsv --rule condition-complexity -- lib.sh
  assert "${STATUS}" == 0
  assert base.tsv has $'condition-complexity\tlib.sh\tf\t4'
  # Another condition of 4 passes; one of 5 fails.
  printf 'g() { :; }\nf() {\n  [[ a || b || c || d || e ]]\n  if [[ a && b && c && d && e ]]; then :; fi\n}\n' >lib.sh
  capture "${BASHQ}" check --shellcheck never --baseline base.tsv --rule condition-complexity -- lib.sh
  assert "${STATUS}" == 0
  printf 'f() {\n  [[ a || b || c || d || e || f ]]\n  if [[ a && b && c && d && e ]]; then :; fi\n}\n' >lib.sh
  capture "${BASHQ}" check --shellcheck never --baseline base.tsv --rule condition-complexity -- lib.sh
  assert "${STATUS}" == 1
  # Then every condition of the function over the max is listed.
  assert "${STDOUT}" contains "lib.sh:2:3 warning condition has 5 logical operators (max 3) (baseline allows 4)"
  assert "${STDOUT}" contains "lib.sh:3:3 warning condition has 4 logical operators (max 3) (baseline allows 4)"
}

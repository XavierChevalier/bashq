#!/usr/bin/env bash
# Proof of cyclomatic-complexity. No claim about how bash behaves: the rule
# counts the paths through a function. The cases check that the rule is off
# by default, that --rule and the configuration of the rule's page turn it
# on, the counts of its examples, and the decisions docs/metrics.md counts.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _cyclomatic <file> <function>
#   Prints the cyclomatic complexity bashq metrics gives the function.
_cyclomatic() {
  "${BASHQ}" metrics --format tsv -- "$1" | awk -F'\t' -v f="$2" '$3 == f { print $5 }'
}

before_each() {
  cd "$(test::tmp_dir)"
  # 1 + 11 ifs = 12 paths; flat, so its cognitive complexity stays at 11.
  {
    echo '#!/usr/bin/env bash'
    echo 'route() {'
    for i in {1..11}; do echo "  if [[ \$1 == c${i} ]]; then echo ${i}; fi"; done
    echo '}'
    echo 'route "$@"'
  } >route.sh
  # The fix: a case on the value, 2 paths, whatever the number of values.
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
route() {
  case $1 in
    c*) echo "${1#c}" ;;
  esac
}
route "$@"
SH
}

test_the_rule_is_off_by_default() {
  capture "${BASHQ}" check --shellcheck never --no-baseline --max cyclomatic-complexity=10 -- route.sh
  assert "${STDOUT}" !contains "[cyclomatic-complexity]"
  capture "${BASHQ}" rules
  assert "${STDOUT}" matches 'cyclomatic-complexity +off +20 '
}

test_rule_runs_it() {
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule cyclomatic-complexity \
    --max cyclomatic-complexity=10 -- route.sh
  assert "${STDOUT}" contains "route.sh:2 warning route has a cyclomatic complexity of 12 (max 10) [cyclomatic-complexity]"
}

test_the_configuration_of_the_docs_turns_it_on() {
  cat >.bashq.yaml <<'YAML'
rules:
  cyclomatic-complexity: {enabled: true, max: 10}
YAML
  capture "${BASHQ}" check --shellcheck never --no-baseline -- route.sh
  assert "${STDOUT}" contains "route has a cyclomatic complexity of 12 (max 10) [cyclomatic-complexity]"
  capture "${BASHQ}" check --shellcheck never --no-baseline -- fixed.sh
  assert "${STDOUT}" !contains "[cyclomatic-complexity]"
}

test_the_default_max_is_20() {
  {
    echo 'f() {'
    for i in {1..19}; do echo "  [[ \$1 == ${i} ]] && echo ${i}"; done
    echo '}'
  } >at.sh
  assert "$(_cyclomatic at.sh f)" == 20
  proof::silent cyclomatic-complexity at.sh
  echo 'g() { if a; then :; fi; for x in y; do a && b || c; done; while d; do :; done; [[ a && b && c && d && e && f && g && h && i && j && k && l && m && n && o ]]; }' >over.sh
  # 1 + if + for + 2 operators + while + 14 operators
  assert "$(_cyclomatic over.sh g)" == 20
  echo 'g() { if a; then :; fi; for x in y; do a && b || c; done; while d; do :; done; [[ a && b && c && d && e && f && g && h && i && j && k && l && m && n && o && p ]]; }' >over.sh
  assert "$(_cyclomatic over.sh g)" == 21
  proof::reports cyclomatic-complexity over.sh
  assert "${STDOUT}" contains "g has a cyclomatic complexity of 21 (max 20)"
}

test_20_tests_and_ands_are_reported_on_the_line_of_the_name() {
  {
    echo 'f() {'
    for i in {1..20}; do echo "  [[ \$1 == ${i} ]] && echo ${i}"; done
    echo '}'
  } >over.sh
  proof::reports cyclomatic-complexity over.sh
  assert "${STDOUT}" contains "over.sh:1 warning f has a cyclomatic complexity of 21 (max 20) [cyclomatic-complexity]"
  # Off by default, even with a lower max; --rule turns it on.
  capture "${BASHQ}" check --shellcheck never --no-baseline --max cyclomatic-complexity=10 -- over.sh
  assert "${STDOUT}" !contains "[cyclomatic-complexity]"
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule cyclomatic-complexity \
    --max cyclomatic-complexity=10 -- over.sh
  assert "${STDOUT}" contains "over.sh:1 warning f has a cyclomatic complexity of 21 (max 10)"
}

test_the_case_routes_as_the_ifs_did_with_2_paths() {
  capture bash route.sh c7
  assert "${STATUS}" == 0
  assert "${STDOUT}" == 7
  capture bash fixed.sh c7
  assert "${STATUS}" == 0
  assert "${STDOUT}" == 7
  assert "$(_cyclomatic fixed.sh route)" == 2
}

test_flat_code_with_many_branches_is_high_cyclomatic_and_low_cognitive() {
  assert "$(_cyclomatic route.sh route)" == 12
  assert "$("${BASHQ}" metrics --format tsv -- route.sh | awk -F'\t' '$3 == "route" { print $4 }')" == 11
}

test_the_code_outside_functions_is_checked() {
  printf '#!/usr/bin/env bash\nif [[ -n ${1:-} ]]; then :; fi\nif [[ -n ${2:-} ]]; then :; fi\n' >top.sh
  capture "${BASHQ}" check --shellcheck never --no-baseline --rule cyclomatic-complexity \
    --max cyclomatic-complexity=2 -- top.sh
  assert "${STDOUT}" contains "top.sh:2 warning (top level) has a cyclomatic complexity of 3 (max 2)"
}

# The decisions of docs/metrics.md: <cyclomatic> <body of f>.
test_each_decision_adds_what_the_table_says() {
  printf 'f() {\n%s\n}\n' "$2" >f.sh
  assert "$(_cyclomatic f.sh f)" == "$1"
}
test::cases test_each_decision_adds_what_the_table_says <<'EOF'
1 'echo straight; local x=1; cmd | sort'
# if, elif: the keyword; else adds nothing
2 'if a; then :; fi'
3 'if a; then :; elif b; then :; else :; fi'
# loops
2 'for x in a; do :; done'
2 'while a; do :; done'
2 'until a; do :; done'
2 'select x in a; do break; done'
2 'for ((i = 0; i < 2; i++)); do :; done'
# case: each branch but the catch-all *)
4 'case $1 in a) :;; b) :;; c) :;; esac'
3 'case $1 in a) :;; b) :;; *) :;; esac'
# && and ||: each operator, in lists, [[ ]] and (( )), error handling included
3 'a && b || c'
3 '[[ a && b || c ]]'
3 '(( a && b || c ))'
2 'cd "$1" || return 1'
# ternary
2 'echo $(( a ? 1 : 2 ))'
EOF

#!/usr/bin/env bash
# Proof of nesting-depth. No claim about how bash behaves: the rule measures
# how many control structures are open inside each other. The cases check the
# depths docs/rules.md and docs/metrics.md give, and the line reported.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _nesting <file> <function>
#   Prints the nesting depth bashq metrics gives the function.
_nesting() {
  "${BASHQ}" metrics --format tsv -- "$1" | awk -F'\t' -v f="$2" '$3 == f { print $7 }'
}

before_each() {
  cd "$(test::tmp_dir)"
  # The default of 4: a loop in a loop in an if in a case.
  cat >allowed.sh <<'SH'
#!/usr/bin/env bash
pairs() {
  case $1 in
    all)
      if [[ -n $2 ]]; then
        for x in a b; do
          for y in c d; do
            echo "$x$y"
          done
        done
      fi
      ;;
  esac
}
SH
  # One more level: a test followed by && opens a structure too.
  cat >deep.sh <<'SH'
#!/usr/bin/env bash
pairs() {
  case $1 in
    all)
      if [[ -n $2 ]]; then
        for x in a b; do
          for y in c d; do
            [[ $x != "$y" ]] && echo "$x$y"
          done
        done
      fi
      ;;
  esac
}
SH
  # The fix: the inner loop in a function of its own, and an early return.
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
pairs::of() {
  local y
  for y in c d; do
    [[ $1 != "$y" ]] && echo "$1$y"
  done
}
pairs() {
  [[ $1 == all && -n $2 ]] || return 0
  for x in a b; do
    pairs::of "$x"
  done
}
SH
}

test_bashq_reports_the_structure_that_goes_over() {
  proof::reports nesting-depth deep.sh
  assert "${STDOUT}" contains "deep.sh:8 warning pairs nests control structures 5 deep (max 4) [nesting-depth]"
  proof::silent nesting-depth fixed.sh
}

test_a_loop_in_a_loop_in_an_if_in_a_case_is_4_and_passes() {
  assert "$(_nesting allowed.sh pairs)" == 4
  proof::silent nesting-depth allowed.sh
}

test_the_example_of_docs_metrics_is_3_deep() {
  cat >f.sh <<'SH'
f() {
  for x in "$@"; do         # depth 1
    if [[ -f $x ]]; then    # depth 2
      while read -r l; do   # depth 3
        :
      done <"$x"
    fi
  done
}
SH
  assert "$(_nesting f.sh f)" == 3
}

test_a_nested_function_starts_from_0() {
  cat >f.sh <<'SH'
outer() {
  for a in 1; do
    for b in 2; do
      inner() {
        for c in 3; do
          if true; then :; fi
        done
      }
    done
  done
}
SH
  assert "$(_nesting f.sh outer)" == 2
  assert "$(_nesting f.sh inner)" == 2
}

test_the_code_outside_functions_is_checked() {
  cat >top.sh <<'SH'
#!/usr/bin/env bash
for a in 1; do
  for b in 1; do
    for c in 1; do
      for d in 1; do
        for e in 1; do echo "$a$b$c$d$e"; done
      done
    done
  done
done
SH
  proof::reports nesting-depth top.sh
  assert "${STDOUT}" contains "top.sh:6 warning (top level) nests control structures 5 deep (max 4)"
}

test_the_fix_prints_the_same_pairs() {
  printf 'pairs all yes\n' >>deep.sh
  printf 'pairs all yes\n' >>fixed.sh
  capture bash deep.sh
  assert "${STDOUT}" == $'ac\nad\nbc\nbd'
  capture bash fixed.sh
  assert "${STDOUT}" == $'ac\nad\nbc\nbd'
}

#!/usr/bin/env bash
# Proof of cognitive-complexity. No claim about how bash behaves: the rule
# measures how hard a function is to read. The cases check the example of the
# rule's page and what bashq explain prints for it, the increments of
# docs/metrics.md (the specification of the score) and the explain output
# that page shows, and that the rewrites of "How to fix it" lower the score
# and do what the code they replace did.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

# _cognitive <file> <function>
#   Prints the cognitive complexity bashq metrics gives the function.
_cognitive() {
  "${BASHQ}" metrics --format tsv -- "$1" | awk -F'\t' -v f="$2" '$3 == f { print $4 }'
}

# _score_of <body>
#   Prints the cognitive complexity of f() { <body> }.
_score_of() {
  local file
  file="$(printf 'f() {\n%s\n}\n' "$1" | proof::write f.sh)"
  _cognitive "${file}" f
}

before_each() {
  cd "$(test::tmp_dir)"
  # The noncompliant example of the page.
  cat >deploy.sh <<'SH'
#!/usr/bin/env bash
# Deploys a release of the app to a list of hosts.
set -euo pipefail

readonly RELEASES=/srv/app/releases
readonly SSH_OPTS=(-o ConnectTimeout=10)
readonly TRIES=3

# Prints how to call the script.
deploy::usage() {
  echo "usage: deploy.sh [-n] <version> <host>..." >&2
}

# Uploads, unpacks and switches every host to <version>; -n prints instead.
deploy::main() {
  local dry_run=false host attempt
  if [[ "${1:-}" == "-n" ]]; then
    dry_run=true
    shift
  fi
  if [[ $# -lt 2 ]]; then
    deploy::usage
    return 2
  fi
  local version="$1"
  shift

  for host in "$@"; do
    if ! ssh "${SSH_OPTS[@]}" "${host}" true; then
      echo "skip ${host}: unreachable" >&2
      continue
    fi
    if [[ "${dry_run}" == true ]]; then
      echo "would deploy ${version} to ${host}"
    else
      for ((attempt = 1; attempt <= TRIES; attempt++)); do
        if scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/"; then
          break
        fi
        if ((attempt == TRIES)); then
          echo "upload to ${host} failed" >&2
          return 1
        fi
        sleep $((attempt * 2))
      done
      deploy::switch "${host}" "${version}"
    fi
  done
}

# Points the current symlink of <host> to <version>.
deploy::switch() {
  echo "switch $1"
}

deploy::main "$@"
SH
  # Its compliant solution.
  FIXED="$(proof::write fixed/deploy.sh <<'SH'
#!/usr/bin/env bash
# Deploys a release of the app to a list of hosts.
set -euo pipefail

readonly RELEASES=/srv/app/releases
readonly SSH_OPTS=(-o ConnectTimeout=10)
readonly TRIES=3

# Prints how to call the script.
deploy::usage() {
  echo "usage: deploy.sh [-n] <version> <host>..." >&2
}

# Uploads the archive of <version> to <host>, retrying.
deploy::upload() {
  local host="$1" version="$2" attempt
  for ((attempt = 1; attempt <= TRIES; attempt++)); do
    scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/" && return 0
    sleep $((attempt * 2))
  done
  echo "upload to ${host} failed" >&2
  return 1
}

# Uploads, unpacks and switches every host to <version>; -n prints instead.
deploy::main() {
  local dry_run=false host
  if [[ "${1:-}" == "-n" ]]; then
    dry_run=true
    shift
  fi
  if [[ $# -lt 2 ]]; then
    deploy::usage
    return 2
  fi
  local version="$1"
  shift

  for host in "$@"; do
    if ! ssh "${SSH_OPTS[@]}" "${host}" true; then
      echo "skip ${host}: unreachable" >&2
      continue
    fi
    if [[ "${dry_run}" == true ]]; then
      echo "would deploy ${version} to ${host}"
      continue
    fi
    deploy::upload "${host}" "${version}" || return 1
    deploy::switch "${host}" "${version}"
  done
}

# Points the current symlink of <host> to <version>.
deploy::switch() {
  echo "switch $1"
}

deploy::main "$@"
SH
)"
}

# _stand_ins
#   Replaces ssh and scp: the host named down is unreachable, every upload
#   succeeds.
_stand_ins() {
  mock ssh <<'MOCK'
[[ "$3" != down ]] || exit 255
MOCK
  mock scp --exit 0
}

test_bashq_reports_the_example_with_its_score() {
  proof::reports cognitive-complexity deploy.sh
  assert "${STDOUT}" contains \
    "deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]"
  proof::silent cognitive-complexity "${FIXED}"
}

test_moving_the_nested_loop_to_a_function_lowers_the_score() {
  assert "$(_cognitive deploy.sh deploy::main)" == 19
  assert "$(_cognitive "${FIXED}" deploy::main)" == 7
  assert "$(_cognitive "${FIXED}" deploy::upload)" == 2
  assert "$(_cognitive "${FIXED}" deploy::usage)" == 0
  assert "$(_cognitive "${FIXED}" deploy::switch)" == 0
}

test_bashq_explain_shows_where_the_19_points_come_from() {
  capture "${BASHQ}" explain deploy.sh:deploy::main
  assert "${STATUS}" == 0
  assert "$(sed 's/ *$//' <<<"${STDOUT}")" == "$(cat <<'TXT'
deploy::main deploy.sh:15: cognitive complexity 19, cyclomatic 9, 35 lines, nesting 4

  15     │ deploy::main() {
  16     │   local dry_run=false host attempt
  17 +1  │   if [[ "${1:-}" == "-n" ]]; then  # +1 if
  18     │     dry_run=true
  19     │     shift
  20     │   fi
  21 +1  │   if [[ $# -lt 2 ]]; then  # +1 if
  22     │     deploy::usage
  23     │     return 2
  24     │   fi
  25     │   local version="$1"
  26     │   shift
  27     │
  28 +1  │   for host in "$@"; do  # +1 for
  29 +2  │     if ! ssh "${SSH_OPTS[@]}" "${host}" true; then  # +2 if (nesting 1)
  30     │       echo "skip ${host}: unreachable" >&2
  31     │       continue
  32     │     fi
  33 +2  │     if [[ "${dry_run}" == true ]]; then  # +2 if (nesting 1)
  34     │       echo "would deploy ${version} to ${host}"
  35 +1  │     else  # +1 else
  36 +3  │       for ((attempt = 1; attempt <= TRIES; attempt++)); do  # +3 for (nesting 2)
  37 +4  │         if scp "${SSH_OPTS[@]}" "app-${version}.tar.gz" "${host}:${RELEASES}/"; then  # +4 if (nesting 3)
  38     │           break
  39     │         fi
  40 +4  │         if ((attempt == TRIES)); then  # +4 if (nesting 3)
  41     │           echo "upload to ${host} failed" >&2
  42     │           return 1
  43     │         fi
  44     │         sleep $((attempt * 2))
  45     │       done
  46     │       deploy::switch "${host}" "${version}"
  47     │     fi
  48     │   done
  49     │ }
TXT
)"
}

test_the_example_and_its_fix_deploy_the_same() {
  _stand_ins
  local script
  for script in deploy.sh "${FIXED}"; do
    capture bash "${script}" 1.2 web1 down web2
    assert "${STATUS}" == 0
    assert "${STDOUT}" == $'switch web1\nswitch web2'
    assert "${STDERR}" == "skip down: unreachable"
    capture bash "${script}" -n 1.2 web1 down
    assert "${STATUS}" == 0
    assert "${STDOUT}" == "would deploy 1.2 to web1"
    assert "${STDERR}" == "skip down: unreachable"
  done
}

test_bashq_explain_prints_what_docs_metrics_shows() {
  local expected
  # The console block of "Reading a score", without its $ line.
  expected="$(awk '/^\$ bashq explain examples\/deploy\/deploy.sh:deploy::main$/ { on = 1; next }
    on && /^```$/ { exit } on' "${REPO}/docs/metrics.md")"
  assert "${expected}" !empty
  cd "${REPO}"
  capture "${BASHQ}" explain examples/deploy/deploy.sh:deploy::main
  assert "${STATUS}" == 0
  # Markdown keeps no blank at the end of a line; bashq prints one after the
  # gutter of an empty line of code.
  assert "$(sed 's/ *$//' <<<"${STDOUT}")" == "${expected}"
}

test_a_score_at_the_max_passes_and_one_over_is_reported() {
  # 15 ifs in a row cost 15; a 16th makes 16.
  local body="" i
  for i in {1..15}; do body+="  if [[ -n \$${i} ]]; then :; fi"$'\n'; done
  printf 'f() {\n%s}\n' "${body}" >at.sh
  assert "$(_cognitive at.sh f)" == 15
  proof::silent cognitive-complexity at.sh
  printf 'f() {\n%s  if [[ -n $16 ]]; then :; fi\n}\n' "${body}" >over.sh
  proof::reports cognitive-complexity over.sh
  assert "${STDOUT}" contains "over.sh:1 warning f has a cognitive complexity of 16 (max 15)"
}

test_the_top_level_is_held_to_the_same_max_on_its_first_increment() {
  local body="" i
  for i in {1..16}; do body+="if [[ -n \${${i}:-} ]]; then :; fi"$'\n'; done
  printf '#!/usr/bin/env bash\necho start\n%s' "${body}" >script.sh
  proof::reports cognitive-complexity script.sh
  assert "${STDOUT}" contains "script.sh:3 warning (top level) has a cognitive complexity of 16 (max 15)"
}

# The increments of docs/metrics.md: <cost> <body of f>.
test_each_construct_costs_what_the_table_says() {
  assert "$(_score_of "$2")" == "$1"
}
test::cases test_each_construct_costs_what_the_table_says <<'EOF'
# if: 1 + nesting; elif and else: 1 each
1 'if [[ -n $1 ]]; then :; fi'
3 'if [[ -n $1 ]]; then :; elif [[ -n $2 ]]; then :; else :; fi'
3 'for x in a; do if [[ -n $x ]]; then :; fi; done'
# elif and else raise the nesting of their body
4 'if a; then :; else if b; then :; fi; fi'
# loops: 1 + nesting
1 'for x in a; do :; done'
1 'while false; do :; done'
1 'until true; do :; done'
1 'select x in a; do break; done'
1 'for ((i = 0; i < 1; i++)); do :; done'
3 'for x in a; do for y in b; do :; done; done'
# case: once, whatever the number of branches
1 'case $1 in a) :;; b) :;; c) :;; d) :;; esac'
# a list that starts with a test is an if, and nests what follows
1 '[[ -n $1 ]] && echo "$1"'
1 '[ -n "$1" ] || echo none'
1 '(( $1 > 0 )) && echo positive'
3 'for x in a; do [[ -n $x ]] && echo "$x"; done'
3 '[[ -n $1 ]] && for x in a; do :; done'
1 '[[ -n $1 ]] || return 1'
1 '[[ -d $d ]] && cd "$d" && make'
# sequences of like operators: 1, each change of operator: 1, no nesting
1 'a && b && c'
2 'a && b || c'
1 '[[ a && b && c ]]'
2 '(( a && b || c ))'
2 'for x in a; do a && b; done'
# conditions are the structure's own: only the && costs
2 'if [[ -n $a ]] && [[ -n $b ]]; then :; fi'
# ternary: 1 + nesting, and does not nest
1 'echo $(( $1 ? 1 : 2 ))'
3 'for x in a; do echo $(( x ? 1 : 2 )); done'
2 'echo $(( a ? (b ? 1 : 2) : 3 ))'
# break N, continue N
4 'for x in a; do for y in b; do break 2; done; done'
4 'for x in a; do for y in b; do continue 2; done; done'
# recursion
1 'f'
# free: error handling, groups, subshells, defaults, plain commands
0 'cd "$1" || return 1'
0 'mkdir -p "$1" || return 1'
0 'cd "$1" || { echo "no $1" >&2; return 1; }'
1 'cd "$1" && make || return 1'
1 'for x in a; do cmd || break; cmd || continue; cmd || exit 1; done'
0 '{ a; }; ( b ); echo "${x:-default}" | sort >out'
# code in $( ), <( ) and $(( )) counts where it is
3 'for x in a; do y=$(if true; then :; fi); done'
3 'for x in a; do cat <(if true; then :; fi); done'
2 'for x in a; do echo $(( a && b )); done'
# text in strings, comments, heredocs and awk programs never counts
0 'echo "if then for while"; awk '"'"'{ if ($1) print; for (;;) x }'"'"''
0 ': # if true; then for x in y; do :; done; fi'
EOF

test_a_heredoc_body_never_counts() {
  printf 'f() {\n  cat <<X\nif true; then\n  for x in y; do :; done\nfi\nX\n}\n' >h.sh
  assert "$(_cognitive h.sh f)" == 0
}

test_every_form_of_declaration_is_measured() {
  cat >forms.sh <<'SH'
a() { if x; then :; fi; }
function b { if x; then :; fi; }
function c() { if x; then :; fi; }
d() ( if x; then :; fi )
logger::info.v-2() { if x; then :; fi; }
SH
  local name
  for name in a b c d logger::info.v-2; do
    assert "$(_cognitive forms.sh "${name}")" == 1
  done
}

test_a_nested_function_is_measured_on_its_own_from_nesting_0() {
  cat >nested.sh <<'SH'
outer() {
  for x in a; do :; done
  inner() {
    if a; then if b; then :; fi; fi
  }
}
SH
  assert "$(_cognitive nested.sh outer)" == 1
  assert "$(_cognitive nested.sh inner)" == 3
}

test_a_case_costs_1_where_an_elif_ladder_costs_one_per_value() {
  cat >ladder.sh <<'SH'
#!/usr/bin/env bash
f() {
  if [[ $1 == start ]]; then echo starting
  elif [[ $1 == stop ]]; then echo stopping
  elif [[ $1 == status ]]; then echo running
  else echo "unknown: $1"
  fi
}
for a in start stop status x; do f "$a"; done
SH
  cat >case.sh <<'SH'
#!/usr/bin/env bash
f() {
  case $1 in
    start) echo starting ;;
    stop) echo stopping ;;
    status) echo running ;;
    *) echo "unknown: $1" ;;
  esac
}
for a in start stop status x; do f "$a"; done
SH
  assert "$(_cognitive ladder.sh f)" == 4
  assert "$(_cognitive case.sh f)" == 1
  assert "$(_cognitive ladder.sh '(top level)')" == 1
  assert "$(_cognitive case.sh '(top level)')" == 1
  capture bash ladder.sh
  local ladder="${STDOUT}"
  capture bash case.sh
  assert "${STDOUT}" == $'starting\nstopping\nrunning\nunknown: x'
  assert "${ladder}" == "${STDOUT}"
}

test_an_early_continue_costs_less_and_does_the_same() {
  cat >wrapped.sh <<'SH'
f() {
  local f
  for f in "$@"; do
    if [[ -f $f ]]; then
      if [[ -s $f ]]; then echo "full: $f"; fi
    fi
  done
}
f a b c
SH
  cat >early.sh <<'SH'
f() {
  local f
  for f in "$@"; do
    [[ -f $f ]] || continue
    if [[ -s $f ]]; then echo "full: $f"; fi
  done
}
f a b c
SH
  assert "$(_cognitive wrapped.sh f)" == 6
  assert "$(_cognitive early.sh f)" == 5
  echo data >a
  : >b
  capture bash wrapped.sh
  assert "${STDOUT}" == "full: a"
  capture bash early.sh
  assert "${STDOUT}" == "full: a"
}

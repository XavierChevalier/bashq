[Documentation](../../docs/README.md) › [Rules](../README.md) › `cognitive-complexity`

# cognitive-complexity

| Reports | Default |
| --- | --- |
| a function is hard to understand: too many branches, nested too deep | on, max 15 |

## Why is this an issue?

A function's [cognitive complexity](../../docs/metrics.md#cognitive-complexity)
counts what a reader has to hold in mind to follow it: each `if`, loop,
`case` and chain of operators costs 1, and costs more the deeper it is
nested. Over 15, SonarQube's usual threshold, a function is hard to
review and easy to break: a change in an inner branch needs the whole
stack of conditions above it in mind. The rule makes no claim about what
bash does; it bounds how hard the code is to read.

### Noncompliant code example

A deploy script, `deploy.sh`, that retries the upload in a loop nested in
the loop on the hosts:

```bash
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
```

bashq reports `deploy::main`:

```text
deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]
```

`bashq explain deploy.sh:deploy::main` prints the function with the cost
of each line beside it, and shows where its 19 points come from: the
upload loop and its two `if`s pay for the three levels around them. The
`for` on the hosts costs 1; the `if`s in its body cost 2 each, and the
`else` 1; the retry loop, at nesting 2, costs 3; and the two `if`s inside
it, at nesting 3, cost 4 each.

## How to fix it

Run `bashq explain <file>:<function>` and look for the biggest
increments. They are the deepest structures:

- return early instead of nesting: `[[ -f $f ]] || continue` rather than
  `if [[ -f $f ]]; then …; fi` around the whole loop body;
- move a nested loop or a `case` branch into a function of its own;
- replace an `if`/`elif` ladder on one value with a `case`, which costs 1
  in total.

### Compliant solution

The retry loop moves to `deploy::upload`, and a `continue` replaces the
`else`:

```bash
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
```

bashq reports nothing: `deploy::main` costs 7 and `deploy::upload` 2. The
script does what it did: it switches the hosts it reaches, skips an
unreachable one with a message on stderr, and with `-n` only prints what
it would deploy.

An `if`/`elif` ladder on one value (`ladder.sh`) costs 1 per value; a
`case` (`case.sh`) costs 1, and prints the same:

```bash
#!/usr/bin/env bash
f() {
  if [[ $1 == start ]]; then echo starting
  elif [[ $1 == stop ]]; then echo stopping
  elif [[ $1 == status ]]; then echo running
  else echo "unknown: $1"
  fi
}
for a in start stop status x; do f "$a"; done
```

```bash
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
```

In `ladder.sh`, `f` costs 4; in `case.sh`, 1. Both scripts print
`starting`, `stopping`, `running` and `unknown: x`.

An early `continue` (`early.sh`) costs less than an `if` around the rest
of the loop (`wrapped.sh`), and does the same:

```bash
f() {
  local f
  for f in "$@"; do
    if [[ -f $f ]]; then
      if [[ -s $f ]]; then echo "full: $f"; fi
    fi
  done
}
f a b c
```

```bash
f() {
  local f
  for f in "$@"; do
    [[ -f $f ]] || continue
    if [[ -s $f ]]; then echo "full: $f"; fi
  done
}
f a b c
```

`f` costs 6 in `wrapped.sh` and 5 in `early.sh`, and both print `full: a`
when `a` holds data and `b` is empty.

## What bashq reports

A function whose cognitive complexity is over the max: 15 passes, 16 is
reported. The finding is on the line of the function's name.

```text
over.sh:1 warning f has a cognitive complexity of 16 (max 15) [cognitive-complexity]
```

The code outside functions is held to the same max, as `(top level)`: a
script with no function at all is not exempt. Its finding is on the line
of its first `if`, loop or operator that costs something.

```text
script.sh:3 warning (top level) has a cognitive complexity of 16 (max 15) [cognitive-complexity]
```

The score follows the [increments of docs/metrics.md](../../docs/metrics.md#increments).
Each function below holds one construct; the comment is what bashq
metrics gives it:

```bash
if_() { if [[ -n $1 ]]; then :; fi; }                                                     # 1
if_elif_else() { if [[ -n $1 ]]; then :; elif [[ -n $2 ]]; then :; else :; fi; }          # 3
if_in_for() { for x in a; do if [[ -n $x ]]; then :; fi; done; }                          # 3
if_in_else() { if a; then :; else if b; then :; fi; fi; }                                 # 4
for_() { for x in a; do :; done; }                                                        # 1
while_() { while false; do :; done; }                                                     # 1
until_() { until true; do :; done; }                                                      # 1
select_() { select x in a; do break; done; }                                              # 1
for_arith() { for ((i = 0; i < 1; i++)); do :; done; }                                    # 1
for_in_for() { for x in a; do for y in b; do :; done; done; }                             # 3
case_4_branches() { case $1 in a) :;; b) :;; c) :;; d) :;; esac; }                        # 1
test_and() { [[ -n $1 ]] && echo "$1"; }                                                  # 1
test_or() { [ -n "$1" ] || echo none; }                                                   # 1
arith_and() { (( $1 > 0 )) && echo positive; }                                            # 1
test_and_in_for() { for x in a; do [[ -n $x ]] && echo "$x"; done; }                      # 3
test_and_for() { [[ -n $1 ]] && for x in a; do :; done; }                                 # 3
test_or_return() { [[ -n $1 ]] || return 1; }                                             # 1
test_and_and() { [[ -d $d ]] && cd "$d" && make; }                                        # 1
and_and() { a && b && c; }                                                                # 1
and_or() { a && b || c; }                                                                 # 2
test_and_and_inside() { [[ a && b && c ]]; }                                              # 1
arith_and_or() { (( a && b || c )); }                                                     # 2
and_in_for() { for x in a; do a && b; done; }                                             # 2
if_two_tests() { if [[ -n $a ]] && [[ -n $b ]]; then :; fi; }                             # 2
ternary() { echo $(( $1 ? 1 : 2 )); }                                                     # 1
ternary_in_for() { for x in a; do echo $(( x ? 1 : 2 )); done; }                          # 3
ternary_in_ternary() { echo $(( a ? (b ? 1 : 2) : 3 )); }                                 # 2
break_2() { for x in a; do for y in b; do break 2; done; done; }                          # 4
continue_2() { for x in a; do for y in b; do continue 2; done; done; }                    # 4
recursion() { recursion; }                                                                # 1
cd_or_return() { cd "$1" || return 1; }                                                   # 0
mkdir_or_return() { mkdir -p "$1" || return 1; }                                          # 0
cd_or_block() { cd "$1" || { echo "no $1" >&2; return 1; }; }                             # 0
cd_and_make_or_return() { cd "$1" && make || return 1; }                                  # 1
or_jumps_in_for() { for x in a; do cmd || break; cmd || continue; cmd || exit 1; done; }  # 1
groups_defaults() { { a; }; ( b ); echo "${x:-default}" | sort >out; }                    # 0
if_in_subst_in_for() { for x in a; do y=$(if true; then :; fi); done; }                   # 3
if_in_procsubst_in_for() { for x in a; do cat <(if true; then :; fi); done; }             # 3
and_in_arith_in_for() { for x in a; do echo $(( a && b )); done; }                        # 2
```

Every form of declaration is measured. A nested function is measured on
its own, from nesting 0, and its code does not count in the function
around it:

```bash
a() { if x; then :; fi; }                 # 1
function b { if x; then :; fi; }          # 1
function c() { if x; then :; fi; }        # 1
d() ( if x; then :; fi )                  # 1
logger::info.v-2() { if x; then :; fi; }  # 1
outer() {                                 # 1: the loop only
  for x in a; do :; done
  inner() {                               # 3
    if a; then if b; then :; fi; fi
  }
}
```

## What is not reported

- error handling: a command followed by `|| return`, `|| exit`,
  `|| break`, `|| continue` or `|| { …; return 1; }` costs nothing (in
  the list above, `cd_or_return` is 0); a test followed by `|| return`
  is a decision and costs 1 (`test_or_return`);
- `{ … }` groups, `( … )` subshells, `${x:-default}`, plain commands and
  pipelines;
- text in strings, comments and heredocs, and the awk, jq or SQL programs
  passed as arguments: only the syntax tree counts.

```bash
f() {  # costs 0
  echo "if then for while"; awk '{ if ($1) print; for (;;) x }'
  : # if true; then for x in y; do :; done; fi
  cat <<X
if true; then
  for x in y; do :; done
fi
X
}
```

## Resources

- [docs/metrics.md](../../docs/metrics.md#cognitive-complexity): the increments,
  and how to read `bashq explain`.
- [SonarSource: Cognitive Complexity](https://www.sonarsource.com/resources/cognitive-complexity/),
  the measure bashq adapts to bash.
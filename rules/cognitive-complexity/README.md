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

A deploy script that retries the upload in a loop nested in the loop on
the hosts:

```bash file=deploy.sh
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

bashq reports `deploy::main`, and `bashq explain` shows where its 19
points come from: the upload loop and its two `if`s pay for the three
levels around them.

```console
$ bashq check --rule cognitive-complexity deploy.sh
deploy.sh:15 warning deploy::main has a cognitive complexity of 19 (max 15) [cognitive-complexity]

✗ 1 issue: cognitive-complexity 1 (1 file, 3 functions)
$ bashq explain deploy.sh:deploy::main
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
```

<!--
Stand-ins for ssh and scp: the host named down is unreachable.

```bash run
mkdir -p bin
printf '#!/bin/sh\n[ "$3" != down ]\n' >bin/ssh
printf '#!/bin/sh\nexit 0\n' >bin/scp
chmod +x bin/ssh bin/scp
PATH="$PWD/bin:$PATH"
```
-->

With `ssh` and `scp` replaced by stand-ins (the host `down` is
unreachable), the script deploys:

```console
$ bash deploy.sh 1.2 web1 down web2
switch web1
skip down: unreachable
switch web2
$ bash deploy.sh -n 1.2 web1 down
would deploy 1.2 to web1
skip down: unreachable
```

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

```bash file=deploy.sh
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

```console
$ bashq check --rule cognitive-complexity deploy.sh
✓ No issues (1 file, 4 functions)
$ bashq metrics --format tsv deploy.sh | cut -f3,4
function	cognitive
deploy::main	7
deploy::upload	2
deploy::usage	0
deploy::switch	0
$ bash deploy.sh 1.2 web1 down web2
switch web1
skip down: unreachable
switch web2
$ bash deploy.sh -n 1.2 web1 down
would deploy 1.2 to web1
skip down: unreachable
```

An `if`/`elif` ladder on one value costs 1 per value; a `case` costs 1,
and prints the same:

```bash file=ladder.sh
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

```bash file=case.sh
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

```console
$ bashq metrics --format tsv ladder.sh case.sh | cut -f1,3,4
path	function	cognitive
ladder.sh	f	4
case.sh	f	1
case.sh	(top level)	1
ladder.sh	(top level)	1
$ bash ladder.sh
starting
stopping
running
unknown: x
$ bash case.sh
starting
stopping
running
unknown: x
```

An early `continue` costs less than an `if` around the rest of the loop,
and does the same:

```bash file=wrapped.sh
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

```bash file=early.sh
f() {
  local f
  for f in "$@"; do
    [[ -f $f ]] || continue
    if [[ -s $f ]]; then echo "full: $f"; fi
  done
}
f a b c
```

```console
$ bashq metrics --format tsv wrapped.sh early.sh | cut -f1,3,4
path	function	cognitive
wrapped.sh	f	6
early.sh	f	5
$ echo data >a; : >b
$ bash wrapped.sh
full: a
$ bash early.sh
full: a
```

## What bashq reports

A function whose cognitive complexity is over the max: 15 passes, 16 is
reported. The finding is on the line of the function's name.

```console
$ { echo 'f() {'; for i in $(seq 15); do echo "  if [[ -n \$$i ]]; then :; fi"; done; echo '}'; } >at.sh
$ bashq check --rule cognitive-complexity at.sh
✓ No issues (1 file, 1 function)
$ { echo 'f() {'; for i in $(seq 16); do echo "  if [[ -n \$$i ]]; then :; fi"; done; echo '}'; } >over.sh
$ bashq check --rule cognitive-complexity over.sh
over.sh:1 warning f has a cognitive complexity of 16 (max 15) [cognitive-complexity]

✗ 1 issue: cognitive-complexity 1 (1 file, 1 function)
```

The code outside functions is held to the same max, as `(top level)`: a
script with no function at all is not exempt. Its finding is on the line
of its first `if`, loop or operator that costs something.

```console
$ { echo '#!/usr/bin/env bash'; echo 'echo start'; for i in $(seq 16); do echo "if [[ -n \${$i:-} ]]; then :; fi"; done; } >script.sh
$ bashq check --rule cognitive-complexity script.sh
script.sh:3 warning (top level) has a cognitive complexity of 16 (max 15) [cognitive-complexity]

✗ 1 issue: cognitive-complexity 1 (1 file, 0 functions)
```

The score follows the [increments of docs/metrics.md](../../docs/metrics.md#increments).
Each function of this file holds one construct; `bashq metrics` prints
what it costs:

```bash file=costs.sh
if_() { if [[ -n $1 ]]; then :; fi; }
if_elif_else() { if [[ -n $1 ]]; then :; elif [[ -n $2 ]]; then :; else :; fi; }
if_in_for() { for x in a; do if [[ -n $x ]]; then :; fi; done; }
if_in_else() { if a; then :; else if b; then :; fi; fi; }
for_() { for x in a; do :; done; }
while_() { while false; do :; done; }
until_() { until true; do :; done; }
select_() { select x in a; do break; done; }
for_arith() { for ((i = 0; i < 1; i++)); do :; done; }
for_in_for() { for x in a; do for y in b; do :; done; done; }
case_4_branches() { case $1 in a) :;; b) :;; c) :;; d) :;; esac; }
test_and() { [[ -n $1 ]] && echo "$1"; }
test_or() { [ -n "$1" ] || echo none; }
arith_and() { (( $1 > 0 )) && echo positive; }
test_and_in_for() { for x in a; do [[ -n $x ]] && echo "$x"; done; }
test_and_for() { [[ -n $1 ]] && for x in a; do :; done; }
test_or_return() { [[ -n $1 ]] || return 1; }
test_and_and() { [[ -d $d ]] && cd "$d" && make; }
and_and() { a && b && c; }
and_or() { a && b || c; }
test_and_and_inside() { [[ a && b && c ]]; }
arith_and_or() { (( a && b || c )); }
and_in_for() { for x in a; do a && b; done; }
if_two_tests() { if [[ -n $a ]] && [[ -n $b ]]; then :; fi; }
ternary() { echo $(( $1 ? 1 : 2 )); }
ternary_in_for() { for x in a; do echo $(( x ? 1 : 2 )); done; }
ternary_in_ternary() { echo $(( a ? (b ? 1 : 2) : 3 )); }
break_2() { for x in a; do for y in b; do break 2; done; done; }
continue_2() { for x in a; do for y in b; do continue 2; done; done; }
recursion() { recursion; }
cd_or_return() { cd "$1" || return 1; }
mkdir_or_return() { mkdir -p "$1" || return 1; }
cd_or_block() { cd "$1" || { echo "no $1" >&2; return 1; }; }
cd_and_make_or_return() { cd "$1" && make || return 1; }
or_jumps_in_for() { for x in a; do cmd || break; cmd || continue; cmd || exit 1; done; }
groups_defaults() { { a; }; ( b ); echo "${x:-default}" | sort >out; }
if_in_subst_in_for() { for x in a; do y=$(if true; then :; fi); done; }
if_in_procsubst_in_for() { for x in a; do cat <(if true; then :; fi); done; }
and_in_arith_in_for() { for x in a; do echo $(( a && b )); done; }
```

```console
$ bashq metrics --format tsv costs.sh | cut -f3,4
function	cognitive
if_in_else	4
break_2	4
continue_2	4
if_elif_else	3
if_in_for	3
for_in_for	3
test_and_in_for	3
test_and_for	3
ternary_in_for	3
if_in_subst_in_for	3
if_in_procsubst_in_for	3
and_or	2
arith_and_or	2
and_in_for	2
if_two_tests	2
ternary_in_ternary	2
and_in_arith_in_for	2
if_	1
for_	1
while_	1
until_	1
select_	1
for_arith	1
case_4_branches	1
test_and	1
test_or	1
arith_and	1
test_or_return	1
test_and_and	1
and_and	1
test_and_and_inside	1
ternary	1
recursion	1
cd_and_make_or_return	1
or_jumps_in_for	1
cd_or_return	0
mkdir_or_return	0
cd_or_block	0
groups_defaults	0
```

Every form of declaration is measured. A nested function is measured on
its own, from nesting 0, and its code does not count in the function
around it:

```bash file=forms.sh
a() { if x; then :; fi; }
function b { if x; then :; fi; }
function c() { if x; then :; fi; }
d() ( if x; then :; fi )
logger::info.v-2() { if x; then :; fi; }
outer() {
  for x in a; do :; done
  inner() {
    if a; then if b; then :; fi; fi
  }
}
```

```console
$ bashq metrics --format tsv forms.sh | cut -f3,4
function	cognitive
inner	3
a	1
b	1
c	1
d	1
logger::info.v-2	1
outer	1
```

## What is not reported

- error handling: a command followed by `|| return`, `|| exit`,
  `|| break`, `|| continue` or `|| { …; return 1; }` costs nothing (in
  `costs.sh` above, `cd_or_return` is 0); a test followed by `|| return`
  is a decision and costs 1 (`test_or_return`);
- `{ … }` groups, `( … )` subshells, `${x:-default}`, plain commands and
  pipelines;
- text in strings, comments and heredocs, and the awk, jq or SQL programs
  passed as arguments: only the syntax tree counts.

```bash file=text.sh
f() {
  echo "if then for while"; awk '{ if ($1) print; for (;;) x }'
  : # if true; then for x in y; do :; done; fi
  cat <<X
if true; then
  for x in y; do :; done
fi
X
}
```

```console
$ bashq metrics --format tsv text.sh | cut -f3,4
function	cognitive
f	0
```

## Resources

- [docs/metrics.md](../../docs/metrics.md#cognitive-complexity): the increments,
  and how to read `bashq explain`.
- [SonarSource: Cognitive Complexity](https://www.sonarsource.com/resources/cognitive-complexity/),
  the measure bashq adapts to bash.

[Documentation](../../docs/README.md) › [Rules](../README.md) › `cyclomatic-complexity`

# cyclomatic-complexity

| Reports | Default |
| --- | --- |
| a function has too many paths to test | off, max 20 |

## Why is this an issue?

A function's [cyclomatic complexity](../../docs/metrics.md#cyclomatic-complexity)
is the number of paths through it: 1, plus 1 for each decision. It is the
number of test cases that run each branch once. A function with many paths
needs many tests, and the ones nobody wrote hide the bugs. The rule makes no
claim about what bash does; it bounds the tests a function needs.

The rule is off by default: [cognitive complexity](../cognitive-complexity/README.md)
says more about how hard the code is to read, and a flat list of branches
is easy to read but has many paths. Turn it on when you want a bound on the
test cases a function needs:

```yaml
rules:
  cyclomatic-complexity: {enabled: true, max: 10}
```

### Noncompliant code example

A function that tests its argument against eleven values, one `if` each:
12 paths, flat, so its cognitive complexity stays at 11.

```bash file=route.sh
#!/usr/bin/env bash
route() {
  if [[ $1 == c1 ]]; then echo 1; fi
  if [[ $1 == c2 ]]; then echo 2; fi
  if [[ $1 == c3 ]]; then echo 3; fi
  if [[ $1 == c4 ]]; then echo 4; fi
  if [[ $1 == c5 ]]; then echo 5; fi
  if [[ $1 == c6 ]]; then echo 6; fi
  if [[ $1 == c7 ]]; then echo 7; fi
  if [[ $1 == c8 ]]; then echo 8; fi
  if [[ $1 == c9 ]]; then echo 9; fi
  if [[ $1 == c10 ]]; then echo 10; fi
  if [[ $1 == c11 ]]; then echo 11; fi
}
route "$@"
```

```bash file=.bashq.yaml
rules:
  cyclomatic-complexity: {enabled: true, max: 10}
```

With the configuration above, bashq reports it; `bashq metrics` shows both
measures:

```console
$ bashq check --rule cyclomatic-complexity route.sh
route.sh:2 warning route has a cyclomatic complexity of 12 (max 10) [cyclomatic-complexity]

✗ 1 issue: cyclomatic-complexity 1 (1 file, 1 function)
$ bashq metrics --format tsv route.sh | cut -f3-5
function	cognitive	cyclomatic
route	11	12
$ bash route.sh c7
7
```

## How to fix it

Replace the branches on one value with a `case` whose patterns group the
values (`c*)` is one branch, so one path), or with a lookup in an
associative array; split a function that does several things, so that each
part is tested on its own.

### Compliant solution

One branch, 2 paths, whatever the number of values:

```bash file=route.sh
#!/usr/bin/env bash
route() {
  case $1 in
    c*) echo "${1#c}" ;;
  esac
}
route "$@"
```

```console
$ bashq check --rule cyclomatic-complexity route.sh
✓ No issues (1 file, 1 function)
$ bash route.sh c7
7
```

## What bashq reports

A function, or the code outside functions as `(top level)`, whose
cyclomatic complexity is over the max: with the default of 20, 20 passes
and 21 is reported. The finding is on the line of the function's name.

```console
$ rm .bashq.yaml
$ { echo 'f() {'; for i in $(seq 19); do echo "  [[ \$1 == $i ]] && echo $i"; done; echo '}'; } >at.sh
$ bashq check --rule cyclomatic-complexity at.sh
✓ No issues (1 file, 1 function)
$ bashq metrics --format tsv at.sh | cut -f3,5
function	cyclomatic
f	20
$ { echo 'f() {'; for i in $(seq 20); do echo "  [[ \$1 == $i ]] && echo $i"; done; echo '}'; } >over.sh
$ bashq check --rule cyclomatic-complexity over.sh
over.sh:1 warning f has a cyclomatic complexity of 21 (max 20) [cyclomatic-complexity]

✗ 1 issue: cyclomatic-complexity 1 (1 file, 1 function)
```

Off by default means that a plain `bashq check` does not run it, even with
a lower max; `--rule` or `enabled: true` turns it on:

```console
$ bashq rules | grep cyclomatic
cyclomatic-complexity           off    20    a function has too many paths to test
$ bashq check --shellcheck never --max cyclomatic-complexity=10 over.sh | grep -c cyclomatic-complexity
0
$ bashq check --rule cyclomatic-complexity --max cyclomatic-complexity=10 over.sh
over.sh:1 warning f has a cyclomatic complexity of 21 (max 10) [cyclomatic-complexity]

✗ 1 issue: cyclomatic-complexity 1 (1 file, 1 function)
```

The code outside functions is checked:

```bash file=top.sh
#!/usr/bin/env bash
if [[ -n ${1:-} ]]; then :; fi
if [[ -n ${2:-} ]]; then :; fi
```

```console
$ bashq check --rule cyclomatic-complexity --max cyclomatic-complexity=2 top.sh
top.sh:2 warning (top level) has a cyclomatic complexity of 3 (max 2) [cyclomatic-complexity]

✗ 1 issue: cyclomatic-complexity 1 (1 file, 0 functions)
```

The decisions are those of [docs/metrics.md](../../docs/metrics.md#cyclomatic-complexity).
Each function of this file holds one; `bashq metrics` prints its paths:

```bash file=paths.sh
straight() { echo straight; local x=1; cmd | sort; }
if_() { if a; then :; fi; }
if_elif_else() { if a; then :; elif b; then :; else :; fi; }
for_() { for x in a; do :; done; }
while_() { while a; do :; done; }
until_() { until a; do :; done; }
select_() { select x in a; do break; done; }
for_arith() { for ((i = 0; i < 2; i++)); do :; done; }
case_3_branches() { case $1 in a) :;; b) :;; c) :;; esac; }
case_2_branches_and_catch_all() { case $1 in a) :;; b) :;; *) :;; esac; }
and_or() { a && b || c; }
and_or_in_test() { [[ a && b || c ]]; }
and_or_in_arith() { (( a && b || c )); }
cd_or_return() { cd "$1" || return 1; }
ternary() { echo $(( a ? 1 : 2 )); }
```

```console
$ bashq metrics --format tsv paths.sh | cut -f3,5
function	cyclomatic
if_elif_else	3
and_or	3
and_or_in_test	3
and_or_in_arith	3
if_	2
for_	2
while_	2
until_	2
select_	2
for_arith	2
case_3_branches	4
case_2_branches_and_catch_all	3
ternary	2
straight	1
cd_or_return	2
```

## What is not reported

- `else` and the catch-all `*)` of a `case`: they add no decision;
- plain commands, pipelines, assignments;
- unlike cognitive complexity, error handling is not free: each `&&` and
  `||` is a path (`cd_or_return` above has 2).

## Resources

- [docs/metrics.md](../../docs/metrics.md#cyclomatic-complexity): what counts as a
  decision.

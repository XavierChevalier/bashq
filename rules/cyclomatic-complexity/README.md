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

A function, in `route.sh`, that tests its argument against eleven values,
one `if` each: 12 paths, flat, so its cognitive complexity stays at 11.

```bash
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

With this `.bashq.yaml`:

```yaml
rules:
  cyclomatic-complexity: {enabled: true, max: 10}
```

bashq reports it, with a cyclomatic complexity of 12 where `bashq metrics`
gives a cognitive complexity of 11. `bash route.sh c7` prints `7`.

```text
route.sh:2 warning route has a cyclomatic complexity of 12 (max 10) [cyclomatic-complexity]
```

## How to fix it

Replace the branches on one value with a `case` whose patterns group the
values (`c*)` is one branch, so one path), or with a lookup in an
associative array; split a function that does several things, so that each
part is tested on its own.

### Compliant solution

One branch, 2 paths, whatever the number of values:

```bash
#!/usr/bin/env bash
route() {
  case $1 in
    c*) echo "${1#c}" ;;
  esac
}
route "$@"
```

bashq reports nothing, and `bash route.sh c7` still prints `7`.

## What bashq reports

A function, or the code outside functions as `(top level)`, whose
cyclomatic complexity is over the max: with the default of 20, 20 passes
and 21 is reported. The finding is on the line of the function's name.

Twenty lines of `[[ $1 == N ]] && echo N` make 21 paths:

```text
over.sh:1 warning f has a cyclomatic complexity of 21 (max 20) [cyclomatic-complexity]
```

Nineteen make 20, which passes.

Off by default means that a plain `bashq check` does not run it, even with
a lower max; `--rule` or `enabled: true` turns it on.

`bashq rules` lists it as `off`, with a max of 20. `bashq check --max
cyclomatic-complexity=10 over.sh` reports nothing for this rule; with
`--rule cyclomatic-complexity` added, it reports `over.sh` with `(max 10)`.

The code outside functions is checked: with `--max
cyclomatic-complexity=2`, this `top.sh` is reported on line 2, the line of
its first `if`, with 3 paths.

```bash
#!/usr/bin/env bash
if [[ -n ${1:-} ]]; then :; fi
if [[ -n ${2:-} ]]; then :; fi
```

The decisions are those of [docs/metrics.md](../../docs/metrics.md#cyclomatic-complexity).
Each function below holds one; the comment is the number of paths `bashq
metrics` gives it:

```bash
straight() { echo straight; local x=1; cmd | sort; }                       # 1
if_() { if a; then :; fi; }                                                # 2
if_elif_else() { if a; then :; elif b; then :; else :; fi; }               # 3
for_() { for x in a; do :; done; }                                         # 2
while_() { while a; do :; done; }                                          # 2
until_() { until a; do :; done; }                                          # 2
select_() { select x in a; do break; done; }                               # 2
for_arith() { for ((i = 0; i < 2; i++)); do :; done; }                     # 2
case_3_branches() { case $1 in a) :;; b) :;; c) :;; esac; }                # 4
case_2_branches_and_catch_all() { case $1 in a) :;; b) :;; *) :;; esac; }  # 3
and_or() { a && b || c; }                                                  # 3
and_or_in_test() { [[ a && b || c ]]; }                                    # 3
and_or_in_arith() { (( a && b || c )); }                                   # 3
cd_or_return() { cd "$1" || return 1; }                                    # 2
ternary() { echo $(( a ? 1 : 2 )); }                                       # 2
```

## What is not reported

- `else` and the catch-all `*)` of a `case`: they add no decision;
- plain commands, pipelines, assignments;
- unlike cognitive complexity, error handling is not free: each `&&` and
  `||` is a path (`cd_or_return` above has 2).

## Resources

- [docs/metrics.md](../../docs/metrics.md#cyclomatic-complexity): what counts as a
  decision.
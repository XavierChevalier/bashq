[Documentation](../../docs/README.md) › [Rules](../README.md) › `condition-complexity`

# condition-complexity

| Reports | Default |
| --- | --- |
| a condition chains too many && and \|\| | on, max 3 |

## Why is this an issue?

A condition that chains many `&&` and `||` has to be read whole, and its
precedence worked out, before the reader knows when the branch runs. Each
operator doubles the cases to think about, and the one that is wrong hides
among the others. The default of 3 is SonarQube's. The rule makes no claim
about what bash does; it bounds a condition.

### Noncompliant code example

`check.sh` deploys a release or a hotfix, confirmed, to a host that is
neither empty nor localhost:

```bash
#!/usr/bin/env bash
deployable() {
  if [[ -n $1 && $1 != localhost ]] && [[ $2 == release || $2 == hotfix ]] && [[ $3 == yes ]]; then
    echo "deploy $1"
  fi
}
deployable "$@"
```

bashq reports the condition of the `if`, which chains four operators:

```text
check.sh:3:3 warning condition has 4 logical operators (max 3) [condition-complexity]
```

## How to fix it

Name the parts: move a test into a function, `if is_host "$1"; then`, or
into a variable, `local is_release=false; [[ … ]] && is_release=true`.

### Compliant solution

The same decision, for the same arguments: `web1 release yes` and `web1
hotfix yes` deploy, `localhost release yes`, `web1 feature yes`, `web1
release no` and an empty host print nothing. bashq reports nothing.

```bash
#!/usr/bin/env bash
is_host() { [[ -n $1 && $1 != localhost ]]; }
is_release() { [[ $1 == release || $1 == hotfix ]]; }
deployable() {
  if is_host "$1" && is_release "$2" && [[ $3 == yes ]]; then
    echo "deploy $1"
  fi
}
deployable "$@"
```

## What bashq reports

A condition with more `&&` and `||` than the max: 3 pass, 4 are reported.
The finding is on the condition.

```text
over.sh:2:3 warning condition has 4 logical operators (max 3) [condition-complexity]
```

What counts as one condition:

- the condition of an `if`, `elif`, `while` or `until`: the `&&` and `||`
  between its commands, plus those inside its `[[ … ]]`, `(( … ))` and
  `[ … -a … -o … ]`. `if [[ a && b ]] && c; then` has 2;
- every other `[[ … ]]` and `(( … ))`, on its own.

With a max of 1, bashq reports each condition of this function, on the
line and column where it starts, with its count in the comment:

```bash
f() {
  if [[ a && b ]] && c; then :; fi                              # 2
  if false; then :; elif [[ a || b ]] && c; then :; fi          # 2, at the elif's condition
  while a && b || c && d; do :; done                            # 3
  until [[ a && b ]] && (( c || d )); do :; done                # 3
  if [ "$a" = 1 -a "$b" = 2 -o "$c" = 3 ] && d; then :; fi      # 3
  x=1; [[ a && b && c || d ]]                                   # 3, at the [[
  (( a && b || c && d ))                                        # 3
}
```

`condition-complexity` is a measure rule: a [baseline](../../docs/baseline.md) row
holds the most operators tolerated in one condition of the function. Other
conditions up to that count pass; one over it fails the check, and bashq
then lists every condition of the function over the max.

With this `lib.sh`, `bashq baseline` writes one row for `f`, with the
value 4, the condition of 4 operators:

```bash
f() {
  if [[ a && b && c && d && e ]]; then :; fi
  if [[ a && b && c && d ]]; then :; fi
}
```

When a condition of 4 replaces the one of 3, the check still passes. When
one of 5 does, it fails with status 1, and lists both conditions over the
max:

```text
lib.sh:2:3 warning condition has 5 logical operators (max 3) (baseline allows 4) [condition-complexity]
lib.sh:3:3 warning condition has 4 logical operators (max 3) (baseline allows 4) [condition-complexity]
```

## What is not reported

A chain of commands outside a condition, `mkdir -p d && cd d && make`, is
not a condition: it runs steps, and the
[cognitive complexity](../cognitive-complexity/README.md) counts it. Even
with a max of 1, this function passes:

```bash
f() {
  mkdir -p d && cd d && make && make install && echo done
}
```

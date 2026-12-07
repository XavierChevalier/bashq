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

```bash file=check.sh
#!/usr/bin/env bash
deployable() {
  if [[ -n $1 && $1 != localhost ]] && [[ $2 == release || $2 == hotfix ]] && [[ $3 == yes ]]; then
    echo "deploy $1"
  fi
}
deployable "$@"
```

```console
$ bashq check --rule condition-complexity check.sh
check.sh:3:3 warning condition has 4 logical operators (max 3) [condition-complexity]

✗ 1 issue: condition-complexity 1 (1 file, 1 function)
$ for args in "web1 release yes" "web1 hotfix yes" "localhost release yes" "web1 feature yes" "web1 release no" "'' release yes"; do
>   echo "$args: $(eval "bash check.sh $args")"
> done
web1 release yes: deploy web1
web1 hotfix yes: deploy web1
localhost release yes:
web1 feature yes:
web1 release no:
'' release yes:
```

## How to fix it

Name the parts: move a test into a function, `if is_host "$1"; then`, or
into a variable, `local is_release=false; [[ … ]] && is_release=true`.

### Compliant solution

The same decision, for the same arguments:

```bash file=check.sh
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

```console
$ bashq check --rule condition-complexity check.sh
✓ No issues (1 file, 3 functions)
$ for args in "web1 release yes" "web1 hotfix yes" "localhost release yes" "web1 feature yes" "web1 release no" "'' release yes"; do
>   echo "$args: $(eval "bash check.sh $args")"
> done
web1 release yes: deploy web1
web1 hotfix yes: deploy web1
localhost release yes:
web1 feature yes:
web1 release no:
'' release yes:
```

## What bashq reports

A condition with more `&&` and `||` than the max: 3 pass, 4 are reported.
The finding is on the condition.

```console
$ printf 'f() {\n  [[ a && b && c && d ]]\n}\n' >at.sh
$ bashq check --rule condition-complexity at.sh
✓ No issues (1 file, 1 function)
$ printf 'f() {\n  [[ a && b && c && d && e ]]\n}\n' >over.sh
$ bashq check --rule condition-complexity over.sh
over.sh:2:3 warning condition has 4 logical operators (max 3) [condition-complexity]

✗ 1 issue: condition-complexity 1 (1 file, 1 function)
```

What counts as one condition:

- the condition of an `if`, `elif`, `while` or `until`: the `&&` and `||`
  between its commands, plus those inside its `[[ … ]]`, `(( … ))` and
  `[ … -a … -o … ]`. `if [[ a && b ]] && c; then` has 2;
- every other `[[ … ]]` and `(( … ))`, on its own.

With a max of 1, bashq prints the count of each:

```bash file=conditions.sh
f() {
  if [[ a && b ]] && c; then :; fi
  if false; then :; elif [[ a || b ]] && c; then :; fi
  while a && b || c && d; do :; done
  until [[ a && b ]] && (( c || d )); do :; done
  if [ "$a" = 1 -a "$b" = 2 -o "$c" = 3 ] && d; then :; fi
  x=1; [[ a && b && c || d ]]
  (( a && b || c && d ))
}
```

```console
$ bashq check --rule condition-complexity --max condition-complexity=1 conditions.sh
conditions.sh:2:3 warning condition has 2 logical operators (max 1) [condition-complexity]
conditions.sh:3:21 warning condition has 2 logical operators (max 1) [condition-complexity]
conditions.sh:4:3 warning condition has 3 logical operators (max 1) [condition-complexity]
conditions.sh:5:3 warning condition has 3 logical operators (max 1) [condition-complexity]
conditions.sh:6:3 warning condition has 3 logical operators (max 1) [condition-complexity]
conditions.sh:7:8 warning condition has 3 logical operators (max 1) [condition-complexity]
conditions.sh:8:3 warning condition has 3 logical operators (max 1) [condition-complexity]

✗ 7 issues: condition-complexity 7 (1 file, 1 function)
```

`condition-complexity` is a measure rule: a [baseline](../../docs/baseline.md) row
holds the most operators tolerated in one condition of the function. Other
conditions up to that count pass; one over it fails the check, and bashq
then lists every condition of the function over the max.

```bash file=lib.sh
f() {
  if [[ a && b && c && d && e ]]; then :; fi
  if [[ a && b && c && d ]]; then :; fi
}
```

```console
$ bashq baseline --baseline base.tsv --rule condition-complexity lib.sh
wrote base.tsv: 1 row for 1 issue
$ grep condition-complexity base.tsv
condition-complexity	lib.sh	f	4
$ printf 'f() {\n  [[ a || b || c || d || e ]]\n  if [[ a && b && c && d && e ]]; then :; fi\n}\n' >lib.sh
$ bashq check --baseline base.tsv --rule condition-complexity lib.sh; echo "exit status: $?"
✓ No issues (1 file, 1 function; 2 baselined)
exit status: 0
$ printf 'f() {\n  [[ a || b || c || d || e || f ]]\n  if [[ a && b && c && d && e ]]; then :; fi\n}\n' >lib.sh
$ bashq check --baseline base.tsv --rule condition-complexity lib.sh; echo "exit status: $?"
lib.sh:2:3 warning condition has 5 logical operators (max 3) (baseline allows 4) [condition-complexity]
lib.sh:3:3 warning condition has 4 logical operators (max 3) (baseline allows 4) [condition-complexity]

✗ 2 issues: condition-complexity 2 (1 file, 1 function)
exit status: 1
```

## What is not reported

A chain of commands outside a condition, `mkdir -p d && cd d && make`, is
not a condition: it runs steps, and the
[cognitive complexity](../cognitive-complexity/README.md) counts it.

```bash file=steps.sh
f() {
  mkdir -p d && cd d && make && make install && echo done
}
```

```console
$ bashq check --rule condition-complexity --max condition-complexity=1 steps.sh
✓ No issues (1 file, 1 function)
```

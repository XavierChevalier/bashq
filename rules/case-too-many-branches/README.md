[Documentation](../../docs/README.md) › [Rules](../README.md) › `case-too-many-branches`

# case-too-many-branches

| Reports | Default |
| --- | --- |
| a case has too many branches | on, max 30 |

## Why is this an issue?

A `case` of more than thirty branches does not fit on a screen: the reader
cannot see which values it handles, a new value is added at the wrong
place, and two branches for the same value go unnoticed (the first one
wins). The default of 30 is SonarQube's. The rule makes no claim about
what bash does; it bounds a count.

### Noncompliant code example

The `case` is long, so a helper writes it: `cli_case N` prints a function
`cli` whose `case` has N branches, the last one `a | b | c)`.

```bash file=gen.sh
cli_case() {
  local i
  echo 'cli() {'
  echo '  case $1 in'
  for ((i = 1; i < $1; i++)); do echo "    c${i}) echo ${i} ;;"; done
  echo '    a | b | c) echo abc ;;'
  echo '  esac'
  echo '}'
}
```

```console
$ source gen.sh
$ { echo '#!/usr/bin/env bash'; cli_case 34; echo 'cli "$@"'; } >cli.sh
$ head -n 5 cli.sh
#!/usr/bin/env bash
cli() {
  case $1 in
    c1) echo 1 ;;
    c2) echo 2 ;;
$ bashq check --rule case-too-many-branches cli.sh
cli.sh:3:3 warning case has 34 branches (max 30) [case-too-many-branches]

✗ 1 issue: case-too-many-branches 1 (1 file, 1 function)
```

In a long `case`, a second branch for a value already handled is easy to
miss, and never runs:

```console
$ bash -c 'case $1 in build) echo "build 1" ;; test) echo test ;; build) echo "build 2" ;; esac' _ build
build 1
```

## How to fix it

Dispatch to functions named after the values, `"cmd::$1"`, after checking
with `declare -F "cmd::$1"` that the function exists; or split the values
into groups, each handled by a `case` in its own function.

### Compliant solution

```bash file=cli.sh
#!/usr/bin/env bash
cmd::build() { echo "building"; }
cmd::test() { echo "testing"; }
cli() {
  declare -F "cmd::$1" >/dev/null || { echo "unknown command: $1" >&2; return 2; }
  "cmd::$1" "${@:2}"
}
cli "$@"
```

The dispatch runs the function of the value, and `declare -F` rejects a
value that has none, a command of the system such as `rm` included:

```console
$ bashq check --rule case-too-many-branches cli.sh
✓ No issues (1 file, 3 functions)
$ bash cli.sh build
building
$ bash cli.sh test
testing
$ bash cli.sh deploy; echo "exit status: $?"
unknown command: deploy
exit status: 2
$ mkdir build; bash cli.sh rm -rf build; echo "exit status: $?"
unknown command: rm
exit status: 2
$ ls -d build
build
```

## What bashq reports

A `case` with more branches than the max: 30 pass, 31 are reported. The
finding is on the `case`.

```console
$ cli_case 30 >at.sh
$ bashq check --rule case-too-many-branches at.sh
✓ No issues (1 file, 1 function)
$ cli_case 31 >over.sh
$ bashq check --rule case-too-many-branches over.sh
over.sh:2:3 warning case has 31 branches (max 30) [case-too-many-branches]

✗ 1 issue: case-too-many-branches 1 (1 file, 1 function)
```

## What is not reported

One branch is one pattern list: `a | b | c)` is one branch, not three.
The 30 branches of `at.sh` above hold 32 patterns, and pass.

```console
$ grep -c 'a | b | c)' at.sh
1
```

## Resources

- [Bash manual: `case`](https://www.gnu.org/software/bash/manual/bash.html#index-case)
  and [`declare`](https://www.gnu.org/software/bash/manual/bash.html#index-declare)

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

`cli.sh` dispatches on its first argument with a `case` of 34 branches:
33 values `c1` to `c33`, then one branch for `a`, `b` and `c`.

```bash
#!/usr/bin/env bash
cli() {
  case $1 in
    c1) echo 1 ;;
    c2) echo 2 ;;
    # ... c3) to c33), one line each
    a | b | c) echo abc ;;
  esac
}
cli "$@"
```

```text
cli.sh:3:3 warning case has 34 branches (max 30) [case-too-many-branches]
```

In a long `case`, a second branch for a value already handled is easy to
miss, and never runs: bash takes the first branch whose pattern matches, and
here `build` prints `build 1`, never `build 2`.

```bash
case $1 in
  build) echo "build 1" ;;
  test) echo test ;;
  build) echo "build 2" ;;
esac
```

## How to fix it

Dispatch to functions named after the values, `"cmd::$1"`, after checking
with `declare -F "cmd::$1"` that the function exists; or split the values
into groups, each handled by a `case` in its own function.

### Compliant solution

```bash
#!/usr/bin/env bash
cmd::build() { echo "building"; }
cmd::test() { echo "testing"; }
cli() {
  declare -F "cmd::$1" >/dev/null || { echo "unknown command: $1" >&2; return 2; }
  "cmd::$1" "${@:2}"
}
cli "$@"
```

bashq reports nothing. The dispatch runs the function of the value:
`bash cli.sh build` prints `building`. `declare -F` rejects a value that
has none with status 2 and `unknown command: …` on stderr, a command of
the system such as `rm` included: `bash cli.sh rm -rf build` runs no `rm`,
and the directory `build` stays.

## What bashq reports

A `case` with more branches than the max: 30 pass, 31 are reported. The
finding is on the `case`.

```text
over.sh:2:3 warning case has 31 branches (max 30) [case-too-many-branches]
```

## What is not reported

One branch is one pattern list: `a | b | c)` is one branch, not three.
A `case` of 30 branches, the last of them `a | b | c)`, holds 32 patterns,
and passes.

## Resources

- [Bash manual: `case`](https://www.gnu.org/software/bash/manual/bash.html#index-case)
  and [`declare`](https://www.gnu.org/software/bash/manual/bash.html#index-declare)
